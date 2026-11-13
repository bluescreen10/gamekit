//go:build darwin && cgo

package cocoa

import (
	"errors"
	"sync"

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
	return defineClass("GKTrayTarget", "NSObject", nil,
		method{"activate:", "v:o", func(self id, _ uintptr) {
			if tray, ok := boundObject(self).(*nativeTray); ok && tray.receiver != nil {
				component.Send(tray.receiver, component.ActivateEvent{})
			}
		}},
	)
})

// NewTray adds a status item to the menu bar. The receiver gets an
// ActivateEvent when the user clicks it.
func (platform) NewTray(receiver component.EventReceiver) (component.NativeTray, error) {
	const nsVariableStatusItemLength = -1
	statusBar := id(sendO(classNamed("NSStatusBar"), selector("systemStatusBar")))
	item := id(sendOD(statusBar, selector("statusItemWithLength:"), nsVariableStatusItemLength))
	if item == 0 {
		return nil, errors.New("ui/cocoa: the menu bar could not create a status item")
	}
	(nsObject{item}).retain()
	tray := &nativeTray{item: item, target: newObject(trayTargetClass()), receiver: receiver}
	bindObject(tray.target, tray)
	button := tray.button()
	sendVO(button, selector("setTarget:"), uintptr(tray.target))
	sendVO(button, selector("setAction:"), uintptr(selector("activate:")))
	return componentTray(tray), nil
}

// button returns the button of the status item.
func (tray *nativeTray) button() id {
	return id(sendO(tray.item, selector("button")))
}

// Configure sets the icon, the title and the tooltip of the item. A template
// icon follows the appearance of the menu bar.
func (tray *nativeTray) Configure(source ui.IconSource, title, tooltip string) {
	defer autoreleasePool()()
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
		image = id(sendO(icon.id, selector("copy")))
		(nsObject{image}).autorelease()
		sendVO(image, selector("setTemplate:"), boolArgument(source.SystemName != ""))
		if size := sendS(image, selector("size")); size.height > menuBarHeight {
			scale := menuBarHeight / size.height
			sendVS(image, selector("setSize:"), nsSize{width: size.width * scale, height: menuBarHeight})
		}
	}
	button := tray.button()
	sendVO(button, selector("setImage:"), uintptr(image))
	sendVO(button, selector("setTitle:"), uintptr(newString(title).id))
	position := nsNoImage
	switch {
	case image != 0 && title != "":
		position = nsImageLeading
	case image != 0:
		position = nsImageOnly
	}
	sendVO(button, selector("setImagePosition:"), uintptr(position))
	var tip uintptr
	if tooltip != "" {
		tip = uintptr(newString(tooltip).id)
	}
	sendVO(button, selector("setToolTip:"), tip)
}

func (tray *nativeTray) SetVisible(isVisible bool) {
	sendVO(tray.item, selector("setVisible:"), boolArgument(isVisible))
}

// SetAttention highlights the item and tints it with the accent color.
func (tray *nativeTray) SetAttention(needsAttention bool) {
	button := tray.button()
	sendVO(button, selector("highlight:"), boolArgument(needsAttention))
	var tint uintptr
	if needsAttention {
		tint = uintptr(namedColor("controlAccentColor").id)
	}
	sendVO(button, selector("setContentTintColor:"), tint)
}

// SetMenu sets the menu that opens from the item. A nil menu removes it.
func (tray *nativeTray) SetMenu(menuValue component.NativeMenu) {
	menu, _ := menuValue.(*nativeMenu)
	var object uintptr
	if menu != nil {
		object = uintptr(menu.menu)
	}
	sendVO(tray.item, selector("setMenu:"), object)
}

// Bounds returns the frame of the item on the screen, in points from the top
// left corner of the primary screen.
func (tray *nativeTray) Bounds() (ui.Rect, error) {
	errNotShown := errors.New("ui/cocoa: the status item is not shown in the menu bar")
	window := id(sendO(tray.button(), selector("window")))
	if window == 0 {
		return ui.Rect{}, errNotShown
	}
	frame := sendR(window, selector("frame"))
	if frame.size.width <= 0 || frame.size.height <= 0 {
		return ui.Rect{}, errNotShown
	}
	top := frame.origin.y + frame.size.height
	screens := nsArray{nsObject{id(sendO(classNamed("NSScreen"), selector("screens")))}}
	if primary := screens.firstObject(); primary != 0 {
		screen := sendR(primary, selector("frame"))
		top = screen.origin.y + screen.size.height - top
	} else {
		top = 0
	}
	return ui.Rect{
		Position: ui.Point{X: int(frame.origin.x), Y: int(top)},
		Size:     ui.Size{Width: int(frame.size.width), Height: int(frame.size.height)},
	}, nil
}

// Destroy removes the item from the menu bar.
func (tray *nativeTray) Destroy() {
	tray.receiver = nil
	sendVO(tray.button(), selector("setTarget:"), 0)
	statusBar := id(sendO(classNamed("NSStatusBar"), selector("systemStatusBar")))
	sendVO(statusBar, selector("removeStatusItem:"), uintptr(tray.item))
	(nsObject{tray.item}).release()
	unbindObject(tray.target)
	(nsObject{tray.target}).release()
}
