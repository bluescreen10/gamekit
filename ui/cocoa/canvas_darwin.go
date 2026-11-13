//go:build darwin && cgo

package cocoa

import (
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/keyboard"
	"github.com/bluescreen10/gamekit/pointer"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// A canvas is a view that a GPU backend presents to. It reports the events
// that AppKit gives it, which are exactly its own: a press goes to the view
// under the pointer, the drags and the release to the view where the press
// began, and the wheel to the view under the pointer, so that scrolling a
// scroll view beside a canvas never reaches the canvas.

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
	reportCanvas(self, ui.PointerMoveEvent{X: point.x, Y: point.y, DeltaX: deltaX, DeltaY: deltaY,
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
	size := sendSS(self, selector("convertSizeToBacking:"), view.bounds().size)
	reportCanvas(self, ui.SurfaceEvent{
		Kind:            surfaceEventKinds[kind],
		FramebufferSize: ui.Size{Width: int(size.width), Height: int(size.height)},
		ScaleFactor:     viewScale(view),
		ColorSpace:      ui.ColorSpace(viewColorSpace(view)),
	})
}

// viewScale returns the number of pixels in a point of the screen of a view.
func viewScale(view nsView) float64 {
	if window := view.window(); !window.isNil() {
		return sendD(window.id, selector("backingScaleFactor"))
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
	if !(nsObject{self}).respondsToSelector(selector("displayLinkWithTarget:selector:")) {
		return false
	}
	link := id(sendOOO(self, selector("displayLinkWithTarget:selector:"), uintptr(self), uintptr(selector("gkFrame:"))))
	loop := sendO(classNamed("NSRunLoop"), selector("mainRunLoop"))
	sendVOO(link, selector("addToRunLoop:forMode:"), loop, uintptr(constantString("NSRunLoopCommonModes").id))
	(nsObject{link}).retain()
	c.displayLink = link
	return true
}

func (c *canvasView) stopFrames() {
	if c.displayLink != 0 {
		sendV(c.displayLink, selector("invalidate"))
		(nsObject{c.displayLink}).release()
		c.displayLink = 0
	}
}

// stopObserving stops the notifications of the window of a canvas.
func (c *canvasView) stopObserving(self id) {
	if c.isObserving {
		sendVO(defaultNotificationCenter(), selector("removeObserver:"), uintptr(self))
		c.isObserving = false
	}
}

// defaultNotificationCenter returns the notification center of the process.
func defaultNotificationCenter() id {
	return id(sendO(classNamed("NSNotificationCenter"), selector("defaultCenter")))
}

var canvasViewClass = sync.OnceValue(func() id {
	state := func(self id) *canvasView {
		return boundObject(self).(*canvasView)
	}
	button := func(action pointer.ButtonAction) func(id, uintptr) {
		return func(self id, event uintptr) {
			reportButton(self, nsEvent{nsObject{id(event)}}, action)
		}
	}
	move := func(self id, event uintptr) {
		reportMove(self, nsEvent{nsObject{id(event)}})
	}
	return defineClass("GKCanvasView", "NSView", nil,
		method{"dealloc", "v:", func(self id) {
			if canvas, ok := boundObject(self).(*canvasView); ok {
				canvas.stopFrames()
				canvas.stopObserving(self)
				(nsObject{canvas.trackingArea}).release()
			}
			unbindObject(self)
			superSendV(self, classNamed("NSView"), selector("dealloc"))
		}},
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"acceptsFirstResponder", "b:", func(id) bool { return true }},
		// The click that activates the window is also the click of the
		// canvas: without this, the first press into an inactive window
		// would only bring the window forward.
		method{"acceptsFirstMouse:", "b:o", func(id, uintptr) bool { return true }},
		method{"mouseDown:", "v:o", button(pointer.Pressed)},
		method{"mouseUp:", "v:o", button(pointer.Released)},
		method{"rightMouseDown:", "v:o", button(pointer.Pressed)},
		method{"rightMouseUp:", "v:o", button(pointer.Released)},
		method{"otherMouseDown:", "v:o", button(pointer.Pressed)},
		method{"otherMouseUp:", "v:o", button(pointer.Released)},
		method{"mouseMoved:", "v:o", move},
		method{"mouseDragged:", "v:o", move},
		method{"rightMouseDragged:", "v:o", move},
		method{"otherMouseDragged:", "v:o", move},
		method{"scrollWheel:", "v:o", func(self id, event uintptr) {
			reportScroll(self, nsEvent{nsObject{id(event)}})
		}},
		method{"updateTrackingAreas", "v:", func(self id) {
			const (
				nsTrackingMouseEnteredAndExited = 0x01
				nsTrackingMouseMoved            = 0x02
				nsTrackingActiveAlways          = 0x80
				nsTrackingInVisibleRect         = 0x200
			)
			canvas := state(self)
			if canvas.trackingArea != 0 {
				sendVO(self, selector("removeTrackingArea:"), uintptr(canvas.trackingArea))
				(nsObject{canvas.trackingArea}).release()
			}
			area := id(sendO(classNamed("NSTrackingArea"), selector("alloc")))
			canvas.trackingArea = id(sendOROOO(area, selector("initWithRect:options:owner:userInfo:"), nsRect{},
				nsTrackingMouseEnteredAndExited|nsTrackingMouseMoved|nsTrackingActiveAlways|nsTrackingInVisibleRect,
				uintptr(self), 0))
			sendVO(self, selector("addTrackingArea:"), uintptr(canvas.trackingArea))
			superSendV(self, classNamed("NSView"), selector("updateTrackingAreas"))
		}},
		method{"mouseEntered:", "v:o", func(self id, event uintptr) {
			point := asView(self).convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{})
			reportCanvas(self, component.PointerEnterEvent{Crossing: ui.PointerCrossingEvent{X: point.x, Y: point.y}})
		}},
		method{"mouseExited:", "v:o", func(self id, event uintptr) {
			point := asView(self).convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{})
			reportCanvas(self, component.PointerLeaveEvent{Crossing: ui.PointerCrossingEvent{X: point.x, Y: point.y}})
		}},
		method{"keyDown:", "v:o", func(self id, event uintptr) {
			key := nsEvent{nsObject{id(event)}}
			action := keyboard.KeyPressed
			if key.isARepeat() {
				action = keyboard.KeyRepeat
			}
			reportKey(self, key, action)
			sendVO(self, selector("interpretKeyEvents:"), uintptr(newArray(id(event)).id))
		}},
		method{"keyUp:", "v:o", func(self id, event uintptr) {
			reportKey(self, nsEvent{nsObject{id(event)}}, keyboard.KeyReleased)
		}},
		// insertText: reports the first character of each composed
		// character sequence of a text.
		method{"insertText:", "v:o", func(self id, value uintptr) {
			text := id(value)
			if (nsObject{text}).isKindOfClass(classNamed("NSAttributedString")) {
				text = id(sendO(text, selector("string")))
			}
			length := nsString{nsObject{text}}.length()
			for index := 0; index < length; {
				sequence := sendNO(text, selector("rangeOfComposedCharacterSequenceAtIndex:"), uintptr(index))
				character := nsString{nsObject{id(sendON(text, selector("substringWithRange:"), sequence))}}.goString()
				for _, r := range character {
					if isTextRune(r) {
						reportCanvas(self, component.CharEvent{Char: r})
					}
					break
				}
				index = int(sequence.location + sequence.length)
			}
		}},
		method{"doCommandBySelector:", "v:o", func(id, uintptr) {}},
		method{"gkFrame:", "v:o", func(self id, link uintptr) {
			display := nsObject{id(link)}
			interval, target := 1.0/60, 0.0
			if display.respondsToSelector(selector("duration")) {
				interval = sendD(display.id, selector("duration"))
			}
			if display.respondsToSelector(selector("targetTimestamp")) {
				target = sendD(display.id, selector("targetTimestamp"))
			}
			// The uptime of the process is the clock of the timestamps of
			// display links.
			now := sendD(id(sendO(classNamed("NSProcessInfo"), selector("processInfo"))), selector("systemUptime"))
			seconds := func(value float64) time.Duration {
				return time.Duration(value * float64(time.Second))
			}
			reportCanvas(self, component.FrameEvent{Delay: seconds(max(0, target-now)), Interval: seconds(interval)})
		}},
		method{"setFrameSize:", "v:s", func(self id, size nsSize) {
			previous := asView(self).frame().size
			superSendVS(self, classNamed("NSView"), selector("setFrameSize:"), size)
			if previous != size {
				reportSurface(self, 0)
			}
		}},
		method{"viewDidChangeBackingProperties", "v:", func(self id) {
			superSendV(self, classNamed("NSView"), selector("viewDidChangeBackingProperties"))
			reportSurface(self, 1)
		}},
		method{"gkOcclusion:", "v:o", func(self id, notification uintptr) {
			const nsWindowOcclusionStateVisible = 1 << 1
			window := id(sendO(id(notification), selector("object")))
			isVisible := sendO(window, selector("occlusionState"))&nsWindowOcclusionStateVisible != 0
			reportCanvas(self, component.OcclusionEvent{Occluded: !isVisible})
		}},
		method{"gkScreen:", "v:o", func(self id, _ uintptr) {
			reportSurface(self, 2)
		}},
		method{"viewWillMoveToWindow:", "v:o", func(self id, window uintptr) {
			canvas := state(self)
			canvas.stopObserving(self)
			if window != 0 {
				center := defaultNotificationCenter()
				for name, handler := range map[string]string{
					"NSWindowDidChangeOcclusionStateNotification": "gkOcclusion:",
					"NSWindowDidChangeScreenNotification":         "gkScreen:",
				} {
					sendVOOOO(center, selector("addObserver:selector:name:object:"), uintptr(self),
						uintptr(selector(handler)), uintptr(constantString(name).id), window)
				}
				canvas.isObserving = true
			}
			superSendVO(self, classNamed("NSView"), selector("viewWillMoveToWindow:"), window)
		}},
	)
})

// NewCanvas makes a view that a GPU backend can present to. The owner gets
// the input of the view.
func (win *nativeWindow) NewCanvas(owner component.EventReceiver) component.NativeView {
	object := newView(canvasViewClass(), nsRect{})
	bindObject(object.id, &canvasView{})
	object.setWantsLayer(true)
	view := win.adoptNewView(object)
	if view != nil {
		view.canvas = owner
	}
	return componentView(view)
}

// detachCanvas stops the frames and the capture of a canvas that goes away.
func detachCanvas(view *nativeView) {
	if canvas, ok := boundObject(view.object).(*canvasView); ok {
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
	return point.x, point.y
}

// SetCanvasFrames starts or stops the frame requests of a canvas.
func (view *nativeView) SetCanvasFrames(wantsFrames bool) {
	canvas, ok := boundObject(view.object).(*canvasView)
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
