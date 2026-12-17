package component

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"sync"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/unsupported"
)

// windowEvents holds the subscribers for the extended window contract.
type windowEvents struct {
	resizes       listeners[ui.ResizeHandler]
	fullscreens   listeners[ui.FullscreenHandler]
	closeRequests listeners[ui.CloseRequestHandler]
	focuses       listeners[ui.FocusHandler]
	blurs         listeners[ui.FocusHandler]
	themes        listeners[ui.ThemeChangeHandler]
	fileDrops     listeners[ui.FileDropHandler]
	preferences   listeners[ui.SystemPreferencesHandler]
	pointerMoves  listeners[ui.PointerMoveHandler]
	enters        listeners[ui.PointerCrossingHandler]
	leaves        listeners[ui.PointerCrossingHandler]
	imes          listeners[ui.IMEHandler]
	touches       listeners[ui.TouchHandler]
	pens          listeners[ui.PenHandler]
	gestures      listeners[ui.GestureHandler]
	devices       listeners[ui.DeviceChangeHandler]

	activated     listeners[ui.FocusHandler]
	deactivated   listeners[ui.FocusHandler]
	reopens       listeners[ui.FocusHandler]
	quitRequests  listeners[ui.CloseRequestHandler]
	clipboard     listeners[ui.FocusHandler]
	notifications listeners[ui.NotificationActivationHandler]
}

// windowFlags are the window attributes that can change at run time.
type windowFlags struct {
	minimum     ui.Size
	maximum     ui.Size
	resizable   bool
	borderless  bool
	alwaysOnTop bool
}

// attachExtensions connects the extended window contract after creation.
func (w *Window) attachExtensions(options WindowOptions) error {
	attachApplication()
	w.flags = windowFlags{
		resizable:   options.Resizable,
		borderless:  options.Borderless,
		alwaysOnTop: options.AlwaysOnTop,
	}
	if options.MinimumSize != (ui.Size{}) || options.MaximumSize != (ui.Size{}) {
		if err := w.SetMinimumSize(options.MinimumSize); err != nil {
			return err
		}
		if err := w.SetMaximumSize(options.MaximumSize); err != nil {
			return err
		}
	}
	if options.Maximized {
		if err := w.Maximize(); err != nil {
			return err
		}
	}
	if options.Fullscreen {
		if err := w.SetFullscreen(true); err != nil && !errors.Is(err, ui.ErrUnavailable) {
			return err
		}
	}
	return nil
}

// MinimumSize implements ui.Window.MinimumSize.
func (w *Window) MinimumSize() ui.Size {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.flags.minimum
}

// SetMinimumSize implements ui.Window.SetMinimumSize.
func (w *Window) SetMinimumSize(size ui.Size) error {
	w.mu.RLock()
	maximum := w.flags.maximum
	w.mu.RUnlock()
	return w.setSizeLimits(size, maximum)
}

// MaximumSize implements ui.Window.MaximumSize.
func (w *Window) MaximumSize() ui.Size {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.flags.maximum
}

// SetMaximumSize implements ui.Window.SetMaximumSize.
func (w *Window) SetMaximumSize(size ui.Size) error {
	w.mu.RLock()
	minimum := w.flags.minimum
	w.mu.RUnlock()
	return w.setSizeLimits(minimum, size)
}

func (w *Window) setSizeLimits(minimum, maximum ui.Size) error {
	if err := ui.ValidateSizeConstraints(minimum, maximum); err != nil {
		return err
	}
	window := w.nativeWindow()
	if window == nil {
		return ui.ErrClosed
	}
	window.SetSizeLimits(minimum.Width, minimum.Height,
		maximum.Width, maximum.Height)
	w.mu.Lock()
	w.flags.minimum = minimum
	w.flags.maximum = maximum
	w.mu.Unlock()
	return nil
}

// IsResizable implements ui.Window.IsResizable.
func (w *Window) IsResizable() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.flags.resizable
}

// SetResizable implements ui.Window.SetResizable.
func (w *Window) SetResizable(resizable bool) {
	w.mu.Lock()
	w.flags.resizable = resizable
	flags := w.flags
	w.mu.Unlock()
	w.applyStyle(flags)
}

// IsBorderless implements ui.Window.IsBorderless.
func (w *Window) IsBorderless() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.flags.borderless
}

// SetBorderless implements ui.Window.SetBorderless.
func (w *Window) SetBorderless(borderless bool) {
	w.mu.Lock()
	w.flags.borderless = borderless
	flags := w.flags
	w.mu.Unlock()
	w.applyStyle(flags)
}

func (w *Window) applyStyle(flags windowFlags) {
	if window := w.nativeWindow(); window != nil {
		window.SetStyle(flags.resizable, flags.borderless)
	}
}

// IsAlwaysOnTop implements ui.Window.IsAlwaysOnTop.
func (w *Window) IsAlwaysOnTop() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.flags.alwaysOnTop
}

// SetAlwaysOnTop implements ui.Window.SetAlwaysOnTop.
func (w *Window) SetAlwaysOnTop(alwaysOnTop bool) {
	window := w.nativeWindow()
	if window == nil {
		return
	}
	window.SetAlwaysOnTop(alwaysOnTop)
	w.mu.Lock()
	w.flags.alwaysOnTop = alwaysOnTop
	w.mu.Unlock()
}

func (w *Window) windowCall(call func(NativeWindow) bool, failure string) error {
	window := w.nativeWindow()
	if window == nil {
		return ui.ErrClosed
	}
	if !call(window) {
		return errors.New("ui: " + failure)
	}
	return nil
}

// Minimize implements ui.Window.Minimize. It returns an error for a fullscreen
// window, which the system does not minimize. A hidden window is shown first,
// because some systems minimize only shown windows.
func (w *Window) Minimize() error {
	return w.windowCall(func(window NativeWindow) bool {
		return window.Minimize()
	},
		"the window could not be minimized")
}

// Maximize implements ui.Window.Maximize.
func (w *Window) Maximize() error {
	return w.windowCall(func(window NativeWindow) bool {
		return window.Maximize()
	},
		"the window could not be maximized")
}

// Restore implements ui.Window.Restore. Leaving fullscreen completes
// asynchronously.
func (w *Window) Restore() error {
	return w.windowCall(func(window NativeWindow) bool {
		return window.Restore()
	},
		"the window could not be restored")
}

// IsMinimized implements ui.Window.IsMinimized.
func (w *Window) IsMinimized() bool {
	window := w.nativeWindow()
	return window != nil && window.IsMinimized()
}

// IsMaximized implements ui.Window.IsMaximized.
func (w *Window) IsMaximized() bool {
	window := w.nativeWindow()
	return window != nil && window.IsMaximized()
}

// IsFullscreen implements ui.Window.IsFullscreen. It reports a completed
// transition into the fullscreen Space of the window.
func (w *Window) IsFullscreen() bool {
	window := w.nativeWindow()
	return window != nil && window.IsFullscreen()
}

// OnFullscreenChange reports completed fullscreen transitions.
func (w *Window) OnFullscreenChange(handler ui.FullscreenHandler) ui.Unsubscribe {
	return subscribe(&w.events.fullscreens, handler, handler == nil)
}

// SetFullscreen asks the system for fullscreen. The transition completes
// asynchronously: when the system reports the state and the content has its
// new size. It returns ui.ErrUnavailable while the system cannot show the
// window in fullscreen, such as while the session is locked.
func (w *Window) SetFullscreen(fullscreen bool) error {
	if w.Kind() == ui.WindowUtility && fullscreen {
		return errors.New("ui: utility window cannot be fullscreen")
	}
	window := w.nativeWindow()
	if window == nil {
		return ui.ErrClosed
	}
	if !window.SetFullscreen(fullscreen) {
		return fmt.Errorf("ui: fullscreen needs an unlocked, awake display: %w", ui.ErrUnavailable)
	}
	return nil
}

// CanBecomeKey reports whether the system lets w take keyboard focus. The
// tests of the backends use it.
func CanBecomeKey(w *Window) bool {
	return w.canBecomeKey()
}

// NativeWindowOf returns the native window of a window, or nil. Backends use
// it in their tests.
func NativeWindowOf(w *Window) NativeWindow {
	return w.nativeWindow()
}

// NativeViewOf returns the native view of a widget of the package, or nil.
// Backends use it in their tests to look at the views that they made.
func NativeViewOf(widget ui.Widget) NativeView {
	native, ok := widget.(nativeWidget)
	if !ok {
		return nil
	}
	base := native.base()
	base.mu.RLock()
	defer base.mu.RUnlock()
	return base.native
}

// canBecomeKey reports whether the system lets the window take keyboard focus.
func (w *Window) canBecomeKey() bool {
	window := w.nativeWindow()
	return window != nil && window.CanBecomeKey()
}

// Screen implements ui.Window.Screen.
func (w *Window) Screen() ui.Screen {
	window := w.nativeWindow()
	if window == nil {
		return ui.Screen{}
	}
	screen := window.Screen()
	return ui.Screen{
		Name: screen.Name,
		Bounds: ui.Rect{
			Position: ui.Point{X: int(screen.X), Y: int(screen.Y)},
			Size:     ui.Size{Width: int(screen.Width), Height: int(screen.Height)},
		},
		WorkArea: ui.Rect{
			Position: ui.Point{X: int(screen.WorkX), Y: int(screen.WorkY)},
			Size:     ui.Size{Width: int(screen.WorkWidth), Height: int(screen.WorkHeight)},
		},
		ScaleFactor: screen.Scale,
		DPI:         screen.Dpi,
		RefreshRate: screen.Refresh,
	}
}

// SystemPreferences implements ui.Window.SystemPreferences.
func (w *Window) SystemPreferences() ui.SystemPreferences {
	return systemPreferences(w.nativeWindow())
}

func systemPreferences(window NativeWindow) ui.SystemPreferences {
	values := platform.SystemPreferenceValuesOf(window)
	channel := func(value float32) uint8 {
		return uint8(math.Round(math.Max(0, math.Min(1, float64(value))) * 255))
	}
	accent := values.Accent
	return ui.SystemPreferences{
		ResolvedTheme:       ui.Theme(values.Theme),
		TextScale:           values.TextScale,
		HighContrast:        values.HighContrast,
		ReducedMotion:       values.ReduceMotion,
		ReducedTransparency: values.ReduceTransparency,
		AccentColor:         color.RGBA{R: channel(accent.R), G: channel(accent.G), B: channel(accent.B), A: channel(accent.A)},
		Locale:              values.Locale,
		RightToLeft:         values.RightToLeft,
	}
}

func subscribe[T any](list *listeners[T], handler T, nilHandler bool) ui.Unsubscribe {
	if nilHandler {
		return noOpUnsubscribe
	}
	return list.add(handler)
}

// OnResize implements ui.Window.OnResize.
func (w *Window) OnResize(handler ui.ResizeHandler) ui.Unsubscribe {
	return subscribe(&w.events.resizes, handler, handler == nil)
}

// OnCloseRequest implements ui.Window.OnCloseRequest.
func (w *Window) OnCloseRequest(handler ui.CloseRequestHandler) ui.Unsubscribe {
	return subscribe(&w.events.closeRequests, handler, handler == nil)
}

// OnFocus implements ui.Window.OnFocus.
func (w *Window) OnFocus(handler ui.FocusHandler) ui.Unsubscribe {
	return subscribe(&w.events.focuses, handler, handler == nil)
}

// OnBlur implements ui.Window.OnBlur.
func (w *Window) OnBlur(handler ui.FocusHandler) ui.Unsubscribe {
	return subscribe(&w.events.blurs, handler, handler == nil)
}

// OnThemeChange implements ui.Window.OnThemeChange.
func (w *Window) OnThemeChange(handler ui.ThemeChangeHandler) ui.Unsubscribe {
	return subscribe(&w.events.themes, handler, handler == nil)
}

// OnFileDrop implements ui.Window.OnFileDrop.
func (w *Window) OnFileDrop(handler ui.FileDropHandler) ui.Unsubscribe {
	if handler == nil {
		return noOpUnsubscribe
	}
	unsubscribe := w.events.fileDrops.add(handler)
	w.updateFileDrops()
	var once sync.Once
	return func() {
		once.Do(func() {
			unsubscribe()
			w.updateFileDrops()
		})
	}
}

// updateFileDrops registers the window for file drops while it has handlers.
func (w *Window) updateFileDrops() {
	if window := w.nativeWindow(); window != nil {
		window.SetAcceptFiles(len(w.events.fileDrops.snapshot()) > 0)
	}
}

// OnSystemPreferencesChange implements ui.Window.OnSystemPreferencesChange.
func (w *Window) OnSystemPreferencesChange(handler ui.SystemPreferencesHandler) ui.Unsubscribe {
	return subscribe(&w.events.preferences, handler, handler == nil)
}

// OnPointerMove implements ui.Window.OnPointerMove.
func (w *Window) OnPointerMove(handler ui.PointerMoveHandler) ui.Unsubscribe {
	return subscribe(&w.events.pointerMoves, handler, handler == nil)
}

// OnPointerEnter implements ui.Window.OnPointerEnter.
func (w *Window) OnPointerEnter(handler ui.PointerCrossingHandler) ui.Unsubscribe {
	return subscribe(&w.events.enters, handler, handler == nil)
}

// OnPointerLeave implements ui.Window.OnPointerLeave.
func (w *Window) OnPointerLeave(handler ui.PointerCrossingHandler) ui.Unsubscribe {
	return subscribe(&w.events.leaves, handler, handler == nil)
}

// OnIME implements ui.Window.OnIME.
func (w *Window) OnIME(handler ui.IMEHandler) ui.Unsubscribe {
	return subscribe(&w.events.imes, handler, handler == nil)
}

// OnTouch implements ui.Window.OnTouch.
func (w *Window) OnTouch(handler ui.TouchHandler) ui.Unsubscribe {
	return subscribe(&w.events.touches, handler, handler == nil)
}

// OnPen implements ui.Window.OnPen.
func (w *Window) OnPen(handler ui.PenHandler) ui.Unsubscribe {
	return subscribe(&w.events.pens, handler, handler == nil)
}

// OnGesture implements ui.Window.OnGesture.
func (w *Window) OnGesture(handler ui.GestureHandler) ui.Unsubscribe {
	return subscribe(&w.events.gestures, handler, handler == nil)
}

// OnDeviceChange implements ui.Window.OnDeviceChange. It opens the shared
// gamepad input, so that gamepads report their connections.
func (w *Window) OnDeviceChange(handler ui.DeviceChangeHandler) ui.Unsubscribe {
	openGamepads()
	return subscribe(&w.events.devices, handler, handler == nil)
}

// OnActivated implements ui.Window.OnActivated.
func (w *Window) OnActivated(handler ui.FocusHandler) ui.Unsubscribe {
	return subscribe(&w.events.activated, handler, handler == nil)
}

// OnDeactivated implements ui.Window.OnDeactivated.
func (w *Window) OnDeactivated(handler ui.FocusHandler) ui.Unsubscribe {
	return subscribe(&w.events.deactivated, handler, handler == nil)
}

// OnReopen implements ui.Window.OnReopen. Some systems start a new process when
// the user opens a running application again. Such a system reports no reopen.
// Then OnReopen panics with an error that wraps ui.ErrNotSupported.
func (w *Window) OnReopen(handler ui.FocusHandler) ui.Unsubscribe {
	if !platform.ReportsReopen() {
		unsupported.Panic("ui: Window.OnReopen")
	}
	attachApplication()
	return subscribe(&w.events.reopens, handler, handler == nil)
}

// OnQuitRequest implements ui.Window.OnQuitRequest. A handler that returns
// false asks the system to wait. A system that reports no quit requests
// panics with an error that wraps ui.ErrNotSupported.
func (w *Window) OnQuitRequest(handler ui.CloseRequestHandler) ui.Unsubscribe {
	if !platform.ReportsQuitRequests() {
		unsupported.Panic("ui: Window.OnQuitRequest")
	}
	attachApplication()
	return subscribe(&w.events.quitRequests, handler, handler == nil)
}

func each[T any](list *listeners[T], call func(T)) {
	for _, handler := range list.snapshot() {
		call(handler)
	}
}

// windowReceiver gets the events and the questions of the native window for
// a Window. It keeps ReceiveEvent and AnswerQuery out of the methods of
// Window.
type windowReceiver Window

// ReceiveEvent gives an event of the native window to the window.
func (r *windowReceiver) ReceiveEvent(event any) {
	(*Window)(r).receiveEvent(event)
}

// AnswerQuery asks the window a question of the native window.
func (r *windowReceiver) AnswerQuery(query any) bool {
	return (*Window)(r).answerQuery(query)
}

// receiveEvent receives the events of the native window.
func (w *Window) receiveEvent(event any) {
	switch event := event.(type) {
	case KeyInputEvent:
		w.dispatchKey(keyboard.Key(event.Key), event.Scancode, keyboard.KeyAction(event.Action),
			keyboard.ModifierKey(event.Modifiers))
	case ButtonInputEvent:
		w.dispatchPointerButton(pointer.Button(event.Button), pointer.ButtonAction(event.Action),
			keyboard.ModifierKey(event.Modifiers))
	case CharEvent:
		w.dispatchChar(event.Char)
	case ScrollInputEvent:
		w.dispatchScroll(event.X, event.Y)
	case WindowMoveEvent:
		w.dispatchMove(event.Position)
	case WindowResizeEvent:
		each(&w.events.resizes, func(handler ui.ResizeHandler) {
			handler(event.Size)
		})
	case FullscreenEvent:
		each(&w.events.fullscreens, func(handler ui.FullscreenHandler) {
			handler(event.Fullscreen)
		})
	case FocusEvent:
		w.mu.RLock()
		bar := w.menuBar
		w.mu.RUnlock()
		if bar != nil {
			bar.install()
		}
		each(&w.events.focuses, func(handler ui.FocusHandler) {
			handler()
		})
	case BlurEvent:
		each(&w.events.blurs, func(handler ui.FocusHandler) {
			handler()
		})
	case ThemeEvent:
		each(&w.events.themes, func(handler ui.ThemeChangeHandler) {
			handler(event.Theme)
		})
		w.dispatchPreferences()
	case ui.IMEEvent:
		each(&w.events.imes, func(handler ui.IMEHandler) {
			handler(event)
		})
	case ui.TouchEvent:
		each(&w.events.touches, func(handler ui.TouchHandler) {
			handler(event)
		})
	case ui.PenEvent:
		each(&w.events.pens, func(handler ui.PenHandler) {
			handler(event)
		})
	case ui.GestureEvent:
		each(&w.events.gestures, func(handler ui.GestureHandler) {
			handler(event)
		})
	case FileDropEvent:
		each(&w.events.fileDrops, func(handler ui.FileDropHandler) {
			handler(append([]string(nil), event.Paths...))
		})
	case ui.PointerMoveEvent:
		each(&w.events.pointerMoves, func(handler ui.PointerMoveHandler) {
			handler(event)
		})
	case PointerEnterEvent:
		each(&w.events.enters, func(handler ui.PointerCrossingHandler) {
			handler(event.Crossing)
		})
	case PointerLeaveEvent:
		each(&w.events.leaves, func(handler ui.PointerCrossingHandler) {
			handler(event.Crossing)
		})
	}
}

func (w *Window) dispatchPreferences() {
	if len(w.events.preferences.snapshot()) == 0 {
		return
	}
	preferences := w.SystemPreferences()
	each(&w.events.preferences, func(handler ui.SystemPreferencesHandler) {
		handler(preferences)
	})
}

// answerQuery asks the close request handlers whether the window can close.
func (w *Window) answerQuery(query any) bool {
	if _, ok := query.(CloseRequest); !ok {
		return true
	}
	allow := true
	each(&w.events.closeRequests, func(handler ui.CloseRequestHandler) {
		if !handler() {
			allow = false
		}
	})
	return allow
}

// utf16Range converts a UTF-16 range in text to a rune range.
func UTF16Range(text string, start, length int) ui.TextRange {
	runeIndex := func(units int) int {
		count := 0
		for i, r := range []rune(text) {
			if count >= units {
				return i
			}
			if r >= 0x10000 {
				count += 2
			} else {
				count++
			}
		}
		return len([]rune(text))
	}
	return ui.TextRange{Start: runeIndex(start), End: runeIndex(start + length)}
}

// application receives application-wide events and forwards them to every
// window.
type application struct{}

var applicationOnce sync.Once

func attachApplication() {
	applicationOnce.Do(func() {
		platform.SetAppReceiver(&application{})
	})
}

func liveWindows() []*Window {
	windowsMu.RLock()
	defer windowsMu.RUnlock()
	result := make([]*Window, 0, len(windows))
	for window := range windows {
		result = append(result, window)
	}
	return result
}

func (*application) ReceiveEvent(event any) {
	for _, window := range liveWindows() {
		switch event := event.(type) {
		case AppActivationEvent:
			if event.Active {
				each(&window.events.activated, func(handler ui.FocusHandler) {
					handler()
				})
			} else {
				each(&window.events.deactivated, func(handler ui.FocusHandler) {
					handler()
				})
			}
		case ReopenEvent:
			each(&window.events.reopens, func(handler ui.FocusHandler) {
				handler()
			})
		case PreferencesEvent:
			window.dispatchPreferences()
		case ui.DeviceChangeEvent:
			each(&window.events.devices, func(handler ui.DeviceChangeHandler) {
				handler(event)
			})
		}
	}
}

// AnswerQuery asks the quit request handlers of every window whether the
// application can quit.
func (*application) AnswerQuery(query any) bool {
	if _, ok := query.(QuitRequest); !ok {
		return true
	}
	allow := true
	for _, window := range liveWindows() {
		each(&window.events.quitRequests, func(handler ui.CloseRequestHandler) {
			if !handler() {
				allow = false
			}
		})
	}
	return allow
}
