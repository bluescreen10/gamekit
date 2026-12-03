//go:build darwin && cgo

package cocoa

import (
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// nativeMenu is an NSMenu, or a submenu of one. The items of a menu and of its
// submenus have the target of the top menu. That target reports the action of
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
	return objc.DefineClass("GKMenuTarget", "NSObject", nil,
		objc.Method{Selector: "activate:", Shape: "v:o", Function: func(self id, item uintptr) {
			menu, ok := objc.Bound(self).(*nativeMenu)
			if !ok || menu.receiver == nil {
				return
			}
			identifier := nsString{nsObject{id(objc.SendO(id(item), selRepresentedObject))}}
			if identifier.isNil() || !identifier.isKindOfClass(classNSString) {
				return
			}
			component.Send(menu.receiver, component.ActionEvent{ID: identifier.goString()})
		}},
	)
})

// newMenu makes an NSMenu with a title that enables its items only as the
// menu says. The caller owns it.
func newMenu(title string) id {
	menu := id(objc.SendO(classNSMenu, selAlloc))
	menu = id(objc.SendOO(menu, selInitWithTitle, uintptr(newString(title).id)))
	objc.SendVO(menu, selSetAutoenablesItems, 0)
	return menu
}

// NewNativeMenu makes an empty top menu. The receiver gets an ActionEvent
// when the user chooses an item.
func (platform) NewNativeMenu(receiver component.EventReceiver, title string) component.NativeMenu {
	defer objc.AutoreleasePool()()
	menu := &nativeMenu{menu: newMenu(title), target: newObject(menuTargetClass()), receiver: receiver}
	menu.root = menu
	objc.Bind(menu.target, menu)
	return componentMenu(menu)
}

// Release detaches the menu from its receiver and gives back the reference
// of the ui.Menu to the NSMenu.
func (menu *nativeMenu) Release() {
	menu.receiver = nil
	objc.Unbind(menu.target)
	(nsObject{menu.target}).release()
	(nsObject{menu.menu}).release()
}

func (menu *nativeMenu) Clear() {
	objc.SendV(menu.menu, selRemoveAllItems)
}

// AddItem adds an item for an action, with a shortcut, an icon and a
// tooltip.
func (menu *nativeMenu) AddItem(actionID, title string, isEnabled, isChecked bool, shortcut ui.Shortcut,
	source ui.IconSource, tooltip string) {
	defer objc.AutoreleasePool()()
	icon := iconImage(source, 16)
	if !icon.isNil() {
		icon.autorelease()
	}
	key, modifiers := keyEquivalent(shortcut)
	item := id(objc.SendO(classNSMenuItem, selAlloc))
	item = id(objc.SendOOOO(item, selInitWithTitleActionKeyEquivalent, uintptr(newString(title).id),
		uintptr(selActivate), uintptr(newString(key).id)))
	(nsObject{item}).autorelease()
	objc.SendVO(item, selSetTarget, uintptr(menu.root.target))
	objc.SendVO(item, selSetRepresentedObject, uintptr(newString(actionID).id))
	objc.SendVO(item, selSetEnabled, boolArgument(isEnabled))
	objc.SendVO(item, selSetState, controlState(isChecked))
	objc.SendVO(item, selSetKeyEquivalentModifierMask, uintptr(modifiers))
	objc.SendVO(item, selSetImage, uintptr(icon.id))
	if tooltip != "" {
		objc.SendVO(item, selSetToolTip, uintptr(newString(tooltip).id))
	}
	objc.SendVO(menu.menu, selAddItem, uintptr(item))
}

// controlState returns NSControlStateValueOn or NSControlStateValueOff.
func controlState(isOn bool) uintptr {
	if isOn {
		return 1
	}
	return 0
}

func (menu *nativeMenu) AddSeparator() {
	objc.SendVO(menu.menu, selAddItem, objc.SendO(classNSMenuItem, selSeparatorItem))
}

// AddSubmenu adds a submenu, which the parent menu owns.
func (menu *nativeMenu) AddSubmenu(title string) component.NativeMenu {
	defer objc.AutoreleasePool()()
	item := id(objc.SendO(classNSMenuItem, selAlloc))
	item = id(objc.SendOOOO(item, selInitWithTitleActionKeyEquivalent, uintptr(newString(title).id), 0,
		uintptr(newString("").id)))
	(nsObject{item}).autorelease()
	submenu := newMenu(title)
	(nsObject{submenu}).autorelease()
	objc.SendVO(item, selSetSubmenu, uintptr(submenu))
	objc.SendVO(menu.menu, selAddItem, uintptr(item))
	return componentMenu(&nativeMenu{menu: submenu, root: menu.root})
}

// SetActionState updates every item of an action, in the menu and its
// submenus. A negative value leaves the state as it is.
func (menu *nativeMenu) SetActionState(actionID string, enabled, checked int) {
	defer objc.AutoreleasePool()()
	setMenuActionState(menu.menu, newString(actionID), enabled, checked)
}

func setMenuActionState(menu id, identifier nsString, enabled, checked int) {
	for _, item := range (nsArray{nsObject{id(objc.SendO(menu, selItemArray))}}).objects() {
		if submenu := id(objc.SendO(item, selSubmenu)); submenu != 0 {
			setMenuActionState(submenu, identifier, enabled, checked)
			continue
		}
		if !identifier.isEqual(nsObject{id(objc.SendO(item, selRepresentedObject))}) {
			continue
		}
		if enabled >= 0 {
			objc.SendVO(item, selSetEnabled, boolArgument(enabled != 0))
		}
		if checked >= 0 {
			objc.SendVO(item, selSetState, controlState(checked != 0))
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
	if !objc.SendB(anchor.id, selIsFlipped) {
		y = anchor.bounds().Size.Height - y
	}
	objc.SendBOPO(menu.menu, selPopUpMenuPositioningItemAtLocationInView, 0, nsPoint{X: x, Y: y},
		uintptr(anchor.id))
}
