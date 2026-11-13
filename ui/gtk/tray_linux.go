//go:build linux && cgo

package gtk

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

var traySerial atomic.Uint64

type trayMenuEntry struct {
	action     string
	properties map[string]any
	children   []int
}

type nativeTray struct {
	bus                *gDBusConnection
	itemPath, menuPath string
	item, menu         *nativeBusObject
	watch              cUint
	// receiver gets an activateEvent when the user activates the item.
	receiver                 component.EventReceiver
	title, tooltip, iconName string
	pixmap                   *gVariant
	visible, attention       bool
	model                    *nativeMenu
	revision                 uint32
	entries                  []trayMenuEntry
}

// errNoSessionBus is the error of a tray without a session bus, which carries
// the StatusNotifierItem protocol.
var errNoSessionBus = errors.Join(ui.ErrNotSupported,
	errors.New("ui/gtk: a system tray needs a D-Bus session bus"))

// NewTray registers a StatusNotifierItem on the session bus. It returns an
// error when the process has no session bus.
func (platform) NewTray(receiver component.EventReceiver) (component.NativeTray, error) {
	address := gDBusAddressGetForBusSync(gBusTypeSession, nil, nil)
	if address == nil {
		return nil, errNoSessionBus
	}
	bus := gDBusConnectionNewForAddressSync(address, gDBusConnectionFlagsAuthenticationClient|gDBusConnectionFlagsMessageBusConnection, nil, nil, nil)
	gFree(unsafe.Pointer(address))
	if bus == nil {
		return nil, errNoSessionBus
	}
	bus.setExitOnClose(false)
	serial := traySerial.Add(1)
	tray := &nativeTray{bus: bus, visible: true, receiver: receiver,
		itemPath: fmt.Sprintf("/StatusNotifierItem/gamekit%d", serial), menuPath: fmt.Sprintf("/MenuBar/gamekit%d", serial)}
	var err error
	tray.item, err = registerNativeBusObject(bus, tray.itemPath, trayItemXML, &nativeBusMethods{
		method: func(method string, _ *gVariant, invocation *gDBusMethodInvocation) {
			if method == "Activate" || method == "SecondaryActivate" {
				component.Send(tray.receiver, component.ActivateEvent{})
			}
			invocation.returnValue(nil)
		}, property: tray.itemProperty,
	})
	if err == nil {
		tray.menu, err = registerNativeBusObject(bus, tray.menuPath, trayMenuXML, &nativeBusMethods{method: tray.menuCall, property: tray.menuProperty})
	}
	if err != nil {
		tray.Destroy()
		return nil, err
	}
	tray.rebuild()
	tray.watch = gBusWatchNameOnConnection(bus, stringPointer("org.kde.StatusNotifierWatcher"), 0,
		gtkBusAppearedCallback(), gtkBusVanishedCallback(), newNativeCallback(&nativeBusWatch{
			appeared: func() {
				reply, _ := callNativeBus(bus, "org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher", "org.kde.StatusNotifierWatcher",
					"RegisterStatusNotifierItem", variantTuple(variantString(tray.itemPath)), "", 2000)
				if reply != nil {
					reply.unref()
				}
			}, vanished: func() {},
		}), gtkDestroyCallback())
	return componentTray(tray), nil
}

func (tray *nativeTray) Destroy() {
	tray.SetMenu(nil)
	if tray.watch != 0 {
		gBusUnwatchName(tray.watch)
	}
	if tray.item != nil {
		tray.item.close()
	}
	if tray.menu != nil {
		tray.menu.close()
	}
	if tray.pixmap != nil {
		tray.pixmap.unref()
	}
	tray.bus.closeSync(nil, nil)
	objectUnref(tray.bus)
}

func (tray *nativeTray) Configure(icon ui.IconSource, title, tooltip string) {
	tray.title, tray.tooltip, tray.iconName = title, tooltip, ""
	if tray.pixmap != nil {
		tray.pixmap.unref()
		tray.pixmap = nil
	}
	if icon.Image != nil && !icon.Image.Bounds().Empty() {
		pixels, width, height := component.RGBAPixels(icon.Image)
		for i := 0; i < len(pixels); i += 4 {
			pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = pixels[i+3], pixels[i], pixels[i+1], pixels[i+2]
		}
		tray.pixmap = variantArray("(iiay)", []*gVariant{variantTuple(newGVariantInt32(width), newGVariantInt32(height), variantBytes(pixels))}).refSink()
	} else if paintable := nativeIcon(icon, 15); paintable != nil {
		tray.iconName = (*gtkIconPaintable)(paintable).iconName()
		objectUnref(paintable)
	}
	for _, signal := range []string{"NewTitle", "NewIcon", "NewToolTip"} {
		tray.signal(signal, nil)
	}
}

func (tray *nativeTray) signal(signal string, parameters *gVariant) {
	gDBusConnectionEmitSignal(tray.bus, nil, stringPointer(tray.itemPath), stringPointer("org.kde.StatusNotifierItem"), stringPointer(signal), parameters, nil)
}

func (tray *nativeTray) status() string {
	if !tray.visible {
		return "Passive"
	}
	if tray.attention {
		return "NeedsAttention"
	}
	return "Active"
}

// SetAttention asks the tray host to draw attention to the item.
func (tray *nativeTray) SetAttention(needsAttention bool) {
	tray.attention = needsAttention
	tray.SetVisible(tray.visible)
}

// Bounds reports no position: the StatusNotifierItem protocol does not tell an
// item where the host shows it.
// bounds returns ErrNotSupported. StatusNotifierItem hosts do not report
// where they show an item.
func (tray *nativeTray) Bounds() (ui.Rect, error) {
	return ui.Rect{}, fmt.Errorf("ui/gtk: StatusNotifierItem hosts do not report where they show an item: %w",
		ui.ErrNotSupported)
}

func (tray *nativeTray) SetVisible(visible bool) {
	tray.visible = visible
	tray.signal("NewStatus", variantTuple(variantString(tray.status())))
}

func (tray *nativeTray) pixmaps() *gVariant {
	if tray.pixmap != nil {
		return tray.pixmap.ref()
	}
	return variantArray("(iiay)", nil)
}

func (tray *nativeTray) itemProperty(name string) *gVariant {
	switch name {
	case "Category":
		return variantString("ApplicationStatus")
	case "Id":
		name := goString(gGetPrgname())
		if name == "" {
			name = "gamekit"
		}
		return variantString(name)
	case "Title":
		return variantString(tray.title)
	case "Status":
		return variantString(tray.status())
	case "WindowId":
		return newGVariantInt32(0)
	case "IconName", "AttentionIconName":
		return variantString(tray.iconName)
	case "IconPixmap":
		return tray.pixmaps()
	case "ToolTip":
		return variantTuple(variantString(tray.iconName), variantArray("(iiay)", nil), variantString(tray.tooltip), variantString(""))
	case "ItemIsMenu":
		return newGVariantBoolean(false)
	case "Menu":
		return newGVariantObjectPath(tray.menuPath)
	}
	return nil
}

func (tray *nativeTray) menuProperty(name string) *gVariant {
	switch name {
	case "Version":
		return newGVariantUint32(3)
	case "TextDirection":
		if gtkWidgetGetDefaultDirection() == gtkTextDirRTL {
			return variantString("rtl")
		}
		return variantString("ltr")
	case "Status":
		return variantString("normal")
	default:
		return variantStrings(nil)
	}
}

func (tray *nativeTray) SetMenu(modelValue component.NativeMenu) {
	model, _ := modelValue.(*nativeMenu)
	if model != nil {
		objectRef(model.model)
	}
	if tray.model != nil {
		tray.model.changed = nil
		objectUnref(tray.model.model)
	}
	tray.model = model
	if model != nil {
		model.changed = tray.changed
	}
	tray.changed()
}

func (tray *nativeTray) changed() {
	tray.revision++
	tray.rebuild()
	gDBusConnectionEmitSignal(tray.bus, nil, stringPointer(tray.menuPath), stringPointer("com.canonical.dbusmenu"), stringPointer("LayoutUpdated"),
		variantTuple(newGVariantUint32(cUint32(tray.revision)), newGVariantInt32(0)), nil)
}

// rebuild makes the flat list of entries that the menu protocol names by
// index. Entry 0 is the root.
func (tray *nativeTray) rebuild() {
	tray.entries = []trayMenuEntry{{properties: map[string]any{"children-display": "submenu"}}}
	if tray.model != nil {
		tray.addEntries(tray.model, 0)
	}
}

// addEntries adds the items of a menu under a parent entry. The protocol
// reads an underscore as a mnemonic, so each one is doubled.
func (tray *nativeTray) addEntries(menu *nativeMenu, parent int) {
	for _, item := range menu.entries {
		entry := trayMenuEntry{action: item.actionID, properties: make(map[string]any)}
		switch {
		case item.isSeparator:
			entry.properties["type"] = "separator"
		case item.submenu != nil:
			entry.properties["label"] = strings.ReplaceAll(item.title, "_", "__")
			entry.properties["children-display"] = "submenu"
		default:
			entry.properties["label"] = strings.ReplaceAll(item.title, "_", "__")
			tray.addActionState(entry.properties, menu.actionOf(item.actionID))
		}

		id := len(tray.entries)
		tray.entries = append(tray.entries, entry)
		tray.entries[parent].children = append(tray.entries[parent].children, id)
		if item.submenu != nil {
			tray.addEntries(item.submenu, id)
		}
	}
}

// addActionState adds whether an item is enabled and checked.
func (tray *nativeTray) addActionState(properties map[string]any, action *gSimpleAction) {
	if action == nil {
		return
	}
	properties["enabled"] = action.asAction().isEnabled()
	if state := action.asAction().state(); state != nil {
		properties["toggle-type"] = "checkmark"
		checked := 0
		if state.isBoolean() {
			checked = 1
		}
		properties["toggle-state"] = checked
		state.unref()
	}
}

func trayProperties(properties map[string]any) *gVariant {
	values := make(map[string]*gVariant, len(properties))
	for name, value := range properties {
		switch value := value.(type) {
		case string:
			values[name] = variantString(value)
		case bool:
			values[name] = newGVariantBoolean(value)
		case int:
			values[name] = newGVariantInt32(value)
		}
	}
	return variantDictionary(values)
}

func (tray *nativeTray) layout(id, depth int) *gVariant {
	entry := tray.entries[id]
	var children []*gVariant
	if depth != 0 {
		for _, child := range entry.children {
			children = append(children, tray.layout(child, max(-1, depth-1)).newVariant())
		}
	}
	return variantTuple(newGVariantInt32(id), trayProperties(entry.properties), variantArray("v", children))
}

func (tray *nativeTray) activateEntry(id int, kind string) bool {
	if id <= 0 || id >= len(tray.entries) {
		return false
	}
	entry := tray.entries[id]
	if kind == "clicked" && entry.action != "" && tray.model != nil {
		tray.model.activate(entry.action)
	}
	return true
}

func (tray *nativeTray) menuCall(method string, parameters *gVariant, invocation *gDBusMethodInvocation) {
	var reply *gVariant
	switch method {
	case "GetLayout":
		id, depth := variantChildInt(parameters, 0), variantChildInt(parameters, 1)
		if id < 0 || id >= len(tray.entries) {
			id = 0
		}
		reply = variantTuple(newGVariantUint32(cUint32(tray.revision)), tray.layout(id, depth))
	case "GetGroupProperties":
		ids := parameters.childValue(0)
		var properties []*gVariant
		for i := gSize(0); i < gSize(ids.nChildren()); i++ {
			id := variantChildInt(ids, int(i))
			if id >= 0 && id < len(tray.entries) {
				properties = append(properties, variantTuple(newGVariantInt32(id), trayProperties(tray.entries[id].properties)))
			}
		}
		ids.unref()
		reply = variantTuple(variantArray("(ia{sv})", properties))
	case "GetProperty":
		id, name := variantChildInt(parameters, 0), variantChildString(parameters, 1)
		value := any("")
		if id >= 0 && id < len(tray.entries) {
			if property, ok := tray.entries[id].properties[name]; ok {
				value = property
			}
		}
		var native *gVariant
		switch value := value.(type) {
		case string:
			native = variantString(value)
		case bool:
			native = newGVariantBoolean(value)
		case int:
			native = newGVariantInt32(value)
		}
		reply = variantTuple(native.newVariant())
	case "Event":
		tray.activateEntry(variantChildInt(parameters, 0), variantChildString(parameters, 1))
	case "EventGroup":
		events := parameters.childValue(0)
		var failures []*gVariant
		for i := gSize(0); i < gSize(events.nChildren()); i++ {
			event := events.childValue(int(i))
			id := variantChildInt(event, 0)
			if !tray.activateEntry(id, variantChildString(event, 1)) {
				failures = append(failures, newGVariantInt32(id))
			}
			event.unref()
		}
		events.unref()
		reply = variantTuple(variantArray("i", failures))
	case "AboutToShow":
		reply = variantTuple(newGVariantBoolean(false))
	case "AboutToShowGroup":
		reply = variantTuple(variantArray("i", nil), variantArray("i", nil))
	default:
		invocation.returnDbusError("org.freedesktop.DBus.Error.UnknownMethod", "Unknown method "+method)
		return
	}
	invocation.returnValue(reply)
}
