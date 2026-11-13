//go:build linux && cgo

package gtk

import (
	"strings"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

var gtkInitialized bool
var systemDark bool

// appReceiver gets the events of the application, such as its activation.
var appReceiver component.EventReceiver
var appActive = -1
var desktopSettings *gSettings

func nativeProperty(object unsafe.Pointer, name string) (gValue, bool) {
	var value gValue
	if object == nil {
		return value, false
	}
	class := (*gObjectClass)(unsafe.Pointer((*gTypeInstance)(object).g_class))
	property := class.findProperty(name)
	if property == nil {
		return value, false
	}
	gValueInit(&value, property.value_type)
	(*gObject)(object).property(name, &value)
	return value, true
}

func nativeBoolProperty(object unsafe.Pointer, name string, fallback bool) bool {
	value, ok := nativeProperty(object, name)
	if !ok {
		return fallback
	}
	defer gValueUnset(&value)
	return gValueGetBoolean(&value) != 0
}

func nativeIntProperty(object unsafe.Pointer, name string, fallback int) int {
	value, ok := nativeProperty(object, name)
	if !ok {
		return fallback
	}
	defer gValueUnset(&value)
	switch gTypeFundamental(value.g_type) {
	case gTypeEnum:
		return int(gValueGetEnum(&value))
	case gTypeUint:
		return int(gValueGetUint(&value))
	case gTypeFlagsKind:
		return int(gValueGetFlags(&value))
	default:
		return int(gValueGetInt(&value))
	}
}

func desktopSetting(name string) string {
	source := gSettingsSchemaSourceGetDefault()
	if source == nil {
		return ""
	}
	schema := source.lookup("org.gnome.desktop.interface", true)
	if schema == nil {
		return ""
	}
	defer schema.unref()
	if !schema.hasKey(name) {
		return ""
	}
	settings := newGSettings("org.gnome.desktop.interface")
	defer objectUnref(settings)
	return settings.string(name)
}

func requestedNativeTheme() int {
	theme := 0
	for _, win := range nativeWindows {
		if win.theme != 0 {
			theme = win.theme
		}
	}
	return theme
}

func resolvedNativeTheme() int {
	if theme := requestedNativeTheme(); theme != 0 {
		return theme
	}
	dark := systemDark
	if scheme := desktopSetting("color-scheme"); scheme != "" {
		dark = scheme == "prefer-dark"
	}
	if dark {
		return 2
	}
	return 1
}

func applyNativeTheme() {
	settings := gtkSettingsGetDefault()
	if settings == nil {
		return
	}
	setNativeProperty(unsafe.Pointer(settings), "gtk-application-prefer-dark-theme", resolvedNativeTheme() == 2)
	if _, ok := nativePropertyExists(unsafe.Pointer(settings), "gtk-interface-color-scheme"); ok {
		scheme := 1
		switch requestedNativeTheme() {
		case 1:
			scheme = 3
		case 2:
			scheme = 2
		}
		setNativeEnumProperty(unsafe.Pointer(settings), "gtk-interface-color-scheme", scheme)
	}
}

func nativePropertyExists(object unsafe.Pointer, name string) (*gParamSpec, bool) {
	if object == nil {
		return nil, false
	}
	class := (*gObjectClass)(unsafe.Pointer((*gTypeInstance)(object).g_class))
	property := class.findProperty(name)
	return property, property != nil
}

func setNativeEnumProperty(object unsafe.Pointer, name string, number int) {
	property, ok := nativePropertyExists(object, name)
	if !ok {
		return
	}
	var value gValue
	gValueInit(&value, property.value_type)
	gValueSetEnum(&value, cInt(number))
	(*gObject)(object).setProperty(name, &value)
	gValueUnset(&value)
}

func notifyNativeThemes() {
	for _, win := range nativeWindows {
		resolved := win.theme
		if resolved == 0 {
			resolved = resolvedNativeTheme()
		}
		if resolved != win.resolvedTheme {
			win.resolvedTheme = resolved
			win.notify(component.ThemeEvent{Theme: ui.Theme(resolved)})
		}
	}
}

func initializeNativeGTK() bool {
	if gtkInitialized {
		return true
	}
	gdkSetAllowedBackends(stringPointer("x11"))
	if gtkInitCheck() == 0 {
		return false
	}
	settings := gtkSettingsGetDefault()
	if settings != nil {
		systemDark = nativeBoolProperty(unsafe.Pointer(settings), "gtk-application-prefer-dark-theme", false)
		for _, property := range []string{"gtk-enable-animations", "gtk-xft-dpi", "gtk-interface-contrast"} {
			if _, ok := nativePropertyExists(unsafe.Pointer(settings), property); ok {
				connectNativeNotify(settings, "notify::"+property, func() {
					notifyNativeThemes()
					component.Send(appReceiver, component.PreferencesEvent{})
				})
			}
		}
	}
	source := gSettingsSchemaSourceGetDefault()
	if source != nil {
		schema := source.lookup("org.gnome.desktop.interface", true)
		if schema != nil {
			schema.unref()
			desktopSettings = newGSettings("org.gnome.desktop.interface")
			connectNativeArgument(desktopSettings, "changed", gtkStringSignalCallback(), func(key string) {
				if key == "color-scheme" {
					applyNativeTheme()
					notifyNativeThemes()
				}
				component.Send(appReceiver, component.PreferencesEvent{})
			})
		}
	}
	if display := gdkDisplayGetDefault(); display != nil {
		if seat := display.defaultSeat(); seat != nil {
			for _, signal := range []struct {
				name      string
				connected bool
			}{{"device-added", true}, {"device-removed", false}} {
				connectNativeArgument(seat, signal.name, gtkObjectSignalCallback(), func(object unsafe.Pointer) {
					device := (*gdkDevice)(object)
					kind := 1
					switch device.source() {
					case gdkSourceKeyboard:
						kind = 0
					case gdkSourceTouchscreen:
						kind = 2
					case gdkSourcePen:
						kind = 3
					}
					component.Send(appReceiver, ui.DeviceChangeEvent{
						Kind:      ui.DeviceKind(kind),
						DeviceID:  int(uintptr(object) & 0x7fffffff),
						Connected: signal.connected,
						Name:      device.name(),
					})
				})
			}
		}
	}
	gtkInitialized = true
	return true
}

func updateNativeAppActive() {
	active := 0
	for _, win := range nativeWindows {
		if win.gtkWindow().isActive() {
			active = 1
			break
		}
	}
	if active != appActive {
		appActive = active
		component.Send(appReceiver, component.AppActivationEvent{Active: active != 0})
	}
}

func (platform) SetAppReceiver(receiver component.EventReceiver) {
	appReceiver = receiver
}

// SetTheme sets the theme of the window. A theme of 0 follows the system.
func (win *nativeWindow) SetTheme(theme int) {
	win.theme = theme
	applyNativeTheme()
	notifyNativeThemes()
}

// themeOf returns the theme that a window shows, or the theme of the system
// for a nil window.
func (win *nativeWindow) themeOf() int {
	if win != nil && win.theme != 0 {
		return win.theme
	}
	return resolvedNativeTheme()
}

func nativeMonitor(win *nativeWindow) *gdkMonitor {
	display := gdkDisplayGetDefault()
	if display == nil {
		return nil
	}
	if win != nil && win.widget.isMapped() {
		if monitor := display.monitorAtSurface(win.surface()); monitor != nil {
			return monitor
		}
	}
	monitors := display.monitors()
	if cUint(monitors.nItems()) == 0 {
		return nil
	}
	monitor := (*gdkMonitor)(monitors.item(0))
	objectUnref(monitor)
	return monitor
}

// Screen describes the monitor that shows the window.
func (win *nativeWindow) Screen() component.ScreenInfo {
	geometry := gdkRectangle{width: 1, height: 1}
	workArea := geometry
	info := component.ScreenInfo{Scale: 1, Dpi: 96, Refresh: 60}

	if monitor := nativeMonitor(win); monitor != nil {
		monitor.geometry(&geometry)
		workArea = geometry
		if isInstance(monitor, gdkX11MonitorGetType()) {
			gdkX11MonitorGetWorkarea(monitor, &workArea)
		}
		info.Scale = monitor.scale()
		info.Dpi = 96 * info.Scale
		if widthMillimeters := monitor.widthMm(); widthMillimeters > 0 {
			info.Dpi = float64(geometry.width) * info.Scale / (float64(widthMillimeters) / 25.4)
		}
		// GDK counts the refresh rate in thousandths of a hertz.
		if rate := monitor.refreshRate(); rate > 0 {
			info.Refresh = float64(rate) / 1000
		}
		info.Name = monitor.description()
		if info.Name == "" {
			info.Name = monitor.connector()
		}
	}

	info.X, info.Y = float64(geometry.x), float64(geometry.y)
	info.Width, info.Height = float64(geometry.width), float64(geometry.height)
	info.WorkX, info.WorkY = float64(workArea.x), float64(workArea.y)
	info.WorkWidth, info.WorkHeight = float64(workArea.width), float64(workArea.height)
	return info
}

// accentColors are the colors of the accent names of GNOME.
var accentColors = map[string][3]byte{
	"blue":   {0x35, 0x84, 0xe4},
	"teal":   {0x21, 0x90, 0xa4},
	"green":  {0x3a, 0x94, 0x4a},
	"yellow": {0xc8, 0x88, 0},
	"orange": {0xed, 0x5b, 0},
	"red":    {0xe6, 0x2d, 0x42},
	"pink":   {0xd5, 0x61, 0x99},
	"purple": {0x91, 0x41, 0xac},
	"slate":  {0x6f, 0x83, 0x96},
}

// localeTag returns the language of the user as a BCP 47 tag.
func localeTag() string {
	tag := "en"
	if languages := gGetLanguageNames(); languages != nil && *languages != nil {
		tag = goString(*languages)
	}
	if cut := strings.IndexAny(tag, ".@"); cut >= 0 {
		tag = tag[:cut]
	}
	tag = strings.ReplaceAll(tag, "_", "-")
	if tag == "" || tag == "C" || tag == "POSIX" {
		return "en"
	}
	return tag
}

// SystemPreferenceValuesOf returns the preferences of the system, with the
// theme of a window, or of the system for nil. GTK has no setting for reduced
// transparency.
func (platform) SystemPreferenceValuesOf(winValue component.NativeWindow) component.SystemPreferenceValues {
	win, _ := winValue.(*nativeWindow)
	settings := unsafe.Pointer(gtkSettingsGetDefault())
	// GTK counts the density of text in 1024ths of a dot for each inch.
	textScale := float64(nativeIntProperty(settings, "gtk-xft-dpi", 0)) / 1024 / 96
	if textScale <= 0 {
		textScale = 1
	}
	accent, ok := accentColors[desktopSetting("accent-color")]
	if !ok {
		accent = accentColors["blue"]
	}
	return component.SystemPreferenceValues{
		Theme:        win.themeOf(),
		TextScale:    textScale,
		HighContrast: nativeIntProperty(settings, "gtk-interface-contrast", 0) == 2,
		ReduceMotion: !nativeBoolProperty(settings, "gtk-enable-animations", true),
		Accent: component.ThemeColor{
			R: float32(accent[0]) / 255,
			G: float32(accent[1]) / 255,
			B: float32(accent[2]) / 255,
			A: 1,
		},
		RightToLeft: gtkWidgetGetDefaultDirection() == gtkTextDirRTL,
		Locale:      localeTag(),
	}
}
