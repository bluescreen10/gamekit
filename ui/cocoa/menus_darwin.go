//go:build darwin && cgo

package cocoa

import (
	"sync"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// nativeMenu is an NSMenu, or a submenu of one. The items of a menu and of
// its submenus have the target of the top menu, which reports the action of
// the item that the user chooses.
type nativeMenu struct {
	menu id
	// root is the top menu. It is the menu itself for a top menu.
	root *nativeMenu
	// The fields below are for a top menu.
	target   id
	receiver component.EventReceiver
}

// menuTargetClass is GKMenuTarget, the target of the items of a menu. Its
// activate: method reports the action of an item, which the item names as
// its represented object.
var menuTargetClass = sync.OnceValue(func() id {
	return defineClass("GKMenuTarget", "NSObject", nil,
		method{"activate:", "v:o", func(self id, item uintptr) {
			menu, ok := boundObject(self).(*nativeMenu)
			if !ok || menu.receiver == nil {
				return
			}
			identifier := nsString{nsObject{id(sendO(id(item), selector("representedObject")))}}
			if identifier.isNil() || !identifier.isKindOfClass(classNamed("NSString")) {
				return
			}
			component.Send(menu.receiver, component.ActionEvent{ID: identifier.goString()})
		}},
	)
})

// newMenu makes an NSMenu with a title that enables its items only as the
// menu says. The caller owns it.
func newMenu(title string) id {
	menu := id(sendO(classNamed("NSMenu"), selector("alloc")))
	menu = id(sendOO(menu, selector("initWithTitle:"), uintptr(newString(title).id)))
	sendVO(menu, selector("setAutoenablesItems:"), 0)
	return menu
}

// NewNativeMenu makes an empty top menu. The receiver gets an ActionEvent
// when the user chooses an item.
func (platform) NewNativeMenu(receiver component.EventReceiver, title string) component.NativeMenu {
	defer autoreleasePool()()
	menu := &nativeMenu{menu: newMenu(title), target: newObject(menuTargetClass()), receiver: receiver}
	menu.root = menu
	bindObject(menu.target, menu)
	return componentMenu(menu)
}

// Release detaches the menu from its receiver and gives back the reference
// of the ui.Menu to the NSMenu.
func (menu *nativeMenu) Release() {
	menu.receiver = nil
	unbindObject(menu.target)
	(nsObject{menu.target}).release()
	(nsObject{menu.menu}).release()
}

func (menu *nativeMenu) Clear() {
	sendV(menu.menu, selector("removeAllItems"))
}

// AddItem adds an item for an action, with a shortcut, an icon and a
// tooltip.
func (menu *nativeMenu) AddItem(actionID, title string, isEnabled, isChecked bool, shortcut ui.Shortcut,
	source ui.IconSource, tooltip string) {
	defer autoreleasePool()()
	icon := iconImage(source, 16)
	if !icon.isNil() {
		icon.autorelease()
	}
	key, modifiers := keyEquivalent(shortcut)
	item := id(sendO(classNamed("NSMenuItem"), selector("alloc")))
	item = id(sendOOOO(item, selector("initWithTitle:action:keyEquivalent:"), uintptr(newString(title).id),
		uintptr(selector("activate:")), uintptr(newString(key).id)))
	(nsObject{item}).autorelease()
	sendVO(item, selector("setTarget:"), uintptr(menu.root.target))
	sendVO(item, selector("setRepresentedObject:"), uintptr(newString(actionID).id))
	sendVO(item, selector("setEnabled:"), boolArgument(isEnabled))
	sendVO(item, selector("setState:"), controlState(isChecked))
	sendVO(item, selector("setKeyEquivalentModifierMask:"), uintptr(modifiers))
	sendVO(item, selector("setImage:"), uintptr(icon.id))
	if tooltip != "" {
		sendVO(item, selector("setToolTip:"), uintptr(newString(tooltip).id))
	}
	sendVO(menu.menu, selector("addItem:"), uintptr(item))
}

// controlState returns NSControlStateValueOn or NSControlStateValueOff.
func controlState(isOn bool) uintptr {
	if isOn {
		return 1
	}
	return 0
}

func (menu *nativeMenu) AddSeparator() {
	sendVO(menu.menu, selector("addItem:"), sendO(classNamed("NSMenuItem"), selector("separatorItem")))
}

// AddSubmenu adds a submenu, which the parent menu owns.
func (menu *nativeMenu) AddSubmenu(title string) component.NativeMenu {
	defer autoreleasePool()()
	item := id(sendO(classNamed("NSMenuItem"), selector("alloc")))
	item = id(sendOOOO(item, selector("initWithTitle:action:keyEquivalent:"), uintptr(newString(title).id), 0,
		uintptr(newString("").id)))
	(nsObject{item}).autorelease()
	submenu := newMenu(title)
	(nsObject{submenu}).autorelease()
	sendVO(item, selector("setSubmenu:"), uintptr(submenu))
	sendVO(menu.menu, selector("addItem:"), uintptr(item))
	return componentMenu(&nativeMenu{menu: submenu, root: menu.root})
}

// SetActionState updates every item of an action, in the menu and its
// submenus. A negative value leaves the state as it is.
func (menu *nativeMenu) SetActionState(actionID string, enabled, checked int) {
	defer autoreleasePool()()
	setMenuActionState(menu.menu, newString(actionID), enabled, checked)
}

func setMenuActionState(menu id, identifier nsString, enabled, checked int) {
	for _, item := range (nsArray{nsObject{id(sendO(menu, selector("itemArray")))}}).objects() {
		if submenu := id(sendO(item, selector("submenu"))); submenu != 0 {
			setMenuActionState(submenu, identifier, enabled, checked)
			continue
		}
		if !identifier.isEqual(nsObject{id(sendO(item, selector("representedObject")))}) {
			continue
		}
		if enabled >= 0 {
			sendVO(item, selector("setEnabled:"), boolArgument(enabled != 0))
		}
		if checked >= 0 {
			sendVO(item, selector("setState:"), controlState(checked != 0))
		}
	}
}

// Popup opens the menu at a point of a view.
func (menu *nativeMenu) Popup(viewValue component.NativeView, x, y float64) {
	view, _ := viewValue.(*nativeView)
	if view == nil || view.object == 0 {
		return
	}
	anchor := nsView{nsResponder{nsObject{view.object}}}
	if !sendB(anchor.id, selector("isFlipped")) {
		y = anchor.bounds().size.height - y
	}
	sendBOPO(menu.menu, selector("popUpMenuPositioningItem:atLocation:inView:"), 0, nsPoint{x: x, y: y},
		uintptr(anchor.id))
}
