//go:build linux && cgo

package gtk

import (
	"math"
	"unicode/utf16"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

func nativeSurfacePoint(widget *gtkWidget, x, y float64) (float64, float64) {
	native := widget.native()
	if native == nil {
		return 0, 0
	}
	var ox, oy cDouble
	native.surfaceTransform(&ox, &oy)
	source := graphenePoint{x: cFloat(x - float64(ox)), y: cFloat(y - float64(oy))}
	destination := source
	native.asWidget().computePoint(widget, &source, &destination)
	return float64(destination.x), float64(destination.y)
}

func nativePointerPosition(widget *gtkWidget) (float64, float64) {
	native := widget.native()
	if native == nil {
		return 0, 0
	}
	surface := native.surface()
	if surface == nil {
		return 0, 0
	}
	seat := surface.display().defaultSeat()
	if seat == nil {
		return 0, 0
	}
	device := seat.pointer()
	var x, y cDouble
	if device == nil || !surface.isDevicePosition(device, &x, &y, nil) {
		return 0, 0
	}
	return nativeSurfacePoint(widget, float64(x), float64(y))
}

func (win *nativeWindow) eventPosition(event *gdkEvent) (float64, float64) {
	var x, y cDouble
	event.isPosition(&x, &y)
	return nativeSurfacePoint(win.root, float64(x), float64(y))
}

func (win *nativeWindow) focusEditable() bool {
	for widget := win.widget.asRoot().focus(); widget != nil; widget = widget.parent() {
		if isInstance(widget, gtkEditableGetType()) || isInstance(widget, gtkTextViewGetType()) {
			return true
		}
	}
	return false
}

func (win *nativeWindow) emitText(text string) {
	for _, r := range text {
		if r >= 0x20 && r != 0x7f {
			win.dispatchChar(r)
		}
	}
}

func (win *nativeWindow) imeEvent(kind int, text string, start, length int) {
	win.notify(ui.IMEEvent{
		Kind:      ui.IMEEventKind(kind),
		Text:      text,
		Selection: component.UTF16Range(text, start, length),
	})
}

func (win *nativeWindow) installIME() {
	win.im = gtkIMMulticontextNew()
	win.im.setClientWidget(win.root)
	connectNativeArgument(win.im, "commit", gtkStringSignalCallback(), func(text string) {
		if win.composing {
			win.composing = false
			win.imeEvent(2, text, len(utf16.Encode([]rune(text))), 0)
		}
		win.emitText(text)
	})
	connectNativeSignal(win.im, "preedit-start", func() {
		if !win.composing {
			win.composing = true
			win.imeEvent(0, "", 0, 0)
		}
	})
	connectNativeSignal(win.im, "preedit-changed", func() {
		var text *cChar
		var cursor cInt
		win.im.preeditString(&text, nil, &cursor)
		value := takeString(text)
		if value != "" {
			if !win.composing {
				win.composing = true
				win.imeEvent(0, "", 0, 0)
			}
			win.imeEvent(1, value, utf16Offset(value, int(cursor)), 0)
		}
	})
	connectNativeSignal(win.im, "preedit-end", func() {
		if win.composing {
			win.composing = false
			win.imeEvent(3, "", 0, 0)
		}
	})
}

func (win *nativeWindow) installFileDrop() {
	drop := newGTKDropTarget(gdkFileListGetType(), gdkActionCopy)
	for _, signal := range []string{"enter", "motion"} {
		connectNativeArgument(drop, signal, gtkDropEnterCallback(), func(x, y float64) gdkDragAction {
			if win.acceptFiles {
				return gdkActionCopy
			}
			return 0
		})
	}
	connectNativeArgument(drop, "drop", gtkValueDropCallback(), func(value *gValue, x, y float64) bool {
		if !win.acceptFiles {
			return false
		}
		files := (*gdkFileList)(gValueGetBoxed(value)).files()
		defer gSListFree(files)
		var paths []string
		for item := files; item != nil; item = item.next {
			if path := gFileGetPath((*gFile)(item.data)); path != nil {
				paths = append(paths, takeString(path))
			}
		}
		if len(paths) > 0 {
			win.notify(component.FileDropEvent{Paths: paths})
		}
		return len(paths) > 0
	})
	win.root.addController(drop.asEventController())
}

func (win *nativeWindow) warpCenter() {
	display, window := win.xdisplay(), win.xwindow()
	if display == nil || window == 0 {
		return
	}
	source := graphenePoint{x: cFloat(cInt(win.root.width()) / 2), y: cFloat(cInt(win.root.height()) / 2)}
	destination := source
	win.root.computePoint(win.widget, &source, &destination)
	scale := cFloat(cInt(win.widget.scaleFactor()))
	xWarpPointer(display, 0, window, 0, 0, 0, 0, cInt(destination.x*scale), cInt(destination.y*scale))
	xFlush(display)
	win.warping = true
}

func nativePenEvent(event *gdkEvent) bool {
	device := event.device()
	return device != nil && device.source() == gdkSourcePen
}

func (win *nativeWindow) sendPen(event *gdkEvent, phase int) {
	x, y := win.eventPosition(event)
	var pressure, tiltX, tiltY, rotation cDouble
	event.isAxis(gdkAxisPressure, &pressure)
	event.isAxis(gdkAxisXtilt, &tiltX)
	event.isAxis(gdkAxisYtilt, &tiltY)
	event.isAxis(gdkAxisRotation, &rotation)
	flags := 0
	if tool := event.deviceTool(); tool != nil && tool.toolType() == gdkDeviceToolTypeEraser {
		flags |= 1
	}
	if event.modifierState()&gdkButton2Mask != 0 {
		flags |= 2
	}
	win.notify(ui.PenEvent{
		Phase:        ui.InputPhase(phase),
		X:            x,
		Y:            y,
		Pressure:     float64(pressure),
		Rotation:     float64(rotation) * 2 * math.Pi,
		TiltX:        float64(tiltX) * math.Pi / 2,
		TiltY:        float64(tiltY) * math.Pi / 2,
		Eraser:       flags&1 != 0,
		BarrelButton: flags&2 != 0,
		DeviceID:     int(uintptr(unsafe.Pointer(event.device())) & 0x7fffffff),
	})
}

func nativeScrollDeltas(event *gdkEvent) (float64, float64) {
	switch gdkScrollEventGetDirection(event) {
	case gdkScrollUp:
		return 0, -1
	case gdkScrollDown:
		return 0, 1
	case gdkScrollLeft:
		return -1, 0
	case gdkScrollRight:
		return 1, 0
	}
	var x, y cDouble
	gdkScrollEventGetDeltas(event, &x, &y)
	return float64(x), float64(y)
}

func (win *nativeWindow) inputEvent(event *gdkEvent) bool {
	if win.destroyed {
		return false
	}
	kind := event.eventType()
	state := event.modifierState()
	mods := nativeModifiers(state)
	switch kind {
	case gdkKeyPress, gdkKeyRelease:
		code := gdkKeyEventGetKeycode(event)
		key := physicalKeyCode(uint32(code))
		pressed := kind == gdkKeyPress
		if key >= 0 {
			win.dispatchKey(key, int(code), int(nativeBool(pressed)), mods)
		}
		editable := win.focusEditable()
		if !editable && win.im != nil && win.im.filterKeypress(event) {
			return false
		}
		if pressed && state&(gdkControlMask|gdkAltMask|gdkSuperMask) == 0 {
			win.emitText(string(rune(gdkKeyvalToUnicode(gdkKeyEventGetKeyval(event)))))
		}
		return false
	case gdkButtonPress, gdkButtonRelease:
		button := nativePointerButton(uint32(gdkButtonEventGetButton(event)))
		pressed := kind == gdkButtonPress
		if button >= 0 && button < 8 {
			mask := uint32(1) << button
			if pressed {
				win.buttons |= mask
			} else {
				win.buttons &^= mask
			}
			win.dispatchButton(button, int(nativeBool(pressed)), mods)
		}
		if nativePenEvent(event) && button == 0 {
			phase := 2
			if pressed {
				phase = 0
			}
			win.sendPen(event, phase)
		}
	case gdkMotionNotify:
		x, y := win.eventPosition(event)
		dx, dy := 0.0, 0.0
		if win.haveLast {
			dx, dy = x-win.lastX, y-win.lastY
		}
		if win.pointerMode == pointer.Disabled {
			cx, cy := float64(cInt(win.root.width())/2), float64(cInt(win.root.height())/2)
			if win.warping && math.Abs(x-cx) < 1 && math.Abs(y-cy) < 1 {
				win.warping = false
				win.lastX, win.lastY, win.haveLast = x, y, true
				break
			}
			dx, dy = x-cx, y-cy
			win.virtualX += dx
			win.virtualY += dy
			win.warpCenter()
			x, y = win.virtualX, win.virtualY
		} else {
			win.lastX, win.lastY, win.haveLast = x, y, true
		}
		win.notify(ui.PointerMoveEvent{X: x, Y: y, DeltaX: dx, DeltaY: dy, Modifiers: keyboard.ModifierKey(mods)})
		if nativePenEvent(event) {
			win.sendPen(event, 1)
		}
	case gdkEnterNotify, gdkLeaveNotify:
		if gdkCrossingEventGetDetail(event) == gdkNotifyInferior {
			break
		}
		x, y := win.eventPosition(event)
		isLeave := false
		if kind == gdkLeaveNotify {
			isLeave = true
			win.haveLast = false
		}
		crossing := ui.PointerCrossingEvent{X: x, Y: y}
		if isLeave {
			win.notify(component.PointerLeaveEvent{Crossing: crossing})
		} else {
			win.notify(component.PointerEnterEvent{Crossing: crossing})
		}
	case gdkScroll:
		dx, dy := nativeScrollDeltas(event)
		win.scrollX -= dx
		win.scrollY -= dy
		if dx != 0 || dy != 0 {
			win.dispatchScroll(-dx, -dy)
		}
	case gdkTouchBegin, gdkTouchUpdate, gdkTouchEnd, gdkTouchCancel:
		phase := 0
		switch kind {
		case gdkTouchUpdate:
			phase = 1
		case gdkTouchEnd:
			phase = 2
		case gdkTouchCancel:
			phase = 3
		}
		x, y := win.eventPosition(event)
		win.notify(ui.TouchEvent{
			ID:       int(uintptr(unsafe.Pointer(event.eventSequence())) & 0x7fffffff),
			Phase:    ui.InputPhase(phase),
			X:        x,
			Y:        y,
			Pressure: 1,
		})
	case gdkTouchpadPinch, gdkTouchpadSwipe:
		phase := 1
		switch gdkTouchpadEventGetGesturePhase(event) {
		case gdkTouchpadGesturePhaseBegin:
			phase = 0
		case gdkTouchpadGesturePhaseEnd:
			phase = 2
		case gdkTouchpadGesturePhaseCancel:
			phase = 3
		}
		x, y := win.eventPosition(event)
		gesture := ui.GestureEvent{Phase: ui.InputPhase(phase), X: x, Y: y}
		if kind == gdkTouchpadSwipe {
			var dx, dy cDouble
			gdkTouchpadEventGetDeltas(event, &dx, &dy)
			gesture.Kind, gesture.DeltaX, gesture.DeltaY = ui.GestureSwipe, float64(dx), float64(dy)
			win.notify(gesture)
			break
		}
		scale := float64(gdkTouchpadEventGetPinchScale(event))
		if phase == 0 {
			win.pinchScale = 1
		}
		gesture.Kind, gesture.Magnification = ui.GestureMagnify, scale-win.pinchScale
		win.pinchScale = scale
		win.notify(gesture)
		if angle := gdkTouchpadEventGetPinchAngleDelta(event); angle != 0 {
			gesture.Kind, gesture.Magnification, gesture.Rotation = ui.GestureRotate, 0, float64(angle)
			win.notify(gesture)
		}
	}
	if capturedCanvas != nil && nativeWinFromWidget(capturedCanvas) == win {
		return deliverNativeCapture(capturedCanvas, event)
	}
	return false
}

// CursorPosition returns the position of the pointer in the content of the
// window. A disabled pointer has a virtual position without limits.
func (win *nativeWindow) CursorPosition() (x, y float64) {
	if win.pointerMode == pointer.Disabled {
		return win.virtualX, win.virtualY
	}
	return nativePointerPosition(win.root)
}

// ScrollTotal returns the sum of all scrolling since the window opened.
func (win *nativeWindow) ScrollTotal() (x, y float64) {
	return win.scrollX, win.scrollY
}

// SetCursorMode shows, hides or disables the pointer. A disabled pointer is
// hidden and grabbed, and the backend moves it back to the center of the
// window after each motion.
func (win *nativeWindow) SetCursorMode(mode pointer.Mode) {
	if win.pointerMode == mode {
		return
	}
	display, window := win.xdisplay(), win.xwindow()
	if mode == pointer.Disabled {
		win.virtualX, win.virtualY = nativePointerPosition(win.root)
		win.gtkWindow().present()
	}
	if win.pointerMode == pointer.Disabled && display != nil {
		xUngrabPointer(display, 0)
		xFlush(display)
	}
	win.pointerMode = mode

	// A nil name gives the default cursor back.
	var cursorName *cChar
	if mode != pointer.Normal {
		cursorName = stringPointer("none")
	}
	gtkWidgetSetCursorFromName(win.widget, cursorName)

	if mode == pointer.Disabled && display != nil && window != 0 && win.widget.isMapped() {
		xGrabPointer(display, window, 1, xButtonPressMask|xButtonReleaseMask|xPointerMotionMask,
			xGrabModeAsync, xGrabModeAsync, window, 0, 0)
		win.warpCenter()
	}
}
