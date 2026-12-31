//go:build darwin && cgo

package cocoa

import (
	"math"
	"sync"
	"unicode/utf16"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// This file has the input of windows. The content view takes the text of input
// methods, touches and dropped files. The window handles the keys, the pointer
// and the pen of its events before AppKit sends them.

// ---- Text ----

// isTextRune reports whether a rune is text. AppKit reports arrows, function
// keys and the like in a private-use block; they are keys, not text.
func isTextRune(r rune) bool {
	return r >= 0x20 && r != 0x7f && (r < 0xf700 || r > 0xf8ff)
}

// emitText reports each character of a text to the window.
func (win *nativeWindow) emitText(text string) {
	for _, r := range text {
		if isTextRune(r) {
			win.notify(component.CharEvent{Char: r})
		}
	}
}

// isTextRepeat reports whether a key down repeats the text of a held key. The
// window reports this text itself. If the input system gets the repeat of a
// letter, macOS opens the menu of accented letters, and a game holds letter keys
// to move. In a test program, the menu opened at the first repeat. A composition
// and a shortcut still need the input system. Native text fields handle their
// own keys, so they keep the menu.
func (win *nativeWindow) isTextRepeat(event nsEvent) bool {
	const shortcutFlags = nsEventModifierFlagCommand | nsEventModifierFlagControl
	return event.isARepeat() && win.markedText == "" && event.modifierFlags()&shortcutFlags == 0
}

// utf16Length returns the length of a text in UTF-16 code units, the unit of
// the ranges of AppKit.
func utf16Length(text string) int {
	return len(utf16.Encode([]rune(text)))
}

// stringOfText returns the text of a string or of an attributed string.
func stringOfText(object id) string {
	if (nsObject{object}).isKindOfClass(classNSAttributedString) {
		object = id(objc.SendO(object, selString))
	}
	return nsString{nsObject{object}}.goString()
}

// ---- The content view ----

// reportIME reports a change of the composition of an input method, with
// the selection in UTF-16 code units.
func (win *nativeWindow) reportIME(kind ui.IMEEventKind, text string, selection nsRange) {
	location := int(selection.Location)
	if selection.Location == nsNotFound {
		location = 0
	}
	win.notify(ui.IMEEvent{Kind: kind, Text: text,
		Selection: component.UTF16Range(text, location, int(selection.Length))})
}

// contentViewClass is GKContentView, the content view of a window. It takes the
// keyboard focus, so that a key that the window handled does not reach
// NSApplication and play the alert sound. It takes text through the input
// system of AppKit, so that input methods can compose text.
var contentViewClass = sync.OnceValue(func() id {
	// window returns the window of the content view.
	window := func(self id) *nativeWindow {
		return windowOf(asView(self).window().id)
	}
	// handle runs a function with the window of the content view, if it
	// has one.
	handle := func(function func(win *nativeWindow, self id, argument uintptr)) func(id, uintptr) {
		return func(self id, argument uintptr) {
			if win := window(self); win != nil {
				function(win, self, argument)
			}
		}
	}
	crossing := func(enters bool) func(id, uintptr) {
		return handle(func(win *nativeWindow, self id, event uintptr) {
			view := asView(self)
			point := view.convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{})
			position := ui.PointerCrossingEvent{X: point.X, Y: view.bounds().Size.Height - point.Y}
			if enters {
				win.notify(component.PointerEnterEvent{Crossing: position})
			} else {
				win.notify(component.PointerLeaveEvent{Crossing: position})
			}
		})
	}
	touches := func(touchPhase int, phase ui.InputPhase) func(id, uintptr) {
		return handle(func(win *nativeWindow, self id, event uintptr) {
			set := objc.SendOOO(id(event), selTouchesMatchingPhaseInView, uintptr(touchPhase), uintptr(self))
			bounds := asView(self).bounds()
			for _, touch := range (nsArray{nsObject{id(objc.SendO(id(set), selAllObjects))}}).objects() {
				position := objc.SendP(touch, selNormalizedPosition)
				identity := objc.SendO(id(objc.SendO(touch, selIdentity)), selHash)
				win.notify(ui.TouchEvent{ID: int(identity & 0x7fffffff), Phase: phase,
					X: position.X * bounds.Size.Width, Y: (1 - position.Y) * bounds.Size.Height, Pressure: 1})
			}
		})
	}
	// droppedFiles returns the files of a drop.
	droppedFiles := func(info uintptr) []string {
		pasteboard := nsPasteboard{nsObject{id(objc.SendO(id(info), selDraggingPasteboard))}}
		options := newDictionary([]id{constantString("NSPasteboardURLReadingFileURLsOnlyKey").id},
			[]id{numberWithBool(true).id})
		var paths []string
		for _, url := range pasteboard.readObjectsForClasses(newArray(classNSURL), options).objects() {
			paths = append(paths, nsURL{nsObject{url}}.path())
		}
		return paths
	}
	dragEntered := func(self id, info uintptr) uintptr {
		if len(droppedFiles(info)) > 0 {
			return nsDragOperationCopy
		}
		return 0
	}
	const (
		nsTouchPhaseBegan     = 1 << 0
		nsTouchPhaseMoved     = 1 << 1
		nsTouchPhaseEnded     = 1 << 3
		nsTouchPhaseCancelled = 1 << 4
	)
	return objc.DefineClass("GKContentView", "NSView", []string{"NSTextInputClient"},
		objc.Method{Selector: "acceptsFirstResponder", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "updateTrackingAreas", Shape: "v:", Function: func(self id) {
			if win := window(self); win != nil {
				const (
					nsTrackingMouseEnteredAndExited = 0x01
					nsTrackingActiveAlways          = 0x80
					nsTrackingInVisibleRect         = 0x200
				)
				if win.trackingArea != 0 {
					objc.SendVO(self, selRemoveTrackingArea, uintptr(win.trackingArea))
					(nsObject{win.trackingArea}).release()
				}
				area := id(objc.SendO(classNSTrackingArea, selAlloc))
				win.trackingArea = id(objc.SendOROOO(area, selInitWithRectOptionsOwnerUserInfo, nsRect{},
					nsTrackingMouseEnteredAndExited|nsTrackingActiveAlways|nsTrackingInVisibleRect, uintptr(self), 0))
				objc.SendVO(self, selAddTrackingArea, uintptr(win.trackingArea))
			}
			objc.SuperSendV(self, classNSView, selUpdateTrackingAreas)
		}},
		objc.Method{Selector: "mouseEntered:", Shape: "v:o", Function: crossing(true)},
		objc.Method{Selector: "mouseExited:", Shape: "v:o", Function: crossing(false)},
		objc.Method{Selector: "viewDidChangeEffectiveAppearance", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, classNSView, selViewDidChangeEffectiveAppearance)
			if win := window(self); win != nil {
				win.notify(component.ThemeEvent{Theme: ui.Theme(resolvedTheme(win.window))})
			}
		}},
		objc.Method{Selector: "touchesBeganWithEvent:", Shape: "v:o", Function: touches(nsTouchPhaseBegan, ui.PhaseBegan)},
		objc.Method{Selector: "touchesMovedWithEvent:", Shape: "v:o", Function: touches(nsTouchPhaseMoved, ui.PhaseMoved)},
		objc.Method{Selector: "touchesEndedWithEvent:", Shape: "v:o", Function: touches(nsTouchPhaseEnded, ui.PhaseEnded)},
		objc.Method{Selector: "touchesCancelledWithEvent:", Shape: "v:o", Function: touches(nsTouchPhaseCancelled, ui.PhaseCancelled)},
		objc.Method{Selector: "draggingEntered:", Shape: "o:o", Function: dragEntered},
		objc.Method{Selector: "draggingUpdated:", Shape: "o:o", Function: dragEntered},
		objc.Method{Selector: "performDragOperation:", Shape: "b:o", Function: func(self id, info uintptr) bool {
			win := window(self)
			paths := droppedFiles(info)
			if win == nil || len(paths) == 0 {
				return false
			}
			win.notify(component.FileDropEvent{Paths: paths})
			return true
		}},
		objc.Method{Selector: "keyDown:", Shape: "v:o", Function: handle(func(win *nativeWindow, self id, event uintptr) {
			key := nsEvent{nsObject{id(event)}}
			if win.isTextRepeat(key) {
				win.emitText(key.characters().goString())
				return
			}
			objc.SendVO(self, selInterpretKeyEvents, uintptr(newArray(id(event)).id))
		})},
		objc.Method{Selector: "keyUp:", Shape: "v:o", Function: func(id, uintptr) {}},
		objc.Method{Selector: "flagsChanged:", Shape: "v:o", Function: func(id, uintptr) {}},
		objc.Method{Selector: "doCommandBySelector:", Shape: "v:o", Function: func(id, uintptr) {}},
		objc.Method{Selector: "insertText:replacementRange:", Shape: "v:on", Function: func(self id, text uintptr, _ nsRange) {
			win := window(self)
			if win == nil {
				return
			}
			value := stringOfText(id(text))
			if win.markedText != "" {
				win.markedText = ""
				win.reportIME(ui.IMECompositionCommit, value, nsRange{Location: uint(utf16Length(value))})
			}
			win.emitText(value)
		}},
		objc.Method{Selector: "setMarkedText:selectedRange:replacementRange:", Shape: "v:onn", Function: func(self id, text uintptr, selection, _ nsRange) {
			win := window(self)
			if win == nil {
				return
			}
			value := stringOfText(id(text))
			isComposing := win.markedText != ""
			if value == "" {
				win.markedText = ""
				if isComposing {
					win.reportIME(ui.IMECompositionCancel, "", nsRange{})
				}
				return
			}
			if !isComposing {
				win.reportIME(ui.IMECompositionStart, "", nsRange{})
			}
			win.markedText = value
			win.reportIME(ui.IMECompositionUpdate, value, selection)
		}},
		objc.Method{Selector: "unmarkText", Shape: "v:", Function: func(self id) {
			win := window(self)
			if win == nil || win.markedText == "" {
				return
			}
			text := win.markedText
			win.markedText = ""
			win.reportIME(ui.IMECompositionCommit, text, nsRange{Location: uint(utf16Length(text))})
			win.emitText(text)
		}},
		objc.Method{Selector: "hasMarkedText", Shape: "b:", Function: func(self id) bool {
			win := window(self)
			return win != nil && win.markedText != ""
		}},
		objc.Method{Selector: "markedRange", Shape: "n:", Function: func(self id) nsRange {
			if win := window(self); win != nil && win.markedText != "" {
				return nsRange{Length: uint(utf16Length(win.markedText))}
			}
			return nsRange{Location: nsNotFound}
		}},
		objc.Method{Selector: "selectedRange", Shape: "n:", Function: func(self id) nsRange {
			if win := window(self); win != nil {
				return nsRange{Location: uint(utf16Length(win.markedText))}
			}
			return nsRange{}
		}},
		objc.Method{Selector: "validAttributesForMarkedText", Shape: "o:", Function: func(id) uintptr {
			return uintptr(newArray().id)
		}},
		objc.Method{Selector: "attributedSubstringForProposedRange:actualRange:", Shape: "o:no", Function: func(id, nsRange, uintptr) uintptr {
			return 0
		}},
		objc.Method{Selector: "characterIndexForPoint:", Shape: "o:p", Function: func(id, nsPoint) uintptr {
			return nsNotFound
		}},
		// The candidates of an input method show at the pointer.
		objc.Method{Selector: "firstRectForCharacterRange:actualRange:", Shape: "r:no", Function: func(self id, _ nsRange, _ uintptr) nsRect {
			view := asView(self)
			window := view.window()
			mouse := view.convertPointFromView(window.mouseLocation(), nsView{})
			rect := objc.SendRRO(self, selConvertRectToView, objc.MakeRect(mouse.X, mouse.Y-20, 0, 20), 0)
			return objc.SendRR(window.id, selConvertRectToScreen, rect)
		}},
	)
})

// ---- Keys ----

// handleKeyEvent reports a key of an event. When the content view does not have
// the focus, a key down also reports its text. The text of a key depends on the
// layout, the modifiers and a pending dead key, which the key does not carry.
// With the focus, the input system gives the text to the content view, and
// input methods can compose it.
func (win *nativeWindow) handleKeyEvent(event nsEvent) {
	eventType := event.eventType()
	if eventType != nsEventTypeKeyDown && eventType != nsEventTypeKeyUp && eventType != nsEventTypeFlagsChanged {
		return
	}
	code := event.keyCode()
	key := macKey(code)
	if key == keyboard.KeyUnknown {
		return
	}
	flags := event.rawModifierFlags()
	action := keyboard.KeyReleased
	switch eventType {
	case nsEventTypeKeyDown:
		action = keyboard.KeyPressed
		if event.isARepeat() {
			action = keyboard.KeyRepeat
		}
	case nsEventTypeFlagsChanged:
		if flags&macModifierFlag(code) != 0 {
			action = keyboard.KeyPressed
		}
	}
	win.notify(component.KeyInputEvent{Key: int(key), Scancode: code, Action: int(action),
		Modifiers: int(macModifiers(flags))})
	if eventType == nsEventTypeKeyDown && win.window.firstResponder().id != win.window.contentView().id {
		win.emitText(event.characters().goString())
	}
}

// ---- The pointer ----

// wheelScale turns the lines of a scroll wheel into about one unit for each
// step, which is what a trackpad reports in pixels.
const wheelScale = 0.1

// scrollDelta returns the scrolling of an event in the units of a trackpad.
func scrollDelta(event nsEvent) (x, y float64) {
	x, y = event.scrollingDelta()
	if !event.hasPreciseScrollingDeltas() {
		x, y = x*wheelScale, y*wheelScale
	}
	return x, y
}

// isButtonEvent reports whether an event is a press or a release of a button,
// and which.
func isButtonEvent(eventType int) (isButton bool, action pointer.ButtonAction) {
	switch eventType {
	case nsEventTypeLeftMouseDown, nsEventTypeRightMouseDown, nsEventTypeOtherMouseDown:
		return true, pointer.Pressed
	case nsEventTypeLeftMouseUp, nsEventTypeRightMouseUp, nsEventTypeOtherMouseUp:
		return true, pointer.Released
	}
	return false, 0
}

// isMoveEvent reports whether an event moves the pointer.
func isMoveEvent(eventType int) bool {
	switch eventType {
	case nsEventTypeMouseMoved, nsEventTypeLeftMouseDragged, nsEventTypeRightMouseDragged,
		nsEventTypeOtherMouseDragged:
		return true
	}
	return false
}

// handlePointerEvent reports the buttons, the scrolling, the motion and the
// gestures of an event.
func (win *nativeWindow) handlePointerEvent(event nsEvent) {
	eventType := event.eventType()
	modifiers := macModifiers(event.rawModifierFlags())
	if isButton, action := isButtonEvent(eventType); isButton {
		if button := event.buttonNumber(); button >= 0 && button < pointer.ButtonCount {
			win.notify(component.ButtonInputEvent{Button: button, Action: int(action), Modifiers: int(modifiers)})
		}
		return
	}
	switch {
	case eventType == nsEventTypeScrollWheel:
		x, y := scrollDelta(event)
		win.scrollX += x
		win.scrollY += y
		win.notify(component.ScrollInputEvent{X: x, Y: y})
	case isMoveEvent(eventType):
		deltaX, deltaY := event.delta()
		if win.cursorMode == pointer.Disabled {
			win.virtualX += deltaX
			win.virtualY += deltaY
		}
		x, y := win.CursorPosition()
		win.notify(ui.PointerMoveEvent{X: x, Y: y, DeltaX: deltaX, DeltaY: deltaY, Modifiers: modifiers})
	case eventType == nsEventTypeMagnify || eventType == nsEventTypeRotate || eventType == nsEventTypeSwipe ||
		eventType == nsEventTypeSmartMagnify:
		win.notify(win.gesture(event))
	}
}

// gesture returns the gesture of a trackpad event.
func (win *nativeWindow) gesture(event nsEvent) ui.GestureEvent {
	gesture := ui.GestureEvent{Kind: ui.GestureSmartMagnify, Phase: ui.PhaseMoved}
	gesture.X, gesture.Y = win.CursorPosition()
	switch event.eventType() {
	case nsEventTypeMagnify:
		gesture.Kind, gesture.Magnification = ui.GestureMagnify, event.magnification()
	case nsEventTypeRotate:
		gesture.Kind, gesture.Rotation = ui.GestureRotate, -event.rotation()*math.Pi/180
	case nsEventTypeSwipe:
		gesture.Kind = ui.GestureSwipe
		gesture.DeltaX, gesture.DeltaY = event.delta()
	}
	switch phase := event.phase(); {
	case phase&nsEventPhaseBegan != 0:
		gesture.Phase = ui.PhaseBegan
	case phase&nsEventPhaseEnded != 0:
		gesture.Phase = ui.PhaseEnded
	case phase&nsEventPhaseCancelled != 0:
		gesture.Phase = ui.PhaseCancelled
	}
	return gesture
}

// CursorPosition returns the position of the pointer in the content of the
// window. While the cursor is disabled, it returns the sum of the motion
// instead.
func (win *nativeWindow) CursorPosition() (x, y float64) {
	if win.cursorMode == pointer.Disabled {
		return win.virtualX, win.virtualY
	}
	content := win.window.contentView()
	point := content.convertPointFromView(win.window.mouseLocation(), nsView{})
	return point.X, content.bounds().Size.Height - point.Y
}

// ScrollTotal returns the sum of all scrolling since the window opened.
func (win *nativeWindow) ScrollTotal() (x, y float64) {
	return win.scrollX, win.scrollY
}

// SetCursorMode shows, hides or disables the cursor. A disabled cursor
// starts its motion from where the cursor is, so that the first frame after
// the change reports no jump.
func (win *nativeWindow) SetCursorMode(mode pointer.Mode) {
	if win.cursorMode == mode {
		return
	}
	defer objc.AutoreleasePool()()
	if mode == pointer.Disabled {
		win.virtualX, win.virtualY = win.CursorPosition()
		activate()
		win.window.makeKeyAndOrderFront()
		win.window.makeFirstResponder(win.window.contentView().nsResponder)
		win.warpToCenter()
	}
	win.cursorMode = mode
	win.applyCursorMode()
}

func (win *nativeWindow) CursorMode() pointer.Mode {
	return win.cursorMode
}

// warpToCenter moves the cursor into the center of the content before a
// disabled cursor detaches from the mouse. macOS sends the motion of the mouse
// to the window under the cursor. Without the move, a window that starts with
// the cursor elsewhere gets no motion. The position in Quartz comes from the
// difference of the positions in AppKit. This also works for secondary
// displays, whose origins can differ from the main display.
func (win *nativeWindow) warpToCenter() {
	content := win.window.contentView()
	bounds := content.bounds()
	center := nsPoint{X: bounds.Origin.X + bounds.Size.Width/2, Y: bounds.Origin.Y + bounds.Size.Height/2}
	target := win.window.convertPointToScreen(objc.SendPPO(content.id, selConvertPointToView, center, 0))
	current := objc.SendP(classNSEvent, selMouseLocation)
	event := cgEventCreate()
	if event == 0 {
		return
	}
	quartz := cgEventGetLocation(event)
	cfRelease(event)
	cgWarpMouseCursorPosition(nsPoint{X: quartz.X + target.X - current.X, Y: quartz.Y - (target.Y - current.Y)})
}

// isCursorHidden is true while the package hides the cursor. AppKit counts
// the hides, so the package hides it once.
var isCursorHidden bool

// applyCursorMode hides the cursor unless its mode is normal, and detaches a
// disabled cursor from the mouse. A detached cursor stays still, and the events
// keep reporting the motion of the mouse. So there are no motions of a warp to
// filter out, and no jitter in a slow frame.
func (win *nativeWindow) applyCursorMode() {
	wantsHidden := win.cursorMode != pointer.Normal
	if wantsHidden != isCursorHidden {
		name := "unhide"
		if wantsHidden {
			name = "hide"
		}
		objc.SendV(classNSCursor, objc.Selector(name))
		isCursorHidden = wantsHidden
	}
	cgAssociateMouseAndMouseCursorPosition(win.cursorMode != pointer.Disabled)
}

// ---- The pen ----

// handlePenEvent reports the pen of a tablet. A tablet reports a pen as
// tablet events and as mouse events of the tablet subtype.
func (win *nativeWindow) handlePenEvent(event nsEvent) {
	const (
		nsPointingDeviceTypeEraser    = 3
		nsEventSubtypeTabletPoint     = 1
		nsEventButtonMaskPenLowerSide = 1 << 1
	)
	eventType := event.eventType()
	if eventType == nsEventTypeTabletProximity {
		win.isPenEraser = objc.SendO(event.id, selPointingDeviceType) == nsPointingDeviceTypeEraser
		win.notify(ui.DeviceChangeEvent{Kind: ui.DevicePen, DeviceID: event.deviceID(),
			Connected: objc.SendB(event.id, selIsEnteringProximity), Name: "Pen"})
		return
	}
	// Only mouse events have a subtype; AppKit raises for the others.
	isTabletPoint := func() bool {
		return objc.SendO(event.id, selSubtype)&0xffff == nsEventSubtypeTabletPoint
	}
	phase := ui.PhaseMoved
	switch eventType {
	case nsEventTypeTabletPoint:
	case nsEventTypeLeftMouseDown:
		phase = ui.PhaseBegan
		if !isTabletPoint() {
			return
		}
	case nsEventTypeLeftMouseUp:
		phase = ui.PhaseEnded
		if !isTabletPoint() {
			return
		}
	case nsEventTypeLeftMouseDragged, nsEventTypeMouseMoved:
		if !isTabletPoint() {
			return
		}
	default:
		return
	}
	x, y := win.CursorPosition()
	tilt := event.tilt()
	win.notify(ui.PenEvent{
		Phase: phase, X: x, Y: y, Pressure: event.pressure(), Rotation: event.rotation() * math.Pi / 180,
		TiltX: tilt.X * math.Pi / 2, TiltY: tilt.Y * math.Pi / 2,
		Eraser:       win.isPenEraser,
		BarrelButton: objc.SendO(event.id, selButtonMask)&nsEventButtonMaskPenLowerSide != 0,
		DeviceID:     event.deviceID(),
	})
}
