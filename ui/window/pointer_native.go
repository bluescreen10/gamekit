//go:build cgo && linux

package window

/*
#include "window_bridge.h"
*/
import "C"

import "github.com/bluescreen10/gamekit/input/pointer"

// ScrollOffset returns the scroll offsets accumulated since the window was created.
//
// This is a running total rather than a per-frame delta, matching GLFW: a caller that
// wants the delta remembers the previous value and subtracts. Totals compose safely
// when several consumers read the same window; a delta would be consumed by whichever
// one read it first.
func (w *Window) ScrollOffset() (x, y float64) {
	if native := w.nativePointer(); native != nil {
		var nativeX, nativeY C.double
		C.gkWindowGetScroll(native, &nativeX, &nativeY)
		return float64(nativeX), float64(nativeY)
	}
	return 0, 0
}

// SetPointerMode selects how the cursor behaves over this window.
func (w *Window) SetPointerMode(mode pointer.Mode) {
	if native := w.nativePointer(); native != nil {
		C.gkWindowSetCursorMode(native, C.int(mode))
	}
}

// PointerMode returns the window's current cursor mode.
func (w *Window) PointerMode() pointer.Mode {
	if native := w.nativePointer(); native != nil {
		return pointer.Mode(C.gkWindowGetCursorMode(native))
	}
	return pointer.Normal
}

// DisablePointer hides the cursor and locks it to the window. Then
// PointerPosition reports unlimited virtual motion, not a position inside the
// window.
//
// A first-person camera needs this. The pointer never reaches the edge of the
// display, so the view can turn without limit. DisablePointer is short for
// SetPointerMode(pointer.Disabled).
func (w *Window) DisablePointer() {
	w.SetPointerMode(pointer.Disabled)
}

// EnablePointer restores the normal visible, free-moving cursor. Shorthand for
// SetPointerMode(pointer.Normal).
func (w *Window) EnablePointer() {
	w.SetPointerMode(pointer.Normal)
}
