//go:build darwin && cgo

package cocoa_test

import (
	"testing"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/input/pointer"
	"github.com/bluescreen10/gamekit/ui/cocoa"
)

// TestCocoaPointerInitialState: a freshly created window reports nothing held and no
// scroll accumulated, which is what a caller diffing against the first frame assumes.
func TestCocoaPointerInitialState(t *testing.T) {
	if cocoaTestWindowError != nil {
		t.Fatal(cocoaTestWindowError)
	}
	for _, button := range []pointer.Button{pointer.ButtonLeft, pointer.ButtonRight, pointer.ButtonMiddle} {
		if action := cocoaTestWindow.PointerButtonState(button); action != pointer.Released {
			t.Errorf("button %v = %v on a new window, want Released", button, action)
		}
	}
	if x, y := cocoaTestWindow.ScrollOffset(); x != 0 || y != 0 {
		t.Errorf("scroll = (%v, %v) on a new window, want (0, 0)", x, y)
	}
	if mode := cocoaTestWindow.PointerMode(); mode != pointer.Normal {
		t.Errorf("cursor mode = %v on a new window, want Normal", mode)
	}
}

// TestCocoaPointerButtonOutOfRange: an index past the tracked buttons must report
// Released rather than reading off the end of the array.
func TestCocoaPointerButtonOutOfRange(t *testing.T) {
	if cocoaTestWindowError != nil {
		t.Fatal(cocoaTestWindowError)
	}
	for _, button := range []pointer.Button{-1, pointer.ButtonCount, pointer.ButtonCount + 100} {
		if action := cocoaTestWindow.PointerButtonState(button); action != pointer.Released {
			t.Errorf("out-of-range button %v = %v, want Released", button, action)
		}
	}
}

// TestCocoaPointerModeRoundTrips checks that the mode reaches the native layer
// and comes back.
//
// The test does not set Disabled. Disabled calls
// CGAssociateMouseAndMouseCursorPosition(false), which detaches the pointer for
// the whole system. A test that failed midway would leave the mouse of the
// developer frozen. Hidden takes the same path through the native layer without
// that risk.
func TestCocoaPointerModeRoundTrips(t *testing.T) {
	if cocoaTestWindowError != nil {
		t.Fatal(cocoaTestWindowError)
	}
	defer cocoaTestWindow.EnablePointer()

	cocoaTestWindow.SetPointerMode(pointer.Hidden)
	if mode := cocoaTestWindow.PointerMode(); mode != pointer.Hidden {
		t.Fatalf("cursor mode = %v after SetPointerMode(Hidden)", mode)
	}
	cocoaTestWindow.EnablePointer()
	if mode := cocoaTestWindow.PointerMode(); mode != pointer.Normal {
		t.Fatalf("cursor mode = %v after EnablePointer", mode)
	}
}

// TestCocoaCallbacksRegisterOnANativeWindow: callbacks must attach to and
// detach from a real native window, not only the zero value that the portable
// tests use.
//
// The test does not call PollEvents. On macOS, PollEvents must run on the main
// thread, as the doc comment of Window says. Go runs every test function on
// another goroutine, so polling here aborts the process inside AppKit. A real
// event round trip needs a harness that runs the loop from TestMain.
func TestCocoaCallbacksRegisterOnANativeWindow(t *testing.T) {
	if cocoaTestWindowError != nil {
		t.Fatal(cocoaTestWindowError)
	}
	defer cocoaTestWindow.SetKeyCallback(nil)
	defer cocoaTestWindow.SetCharCallback(nil)
	defer cocoaTestWindow.SetScrollCallback(nil)
	defer cocoaTestWindow.SetPointerButtonCallback(nil)

	cocoaTestWindow.SetKeyCallback(func(*cocoa.Window, keyboard.Key, int, keyboard.KeyAction, keyboard.ModifierKey) {
	})
	cocoaTestWindow.SetCharCallback(func(*cocoa.Window, rune) {
	})
	cocoaTestWindow.SetScrollCallback(func(*cocoa.Window, float64, float64) {
	})
	cocoaTestWindow.SetPointerButtonCallback(func(*cocoa.Window, pointer.Button, pointer.ButtonAction, keyboard.ModifierKey) {
	})

	if prev := cocoaTestWindow.SetScrollCallback(nil); prev == nil {
		t.Fatal("the scroll callback did not survive registration on a native window")
	}
}
