//go:build darwin && cgo

package cocoa

import (
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// A canvas is a view that a GPU backend presents to. It reports the events that
// AppKit gives it, which are exactly its own. A press goes to the view under
// the pointer. The drags and the release go to the view where the press began.
// The wheel goes to the view under the pointer, so scrolling beside a canvas
// never reaches the canvas.

// canvasView is the state of GKCanvasView.
type canvasView struct {
	trackingArea id
	// displayLink requests the frames of the canvas while it runs.
	displayLink id
	// isObserving is true while the canvas observes its window.
	isObserving bool
}

// surfaceEventKinds are the kinds of the changes of a surface: of its size,
// of its scale, and of its color space.
var surfaceEventKinds = [...]ui.SurfaceEventKind{ui.SurfaceResized, ui.SurfaceScaleChanged, ui.SurfaceColorSpaceChanged}

// reportCanvas reports an event of a canvas view to its canvas.
func reportCanvas(self id, event any) {
	if view := viewsByObject[self]; view != nil && view.canvas != nil {
		view.canvas.ReceiveEvent(event)
	}
}

// reportButton reports a press or a release of a button over a canvas.
func reportButton(self id, event nsEvent, action pointer.ButtonAction) {
	if button := event.buttonNumber(); button >= 0 && button < pointer.ButtonCount {
		reportCanvas(self, component.ButtonInputEvent{Button: button, Action: int(action),
			Modifiers: int(macModifiers(event.rawModifierFlags()))})
	}
}

// reportMove reports a motion of the pointer over a canvas.
func reportMove(self id, event nsEvent) {
	point := asView(self).convertPointFromView(event.locationInWindow(), nsView{})
	deltaX, deltaY := event.delta()
	reportCanvas(self, ui.PointerMoveEvent{X: point.X, Y: point.Y, DeltaX: deltaX, DeltaY: deltaY,
		Modifiers: macModifiers(event.rawModifierFlags())})
}

// reportScroll reports the scrolling of a wheel or a trackpad over a canvas.
func reportScroll(self id, event nsEvent) {
	x, y := scrollDelta(event)
	reportCanvas(self, component.ScrollInputEvent{X: x, Y: y})
}

// reportKey reports a key of a canvas that has the keyboard focus.
func reportKey(self id, event nsEvent, action keyboard.KeyAction) {
	code := event.keyCode()
	key := macKey(code)
	if key == keyboard.KeyUnknown {
		return
	}
	reportCanvas(self, ui.KeyEvent{Key: key, Scancode: code, Action: action,
		Modifiers: macModifiers(event.rawModifierFlags()), IsRepeat: action == keyboard.KeyRepeat})
}

// reportSurface reports a change of the surface of a canvas: its size in
// pixels, its scale and its color space.
func reportSurface(self id, kind int) {
	view := asView(self)
	size := objc.SendSS(self, selConvertSizeToBacking, view.bounds().Size)
	reportCanvas(self, ui.SurfaceEvent{
		Kind:            surfaceEventKinds[kind],
		FramebufferSize: ui.Size{Width: int(size.Width), Height: int(size.Height)},
		ScaleFactor:     viewScale(view),
		ColorSpace:      ui.ColorSpace(viewColorSpace(view)),
	})
}

// viewScale returns the number of pixels in a point of the screen of a view.
func viewScale(view nsView) float64 {
	if window := view.window(); !window.isNil() {
		return objc.SendD(window.id, selBackingScaleFactor)
	}
	return mainScreen().backingScaleFactor()
}

// viewColorSpace returns the ui.ColorSpace value of the screen of a view.
func viewColorSpace(view nsView) int {
	if win := windowOf(view.window().id); win != nil {
		return win.colorSpace()
	}
	return colorSpaceKind(mainScreen().colorSpace())
}

// startFrames starts the frame requests of a canvas. It reports false when
// the system has no display link for views.
func (c *canvasView) startFrames(self id) bool {
	if c.displayLink != 0 {
		return true
	}
	if !(nsObject{self}).respondsToSelector(selDisplayLinkWithTargetSelector) {
		return false
	}
	link := id(objc.SendOOO(self, selDisplayLinkWithTargetSelector, uintptr(self), uintptr(selGkFrame)))
	loop := objc.SendO(classNSRunLoop, selMainRunLoop)
	objc.SendVOO(link, selAddToRunLoopForMode, loop, uintptr(constantString("NSRunLoopCommonModes").id))
	(nsObject{link}).retain()
	c.displayLink = link
	return true
}

func (c *canvasView) stopFrames() {
	if c.displayLink != 0 {
		objc.SendV(c.displayLink, selInvalidate)
		(nsObject{c.displayLink}).release()
		c.displayLink = 0
	}
}

// stopObserving stops the notifications of the window of a canvas.
func (c *canvasView) stopObserving(self id) {
	if c.isObserving {
		objc.SendVO(defaultNotificationCenter(), selRemoveObserver, uintptr(self))
		c.isObserving = false
	}
}

// defaultNotificationCenter returns the notification center of the process.
func defaultNotificationCenter() id {
	return id(objc.SendO(classNSNotificationCenter, selDefaultCenter))
}

var canvasViewClass = sync.OnceValue(func() id {
	state := func(self id) *canvasView {
		return objc.Bound(self).(*canvasView)
	}
	button := func(action pointer.ButtonAction) func(id, uintptr) {
		return func(self id, event uintptr) {
			reportButton(self, nsEvent{nsObject{id(event)}}, action)
		}
	}
	move := func(self id, event uintptr) {
		reportMove(self, nsEvent{nsObject{id(event)}})
	}
	return objc.DefineClass("GKCanvasView", "NSView", nil,
		objc.Method{Selector: "dealloc", Shape: "v:", Function: func(self id) {
			if canvas, ok := objc.Bound(self).(*canvasView); ok {
				canvas.stopFrames()
				canvas.stopObserving(self)
				(nsObject{canvas.trackingArea}).release()
			}
			objc.Unbind(self)
			objc.SuperSendV(self, classNSView, selDealloc)
		}},
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "acceptsFirstResponder", Shape: "b:", Function: func(id) bool { return true }},
		// The click that activates the window is also the click of the canvas.
		// Without this, the first press into an inactive window only brings the
		// window forward.
		objc.Method{Selector: "acceptsFirstMouse:", Shape: "b:o", Function: func(id, uintptr) bool { return true }},
		objc.Method{Selector: "mouseDown:", Shape: "v:o", Function: button(pointer.Pressed)},
		objc.Method{Selector: "mouseUp:", Shape: "v:o", Function: button(pointer.Released)},
		objc.Method{Selector: "rightMouseDown:", Shape: "v:o", Function: button(pointer.Pressed)},
		objc.Method{Selector: "rightMouseUp:", Shape: "v:o", Function: button(pointer.Released)},
		objc.Method{Selector: "otherMouseDown:", Shape: "v:o", Function: button(pointer.Pressed)},
		objc.Method{Selector: "otherMouseUp:", Shape: "v:o", Function: button(pointer.Released)},
		objc.Method{Selector: "mouseMoved:", Shape: "v:o", Function: move},
		objc.Method{Selector: "mouseDragged:", Shape: "v:o", Function: move},
		objc.Method{Selector: "rightMouseDragged:", Shape: "v:o", Function: move},
		objc.Method{Selector: "otherMouseDragged:", Shape: "v:o", Function: move},
		objc.Method{Selector: "scrollWheel:", Shape: "v:o", Function: func(self id, event uintptr) {
			reportScroll(self, nsEvent{nsObject{id(event)}})
		}},
		objc.Method{Selector: "updateTrackingAreas", Shape: "v:", Function: func(self id) {
			const (
				nsTrackingMouseEnteredAndExited = 0x01
				nsTrackingMouseMoved            = 0x02
				nsTrackingActiveAlways          = 0x80
				nsTrackingInVisibleRect         = 0x200
			)
			canvas := state(self)
			if canvas.trackingArea != 0 {
				objc.SendVO(self, selRemoveTrackingArea, uintptr(canvas.trackingArea))
				(nsObject{canvas.trackingArea}).release()
			}
			area := id(objc.SendO(classNSTrackingArea, selAlloc))
			canvas.trackingArea = id(objc.SendOROOO(area, selInitWithRectOptionsOwnerUserInfo, nsRect{},
				nsTrackingMouseEnteredAndExited|nsTrackingMouseMoved|nsTrackingActiveAlways|nsTrackingInVisibleRect,
				uintptr(self), 0))
			objc.SendVO(self, selAddTrackingArea, uintptr(canvas.trackingArea))
			objc.SuperSendV(self, classNSView, selUpdateTrackingAreas)
		}},
		objc.Method{Selector: "mouseEntered:", Shape: "v:o", Function: func(self id, event uintptr) {
			point := asView(self).convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{})
			reportCanvas(self, component.PointerEnterEvent{Crossing: ui.PointerCrossingEvent{X: point.X, Y: point.Y}})
		}},
		objc.Method{Selector: "mouseExited:", Shape: "v:o", Function: func(self id, event uintptr) {
			point := asView(self).convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{})
			reportCanvas(self, component.PointerLeaveEvent{Crossing: ui.PointerCrossingEvent{X: point.X, Y: point.Y}})
		}},
		objc.Method{Selector: "keyDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			key := nsEvent{nsObject{id(event)}}
			action := keyboard.KeyPressed
			if key.isARepeat() {
				action = keyboard.KeyRepeat
			}
			reportKey(self, key, action)
			objc.SendVO(self, selInterpretKeyEvents, uintptr(newArray(id(event)).id))
		}},
		objc.Method{Selector: "keyUp:", Shape: "v:o", Function: func(self id, event uintptr) {
			reportKey(self, nsEvent{nsObject{id(event)}}, keyboard.KeyReleased)
		}},
		// insertText: reports the first character of each composed
		// character sequence of a text.
		objc.Method{Selector: "insertText:", Shape: "v:o", Function: func(self id, value uintptr) {
			text := id(value)
			if (nsObject{text}).isKindOfClass(classNSAttributedString) {
				text = id(objc.SendO(text, selString))
			}
			length := nsString{nsObject{text}}.length()
			for index := 0; index < length; {
				sequence := objc.SendNO(text, selRangeOfComposedCharacterSequenceAtIndex, uintptr(index))
				character := nsString{nsObject{id(objc.SendON(text, selSubstringWithRange, sequence))}}.goString()
				for _, r := range character {
					if isTextRune(r) {
						reportCanvas(self, component.CharEvent{Char: r})
					}
					break
				}
				index = int(sequence.Location + sequence.Length)
			}
		}},
		objc.Method{Selector: "doCommandBySelector:", Shape: "v:o", Function: func(id, uintptr) {}},
		objc.Method{Selector: "gkFrame:", Shape: "v:o", Function: func(self id, link uintptr) {
			display := nsObject{id(link)}
			interval, target := 1.0/60, 0.0
			if display.respondsToSelector(selDuration) {
				interval = objc.SendD(display.id, selDuration)
			}
			if display.respondsToSelector(selTargetTimestamp) {
				target = objc.SendD(display.id, selTargetTimestamp)
			}
			// The uptime of the process is the clock of the timestamps of
			// display links.
			now := objc.SendD(id(objc.SendO(classNSProcessInfo, selProcessInfo)), selSystemUptime)
			seconds := func(value float64) time.Duration {
				return time.Duration(value * float64(time.Second))
			}
			reportCanvas(self, component.FrameEvent{Delay: seconds(max(0, target-now)), Interval: seconds(interval)})
		}},
		objc.Method{Selector: "setFrameSize:", Shape: "v:s", Function: func(self id, size nsSize) {
			previous := asView(self).frame().Size
			objc.SuperSendVS(self, classNSView, selSetFrameSize, size)
			if previous != size {
				reportSurface(self, 0)
			}
		}},
		objc.Method{Selector: "viewDidChangeBackingProperties", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, classNSView, selViewDidChangeBackingProperties)
			reportSurface(self, 1)
		}},
		objc.Method{Selector: "gkOcclusion:", Shape: "v:o", Function: func(self id, notification uintptr) {
			const nsWindowOcclusionStateVisible = 1 << 1
			window := id(objc.SendO(id(notification), selObject))
			isVisible := objc.SendO(window, selOcclusionState)&nsWindowOcclusionStateVisible != 0
			reportCanvas(self, component.OcclusionEvent{Occluded: !isVisible})
		}},
		objc.Method{Selector: "gkScreen:", Shape: "v:o", Function: func(self id, _ uintptr) {
			reportSurface(self, 2)
		}},
		objc.Method{Selector: "viewWillMoveToWindow:", Shape: "v:o", Function: func(self id, window uintptr) {
			canvas := state(self)
			canvas.stopObserving(self)
			if window != 0 {
				center := defaultNotificationCenter()
				for name, handler := range map[string]string{
					"NSWindowDidChangeOcclusionStateNotification": "gkOcclusion:",
					"NSWindowDidChangeScreenNotification":         "gkScreen:",
				} {
					objc.SendVOOOO(center, selAddObserverSelectorNameObject, uintptr(self),
						uintptr(objc.Selector(handler)), uintptr(constantString(name).id), window)
				}
				canvas.isObserving = true
			}
			objc.SuperSendVO(self, classNSView, selViewWillMoveToWindow, window)
		}},
	)
})

// NewCanvas makes a view that a GPU backend can present to. The owner gets
// the input of the view.
func (win *nativeWindow) NewCanvas(owner component.EventReceiver) component.NativeView {
	object := newView(canvasViewClass(), nsRect{})
	objc.Bind(object.id, &canvasView{})
	object.setWantsLayer(true)
	view := win.adoptNewView(object)
	if view != nil {
		view.canvas = owner
	}
	return componentView(view)
}

// detachCanvas stops the frames and the capture of a canvas that goes away.
func detachCanvas(view *nativeView) {
	if canvas, ok := objc.Bound(view.object).(*canvasView); ok {
		canvas.stopFrames()
	}
	if captureView == view {
		captureView = nil
	}
}

// NativeSurface describes the view that a GPU backend presents to.
func (view *nativeView) NativeSurface() gpu.NativeSurface {
	return gpu.NativeSurface{
		Kind:   gpu.NativeSurfaceCocoaView,
		Handle: uintptr(view.object),
	}
}

// CanvasPointerPosition returns the position of the pointer in the view.
// The view is flipped, so the position is from its top left corner.
func (view *nativeView) CanvasPointerPosition() (x, y float64) {
	object := asView(view.object)
	window := object.window()
	if window.isNil() {
		return 0, 0
	}
	point := object.convertPointFromView(window.mouseLocation(), nsView{})
	return point.X, point.Y
}

// SetCanvasFrames starts or stops the frame requests of a canvas.
func (view *nativeView) SetCanvasFrames(wantsFrames bool) {
	canvas, ok := objc.Bound(view.object).(*canvasView)
	if !ok {
		return
	}
	if wantsFrames {
		canvas.startFrames(view.object)
	} else {
		canvas.stopFrames()
	}
}

// captureView is the canvas that gets the pointer events of its window, or
// nil.
var captureView *nativeView

// CaptureCanvasPointer gives the canvas the pointer events outside it, or
// stops that. It reports false for a canvas that is not in a window.
func (view *nativeView) CaptureCanvasPointer(captures bool) bool {
	if captures {
		if asView(view.object).window().isNil() {
			return false
		}
		captureView = view
	} else if captureView == view {
		captureView = nil
	}
	return true
}

func (view *nativeView) HasCapture() bool {
	return captureView == view
}

// ViewColorSpace returns the ui.ColorSpace value of the screen of the view.
func (view *nativeView) ViewColorSpace() int {
	return viewColorSpace(asView(view.object))
}

// captureTarget returns the canvas that captures a pointer event of its
// window, so that the event loop gives it the event, or nil.
func captureTarget(event nsEvent) *nativeView {
	if captureView == nil {
		return nil
	}
	window := asView(captureView.object).window()
	if window.isNil() || event.window().id != window.id {
		return nil
	}
	eventType := event.eventType()
	if isButton, _ := isButtonEvent(eventType); isButton || isMoveEvent(eventType) ||
		eventType == nsEventTypeScrollWheel {
		return captureView
	}
	return nil
}

// deliverCaptured gives a pointer event to the canvas that captures it.
func deliverCaptured(view *nativeView, event nsEvent) {
	self := view.object
	eventType := event.eventType()
	switch isButton, action := isButtonEvent(eventType); {
	case isButton:
		reportButton(self, event, action)
	case eventType == nsEventTypeScrollWheel:
		reportScroll(self, event)
	default:
		reportMove(self, event)
	}
}
