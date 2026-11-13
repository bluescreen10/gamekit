//go:build darwin && cgo

package cocoa

import (
	"fmt"
	"sync"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Menu bar ----

// nativeMenuBar is the main menu of the application while its window is the
// key window: the application menu, then the menus of the bar.
type nativeMenuBar struct {
	bar id
}

// menuBars holds the main menu that the first installed bar replaced, which
// comes back when that bar goes away.
var menuBars struct {
	previous id
}

// NewMenuBar makes a menu bar. It returns nil when a menu already belongs to
// another menu.
func (win *nativeWindow) NewMenuBar(menus []component.BarMenu) component.NativeMenuBar {
	defer autoreleasePool()()
	natives := make([]id, len(menus))
	for i, entry := range menus {
		menu, ok := entry.Menu.(*nativeMenu)
		if !ok || id(sendO(menu.menu, selector("supermenu"))) != 0 {
			return nil
		}
		natives[i] = menu.menu
	}
	bar := newMenu("Main Menu")
	sendVO(bar, selector("addItem:"), uintptr(applicationMenuItem()))
	for i, menu := range natives {
		title := newString(menus[i].Title)
		sendVO(menu, selector("setTitle:"), uintptr(title.id))
		item := newMenuItem(title, 0, "")
		sendVO(item, selector("setSubmenu:"), uintptr(menu))
		sendVO(bar, selector("addItem:"), uintptr(item))
	}
	return componentMenuBar(&nativeMenuBar{bar: bar})
}

// newMenuItem returns an autoreleased menu item with a title, an action and a
// key equivalent.
func newMenuItem(title nsString, action sel, key string) id {
	item := id(sendO(classNamed("NSMenuItem"), selector("alloc")))
	item = id(sendOOOO(item, selector("initWithTitle:action:keyEquivalent:"), uintptr(title.id), uintptr(action),
		uintptr(newString(key).id)))
	(nsObject{item}).autorelease()
	return item
}

// applicationMenuItem returns an autoreleased item with the application
// menu: About, Hide, Hide Others, Show All and Quit.
func applicationMenuItem() id {
	application := id(sendO(classNamed("NSRunningApplication"), selector("currentApplication")))
	name := nsString{nsObject{id(sendO(application, selector("localizedName")))}}.goString()
	if name == "" {
		processInfo := id(sendO(classNamed("NSProcessInfo"), selector("processInfo")))
		name = nsString{nsObject{id(sendO(processInfo, selector("processName")))}}.goString()
	}
	menu := newMenu(name)
	(nsObject{menu}).autorelease()
	sendVO(menu, selector("setAutoenablesItems:"), 1)
	add := func(title, action, key string) id {
		item := newMenuItem(newString(title), selector(action), key)
		sendVO(menu, selector("addItem:"), uintptr(item))
		return item
	}
	separator := func() {
		sendVO(menu, selector("addItem:"), sendO(classNamed("NSMenuItem"), selector("separatorItem")))
	}
	add("About "+name, "orderFrontStandardAboutPanel:", "")
	separator()
	add("Hide "+name, "hide:", "h")
	others := add("Hide Others", "hideOtherApplications:", "h")
	sendVO(others, selector("setKeyEquivalentModifierMask:"), modifierCommand|modifierOption)
	add("Show All", "unhideAllApplications:", "")
	separator()
	add("Quit "+name, "terminate:", "q")
	item := newMenuItem(newString(name), 0, "")
	sendVO(item, selector("setSubmenu:"), uintptr(menu))
	return item
}

// Install makes the bar the main menu.
func (bar *nativeMenuBar) Install() {
	application := sharedApplication()
	if id(sendO(application.id, selector("mainMenu"))) == bar.bar {
		return
	}
	if menuBars.previous == 0 {
		menuBars.previous = id(sendO(application.id, selector("mainMenu")))
		(nsObject{menuBars.previous}).retain()
	}
	sendVO(application.id, selector("setMainMenu:"), uintptr(bar.bar))
}

// Destroy removes the bar. The main menu that it replaced comes back, and
// the menus of the bar, which outlive it, leave it.
func (bar *nativeMenuBar) Destroy() {
	application := sharedApplication()
	if id(sendO(application.id, selector("mainMenu"))) == bar.bar {
		sendVO(application.id, selector("setMainMenu:"), uintptr(menuBars.previous))
		(nsObject{menuBars.previous}).release()
		menuBars.previous = 0
	}
	items := (nsArray{nsObject{id(sendO(bar.bar, selector("itemArray")))}}).objects()
	for i, item := range items {
		if i > 0 {
			sendVO(item, selector("setSubmenu:"), 0)
		}
	}
	(nsObject{bar.bar}).release()
}

// ---- Toolbar ----

// The kinds of toolbar items.
const (
	toolAction = iota
	toolSeparator
	toolSpace
	toolFlexibleSpace
)

// toolItem is an item of a toolbar.
type toolItem struct {
	kind    int
	id      string
	label   string
	icon    ui.IconSource
	enabled bool
}

// toolItems returns the items of a toolbar for its ui items and the actions
// that they name.
func toolItems(items []ui.ToolbarItem, actions []ui.Action) ([]toolItem, error) {
	byID := map[string]ui.Action{}
	for _, action := range actions {
		byID[action.ID] = action
	}
	tools := make([]toolItem, len(items))
	for i, item := range items {
		switch {
		case item.Separator:
			tools[i] = toolItem{kind: toolSeparator}
		case item.Space:
			tools[i] = toolItem{kind: toolSpace}
		case item.FlexibleSpace:
			tools[i] = toolItem{kind: toolFlexibleSpace}
		default:
			action, ok := byID[item.ActionID]
			if !ok {
				return nil, fmt.Errorf("ui: toolbar item names an unknown action %s", item.ActionID)
			}
			icon := action.Icon
			if icon.IsZero() {
				icon = ui.IconSource{SystemName: "circle"}
			}
			tools[i] = toolItem{kind: toolAction, id: action.ID, label: action.Text, icon: icon,
				enabled: action.Enabled}
		}
	}
	return tools, nil
}

// nativeToolbar is the NSToolbar of a window. A GKToolbarDelegate object is
// its delegate and the target of its items.
type nativeToolbar struct {
	toolbar     id
	window      id
	delegate    id
	identifiers id
	items       map[string]id
	receiver    component.EventReceiver
}

var toolbarCount int

// toolbarDelegateClass is GKToolbarDelegate.
var toolbarDelegateClass = sync.OnceValue(func() id {
	identifiers := func(self id, _ uintptr) uintptr {
		return uintptr(boundObject(self).(*nativeToolbar).identifiers)
	}
	return defineClass("GKToolbarDelegate", "NSObject", []string{"NSToolbarDelegate"},
		method{"toolbar:itemForItemIdentifier:willBeInsertedIntoToolbar:", "o:ooo",
			func(self id, _, identifier, _ uintptr) uintptr {
				bar := boundObject(self).(*nativeToolbar)
				return uintptr(bar.items[nsString{nsObject{id(identifier)}}.goString()])
			}},
		method{"toolbarDefaultItemIdentifiers:", "o:o", identifiers},
		method{"toolbarAllowedItemIdentifiers:", "o:o", identifiers},
		method{"activate:", "v:o", func(self id, item uintptr) {
			bar, ok := boundObject(self).(*nativeToolbar)
			if !ok || bar.receiver == nil {
				return
			}
			identifier := nsString{nsObject{id(sendO(id(item), selector("itemIdentifier")))}}.goString()
			component.Send(bar.receiver, component.ActionEvent{ID: identifier})
		}},
	)
})

// NewToolbar gives a window a toolbar. The receiver gets an ActionEvent when
// the user clicks an item.
func (platform) NewToolbar(receiver component.EventReceiver, winValue component.NativeWindow, items []ui.ToolbarItem,
	actions []ui.Action, showsLabels bool) (component.NativeToolbar, error) {
	defer autoreleasePool()()
	win, _ := winValue.(*nativeWindow)
	if win == nil {
		return nil, ui.ErrClosed
	}
	tools, err := toolItems(items, actions)
	if err != nil {
		return nil, err
	}
	bar := &nativeToolbar{window: win.window.id, delegate: newObject(toolbarDelegateClass()),
		items: map[string]id{}, receiver: receiver}
	bindObject(bar.delegate, bar)
	var identifiers []id
	for _, tool := range tools {
		switch tool.kind {
		case toolSeparator, toolSpace:
			identifiers = append(identifiers, constantString("NSToolbarSpaceItemIdentifier").id)
		case toolFlexibleSpace:
			identifiers = append(identifiers, constantString("NSToolbarFlexibleSpaceItemIdentifier").id)
		default:
			bar.items[tool.id] = newToolbarItem(tool, bar.delegate)
			identifiers = append(identifiers, newString(tool.id).id)
		}
	}
	bar.identifiers = newArray(identifiers...).id
	(nsObject{bar.identifiers}).retain()

	toolbarCount++
	name := newString(fmt.Sprintf("dev.gamekit.toolbar.%d", toolbarCount))
	bar.toolbar = id(sendO(classNamed("NSToolbar"), selector("alloc")))
	bar.toolbar = id(sendOO(bar.toolbar, selector("initWithIdentifier:"), uintptr(name.id)))
	sendVO(bar.toolbar, selector("setDelegate:"), uintptr(bar.delegate))
	const (
		nsToolbarDisplayModeIconAndLabel = 1
		nsToolbarDisplayModeIconOnly     = 2
	)
	mode := nsToolbarDisplayModeIconOnly
	if showsLabels {
		mode = nsToolbarDisplayModeIconAndLabel
	}
	sendVO(bar.toolbar, selector("setDisplayMode:"), uintptr(mode))
	sendVO(bar.toolbar, selector("setAllowsUserCustomization:"), 0)
	sendVO(bar.window, selector("setToolbar:"), uintptr(bar.toolbar))
	return componentToolbar(bar), nil
}

// newToolbarItem makes the retained item of an action, with the target of
// the toolbar.
func newToolbarItem(tool toolItem, target id) id {
	item := id(sendO(classNamed("NSToolbarItem"), selector("alloc")))
	item = id(sendOO(item, selector("initWithItemIdentifier:"), uintptr(newString(tool.id).id)))
	label := tool.label
	if label == "" {
		label = tool.id
	}
	text := uintptr(newString(label).id)
	sendVO(item, selector("setLabel:"), text)
	sendVO(item, selector("setPaletteLabel:"), text)
	sendVO(item, selector("setToolTip:"), text)
	icon := iconImage(tool.icon, 0)
	sendVO(item, selector("setImage:"), uintptr(icon.id))
	if !icon.isNil() {
		icon.release()
	}
	sendVO(item, selector("setTarget:"), uintptr(target))
	sendVO(item, selector("setAction:"), uintptr(selector("activate:")))
	sendVO(item, selector("setAutovalidates:"), 0)
	sendVO(item, selector("setEnabled:"), boolArgument(tool.enabled))
	return item
}

// SetEnabled enables or disables the item of an action.
func (bar *nativeToolbar) SetEnabled(actionID string, isEnabled bool) {
	if item, ok := bar.items[actionID]; ok {
		sendVO(item, selector("setEnabled:"), boolArgument(isEnabled))
	}
}

// Destroy removes the toolbar from its window.
func (bar *nativeToolbar) Destroy() {
	bar.receiver = nil
	if id(sendO(bar.window, selector("toolbar"))) == bar.toolbar {
		sendVO(bar.window, selector("setToolbar:"), 0)
	}
	sendVO(bar.toolbar, selector("setDelegate:"), 0)
	(nsObject{bar.toolbar}).release()
	for _, item := range bar.items {
		(nsObject{item}).release()
	}
	(nsObject{bar.identifiers}).release()
	unbindObject(bar.delegate)
	(nsObject{bar.delegate}).release()
}
