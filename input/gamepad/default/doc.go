// Package defaultgamepad registers the default gamepad backend for the target
// platform. Import this package for its side effect:
//
//	import _ "github.com/bluescreen10/gamekit/input/gamepad/default"
//
// The default is gamecontroller on macOS, which requires cgo, evdev on Linux
// and xinput on Windows, which do not. On macOS without cgo, and on other
// platforms, the default is null, which finds no gamepads.
//
// Import does not open a backend. Call gamepad.New to open it.
package defaultgamepad
