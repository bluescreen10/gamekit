//go:build linux && cgo

package gtk

import (
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// nativeCanvas is the state of a canvas view. The view is a GTK widget that
// takes the input. A GPU backend presents to an X11 child window that the
// canvas keeps over the widget.
type nativeCanvas struct {
	view *nativeView
	// owner gets the events of the canvas. It is nil after the canvas
	// closes.
	owner component.EventReceiver

	xdisplay *display
	xwindow  xWindow
	isMapped bool

	// tick is the tick callback that moves the surface and asks for frames.
	tick            cUint
	wantsFrames     bool
	pressedButtons  int
	lastX, lastY    float64
	hasLastPosition bool
}

// maximumPointerButtons is the number of pointer buttons that a canvas
// follows.
const maximumPointerButtons = 8

// capturedCanvas is the widget of the canvas that captured the pointer, or
// nil. A canvas with the capture gets the pointer events outside it.
var capturedCanvas *gtkWidget

// send reports an event to the owner of the canvas.
func (canvas *nativeCanvas) send(event any) {
	if canvas.owner != nil {
		canvas.owner.ReceiveEvent(event)
	}
}

// syncSurface moves the X11 window over the widget and maps it while the
// widget shows. X11 counts in device pixels.
func (canvas *nativeCanvas) syncSurface() {
	if canvas.xwindow == 0 {
		return
	}
	widget := canvas.view.outer
	native := widget.native()
	if native == nil || !isInstance(native.surface(), gdkX11SurfaceGetType()) {
		return
	}

	x, y, width, height := 0, 0, 1, 1
	scale := float64(widget.scaleFactor())
	var bounds grapheneRect
	if widget.computeBounds(native.asWidget(), &bounds) {
		var originX, originY cDouble
		native.surfaceTransform(&originX, &originY)
		x = int((float64(bounds.origin.x) + float64(originX)) * scale)
		y = int((float64(bounds.origin.y) + float64(originY)) * scale)
		width = max(1, int(float64(bounds.size.width)*scale))
		height = max(1, int(float64(bounds.size.height)*scale))
	}
	xMoveResizeWindow(canvas.xdisplay, canvas.xwindow, cInt(x), cInt(y), cUint(width), cUint(height))

	isMapped := widget.isMapped() && widget.width() > 0
	if isMapped && !canvas.isMapped {
		xMapWindow(canvas.xdisplay, canvas.xwindow)
	} else if !isMapped && canvas.isMapped {
		xUnmapWindow(canvas.xdisplay, canvas.xwindow)
	}
	canvas.isMapped = isMapped
	xFlush(canvas.xdisplay)
}

// surfaceWindow returns the X11 window of the canvas. It makes the window the
// first time, as a child of the X11 window of the GTK window.
func (canvas *nativeCanvas) surfaceWindow() xWindow {
	if canvas.xwindow != 0 {
		return canvas.xwindow
	}
	win := nativeWinFromWidget(canvas.view.outer)
	if win == nil {
		win = canvas.view.window
	}
	if win == nil {
		return 0
	}
	display, parent := win.xdisplay(), win.xwindow()
	if display == nil || parent == 0 {
		return 0
	}
	canvas.xdisplay = display
	canvas.xwindow = xCreateSimpleWindow(display, parent, 0, 0, 1, 1, 0, 0, 0)
	// The X11 window takes no input, so GTK gets the events of the widget.
	xSelectInput(display, canvas.xwindow, 0)
	canvas.syncSurface()
	return canvas.xwindow
}

func (canvas *nativeCanvas) close() {
	if canvas.tick != 0 {
		canvas.view.outer.removeTickCallback(uint(canvas.tick))
		canvas.tick = 0
	}
	if canvas.xwindow != 0 && canvas.xdisplay != nil {
		xDestroyWindow(canvas.xdisplay, canvas.xwindow)
		xFlush(canvas.xdisplay)
		canvas.xwindow = 0
	}
}

// reportSurface reports the size and the scale of the surface after a change
// of the given kind.
func (canvas *nativeCanvas) reportSurface(kind ui.SurfaceEventKind) {
	scale := canvas.view.outer.scaleFactor()
	canvas.send(ui.SurfaceEvent{
		Kind:            kind,
		FramebufferSize: ui.Size{Width: canvas.view.width * scale, Height: canvas.view.height * scale},
		ScaleFactor:     float64(scale),
		ColorSpace:      ui.ColorSpaceSRGB,
	})
}

// reportButton reports a press or a release of a GDK button. It drops a
// release of a button that the canvas did not see pressed.
func (canvas *nativeCanvas) reportButton(gdkButton uint32, isPressed bool, state gdkModifierType) {
	button := nativePointerButton(gdkButton)
	if canvas.owner == nil || button < 0 || button >= maximumPointerButtons {
		return
	}
	mask := 1 << button
	action := 0
	if isPressed {
		action = 1
		canvas.pressedButtons |= mask
	} else {
		if canvas.pressedButtons&mask == 0 {
			return
		}
		canvas.pressedButtons &^= mask
	}
	canvas.owner.ReceiveEvent(component.ButtonInputEvent{Button: button, Action: action, Modifiers: nativeModifiers(state)})
}

// releaseButtons reports a release for each button that is pressed, when GTK
// cancels the gesture.
func (canvas *nativeCanvas) releaseButtons() {
	for button := range maximumPointerButtons {
		if canvas.pressedButtons&(1<<button) != 0 && canvas.owner != nil {
			canvas.owner.ReceiveEvent(component.ButtonInputEvent{Button: button})
		}
	}
	canvas.pressedButtons = 0
}

func (canvas *nativeCanvas) reportScroll(x, y float64) {
	if canvas.owner != nil {
		canvas.owner.ReceiveEvent(component.ScrollInputEvent{X: x, Y: y})
	}
}

// reportMotion reports a pointer position and the distance from the position
// before.
func (canvas *nativeCanvas) reportMotion(x, y float64, state gdkModifierType) {
	deltaX, deltaY := 0.0, 0.0
	if canvas.hasLastPosition {
		deltaX, deltaY = x-canvas.lastX, y-canvas.lastY
	}
	canvas.lastX, canvas.lastY, canvas.hasLastPosition = x, y, true
	canvas.send(ui.PointerMoveEvent{
		X: x, Y: y, DeltaX: deltaX, DeltaY: deltaY,
		Modifiers: keyboard.ModifierKey(nativeModifiers(state)),
	})
}

// reportKey reports a key of the keyboard, and the character of a key press.
func (canvas *nativeCanvas) reportKey(keyval, keycode uint32, state gdkModifierType, isPressed bool) {
	if key := physicalKeyCode(keycode); key >= 0 {
		action := keyboard.KeyAction(0)
		if isPressed {
			action = 1
		}
		canvas.send(ui.KeyEvent{
			Key:       keyboard.Key(key),
			Scancode:  int(keycode),
			Action:    action,
			Modifiers: keyboard.ModifierKey(nativeModifiers(state)),
		})
	}
	if !isPressed {
		return
	}
	// A key with Control, Alt or Super is a shortcut, not text.
	character := rune(gdkKeyvalToUnicode(cUint(keyval)))
	if character >= 0x20 && character != 0x7f && state&(gdkControlMask|gdkAltMask|gdkSuperMask) == 0 {
		canvas.send(component.CharEvent{Char: character})
	}
}

// requestFrame asks the owner for a frame, with the time until the display
// shows it and the time between frames.
func (canvas *nativeCanvas) requestFrame(clock *gdkFrameClock) {
	now := gGetMonotonicTime()
	var interval, presentation cInt64
	clock.refreshInfo(clock.frameTime(), &interval, &presentation)

	var delay time.Duration
	if presentation > now {
		delay = time.Duration(presentation-now) * time.Microsecond
	}
	period := time.Second / 60
	if interval > 0 {
		period = time.Duration(interval) * time.Microsecond
	}
	canvas.send(component.FrameEvent{Delay: delay, Interval: period})
	canvas.view.outer.queueDraw()
}

// connectPointer reports the buttons, the scrolling and the motion of the
// pointer over the widget.
func (canvas *nativeCanvas) connectPointer(area *gtkWidget) {
	click := gtkGestureClickNew()
	click.asGestureSingle().setButton(0)
	for _, signal := range []struct {
		name      string
		isPressed bool
	}{{"pressed", true}, {"released", false}} {
		connectNativeArgument(click, signal.name, gtkPressedCallback(), func(x, y float64) {
			if signal.isPressed && area.isFocusable() {
				area.grabFocus()
			}
			button := uint32(click.asGestureSingle().currentButton())
			canvas.reportButton(button, signal.isPressed, click.asEventController().currentEventState())
		})
	}
	connectNativeArgument(click, "cancel", gtkObjectSignalCallback(), func(_ unsafe.Pointer) {
		canvas.releaseButtons()
	})
	area.addController(click.asEventController())

	// GDK and the ui package count scrolling in opposite directions.
	scroll := gtkEventControllerScrollNew(gtkEventControllerScrollBothAxes)
	connectNativeArgument(scroll, "scroll", gtkScrollSignalCallback(), func(x, y float64) bool {
		canvas.reportScroll(-x, -y)
		return true
	})
	area.addController(scroll)

	motion := gtkEventControllerMotionNew()
	connectNativeArgument(motion, "motion", gtkXYSignalCallback(), func(x, y float64) {
		canvas.reportMotion(x, y, motion.currentEventState())
	})
	connectNativeArgument(motion, "enter", gtkXYSignalCallback(), func(x, y float64) {
		canvas.send(component.PointerEnterEvent{Crossing: ui.PointerCrossingEvent{X: x, Y: y}})
	})
	connectNativeSignal(motion, "leave", func() {
		x, y := nativePointerPosition(area)
		canvas.hasLastPosition = false
		canvas.send(component.PointerLeaveEvent{Crossing: ui.PointerCrossingEvent{X: x, Y: y}})
	})
	area.addController(motion)
}

func (canvas *nativeCanvas) connectKeyboard(area *gtkWidget) {
	keys := gtkEventControllerKeyNew()
	connectNativeArgument(keys, "key-pressed", gtkKeySignalCallback(),
		func(keyval, keycode uint32, state gdkModifierType) bool {
			canvas.reportKey(keyval, keycode, state, true)
			return true
		})
	connectNativeArgument(keys, "key-released", gtkKeyReleasedCallback(),
		func(keyval, keycode uint32, state gdkModifierType) {
			canvas.reportKey(keyval, keycode, state, false)
		})
	area.addController(keys)
}

// NewCanvas makes a view that a GPU backend can present to. The owner gets
// the input of the view.
func (win *nativeWindow) NewCanvas(owner component.EventReceiver) component.NativeView {
	area := createNativeLayout(gtkAccessibleRoleApplication)
	area.setFocusable(true)
	view := newView(win, area, nil, kindCanvas)
	canvas := &nativeCanvas{view: view, owner: owner}
	view.canvas = canvas

	canvas.connectPointer(area)
	canvas.connectKeyboard(area)

	// Each frame of GTK moves the surface to the widget, because GTK does
	// not report the moves of a widget.
	canvas.tick = gtkWidgetAddTickCallback(area, gtkTickCallbackAddress(),
		newNativeCallback(func(clock *gdkFrameClock) bool {
			canvas.syncSurface()
			if canvas.wantsFrames {
				canvas.requestFrame(clock)
			}
			return true
		}), gtkDestroyCallback())

	connectNativeNotify(area, "notify::scale-factor", func() {
		canvas.reportSurface(ui.SurfaceScaleChanged)
	})
	connectNativeSignal(area, "map", func() {
		canvas.syncSurface()
		canvas.send(component.OcclusionEvent{Occluded: false})
	})
	connectNativeSignal(area, "unmap", func() {
		canvas.syncSurface()
		canvas.send(component.OcclusionEvent{Occluded: true})
	})
	return componentView(view)
}

// NativeSurface describes the X11 window that a GPU backend presents to. It
// is empty while the canvas has no window.
func (view *nativeView) NativeSurface() gpu.NativeSurface {
	if view.canvas == nil {
		return gpu.NativeSurface{}
	}
	window := view.canvas.surfaceWindow()
	if window == 0 || view.canvas.xdisplay == nil {
		return gpu.NativeSurface{}
	}
	return gpu.NativeSurface{
		Kind:    gpu.NativeSurfaceXlibWindow,
		Handle:  uintptr(window),
		Display: uintptr(unsafe.Pointer(view.canvas.xdisplay)),
	}
}

// CanvasPointerPosition returns the position of the pointer in the view.
func (view *nativeView) CanvasPointerPosition() (x, y float64) {
	return nativePointerPosition(view.outer)
}

// SetCanvasFrames starts or stops the frame requests of a canvas.
func (view *nativeView) SetCanvasFrames(wantsFrames bool) {
	if view.canvas == nil {
		return
	}
	view.canvas.wantsFrames = wantsFrames
	if wantsFrames {
		view.outer.queueDraw()
	}
}

// CaptureCanvasPointer gives the canvas the pointer events outside it, or
// stops that. It reports false for a canvas that is not in a window.
func (view *nativeView) CaptureCanvasPointer(captures bool) bool {
	if !captures {
		releaseNativeCapture(view.outer)
		return true
	}
	if nativeWinFromWidget(view.outer) == nil {
		return false
	}
	capturedCanvas = view.outer
	return true
}

func (view *nativeView) HasCapture() bool {
	return capturedCanvas == view.outer
}

// releaseNativeCapture ends the pointer capture of a widget, if it has it.
func releaseNativeCapture(widget *gtkWidget) {
	if capturedCanvas == widget {
		capturedCanvas = nil
	}
}

// deliverNativeCapture gives a pointer event outside the canvas with the
// capture to that canvas. It reports whether the canvas took the event. GTK
// delivers the events inside the canvas itself.
func deliverNativeCapture(widget *gtkWidget, event *gdkEvent) bool {
	view := viewState(unsafe.Pointer(widget))
	if view == nil || view.canvas == nil || view.canvas.owner == nil {
		return false
	}
	var surfaceX, surfaceY cDouble
	event.isPosition(&surfaceX, &surfaceY)
	x, y := nativeSurfacePoint(widget, float64(surfaceX), float64(surfaceY))
	isInside := x >= 0 && y >= 0 && x < float64(widget.width()) && y < float64(widget.height())
	if isInside {
		return false
	}

	state := event.modifierState()
	switch event.eventType() {
	case gdkButtonPress:
		view.canvas.reportButton(uint32(gdkButtonEventGetButton(event)), true, state)
	case gdkButtonRelease:
		view.canvas.reportButton(uint32(gdkButtonEventGetButton(event)), false, state)
	case gdkMotionNotify:
		view.canvas.send(ui.PointerMoveEvent{X: x, Y: y, Modifiers: keyboard.ModifierKey(nativeModifiers(state))})
	case gdkScroll:
		var deltaX, deltaY cDouble
		gdkScrollEventGetDeltas(event, &deltaX, &deltaY)
		view.canvas.reportScroll(float64(-deltaX), float64(-deltaY))
	default:
		return false
	}
	return true
}

// ViewColorSpace returns the ui.ColorSpace value of the screen of the view.
// GTK draws windows in sRGB.
func (view *nativeView) ViewColorSpace() int {
	return int(ui.ColorSpaceSRGB)
}
