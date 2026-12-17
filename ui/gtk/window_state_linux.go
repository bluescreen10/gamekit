//go:build linux && cgo

package gtk

import (
	"errors"
	"slices"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

type nativeWindow struct {
	widget, overlay, box, top, root, bottom *gtkWidget
	owner                                   *nativeWindow
	// receiver gets the events of the native window. It is nil while the
	// window opens and after it closes.
	receiver                  component.EventReceiver
	closeRequested, destroyed bool

	utility, borderless, resizable bool
	alwaysOnTop, transparent       bool
	theme, resolvedTheme           int

	x, y, width, height                      int
	reportedWidth, reportedHeight            int
	minWidth, minHeight, maxWidth, maxHeight int
	havePosition                             bool

	focus                            *gtkWidget
	im                               *gtkIMContext
	acceptFiles, composing, occluded bool
	pointerMode                      pointer.Mode
	virtualX, virtualY, lastX, lastY float64
	scrollX, scrollY, pinchScale     float64
	haveLast, warping                bool
	buttons                          uint32

	fullscreen, fullscreenTarget, fullscreenState bool
	windowedWidth, windowedHeight                 int
	restoreWidth, restoreHeight, restoreTries     int
	fullscreenTimer, restoreTimer                 cUint
}

var nativeWindows []*nativeWindow

func nativeWin(pointer unsafe.Pointer) *nativeWindow {
	for _, win := range nativeWindows {
		if unsafe.Pointer(win.widget) == pointer {
			return win
		}
	}
	return nil
}

func nativeWinFromWidget(widget *gtkWidget) *nativeWindow {
	if widget == nil {
		return nil
	}
	return nativeWin(unsafe.Pointer(widget.root()))
}

func (win *nativeWindow) gtkWindow() *gtkWindow {
	return win.widget.asWindow()
}

// notify reports an event to the window that owns the native window.
func (win *nativeWindow) notify(event any) {
	if win != nil && !win.destroyed {
		component.Send(win.receiver, event)
	}
}

func (win *nativeWindow) surface() *gdkSurface {
	if win == nil || win.destroyed {
		return nil
	}
	win.widget.realize()
	native := win.widget.native()
	if native == nil {
		return nil
	}
	return native.surface()
}

func (win *nativeWindow) xdisplay() *display {
	surface := win.surface()
	if !isInstance(surface, gdkX11SurfaceGetType()) {
		return nil
	}
	return gdkX11DisplayGetXdisplay(surface.display())
}

func (win *nativeWindow) xwindow() xWindow {
	surface := win.surface()
	if !isInstance(surface, gdkX11SurfaceGetType()) {
		return 0
	}
	return gdkX11SurfaceGetXid(surface)
}

func pumpNativeUntil(done func() bool, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for !done() && time.Now().Before(deadline) {
		if gMainContextIteration(nil, 0) == 0 {
			time.Sleep(2 * time.Millisecond)
		}
	}
}

func (win *nativeWindow) chromeHeight() int {
	return measureWidget(win.top, gtkOrientationVertical, -1) + measureWidget(win.bottom, gtkOrientationVertical, -1)
}

func (win *nativeWindow) Size() (int, int) {
	width, height := win.width, win.height
	if win.widget.isMapped() {
		w, h := win.root.width(), win.root.height()
		if w > 0 && h > 0 {
			width, height = w, h
		}
	}
	return width, height
}

func (win *nativeWindow) rootAllocated(width, height int) {
	if win.fullscreenState != win.fullscreen && win.fullscreenSettled(width, height) {
		win.restoreWidth, win.restoreHeight = 0, 0
		win.fullscreenChanged(win.fullscreenState)
	}
	if width == win.reportedWidth && height == win.reportedHeight {
		return
	}
	win.reportedWidth, win.reportedHeight, win.width, win.height = width, height, width, height
	win.notify(component.WindowResizeEvent{Size: ui.Size{Width: width, Height: height}})
}

// TrackFocus reports a change of the focused view since the last check.
func (win *nativeWindow) TrackFocus() {
	if win == nil || win.destroyed {
		return
	}
	focus := win.widget.asRoot().focus()
	view := viewFromDescendant(focus)
	var current *gtkWidget
	if view != nil {
		current = view.outer
	}
	if current == win.focus {
		return
	}
	previous := win.focus
	win.focus = current
	if old := viewState(unsafe.Pointer(previous)); old != nil {
		old.send(component.BlurEvent{})
	}
	if view != nil {
		view.send(component.FocusEvent{})
	}
}

// ForgetFocus makes the window forget the focused view when the view belongs
// to a widget that closes.
// forgetFocus makes the window forget its focused view when receiver gets
// its events, so that a later change of focus reports nothing to it.
func (win *nativeWindow) ForgetFocus(receiver component.EventReceiver) {
	view := viewState(unsafe.Pointer(win.focus))
	if view == nil || view.receiver == nil || view.receiver == receiver {
		win.focus = nil
	}
}

func (win *nativeWindow) mapped() bool {
	if !win.widget.isMapped() {
		return false
	}
	display, window := win.xdisplay(), win.xwindow()
	if display == nil || window == 0 {
		return true
	}
	var attributes xWindowAttributes
	return xGetWindowAttributes(display, window, &attributes) != 0 && attributes.map_state == xIsViewable
}

func (win *nativeWindow) applyMapped() {
	win.setUtilityType()
	win.applyHints()
	if win.havePosition {
		win.moveFrame(win.x, win.y)
	}
	if win.alwaysOnTop {
		win.sendState(true, "_NET_WM_STATE_ABOVE", "")
	}
}

func (win *nativeWindow) surfaceStateChanged() {
	if win.destroyed {
		return
	}
	win.pollState()
	occluded := win.surface().asToplevel().state()&gdkToplevelStateMinimized != 0
	if occluded != win.occluded {
		win.occluded = occluded
		win.notify(component.OcclusionEvent{Occluded: occluded})
	}
}

func (win *nativeWindow) activeChanged() {
	active := win.gtkWindow().isActive()
	if win.im != nil {
		if active {
			win.im.focusIn()
		} else {
			win.im.focusOut()
		}
	}
	if !active {
		for button := 0; button < 8; button++ {
			if win.buttons&(1<<button) != 0 {
				win.dispatchButton(button, 0, 0)
			}
		}
		win.buttons = 0
	}
	if active {
		win.notify(component.FocusEvent{})
	} else {
		win.notify(component.BlurEvent{})
	}
	gIdleAddFull(0, gtkSourceCallback(), newNativeCallback(func() bool {
		updateNativeAppActive()
		return false
	}), gtkDestroyCallback())
}

// dispatchKey, dispatchButton, dispatchChar, dispatchScroll and dispatchMove
// report input and moves to the window, while it is open.
func (win *nativeWindow) dispatchKey(key, scancode, action, modifiers int) {
	win.notify(component.KeyInputEvent{Key: key, Scancode: scancode, Action: action, Modifiers: modifiers})
}

func (win *nativeWindow) dispatchButton(button, action, modifiers int) {
	win.notify(component.ButtonInputEvent{Button: button, Action: action, Modifiers: modifiers})
}

func (win *nativeWindow) dispatchChar(char rune) {
	win.notify(component.CharEvent{Char: char})
}

func (win *nativeWindow) dispatchScroll(x, y float64) {
	win.notify(component.ScrollInputEvent{X: x, Y: y})
}

func (win *nativeWindow) dispatchMove(x, y int) {
	win.notify(component.WindowMoveEvent{Position: ui.Point{X: x, Y: y}})
}

// NewNativeWindow makes a GTK window: an overlay over a column of the top
// chrome, the content layout and the bottom chrome. An owned window opens at
// the position of the options.
func (platform) NewNativeWindow(title string, width, height int, options component.WindowOptions, ownerValue component.NativeWindow) (component.NativeWindow, error) {
	owner, _ := ownerValue.(*nativeWindow)
	if !initializeNativeGTK() {
		return nil, errors.New("ui/gtk: GTK 4 could not open an X11 display")
	}
	win := &nativeWindow{
		owner:        owner,
		width:        max(1, width),
		height:       max(1, height),
		x:            options.Position.X,
		y:            options.Position.Y,
		havePosition: owner != nil,
		resizable:    options.Resizable,
		borderless:   options.Borderless,
		alwaysOnTop:  options.AlwaysOnTop,
		transparent:  options.TransparentFramebuffer,
		utility:      options.Kind == ui.WindowUtility,
		widget:       newGTKWindow(),
	}
	objectRefSink(win.widget)
	win.buildContent()

	window := win.gtkWindow()
	window.setTitle(title)
	window.setDefaultSize(win.width, win.height)
	window.setResizable(win.resizable)
	window.setDecorated(!win.borderless)
	if win.transparent {
		win.widget.addCSSClass("gk-transparent")
		setNativeCSS("window.gk-transparent, window.gk-transparent > overlay", "background: transparent;")
	}
	if win.owner != nil {
		window.setTransientFor(win.owner.gtkWindow())
	}
	nativeWindows = append(nativeWindows, win)
	win.connectSignals()

	// The X11 window exists after realize, before the window shows.
	win.widget.realize()
	if surface := win.surface(); surface != nil {
		connectNativeNotify(surface, "notify::state", win.surfaceStateChanged)
	}
	win.setUtilityType()
	if win.alwaysOnTop {
		win.sendState(true, "_NET_WM_STATE_ABOVE", "")
	}
	if win.owner != nil {
		win.applyHints()
		win.moveFrame(win.x, win.y)
	}
	win.resolvedTheme = resolvedNativeTheme()
	if !options.Hidden {
		window.present()
	}
	return componentWindow(win), nil
}

// buildContent makes the widgets inside the window.
func (win *nativeWindow) buildContent() {
	win.overlay = newGTKOverlay()
	win.box = newGTKBox(gtkOrientationVertical, 0)
	win.top = newGTKBox(gtkOrientationVertical, 0)
	win.bottom = newGTKBox(gtkOrientationVertical, 0)
	win.root = createNativeLayout(gtkAccessibleRoleGroup)
	win.root.setVexpand(true)
	win.root.setHexpand(true)
	win.root.setFocusable(true)
	layoutState(win.root).allocate = win.rootAllocated

	for _, child := range []*gtkWidget{win.top, win.root, win.bottom} {
		win.box.asBox().append(child)
	}
	win.overlay.asOverlay().setChild(win.box)
	win.gtkWindow().setChild(win.overlay)
}

// connectSignals reports the close request, the focus and the input of the
// window.
func (win *nativeWindow) connectSignals() {
	// The handler returns true, so GTK never closes the window itself. The
	// application sees ShouldClose and closes the window.
	connectNativeCloseRequest(win.gtkWindow(), func() bool {
		if win.receiver != nil && !component.Ask(win.receiver, component.CloseRequest{}) {
			return true
		}
		win.closeRequested = true
		if win.utility {
			win.widget.setVisible(false)
		}
		return true
	})
	connectNativeNotify(win.widget, "notify::is-active", win.activeChanged)
	connectNativeNotify(win.widget, "notify::focus-widget", win.TrackFocus)
	connectNativeSignal(win.widget, "map", win.applyMapped)

	// The capture phase sees each event before the widgets do.
	controller := gtkEventControllerLegacyNew()
	controller.setPropagationPhase(gtkPhaseCapture)
	connectNativeArgument(controller, "event", gtkLegacyEventCallback(), win.inputEvent)
	win.widget.addController(controller)
	win.installFileDrop()
	win.installIME()
}

// Close destroys the GTK window.
func (win *nativeWindow) Close() {
	win.receiver = nil
	if win.fullscreenTimer != 0 {
		gSourceRemove(win.fullscreenTimer)
	}
	if win.restoreTimer != 0 {
		gSourceRemove(win.restoreTimer)
	}
	if nativeWinFromWidget(capturedCanvas) == win {
		capturedCanvas = nil
	}
	if win.pointerMode != pointer.Normal {
		if display := win.xdisplay(); display != nil {
			xUngrabPointer(display, 0)
		}
	}
	nativeWindows = slices.DeleteFunc(nativeWindows, func(other *nativeWindow) bool {
		return other == win
	})
	win.destroyed = true
	if win.im != nil {
		win.im.setClientWidget(nil)
		objectUnref(win.im)
		win.im = nil
	}
	win.gtkWindow().destroy()
	objectUnref(win.widget)
	applyNativeTheme()
}

// Poll runs the pending events of GTK, and reports a move of the window. X11
// has no signal for a move that GTK passes on, so each poll reads the
// position.
func (win *nativeWindow) Poll() {
	runNativePending()
	if win.widget.isMapped() {
		win.pollState()
		if !win.destroyed && win.receiver != nil {
			x, y := win.Position()
			if !win.havePosition || x != win.x || y != win.y {
				hadPosition := win.havePosition
				win.x, win.y, win.havePosition = x, y, true
				if hadPosition {
					win.dispatchMove(x, y)
				}
			}
		}
	}
	for _, other := range nativeWindows {
		other.TrackFocus()
	}
}

// FramebufferSize returns the size of the content in device pixels.
func (win *nativeWindow) FramebufferSize() (width, height int) {
	width, height = win.Size()
	scale := win.widget.scaleFactor()
	return width * scale, height * scale
}

// clampSize keeps a size inside the size limits of the window.
func (win *nativeWindow) clampSize(width, height int) (int, int) {
	width, height = max(1, width, win.minWidth), max(1, height, win.minHeight)
	if win.maxWidth > 0 {
		width = min(width, win.maxWidth)
	}
	if win.maxHeight > 0 {
		height = min(height, win.maxHeight)
	}
	return width, height
}

// SetSize sets the size of the content, and waits up to one second for the
// window manager to apply it.
func (win *nativeWindow) SetSize(width, height int) {
	width, height = win.clampSize(width, height)
	win.width, win.height = width, height
	win.gtkWindow().setDefaultSize(width, height+win.chromeHeight())
	if !win.widget.isMapped() {
		return
	}

	// A window that the user cannot resize has equal size limits, which
	// must move with the size.
	if !win.resizable {
		win.reportedWidth, win.reportedHeight = width, height
		win.applyHints()
	}
	if display, window := win.xdisplay(), win.xwindow(); display != nil && window != 0 {
		scale := win.widget.scaleFactor()
		xResizeWindow(display, window, cUint(width*scale), cUint((height+win.chromeHeight())*scale))
		xFlush(display)
	}
	pumpNativeUntil(func() bool {
		return win.root.width() == width && win.root.height() == height
	}, time.Second)
}

// SetPosition moves the window, and waits up to one second for the window
// manager to apply the move.
func (win *nativeWindow) SetPosition(x, y int) {
	beforeX, beforeY := win.Position()
	win.havePosition = true
	if !win.widget.isMapped() {
		win.x, win.y = x, y
		win.applyHints()
		return
	}
	win.moveFrame(x, y)
	pumpNativeUntil(func() bool {
		currentX, currentY := win.Position()
		return currentX == x && currentY == y
	}, time.Second)

	win.x, win.y = win.Position()
	if win.x != beforeX || win.y != beforeY {
		win.dispatchMove(win.x, win.y)
	}
}

func (win *nativeWindow) IsVisible() bool {
	return win.widget.isVisible()
}

// SetVisible shows or hides the window, and waits for the window manager to
// map or unmap it.
func (win *nativeWindow) SetVisible(isVisible bool) {
	if !isVisible {
		win.widget.setVisible(false)
		pumpNativeUntil(func() bool {
			return !win.widget.isMapped()
		}, 200*time.Millisecond)
		return
	}
	if win.fullscreenTarget {
		win.gtkWindow().fullscreen()
	}
	win.gtkWindow().present()
	pumpNativeUntil(win.mapped, time.Second)
}

func (win *nativeWindow) BringToFront() {
	if !win.widget.isVisible() {
		return
	}
	if display, window := win.xdisplay(), win.xwindow(); display != nil && window != 0 {
		xRaiseWindow(display, window)
		xFlush(display)
	}
}

func (win *nativeWindow) SetTitle(title string) {
	win.gtkWindow().setTitle(title)
}

// NativeHandle returns the X11 window of the window.
func (win *nativeWindow) NativeHandle() uintptr {
	return uintptr(win.xwindow())
}

// NativeDisplay returns the Xlib display of the window, or nil.
func (win *nativeWindow) NativeDisplay() unsafe.Pointer {
	return unsafe.Pointer(win.xdisplay())
}

// NativeSurface describes the X11 window of the window to a GPU backend.
func (win *nativeWindow) NativeSurface() gpu.NativeSurface {
	handle, display := win.NativeHandle(), uintptr(win.NativeDisplay())
	if handle == 0 || display == 0 {
		return gpu.NativeSurface{}
	}
	return gpu.NativeSurface{
		Kind:    gpu.NativeSurfaceXlibWindow,
		Handle:  handle,
		Display: display,
	}
}

// ShouldClose reports whether the user asked to close the window.
func (win *nativeWindow) ShouldClose() bool {
	return win.closeRequested
}

// SetShouldClose sets or clears the request to close the window.
func (win *nativeWindow) SetShouldClose(shouldClose bool) {
	win.closeRequested = shouldClose
}

func (win *nativeWindow) SetAcceptFiles(acceptsFiles bool) {
	win.acceptFiles = acceptsFiles
}

func (win *nativeWindow) CanBecomeKey() bool {
	return win.widget.canFocus()
}

// SetSizeLimits sets the least and the greatest size of the content. A limit
// of 0 is no limit.
func (win *nativeWindow) SetSizeLimits(minWidth, minHeight, maxWidth, maxHeight int) {
	win.minWidth, win.minHeight = max(0, minWidth), max(0, minHeight)
	win.maxWidth, win.maxHeight = max(0, maxWidth), max(0, maxHeight)
	setNativeLayoutMinimum(win.root, win.minWidth, win.minHeight)
	win.applyHints()
	if width, height := win.clampSize(win.width, win.height); width != win.width || height != win.height {
		win.SetSize(width, height)
	}
}

func (win *nativeWindow) SetStyle(isResizable, isBorderless bool) {
	win.resizable, win.borderless = isResizable, isBorderless
	win.gtkWindow().setResizable(isResizable)
	win.gtkWindow().setDecorated(!isBorderless)
	win.applyHints()
}

func (win *nativeWindow) SetAlwaysOnTop(isAlwaysOnTop bool) {
	win.alwaysOnTop = isAlwaysOnTop
	win.sendState(isAlwaysOnTop, "_NET_WM_STATE_ABOVE", "")
}

// CursorMode returns how the cursor behaves over the window.
func (win *nativeWindow) CursorMode() pointer.Mode {
	return win.pointerMode
}

// SetReceiver sets the receiver of the events of the window. A nil receiver
// stops the events.
func (win *nativeWindow) SetReceiver(receiver component.EventReceiver) {
	win.receiver = receiver
}
