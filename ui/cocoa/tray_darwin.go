//go:build darwin && cgo

package cocoa

import (
	"errors"
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// nativeTray is a status item in the menu bar. A GKTrayTarget object is the
// target of its button.
type nativeTray struct {
	item     id
	target   id
	receiver component.EventReceiver
}

// trayTargetClass is GKTrayTarget, the class of the target of the button of
// a status item. Its activate: method reports a click to the tray.
var trayTargetClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKTrayTarget", "NSObject", nil,
		objc.Method{Selector: "activate:", Shape: "v:o", Function: func(self id, _ uintptr) {
			if tray, ok := objc.Bound(self).(*nativeTray); ok && tray.receiver != nil {
				component.Send(tray.receiver, component.ActivateEvent{})
			}
		}},
	)
})

// NewTray adds a status item to the menu bar. The receiver gets an
// ActivateEvent when the user clicks it.
func (platform) NewTray(receiver component.EventReceiver) (component.NativeTray, error) {
	const nsVariableStatusItemLength = -1
	statusBar := id(objc.SendO(classNSStatusBar, selSystemStatusBar))
	item := id(objc.SendOD(statusBar, selStatusItemWithLength, nsVariableStatusItemLength))
	if item == 0 {
		return nil, errors.New("ui/cocoa: the menu bar could not create a status item")
	}
	(nsObject{item}).retain()
	tray := &nativeTray{item: item, target: newObject(trayTargetClass()), receiver: receiver}
	objc.Bind(tray.target, tray)
	button := tray.button()
	objc.SendVO(button, selSetTarget, uintptr(tray.target))
	objc.SendVO(button, selSetAction, uintptr(selActivate))
	return componentTray(tray), nil
}

// button returns the button of the status item.
func (tray *nativeTray) button() id {
	return id(objc.SendO(tray.item, selButton))
}

// Configure sets the icon, the title and the tooltip of the item. A template
// icon follows the appearance of the menu bar.
func (tray *nativeTray) Configure(source ui.IconSource, title, tooltip string) {
	defer objc.AutoreleasePool()()
	const (
		nsNoImage      = 0
		nsImageOnly    = 1
		nsImageLeading = 7
		menuBarHeight  = 18
	)
	icon := iconImage(source, 15)
	defer icon.release()
	var image id
	if !icon.isNil() {
		image = id(objc.SendO(icon.id, selCopy))
		(nsObject{image}).autorelease()
		objc.SendVO(image, selSetTemplate, boolArgument(source.SystemName != ""))
		if size := objc.SendS(image, selSize); size.Height > menuBarHeight {
			scale := menuBarHeight / size.Height
			objc.SendVS(image, selSetSize, nsSize{Width: size.Width * scale, Height: menuBarHeight})
		}
	}
	button := tray.button()
	objc.SendVO(button, selSetImage, uintptr(image))
	objc.SendVO(button, selSetTitle, uintptr(newString(title).id))
	position := nsNoImage
	switch {
	case image != 0 && title != "":
		position = nsImageLeading
	case image != 0:
		position = nsImageOnly
	}
	objc.SendVO(button, selSetImagePosition, uintptr(position))
	var tip uintptr
	if tooltip != "" {
		tip = uintptr(newString(tooltip).id)
	}
	objc.SendVO(button, selSetToolTip, tip)
}

func (tray *nativeTray) SetVisible(isVisible bool) {
	objc.SendVO(tray.item, selSetVisible, boolArgument(isVisible))
}

// SetAttention highlights the item and tints it with the accent color.
func (tray *nativeTray) SetAttention(needsAttention bool) {
	button := tray.button()
	objc.SendVO(button, selHighlight, boolArgument(needsAttention))
	var tint uintptr
	if needsAttention {
		tint = uintptr(namedColor("controlAccentColor").id)
	}
	objc.SendVO(button, selSetContentTintColor, tint)
}

// SetMenu sets the menu that opens from the item. A nil menu removes it.
func (tray *nativeTray) SetMenu(menuValue component.NativeMenu) {
	menu, _ := menuValue.(*nativeMenu)
	var object uintptr
	if menu != nil {
		object = uintptr(menu.menu)
	}
	objc.SendVO(tray.item, selSetMenu, object)
}

// Bounds returns the frame of the item on the screen, in points from the top
// left corner of the primary screen.
func (tray *nativeTray) Bounds() (ui.Rect, error) {
	errNotShown := errors.New("ui/cocoa: the status item is not shown in the menu bar")
	window := id(objc.SendO(tray.button(), selWindow))
	if window == 0 {
		return ui.Rect{}, errNotShown
	}
	frame := objc.SendR(window, selFrame)
	if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
		return ui.Rect{}, errNotShown
	}
	top := frame.Origin.Y + frame.Size.Height
	screens := nsArray{nsObject{id(objc.SendO(classNSScreen, selScreens))}}
	if primary := screens.firstObject(); primary != 0 {
		screen := objc.SendR(primary, selFrame)
		top = screen.Origin.Y + screen.Size.Height - top
	} else {
		top = 0
	}
	return ui.Rect{
		Position: ui.Point{X: int(frame.Origin.X), Y: int(top)},
		Size:     ui.Size{Width: int(frame.Size.Width), Height: int(frame.Size.Height)},
	}, nil
}

// Destroy removes the item from the menu bar.
func (tray *nativeTray) Destroy() {
	tray.receiver = nil
	objc.SendVO(tray.button(), selSetTarget, 0)
	statusBar := id(objc.SendO(classNSStatusBar, selSystemStatusBar))
	objc.SendVO(statusBar, selRemoveStatusItem, uintptr(tray.item))
	(nsObject{tray.item}).release()
	objc.Unbind(tray.target)
	(nsObject{tray.target}).release()
}
