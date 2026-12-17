package window_test

import (
	"testing"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/ui/window"
)

func TestNativeCreateWindowRejectsInvalidSize(t *testing.T) {
	for _, size := range [][2]int{{0, 100}, {100, 0}, {-1, 100}, {100, -1}} {
		win, err := window.CreateWindow("invalid", size[0], size[1], nil)
		if err == nil || win != nil {
			t.Fatalf("CreateWindow(%d, %d) = (%v, %v), want (nil, error)", size[0], size[1], win, err)
		}
	}
}

func TestZeroWindowCursorPosition(t *testing.T) {
	win := &window.Window{}
	if x, y := win.PointerPosition(); x != 0 || y != 0 {
		t.Fatalf("zero window cursor position = (%v, %v), want (0, 0)", x, y)
	}
}

func TestZeroWindowKeyState(t *testing.T) {
	win := &window.Window{}
	if action := win.KeyState(keyboard.KeyEsc); action != keyboard.KeyReleased {
		t.Fatalf("zero window escape action = %v, want KeyReleased", action)
	}
}
