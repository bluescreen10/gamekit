//go:build darwin && cgo

package cocoa

import (
	"errors"
	"math"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Windows ----

// nativeWindow is a window of the package: a GKWindow, or a GKPanel for a
// utility window, which is its own delegate.
type nativeWindow struct {
	window nsWindow
	// owner is the window that owns the window, or nil.
	owner nsWindow
	// receiver gets the events of the window. It is nil while the window
	// opens and after it closes.
	receiver component.EventReceiver

	shouldClose bool
	isUtility   bool
	// isMoving is true while the program moves the window, which reports the
	// move itself.
	isMoving bool
	// trackingArea reports the pointer that enters and leaves the content.
	trackingArea id

	// The input of the window: the sum of the scrolling, the mode of the
	// cursor, and the position of the cursor while it is disabled. The real
	// cursor is frozen then, so the window adds up the motion.
	scrollX, scrollY   float64
	cursorMode         pointer.Mode
	virtualX, virtualY float64
	isPenEraser        bool
	// markedText is the text that an input method composes.
	markedText string

	// The state that AppKit does not keep: the frame that a maximized window
	// restores, the style of the window outside fullscreen, and fullscreen.
	isMaximized               bool
	normalFrame               nsRect
	isResizable, isBorderless bool
	fullscreen                fullscreenState
}

// fullscreenState is the fullscreen of a window. AppKit animates a change of
// fullscreen, so a request waits while the window is hidden or changes.
type fullscreenState struct {
	// isPending is true while a request for target waits.
	isPending, target bool
	isTransitioning   bool
	// isFullscreen is true when a change into fullscreen completes.
	isFullscreen bool
	// isWindowedSaved is true while savedMaxSize and restoresBorderless hold
	// the windowed state that fullscreen replaced.
	isWindowedSaved    bool
	savedMaxSize       nsSize
	restoresBorderless bool
}

// windowsByObject holds the windows of the package by their NSWindow.
var windowsByObject = map[id]*nativeWindow{}

// windowOf returns the window of an NSWindow, or nil.
func windowOf(object id) *nativeWindow {
	return windowsByObject[object]
}

// notify reports an event to the receiver of the window.
func (win *nativeWindow) notify(event any) {
	if win.receiver != nil {
		win.receiver.ReceiveEvent(event)
	}
}

// The style masks of a window.
const (
	nsWindowStyleMaskBorderless     = 0
	nsWindowStyleMaskTitled         = 1 << 0
	nsWindowStyleMaskClosable       = 1 << 1
	nsWindowStyleMaskMiniaturizable = 1 << 2
	nsWindowStyleMaskResizable      = 1 << 3
	nsWindowStyleMaskUtilityWindow  = 1 << 4
	nsWindowStyleMaskFullScreen     = 1 << 14
)

// The levels of a window.
const (
	nsNormalWindowLevel   = 0
	nsFloatingWindowLevel = 3
)

func (w nsWindow) styleMask() uint {
	return uint(objc.SendO(w.id, selStyleMask))
}

func (w nsWindow) setStyleMask(mask uint) {
	objc.SendVO(w.id, selSetStyleMask, uintptr(mask))
}

func (w nsWindow) frame() nsRect {
	return objc.SendR(w.id, selFrame)
}

func (w nsWindow) contentRectForFrameRect(frame nsRect) nsRect {
	return objc.SendRR(w.id, selContentRectForFrameRect, frame)
}

func (w nsWindow) frameRectForContentRect(content nsRect) nsRect {
	return objc.SendRR(w.id, selFrameRectForContentRect, content)
}

// contentSize returns the size of the content of the window.
func (w nsWindow) contentSize() nsSize {
	return w.contentRectForFrameRect(w.frame()).Size
}

func (w nsWindow) setContentSize(size nsSize) {
	objc.SendVS(w.id, selSetContentSize, size)
}

func (w nsWindow) setFrameOrigin(origin nsPoint) {
	objc.SendVP(w.id, selSetFrameOrigin, origin)
}

func (w nsWindow) setFrameAnimated(frame nsRect, display, animate bool) {
	objc.SendVROO(w.id, selSetFrameDisplayAnimate, frame, boolArgument(display), boolArgument(animate))
}

func (w nsWindow) convertPointToScreen(point nsPoint) nsPoint {
	return objc.SendPP(w.id, selConvertPointToScreen, point)
}

func (w nsWindow) isMiniaturized() bool {
	return objc.SendB(w.id, selIsMiniaturized)
}

func (w nsWindow) isZoomed() bool {
	return objc.SendB(w.id, selIsZoomed)
}

func (w nsWindow) makeKeyAndOrderFront() {
	objc.SendVO(w.id, selMakeKeyAndOrderFront, 0)
}

func (w nsWindow) contentMaxSize() nsSize {
	return objc.SendS(w.id, selContentMaxSize)
}

func (w nsWindow) setContentMaxSize(size nsSize) {
	objc.SendVS(w.id, selSetContentMaxSize, size)
}

// mouseLocation returns the position of the pointer in the coordinates of
// the window.
func (w nsWindow) mouseLocation() nsPoint {
	return objc.SendP(w.id, selMouseLocationOutsideOfEventStream)
}

// activate brings the application to the front, even from another
// application.
func activate() {
	objc.SendVO(sharedApplication().id, selActivateIgnoringOtherApps, boolArgument(true))
}

// windowMethods are the methods of GKWindow and GKPanel. A window is its own
// delegate.
func windowMethods() []objc.Method {
	notification := func(handle func(win *nativeWindow)) func(id, uintptr) {
		return func(self id, _ uintptr) {
			if win := windowOf(self); win != nil {
				handle(win)
			}
		}
	}
	return []objc.Method{
		// AppKit refuses the keyboard focus to borderless windows unless
		// their class allows it, and games use borderless windows.
		{Selector: "canBecomeKeyWindow", Shape: "b:", Function: func(id) bool { return true }},
		{Selector: "windowShouldClose:", Shape: "b:o", Function: func(self id, _ uintptr) bool {
			win := windowOf(self)
			if win == nil || !component.Ask(win.receiver, component.CloseRequest{}) {
				return false
			}
			win.shouldClose = true
			if win.isUtility {
				win.window.orderOut()
			}
			return false
		}},
		{Selector: "windowDidMove:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			if !win.isMoving {
				win.notify(component.WindowMoveEvent{Position: win.position()})
			}
		})},
		{Selector: "windowDidResize:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			// The user ends the maximized state by resizing the window.
			if win.isMaximized && win.window.frame() != win.screen().visibleFrame() {
				win.isMaximized = false
			}
			size := win.window.contentSize()
			win.notify(component.WindowResizeEvent{Size: ui.Size{Width: int(size.Width), Height: int(size.Height)}})
		})},
		{Selector: "windowDidBecomeKey:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.notify(component.FocusEvent{})
		})},
		{Selector: "windowDidResignKey:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.notify(component.BlurEvent{})
		})},
		{Selector: "windowWillEnterFullScreen:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.fullscreen.isTransitioning = true
		})},
		{Selector: "windowWillExitFullScreen:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.fullscreen.isTransitioning = true
		})},
		{Selector: "windowDidEnterFullScreen:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.fullscreen.isTransitioning = false
			win.fullscreen.isFullscreen = true
			win.notify(component.FullscreenEvent{Fullscreen: true})
			win.applyFullscreen()
		})},
		{Selector: "windowDidExitFullScreen:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			// The window stays transitioning until finishWindowed runs.
			win.fullscreen.isFullscreen = false
			win.notify(component.FullscreenEvent{Fullscreen: false})
			win.scheduleFinishWindowed(0, finishWindowedRetries)
		})},
		{Selector: "windowDidFailToEnterFullScreen:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.scheduleFinishWindowed(0, finishWindowedRetries)
		})},
		{Selector: "windowDidFailToExitFullScreen:", Shape: "v:o", Function: notification(func(win *nativeWindow) {
			win.fullscreen.isTransitioning = false
			win.applyFullscreen()
		})},
	}
}

var windowClass = sync.OnceValue(func() id {
	methods := append(windowMethods(), objc.Method{Selector: "canBecomeMainWindow", Shape: "b:", Function: func(id) bool { return true }})
	return objc.DefineClass("GKWindow", "NSWindow", []string{"NSWindowDelegate"}, methods...)
})

var panelClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKPanel", "NSPanel", []string{"NSWindowDelegate"}, windowMethods()...)
})

// launchDelegateClass is GKLaunchDelegate, the delegate of the application
// while launch runs the application. When the application finishes launching,
// the delegate stops the run loop. A stop takes effect after the next event,
// so the delegate also posts an empty event.
var launchDelegateClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKLaunchDelegate", "NSObject", []string{"NSApplicationDelegate"},
		objc.Method{Selector: "applicationDidFinishLaunching:", Shape: "v:o", Function: func(id, uintptr) {
			const nsEventTypeApplicationDefined = 15
			app := sharedApplication()
			objc.SendVO(app.id, selStop, 0)
			event := objc.SendOOPODOOOOO(classNSEvent, selOtherEventWithTypeLocationModifierFlagsTimestampWindowNumberContextSubtypeData1Data2,
				nsEventTypeApplicationDefined, nsPoint{}, 0, 0, 0, 0, 0, 0, 0)
			objc.SendVOO(app.id, selPostEventAtStart, event, boolArgument(true))
		}},
	)
})

// launch makes the process a regular application with a Dock icon and a menu
// bar, and finishes its launch once, before the first window. macOS registers
// a program without an application bundle as a regular application
// asynchronously. A window that asks for activation before the registration
// completes can stay inactive, and then clicks do not activate it. Run
// returns only after the launch is complete. An application that the host
// already launched, such as a program with its own run loop, does not run
// again.
var launch = sync.OnceFunc(func() {
	const nsApplicationActivationPolicyRegular = 0
	app := sharedApplication()
	objc.SendVO(app.id, selSetActivationPolicy, nsApplicationActivationPolicyRegular)
	running := id(objc.SendO(classNSRunningApplication, selCurrentApplication))
	if objc.SendB(running, selIsFinishedLaunching) {
		return
	}
	previous := id(objc.SendO(app.id, selDelegate))
	delegate := newObject(launchDelegateClass())
	objc.SendVO(app.id, selSetDelegate, uintptr(delegate))
	objc.SendV(app.id, selRun)
	objc.SendVO(app.id, selSetDelegate, uintptr(previous))
	(nsObject{delegate}).release()
})

// errNotMainThread is the error of a window that a thread other than the
// main thread creates.
var errNotMainThread = errors.New("ui/cocoa: Cocoa windows must be created on the main thread")

// NewNativeWindow makes a window. An owned window opens at the position of
// the options, from the top left corner of the content of its owner.
func (platform) NewNativeWindow(title string, width, height int, options component.WindowOptions,
	ownerValue component.NativeWindow) (component.NativeWindow, error) {
	owner, _ := ownerValue.(*nativeWindow)
	if !objc.SendB(classNSThread, selIsMainThread) {
		return nil, errNotMainThread
	}
	defer objc.AutoreleasePool()()
	launch()

	isUtility := options.Kind == ui.WindowUtility
	class := windowClass()
	if isUtility {
		class = panelClass()
	}
	win := &nativeWindow{isUtility: isUtility, isResizable: options.Resizable, isBorderless: options.Borderless}
	object := id(objc.SendO(class, selAlloc))
	object = id(objc.SendOROOO(object, selInitWithContentRectStyleMaskBackingDefer,
		objc.MakeRect(0, 0, float64(width), float64(height)), uintptr(win.styleMaskFor(options.Resizable, options.Borderless)),
		nsBackingStoreBuffered, boolArgument(false)))
	if object == 0 {
		return nil, errors.New("ui/cocoa: Cocoa could not create NSWindow")
	}
	win.window = nsWindow{nsResponder{nsObject{object}}}
	windowsByObject[object] = win
	window := win.window
	objc.SendVO(object, selSetDelegate, uintptr(object))
	objc.SendVO(object, selSetAcceptsMouseMovedEvents, boolArgument(true))
	content := newView(contentViewClass(), window.contentView().frame())
	const nsViewWidthSizable, nsViewHeightSizable = 2, 16
	content.setAutoresizingMask(nsViewWidthSizable | nsViewHeightSizable)
	// The content view reports the touches of the trackpad.
	const nsTouchTypeMaskIndirect = 1 << 1
	objc.SendVO(content.id, selSetAllowedTouchTypes, nsTouchTypeMaskIndirect)
	objc.SendVO(content.id, selSetWantsRestingTouches, boolArgument(false))
	window.setContentView(content)
	window.makeFirstResponder(content.nsResponder)
	content.release()
	objc.SendVO(object, selSetReleasedWhenClosed, boolArgument(false))
	window.setTitle(title)
	if owner != nil {
		const nsWindowAbove = 1
		win.owner = owner.window
		objc.SendVOO(owner.window.id, selAddChildWindowOrdered, uintptr(object), nsWindowAbove)
		topLeft := owner.contentTopLeft()
		height := window.frame().Size.Height
		window.setFrameOrigin(nsPoint{X: topLeft.X + float64(options.Position.X),
			Y: topLeft.Y - float64(options.Position.Y) - height})
	} else {
		window.center()
	}
	if options.AlwaysOnTop {
		objc.SendVO(object, selSetLevel, nsFloatingWindowLevel)
	}
	if options.TransparentFramebuffer {
		objc.SendVO(object, selSetOpaque, boolArgument(false))
		objc.SendVO(object, selSetBackgroundColor, uintptr(namedColor("clearColor").id))
	}
	if !options.Hidden {
		if isUtility {
			window.orderFront()
		} else {
			window.makeKeyAndOrderFront()
			activate()
		}
	}
	return componentWindow(win), nil
}

// contentTopLeft returns the top left corner of the content of the window in
// screen coordinates.
func (win *nativeWindow) contentTopLeft() nsPoint {
	content := win.window.contentView()
	bounds := content.bounds()
	corner := objc.SendPPO(content.id, selConvertPointToView,
		nsPoint{X: bounds.Origin.X, Y: bounds.Origin.Y + bounds.Size.Height}, 0)
	return win.window.convertPointToScreen(corner)
}

// Close destroys the window. The window forgets its receiver first, so that
// an event that is on its way finds no window.
func (win *nativeWindow) Close() {
	defer objc.AutoreleasePool()()
	win.receiver = nil
	window := win.window
	delete(focusedViews, window.id)
	// A hidden or detached cursor would outlive the window and affect the
	// whole application.
	if win.cursorMode != pointer.Normal {
		win.cursorMode = pointer.Normal
		win.applyCursorMode()
	}
	window.orderOut()
	objc.SendV(window.id, selClose)
	objc.SendVO(window.id, selSetDelegate, 0)
	delete(windowsByObject, window.id)
	(nsObject{win.trackingArea}).release()
	window.release()
	win.window = nsWindow{}
}

// Poll handles the pending events of the application, then reports the changes
// of the focus of each window. The window handles the input of its events
// before AppKit sends them. A canvas that captures the pointer gets the pointer
// events of its window.
func (win *nativeWindow) Poll() {
	defer objc.AutoreleasePool()()
	app := sharedApplication()
	for {
		event := app.nextEvent(0)
		if event.isNil() {
			break
		}
		if owner := windowOf(event.window().id); owner != nil {
			owner.handleKeyEvent(event)
			owner.handlePointerEvent(event)
			owner.handlePenEvent(event)
		}
		if capture := captureTarget(event); capture != nil {
			deliverCaptured(capture, event)
			continue
		}
		if handleDragEvent(event) {
			continue
		}
		app.sendEvent(event)
	}
	objc.SendV(app.id, selUpdateWindows)
	trackAllFocus()
}

// ShouldClose reports whether the user asked to close the window.
func (win *nativeWindow) ShouldClose() bool {
	return win.shouldClose
}

// SetShouldClose sets or clears the request to close the window.
func (win *nativeWindow) SetShouldClose(shouldClose bool) {
	win.shouldClose = shouldClose
}

// Size returns the size of the content in points.
func (win *nativeWindow) Size() (width, height int) {
	size := win.window.contentSize()
	return int(size.Width), int(size.Height)
}

// FramebufferSize returns the size of the content in device pixels.
func (win *nativeWindow) FramebufferSize() (width, height int) {
	content := win.window.contentView()
	pixels := objc.SendRR(content.id, selConvertRectToBacking, content.bounds())
	return int(pixels.Size.Width), int(pixels.Size.Height)
}

func (win *nativeWindow) SetSize(width, height int) {
	win.window.setContentSize(nsSize{Width: float64(max(1, width)), Height: float64(max(1, height))})
}

// position returns the position of the window from the top left corner of
// the content of its owner, or of the main screen.
func (win *nativeWindow) position() ui.Point {
	frame := win.window.frame()
	var reference nsPoint
	if owner := windowOf(win.owner.id); owner != nil {
		reference = owner.contentTopLeft()
	} else {
		main := nsScreen{nsObject{id(objc.SendO(classNSScreen, selMainScreen))}}
		reference.Y = main.frame().Origin.Y + main.frame().Size.Height
	}
	return ui.Point{X: int(math.Round(frame.Origin.X - reference.X)),
		Y: int(math.Round(reference.Y - (frame.Origin.Y + frame.Size.Height)))}
}

func (win *nativeWindow) Position() (x, y int) {
	position := win.position()
	return position.X, position.Y
}

// SetPosition moves the window, and reports the move once, whether or not
// AppKit reports it.
func (win *nativeWindow) SetPosition(x, y int) {
	current := win.position()
	frame := win.window.frame()
	win.isMoving = true
	win.window.setFrameOrigin(nsPoint{X: frame.Origin.X + float64(x-current.X),
		Y: frame.Origin.Y + float64(current.Y-y)})
	win.isMoving = false
	if moved := win.position(); moved != current {
		win.notify(component.WindowMoveEvent{Position: moved})
	}
}

func (win *nativeWindow) IsVisible() bool {
	return win.window.isVisible()
}

// SetVisible shows or hides the window. A shown window applies the
// fullscreen that the program asked for while it was hidden.
func (win *nativeWindow) SetVisible(isVisible bool) {
	if !isVisible {
		win.window.orderOut()
		return
	}
	win.window.orderFront()
	if win.fullscreen.isPending {
		// The window finishes ordering in before the change starts.
		dispatchMain(win.applyFullscreen)
	}
}

func (win *nativeWindow) BringToFront() {
	if win.window.isVisible() {
		win.window.orderFront()
	}
}

func (win *nativeWindow) SetTitle(title string) {
	defer objc.AutoreleasePool()()
	win.window.setTitle(title)
}

// SetTheme sets the theme of the window. A theme of 0 follows the system.
func (win *nativeWindow) SetTheme(theme int) {
	var appearance uintptr
	names := map[int]string{1: "NSAppearanceNameAqua", 2: "NSAppearanceNameDarkAqua"}
	if name, ok := names[theme]; ok {
		appearance = objc.SendOO(classNSAppearance, selAppearanceNamed, uintptr(constantString(name).id))
	}
	objc.SendVO(win.window.id, selSetAppearance, appearance)
}

// NativeHandle returns the address of the NSWindow.
func (win *nativeWindow) NativeHandle() uintptr {
	return uintptr(win.window.id)
}

// NativeDisplay returns nil. macOS has no display that surface APIs take
// with a window.
func (win *nativeWindow) NativeDisplay() unsafe.Pointer {
	return nil
}

// NativeSurface describes the NSWindow of the window to a GPU backend.
func (win *nativeWindow) NativeSurface() gpu.NativeSurface {
	return gpu.NativeSurface{
		Kind:   gpu.NativeSurfaceCocoaWindow,
		Handle: win.NativeHandle(),
	}
}

func (win *nativeWindow) CanBecomeKey() bool {
	return objc.SendB(win.window.id, selCanBecomeKeyWindow)
}

// SetAcceptFiles lets the user drop files on the content of the window.
func (win *nativeWindow) SetAcceptFiles(acceptsFiles bool) {
	content := win.window.contentView()
	if acceptsFiles {
		objc.SendVO(content.id, selRegisterForDraggedTypes, uintptr(newArray(nsPasteboardTypeFileURL.id).id))
	} else {
		objc.SendV(content.id, selUnregisterDraggedTypes)
	}
}

// SetReceiver sets the receiver of the events of the window. A nil receiver
// stops the events.
func (win *nativeWindow) SetReceiver(receiver component.EventReceiver) {
	win.receiver = receiver
}

// ---- Window state ----

// styleMaskFor returns the style mask of the window with a style.
func (win *nativeWindow) styleMaskFor(isResizable, isBorderless bool) uint {
	style := uint(nsWindowStyleMaskBorderless)
	if !isBorderless {
		style = nsWindowStyleMaskTitled | nsWindowStyleMaskClosable
		if win.isUtility {
			style |= nsWindowStyleMaskUtilityWindow
		} else {
			style |= nsWindowStyleMaskMiniaturizable
		}
	}
	if isResizable {
		style |= nsWindowStyleMaskResizable
	}
	return style
}

func (win *nativeWindow) SetSizeLimits(minWidth, minHeight, maxWidth, maxHeight int) {
	window := win.window
	unbounded := func(limit int) float64 {
		if limit > 0 {
			return float64(limit)
		}
		return math.MaxFloat64
	}
	maximum := nsSize{Width: unbounded(maxWidth), Height: unbounded(maxHeight)}
	minimum := nsSize{Width: float64(max(1, minWidth)), Height: float64(max(1, minHeight))}
	objc.SendVS(window.id, selSetContentMinSize, minimum)
	if win.fullscreen.isWindowedSaved {
		// The window applies the maximum when it leaves fullscreen.
		win.fullscreen.savedMaxSize = maximum
		return
	}
	window.setContentMaxSize(maximum)
	current := window.contentSize()
	size := nsSize{Width: min(max(current.Width, minimum.Width), maximum.Width),
		Height: min(max(current.Height, minimum.Height), maximum.Height)}
	if size != current {
		window.setContentSize(size)
	}
}

func (win *nativeWindow) SetStyle(isResizable, isBorderless bool) {
	win.isResizable, win.isBorderless = isResizable, isBorderless
	if win.fullscreen.isFullscreen || win.fullscreen.isTransitioning {
		// The window applies the style when it leaves fullscreen.
		return
	}
	window := win.window
	content := window.contentRectForFrameRect(window.frame())
	window.setStyleMask(win.styleMaskFor(isResizable, isBorderless))
	window.setFrame(window.frameRectForContentRect(content), true)
}

func (win *nativeWindow) SetAlwaysOnTop(isAlwaysOnTop bool) {
	level := nsNormalWindowLevel
	if isAlwaysOnTop {
		level = nsFloatingWindowLevel
	}
	objc.SendVO(win.window.id, selSetLevel, uintptr(level))
}

// wait runs the event loop until done returns true or a second passes.
// AppKit minimizes and restores windows asynchronously.
func wait(done func() bool) {
	app := sharedApplication()
	deadline := time.Now().Add(time.Second)
	for !done() && time.Now().Before(deadline) {
		func() {
			defer objc.AutoreleasePool()()
			app.processNextEvent(0.01)
		}()
	}
}

func (win *nativeWindow) IsMinimized() bool {
	return win.window.isMiniaturized()
}

// Minimize minimizes the window. macOS does not minimize fullscreen windows.
func (win *nativeWindow) Minimize() bool {
	window := win.window
	if window.isMiniaturized() {
		return true
	}
	if win.fullscreen.isFullscreen {
		return false
	}
	// Borderless and utility windows have no minimize button, but they
	// minimize once the style has the flag.
	if style := window.styleMask(); style&nsWindowStyleMaskMiniaturizable == 0 {
		window.setStyleMask(style | nsWindowStyleMaskMiniaturizable)
	}
	objc.SendVO(window.id, selMiniaturize, 0)
	wait(window.isMiniaturized)
	return window.isMiniaturized()
}

// deminiaturize restores the window from the Dock.
func (win *nativeWindow) deminiaturize() {
	if win.window.isMiniaturized() {
		objc.SendVO(win.window.id, selDeminiaturize, 0)
		wait(func() bool { return !win.window.isMiniaturized() })
	}
}

func (win *nativeWindow) IsMaximized() bool {
	window := win.window
	if win.fullscreen.isFullscreen || window.isMiniaturized() {
		return false
	}
	return win.isMaximized ||
		window.isVisible() && window.styleMask()&nsWindowStyleMaskTitled != 0 && window.isZoomed()
}

// Maximize fills the visible frame of the screen with the window.
func (win *nativeWindow) Maximize() bool {
	if win.fullscreen.isFullscreen || win.fullscreen.isTransitioning {
		return false
	}
	win.deminiaturize()
	if win.isMaximized {
		return true
	}
	win.normalFrame = win.window.frame()
	win.isMaximized = true
	win.window.setFrameAnimated(win.screen().visibleFrame(), true, false)
	return true
}

// Restore leaves fullscreen, the Dock or the maximized state.
func (win *nativeWindow) Restore() bool {
	window := win.window
	state := &win.fullscreen
	if state.isFullscreen || state.isTransitioning || state.isPending {
		// Leaving fullscreen completes asynchronously.
		state.target = false
		state.isPending = true
		win.applyFullscreen()
	}
	win.deminiaturize()
	if win.isMaximized {
		win.isMaximized = false
		window.setFrameAnimated(win.normalFrame, true, false)
	} else if !state.isFullscreen && !state.isTransitioning && window.isVisible() &&
		window.styleMask()&nsWindowStyleMaskTitled != 0 && window.isZoomed() {
		// A zoom during a change of fullscreen interrupts the change.
		objc.SendVO(window.id, selZoom, 0)
	}
	return !window.isMiniaturized()
}

// ---- Fullscreen ----

// Fullscreen is the native fullscreen of macOS. The window moves to its own
// Space, which enables Game Mode and keeps the content clear of the camera
// housing. The menu bar stays hidden until the pointer reaches the top of the
// screen. AppKit animates the change, which completes later and reports to the
// delegate. A window must be visible to enter fullscreen, so a hidden window
// applies a request when it shows.

func (win *nativeWindow) IsFullscreen() bool {
	return win.fullscreen.isFullscreen
}

// inFullscreenSpace reports whether AppKit has the window in its fullscreen
// Space, or moving into it.
func (win *nativeWindow) inFullscreenSpace() bool {
	return win.window.styleMask()&nsWindowStyleMaskFullScreen != 0
}

// toggleFullscreen starts a change into or out of fullscreen.
func (win *nativeWindow) toggleFullscreen() {
	const (
		nsWindowCollectionBehaviorFullScreenPrimary   = 1 << 7
		nsWindowCollectionBehaviorFullScreenAuxiliary = 1 << 8
		nsWindowCollectionBehaviorFullScreenNone      = 1 << 9
	)
	window := win.window
	state := &win.fullscreen
	behavior := uint(objc.SendO(window.id, selCollectionBehavior))
	behavior &^= nsWindowCollectionBehaviorFullScreenAuxiliary | nsWindowCollectionBehaviorFullScreenNone
	objc.SendVO(window.id, selSetCollectionBehavior, uintptr(behavior|nsWindowCollectionBehaviorFullScreenPrimary))
	if !win.inFullscreenSpace() {
		if win.isMaximized {
			window.setFrame(win.normalFrame, false)
			win.isMaximized = false
		}
		// A maximum size smaller than the screen would keep the window from
		// filling it, and macOS takes only titled windows into fullscreen.
		// A failed change can leave the windowed state saved; it stays.
		if !state.isWindowedSaved {
			state.isWindowedSaved = true
			state.savedMaxSize = window.contentMaxSize()
			state.restoresBorderless = window.styleMask()&nsWindowStyleMaskTitled == 0
		}
		window.setContentMaxSize(nsSize{Width: math.MaxFloat64, Height: math.MaxFloat64})
		if window.styleMask()&nsWindowStyleMaskTitled == 0 {
			window.setStyleMask(win.styleMaskFor(true, false))
		}
		// macOS refuses fullscreen to a window of an inactive application, and
		// a fullscreen game needs the keyboard focus.
		activate()
		window.makeKeyAndOrderFront()
	}
	state.isTransitioning = true
	objc.SendVO(window.id, selToggleFullScreen, 0)
}

// applyFullscreen starts a waiting request when the window can take it.
func (win *nativeWindow) applyFullscreen() {
	state := &win.fullscreen
	if win.window.isNil() || !state.isPending || state.isTransitioning || !win.window.isVisible() {
		return
	}
	state.isPending = false
	if state.target != win.inFullscreenSpace() {
		win.toggleFullscreen()
	}
}

// displayIsAvailable reports whether macOS can show a fullscreen Space: not
// while the session is locked or the main display sleeps.
func displayIsAvailable() bool {
	if cgDisplayIsAsleep(cgMainDisplayID()) {
		return false
	}
	session := cgSessionCopyCurrentDictionary()
	if session.isNil() {
		return true
	}
	defer cfRelease(session.id)
	locked := nsNumber{nsObject{session.objectForKey(newString("CGSSessionScreenIsLocked").id)}}
	return locked.isNil() || !locked.boolValue()
}

// SetFullscreen asks AppKit to enter or leave fullscreen. The change completes
// later, and the window reports it then. It returns false when a visible
// window cannot change now; a hidden window keeps the request until it is
// shown.
func (win *nativeWindow) SetFullscreen(isFullscreen bool) bool {
	defer objc.AutoreleasePool()()
	window := win.window
	if (window.isVisible() || window.isMiniaturized()) && isFullscreen != win.inFullscreenSpace() &&
		!displayIsAvailable() {
		return false
	}
	win.deminiaturize()
	win.fullscreen.target = isFullscreen
	win.fullscreen.isPending = true
	win.applyFullscreen()
	return true
}

// restoreWindowed restores the windowed state that fullscreen replaced.
func (win *nativeWindow) restoreWindowed() {
	state := &win.fullscreen
	if !state.isWindowedSaved || state.isTransitioning || state.isFullscreen {
		return
	}
	window := win.window
	state.isWindowedSaved = false
	maximum := state.savedMaxSize
	if maximum.Width <= 0 {
		maximum = nsSize{Width: math.MaxFloat64, Height: math.MaxFloat64}
	}
	window.setContentMaxSize(maximum)
	content := window.contentRectForFrameRect(window.frame())
	window.setStyleMask(win.styleMaskFor(win.isResizable, win.isBorderless))
	if state.restoresBorderless || win.isBorderless {
		window.setFrame(window.frameRectForContentRect(content), true)
	}
	state.restoresBorderless = false
}

// finishWindowedRetries limits the wait for AppKit to clear the fullscreen
// style, in steps of 50 ms.
const finishWindowedRetries = 100

// scheduleFinishWindowed runs finishWindowed on a later pass of the main
// loop.
func (win *nativeWindow) scheduleFinishWindowed(delay time.Duration, retries int) {
	dispatchAfter(delay, func() {
		win.finishWindowed(retries)
	})
}

// finishWindowed completes an exit from fullscreen or a failed entry. It
// restores the windowed state and starts a request that came during the change.
// It must not run inside windowDidExitFullScreen. AppKit dismantles its
// transition controller after that method returns. A change of the style mask
// before then raises NSInternalInconsistencyException ("Must have content
// controller"). The window stays transitioning until finishWindowed runs, so no
// change starts before it.
func (win *nativeWindow) finishWindowed(retries int) {
	if win.window.isNil() {
		return
	}
	if win.inFullscreenSpace() && retries > 0 {
		// After a failed change, AppKit clears the fullscreen style later. A
		// change of the style mask before that raises NSGenericException
		// ("NSWindowStyleMaskFullScreen cleared on a window outside of a full
		// screen transition").
		win.scheduleFinishWindowed(50*time.Millisecond, retries-1)
		return
	}
	win.fullscreen.isTransitioning = false
	if !win.inFullscreenSpace() {
		win.restoreWindowed()
	}
	win.applyFullscreen()
}

// ---- Screens and preferences ----

// nsScreen is NSScreen.
type nsScreen struct {
	nsObject
}

func (s nsScreen) frame() nsRect {
	return objc.SendR(s.id, selFrame)
}

func (s nsScreen) visibleFrame() nsRect {
	return objc.SendR(s.id, selVisibleFrame)
}

func (s nsScreen) backingScaleFactor() float64 {
	return objc.SendD(s.id, selBackingScaleFactor)
}

func (s nsScreen) colorSpace() id {
	return id(objc.SendO(s.id, selColorSpace))
}

// mainScreen returns the screen of the key window, or the first screen.
func mainScreen() nsScreen {
	class := classNSScreen
	if screen := id(objc.SendO(class, selMainScreen)); screen != 0 {
		return nsScreen{nsObject{screen}}
	}
	return nsScreen{nsObject{nsArray{nsObject{id(objc.SendO(class, selScreens))}}.firstObject()}}
}

// screen returns the screen that shows the window, or the main screen.
func (win *nativeWindow) screen() nsScreen {
	if screen := id(objc.SendO(win.window.id, selScreen)); screen != 0 {
		return nsScreen{nsObject{screen}}
	}
	return mainScreen()
}

// topLeftRect returns a rectangle of the screen coordinates of AppKit from
// the top left corner of the primary screen.
func topLeftRect(rect nsRect) nsRect {
	top := rect.Origin.Y + rect.Size.Height
	screens := nsArray{nsObject{id(objc.SendO(classNSScreen, selScreens))}}
	if primary := screens.firstObject(); primary != 0 {
		frame := (nsScreen{nsObject{primary}}).frame()
		top = frame.Origin.Y + frame.Size.Height
	}
	return objc.MakeRect(rect.Origin.X, top-(rect.Origin.Y+rect.Size.Height), rect.Size.Width, rect.Size.Height)
}

// Screen describes the screen that shows the window.
func (win *nativeWindow) Screen() component.ScreenInfo {
	defer objc.AutoreleasePool()()
	screen := win.screen()
	frame, visible := topLeftRect(screen.frame()), topLeftRect(screen.visibleFrame())
	scale := screen.backingScaleFactor()
	display := cgMainDisplayID()
	description := nsDictionary{nsObject{id(objc.SendO(screen.id, selDeviceDescription))}}
	if number := description.objectForKey(newString("NSScreenNumber").id); number != 0 {
		display = uint32(objc.SendO(number, selUnsignedIntValue))
	}
	dpi := 72 * scale
	if millimeters := cgDisplayScreenSize(display); millimeters.Width > 0 {
		dpi = float64(cgDisplayPixelsWide(display)) * scale / (millimeters.Width / 25.4)
	}
	refresh := float64(int(objc.SendO(screen.id, selMaximumFramesPerSecond)))
	if refresh <= 0 {
		if mode := cgDisplayCopyDisplayMode(display); mode != 0 {
			refresh = cgDisplayModeGetRefreshRate(mode)
			cgDisplayModeRelease(mode)
		}
	}
	if refresh <= 0 {
		refresh = 60
	}
	return component.ScreenInfo{
		X: frame.Origin.X, Y: frame.Origin.Y, Width: frame.Size.Width, Height: frame.Size.Height,
		WorkX: visible.Origin.X, WorkY: visible.Origin.Y, WorkWidth: visible.Size.Width, WorkHeight: visible.Size.Height,
		Scale: scale, Dpi: dpi, Refresh: refresh,
		Name: nsString{nsObject{id(objc.SendO(screen.id, selLocalizedName))}}.goString(),
	}
}

// themeOf returns the theme of an appearance: 1 for light and 2 for dark.
func themeOf(appearance id) int {
	names := newArray(constantString("NSAppearanceNameAqua").id, constantString("NSAppearanceNameDarkAqua").id)
	match := nsString{nsObject{id(objc.SendOO(appearance, selBestMatchFromAppearancesWithNames,
		uintptr(names.id)))}}
	if match.isEqualToString(constantString("NSAppearanceNameDarkAqua")) {
		return 2
	}
	return 1
}

// resolvedTheme returns the theme that a window shows, or the application
// for nil.
func resolvedTheme(window nsWindow) int {
	object := sharedApplication().id
	if !window.isNil() {
		object = window.id
	}
	return themeOf(id(objc.SendO(object, selEffectiveAppearance)))
}

// SystemPreferenceValuesOf returns the preferences of the system, with the
// theme of a window, or of the system for nil.
func (platform) SystemPreferenceValuesOf(winValue component.NativeWindow) component.SystemPreferenceValues {
	defer objc.AutoreleasePool()()
	var window nsWindow
	if win, _ := winValue.(*nativeWindow); win != nil {
		window = win.window
	}
	workspace := id(objc.SendO(classNSWorkspace, selSharedWorkspace))
	accent := namedColor("controlAccentColor").sRGBComponents()
	languages := nsArray{nsObject{id(objc.SendO(classNSLocale, selPreferredLanguages))}}
	language := nsString{nsObject{languages.firstObject()}}.goString()
	if language == "" {
		locale := id(objc.SendO(classNSLocale, selCurrentLocale))
		language = strings.ReplaceAll(nsString{nsObject{id(objc.SendO(locale, selLocaleIdentifier))}}.goString(),
			"_", "-")
	}
	if language == "" {
		language = "en"
	}
	return component.SystemPreferenceValues{
		Theme:              resolvedTheme(window),
		TextScale:          1,
		HighContrast:       objc.SendB(workspace, selAccessibilityDisplayShouldIncreaseContrast),
		ReduceMotion:       objc.SendB(workspace, selAccessibilityDisplayShouldReduceMotion),
		ReduceTransparency: objc.SendB(workspace, selAccessibilityDisplayShouldReduceTransparency),
		Accent: component.ThemeColor{
			R: float32(accent[0]), G: float32(accent[1]), B: float32(accent[2]), A: float32(accent[3]),
		},
		RightToLeft: sharedApplication().userInterfaceLayoutDirection() == nsUserInterfaceLayoutDirectionRightToLeft,
		Locale:      language,
	}
}

// colorSpaceKind returns the ui.ColorSpace value of an NSColorSpace: sRGB,
// Display P3 or extended sRGB.
func colorSpaceKind(space id) int {
	const (
		colorSpaceSRGB         = 1
		colorSpaceDisplayP3    = 2
		colorSpaceExtendedSRGB = 3
	)
	if space == 0 {
		return colorSpaceSRGB
	}
	class := classNSColorSpace
	switch {
	case (nsObject{space}).isEqual(nsObject{id(objc.SendO(class, selDisplayP3ColorSpace))}):
		return colorSpaceDisplayP3
	case (nsObject{space}).isEqual(nsObject{id(objc.SendO(class, selExtendedSRGBColorSpace))}):
		return colorSpaceExtendedSRGB
	}
	cgSpace := id(objc.SendO(space, selCGColorSpace))
	if cgSpace == 0 {
		return colorSpaceSRGB
	}
	name := cgColorSpaceCopyName(cgSpace)
	if name.isNil() {
		return colorSpaceSRGB
	}
	defer cfRelease(name.id)
	switch {
	case name.isEqualToString(nsString{nsObject{objc.SymbolObject("kCGColorSpaceDisplayP3")}}):
		return colorSpaceDisplayP3
	case name.isEqualToString(nsString{nsObject{objc.SymbolObject("kCGColorSpaceExtendedSRGB")}}):
		return colorSpaceExtendedSRGB
	}
	return colorSpaceSRGB
}

// colorSpace returns the ui.ColorSpace value of the window, or of its
// screen.
func (win *nativeWindow) colorSpace() int {
	space := id(objc.SendO(win.window.id, selColorSpace))
	if space == 0 {
		space = win.screen().colorSpace()
	}
	return colorSpaceKind(space)
}
