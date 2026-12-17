// Package pointer defines portable buttons, actions and modifiers of pointing
// devices.
//
// The name is "pointer" and not "mouse", because the device can be a trackpad,
// a trackball, a stylus or a touch surface. X11 (core pointer), Wayland
// (wl_pointer) and the W3C Pointer Events specification make the same choice.
// GameKit reports the abstract pointing device, whatever hardware drives it.
//
// The values match the numbering of GLFW. So code ported from GLFW, or code
// over both, needs no translation table.
package pointer

// Button identifies a pointing-device button. Buttons beyond the named three are
// reported by index; a device with fewer simply never emits them.
type Button int

const (
	ButtonLeft   Button = 0
	ButtonRight  Button = 1
	ButtonMiddle Button = 2
	Button4      Button = 3
	Button5      Button = 4
	Button6      Button = 5
	Button7      Button = 6
	Button8      Button = 7

	// ButtonCount is the number of buttons GameKit tracks per window.
	ButtonCount = 8
)

// ButtonAction is a button's state, or the transition a callback is reporting.
type ButtonAction uint8

const (
	Released ButtonAction = 0
	Pressed  ButtonAction = 1
)

// A pointer event reports the held modifiers as keyboard.ModifierKey. They are
// keyboard state, and a second type here would give two names for the same
// bitmask.

// Mode selects how the pointer behaves over a window.
type Mode int

const (
	// CursorNormal shows the cursor and lets it leave the window.
	Normal Mode = iota

	// Hidden hides the pointer while it is over the window but otherwise leaves
	// it alone — it still moves, and can still leave.
	Hidden

	// Disabled hides the pointer and locks it to the window. It reports
	// unlimited virtual motion instead of a screen position. A first-person
	// camera needs this. The pointer never reaches the edge of the display, so
	// the view can turn without limit. Window.PointerPosition then returns the
	// sum of the motion, not a position inside the window.
	Disabled
)
