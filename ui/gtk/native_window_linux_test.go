//go:build linux && cgo

package gtk_test

import (
	"math"
	"testing"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/ui/gtk"
)

// gtkTestWindow is a hidden low-level window. TestMain creates it on the
// main thread.
var gtkTestWindow *gtk.Window
var gtkTestWindowError error

func TestNativeGTKWindow(t *testing.T) {
	if gtkTestWindowError != nil {
		t.Fatal(gtkTestWindowError)
	}
	if gtkTestWindow.NativeHandle() == 0 {
		t.Fatal("native NSWindow handle is missing")
	}
	if size := gtkTestWindow.Size(); size.Width != 320 || size.Height != 200 {
		t.Fatalf("Size() = %dx%d, want 320x200", size.Width, size.Height)
	}
	x, y := gtkTestWindow.PointerPosition()
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
		t.Fatalf("cursor position = (%v, %v), want finite coordinates", x, y)
	}
	if action := gtkTestWindow.KeyState(keyboard.KeyEsc); action != keyboard.KeyReleased {
		t.Fatalf("initial escape action = %v, want KeyReleased", action)
	}
	gtkTestWindow.SetShouldClose(true)
	if !gtkTestWindow.ShouldClose() {
		t.Fatal("SetShouldClose(true) was ignored")
	}
}
