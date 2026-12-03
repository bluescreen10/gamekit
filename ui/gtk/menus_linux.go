//go:build linux && cgo

package gtk

import (
	"fmt"
	"sync/atomic"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

var menuSerial atomic.Uint64

var menuDataKey = gQuarkFromString(stringPointer("gamekit-menu"))

// menuEntry is an item of a menu, in the order that the application added
// it. The tray reads the entries, because the StatusNotifierItem protocol
// sends a menu as data.
type menuEntry struct {
	isSeparator bool
	actionID    string
	title       string
	submenu     *nativeMenu
}

// nativeMenu is a menu or a submenu. Each one has a GMenu model. The top menu
// also has the action group of all its items. The widgets that show the menu
// install that group under the prefix of the menu.
type nativeMenu struct {
	// root is the top menu. It is the menu itself for a top menu.
	root    *nativeMenu
	model   *gMenu
	entries []menuEntry
	// section is the part of the model that takes the next item. A separator
	// starts a new section.
	section *gMenu

	// The fields below are for the top menu only.

	// receiver gets an actionEvent when the user chooses an item.
	receiver  component.EventReceiver
	actions   *gSimpleActionGroup
	shortcuts *gListStore
	prefix    string
	// names are the names of the GActions by action identifier.
	names    map[string]string
	nextName int
	// bar is the menu bar that shows the menu, or nil.
	bar     *nativeMenuBar
	popover *gtkWidget
	// changed runs after the items or their states change, or is nil. The
	// tray of the menu sets it.
	changed func()
	// changeSource is the idle source that calls changed, or 0.
	changeSource cUint
}

// NewNativeMenu makes an empty top menu. GTK shows no title for a menu, so
// the title is not used.
func (platform) NewNativeMenu(receiver component.EventReceiver, title string) component.NativeMenu {
	menu := &nativeMenu{
		receiver:  receiver,
		model:     newGMenu(),
		actions:   newGSimpleActionGroup(),
		shortcuts: newGListStore(gtkShortcutGetType()),
		names:     make(map[string]string),
		prefix:    fmt.Sprintf("gkm%d", menuSerial.Add(1)),
	}
	menu.root = menu
	// The record lives as long as the model, which the menu bar, the tray
	// and the context menus also hold.
	gObjectSetQdataFull(menu.model.asObject(), menuDataKey, newNativeCallback(menu), gtkDestroyCallback())
	return componentMenu(menu)
}

// releaseNative runs when GTK frees the model of the top menu.
func (menu *nativeMenu) releaseNative() {
	if menu.changeSource != 0 {
		gSourceRemove(menu.changeSource)
	}
	if menu.popover != nil {
		if menu.popover.parent() != nil {
			menu.popover.unparent()
		}
		objectUnref(menu.popover)
	}
	objectUnref(menu.actions)
	objectUnref(menu.shortcuts)
}

// Release detaches the menu from its receiver and gives back the reference
// of the ui.Menu to the model.
func (menu *nativeMenu) Release() {
	menu.root.receiver = nil
	objectUnref(menu.model)
}

// notifyChanged calls changed when the main loop is idle, one time for all the
// changes of a rebuild.
func (menu *nativeMenu) notifyChanged() {
	root := menu.root
	if root.changeSource != 0 {
		return
	}
	root.changeSource = gIdleAddFull(200, gtkSourceCallback(), newNativeCallback(func() bool {
		root.changeSource = 0
		if root.changed != nil {
			root.changed()
		}
		return false
	}), gtkDestroyCallback())
}

// Clear removes the items of a top menu.
func (menu *nativeMenu) Clear() {
	menu.model.removeAll()
	menu.entries, menu.section = nil, nil
	for _, name := range menu.names {
		menu.actions.asActionMap().removeAction(name)
	}
	clear(menu.names)
	menu.shortcuts.removeAll()
	menu.notifyChanged()
}

// currentSection returns the section that takes the next item.
func (menu *nativeMenu) currentSection() *gMenu {
	if menu.section == nil {
		menu.section = newGMenu()
		gMenuAppendSection(menu.model, nil, menu.section.asMenuModel())
		objectUnref(menu.section)
	}
	return menu.section
}

// AddSeparator ends the section. GTK draws a line between sections.
func (menu *nativeMenu) AddSeparator() {
	menu.entries = append(menu.entries, menuEntry{isSeparator: true})
	menu.section = nil
	menu.currentSection()
	menu.notifyChanged()
}

func (menu *nativeMenu) AddSubmenu(title string) component.NativeMenu {
	submenu := &nativeMenu{root: menu.root, model: newGMenu()}
	menu.currentSection().appendSubmenu(title, submenu.model.asMenuModel())
	objectUnref(submenu.model)
	menu.entries = append(menu.entries, menuEntry{title: title, submenu: submenu})
	menu.notifyChanged()
	return componentMenu(submenu)
}

// newAction adds the GAction of an item to the action group. A checked item
// has a stateful action, which GTK shows with a check mark.
func (menu *nativeMenu) newAction(name, actionID string, isChecked bool) *gSimpleAction {
	root := menu.root
	var action *gSimpleAction
	if isChecked {
		action = newGSimpleActionStateful(name, nil, newGVariantBoolean(true))
	} else {
		action = newGSimpleAction(name, nil)
	}
	connectNativeArgument(action, "activate", gtkActionCallback(), func(_ *gVariant) {
		// GTK does not toggle a stateful action by itself.
		if state := action.asAction().state(); state != nil {
			action.setState(newGVariantBoolean(!state.isBoolean()))
			state.unref()
			root.notifyChanged()
		}
		component.Send(root.receiver, component.ActionEvent{ID: actionID})
	})
	root.actions.asActionMap().addAction(action.asAction())
	objectUnref(action)
	return action
}

// AddItem adds an item for an action. The key is a GTK accelerator, which
// already has its modifiers. GTK menus show no tooltips.
func (menu *nativeMenu) AddItem(actionID, title string, isEnabled, isChecked bool, shortcut ui.Shortcut,
	source ui.IconSource, tooltip string) {
	icon := nativeIcon(source, 16)
	defer releaseIcon(icon)
	key, _ := keyEquivalent(shortcut)
	root := menu.root
	name, exists := root.names[actionID]
	if !exists {
		root.nextName++
		name = fmt.Sprintf("a%d", root.nextName)
		root.names[actionID] = name
	}
	action := root.actions.asActionMap().lookupAction(name).asSimpleAction()
	if action == nil || isChecked && action.asAction().stateType() == nil {
		action = menu.newAction(name, actionID, isChecked)
	}
	action.setEnabled(isEnabled)

	detailedName := root.prefix + "." + name
	item := newGMenuItem(title, detailedName)
	defer objectUnref(item)
	if key != "" {
		item.setAttributeValue("accel", variantString(key))
		if trigger := gtkShortcutTriggerParseString(stringPointer(key)); trigger != nil {
			shortcut := newGTKShortcut(trigger, gtkNamedActionNew(stringPointer(detailedName)))
			gListStoreAppend(root.shortcuts, unsafe.Pointer(shortcut))
			objectUnref(shortcut)
		}
	}
	setMenuItemIcon(item, icon)

	menu.currentSection().appendItem(item)
	menu.entries = append(menu.entries, menuEntry{actionID: actionID, title: title})
	menu.notifyChanged()
}

// setMenuItemIcon gives an item an icon. A menu model takes a GIcon: an image
// is one, and an icon of the theme goes by its name.
func setMenuItemIcon(item *gMenuItem, icon *gdkPaintable) {
	switch {
	case icon == nil:
	case isInstance(icon, gdkTextureGetType()):
		item.setIcon(icon.asIcon())
	default:
		if name := gtkIconPaintableGetIconName((*gtkIconPaintable)(unsafe.Pointer(icon))); name != nil {
			themed := gThemedIconNew(name)
			item.setIcon(themed)
			objectUnref(themed)
		}
	}
}

// actionOf returns the GAction of an action identifier, or nil.
func (menu *nativeMenu) actionOf(actionID string) *gSimpleAction {
	root := menu.root
	name, exists := root.names[actionID]
	if !exists {
		return nil
	}
	return root.actions.asActionMap().lookupAction(name).asSimpleAction()
}

// SetActionState updates every item of an action. A negative value leaves the
// state as it is.
func (menu *nativeMenu) SetActionState(actionID string, enabled, checked int) {
	action := menu.actionOf(actionID)
	if action == nil {
		return
	}
	if enabled >= 0 {
		action.setEnabled(enabled != 0)
	}

	// A GAction cannot get a state later, so an action that becomes checked
	// is made again.
	isStateful := action.asAction().stateType() != nil
	if checked > 0 && !isStateful {
		wasEnabled := action.asAction().isEnabled()
		action = menu.newAction(menu.root.names[actionID], actionID, true)
		action.setEnabled(wasEnabled)
	} else if checked >= 0 && isStateful {
		action.setState(newGVariantBoolean(checked != 0))
	}
	menu.notifyChanged()
}

// activate chooses an item for the user.
func (menu *nativeMenu) activate(actionID string) {
	if name, exists := menu.root.names[actionID]; exists {
		menu.root.actions.asActionGroup().activateAction(name, nil)
	}
}

// Popup opens the menu at a point of a view.
func (menu *nativeMenu) Popup(viewValue component.NativeView, x, y float64) {
	view, _ := viewValue.(*nativeView)
	widget := view.outer
	if menu.popover != nil && menu.popover.parent() != widget {
		menu.popover.unparent()
		objectUnref(menu.popover)
		menu.popover = nil
	}
	if menu.popover == nil {
		menu.popover = gtkPopoverMenuNewFromModel(menu.model.asMenuModel())
		objectRefSink(menu.popover)
		menu.popover.asPopover().setHasArrow(false)
		menu.popover.setHalign(gtkAlignStart)
		menu.popover.setParent(widget)
	}
	widget.insertActionGroup(menu.prefix, menu.actions.asActionGroup())
	rect := gdkRectangle{x: cInt(x), y: cInt(y), width: 1, height: 1}
	menu.popover.asPopover().setPointingTo(&rect)
	menu.popover.asPopover().popup()
}

// SetMenu makes a menu the context menu of the view, which opens for the
// secondary button of the pointer. A nil menu removes it.
func (view *nativeView) SetMenu(menuValue component.NativeMenu) {
	menu, _ := menuValue.(*nativeMenu)
	if view.contextMenu == nil && menu != nil {
		gesture := gtkGestureClickNew()
		gesture.asGestureSingle().setButton(3)
		gesture.asEventController().setPropagationPhase(gtkPhaseCapture)
		connectNativeArgument(gesture, "pressed", gtkPressedCallback(), func(x, y float64) {
			if view.contextMenu != nil {
				gesture.setState(gtkEventSequenceClaimed)
				view.contextMenu.Popup(view, x, y)
			}
		})
		view.outer.addController(gesture.asEventController())
	}
	// The view keeps the model of the menu alive, so that the context menu
	// still opens after the application closes the ui.Menu.
	if menu != nil {
		objectRef(menu.model)
	}
	view.releaseContextMenu()
	view.contextMenu = menu
}

func (view *nativeView) releaseContextMenu() {
	if view.contextMenu != nil {
		objectUnref(view.contextMenu.model)
		view.contextMenu = nil
	}
}

func nativeBool(value bool) gBoolean {
	if value {
		return 1
	}
	return 0
}
