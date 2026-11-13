//go:build darwin && cgo

package cocoa

import (
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// Window owns a native operating-system window. Window and event methods must
// be called from the goroutine that called CreateWindow, which must be locked
// to its operating-system thread. On macOS that goroutine must be the main
// goroutine of the program.
type Window = component.Window

// WindowOptions controls optional native-window behavior. Its zero value creates
// a visible, fixed-size, decorated window, like SDL_CreateWindow without flags.
type WindowOptions = component.WindowOptions

type (
	// KeyCallback receives physical key transitions. scancode is the raw
	// platform-specific code, for keys with no portable identity.
	KeyCallback = component.KeyCallback

	// CharCallback receives text, already mapped through the user's keyboard
	// layout. This cannot be reconstructed from KeyCallback: layout, shift
	// states and dead keys all sit between a keystroke and the character it
	// produces.
	CharCallback = component.CharCallback

	// ScrollCallback receives scroll deltas. A trackpad reports fractional
	// values and both axes; a wheel mouse typically reports whole steps on y
	// only.
	ScrollCallback = component.ScrollCallback

	// PointerButtonCallback receives pointing-device button transitions.
	PointerButtonCallback = component.PointerButtonCallback
)

// CreateWindow creates a native window without an OpenGL context. Its native
// handle is exposed through NativeSurface for GPU presentation.
func CreateWindow(title string, width, height int, options *WindowOptions) (*Window, error) {
	return component.CreateWindow(title, width, height, options)
}

// PollEvents processes events for every live GameKit window.
func PollEvents() {
	component.PollEvents()
}

// newWindow creates a window for Backend.CreateWindow.
func newWindow(options ui.WindowOptions) (ui.Window, error) {
	return component.NewWindow(options)
}

// platform is the native layer of the backend for the components.
type platform struct{}

func init() {
	component.SetPlatform(platform{})
}

// componentView returns a native view as a component view. A nil view gives a nil
// interface, so that the components can compare it with nil.
func componentView(value *nativeView) component.NativeView {
	if value == nil {
		return nil
	}
	return value
}

// componentWindow returns a native window as a component window. A nil window gives a nil
// interface, so that the components can compare it with nil.
func componentWindow(value *nativeWindow) component.NativeWindow {
	if value == nil {
		return nil
	}
	return value
}

// componentMenu returns a native menu as a component menu. A nil menu gives a nil
// interface, so that the components can compare it with nil.
func componentMenu(value *nativeMenu) component.NativeMenu {
	if value == nil {
		return nil
	}
	return value
}

// componentMenuBar returns a native menu bar as a component menu bar. A nil menu bar gives a nil
// interface, so that the components can compare it with nil.
func componentMenuBar(value *nativeMenuBar) component.NativeMenuBar {
	if value == nil {
		return nil
	}
	return value
}

// componentPopover returns a native popover as a component popover. A nil popover gives a nil
// interface, so that the components can compare it with nil.
func componentPopover(value *nativePopover) component.NativePopover {
	if value == nil {
		return nil
	}
	return value
}

// componentProgressDialog returns a native progress dialog as a component progress dialog. A nil progress dialog gives a nil
// interface, so that the components can compare it with nil.
func componentProgressDialog(value *nativeProgressDialog) component.NativeProgressDialog {
	if value == nil {
		return nil
	}
	return value
}

// componentToast returns a native toast as a component toast. A nil toast gives a nil
// interface, so that the components can compare it with nil.
func componentToast(value *nativeToast) component.NativeToast {
	if value == nil {
		return nil
	}
	return value
}

// componentToolbar returns a native toolbar as a component toolbar. A nil toolbar gives a nil
// interface, so that the components can compare it with nil.
func componentToolbar(value *nativeToolbar) component.NativeToolbar {
	if value == nil {
		return nil
	}
	return value
}

// componentTooltip returns a native tooltip as a component tooltip. A nil tooltip gives a nil
// interface, so that the components can compare it with nil.
func componentTooltip(value *nativeTooltip) component.NativeTooltip {
	if value == nil {
		return nil
	}
	return value
}

// componentTray returns a native tray item as a component tray item. A nil tray item gives a nil
// interface, so that the components can compare it with nil.
func componentTray(value *nativeTray) component.NativeTray {
	if value == nil {
		return nil
	}
	return value
}

// componentAccessory returns a native accessory as a component accessory. A nil accessory gives a nil
// interface, so that the components can compare it with nil.
func componentAccessory(value *nativeAccessory) component.NativeAccessory {
	if value == nil {
		return nil
	}
	return value
}
