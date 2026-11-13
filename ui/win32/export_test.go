//go:build windows

package win32

import (
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// CanBecomeKey reports whether Windows lets window take keyboard focus.
func CanBecomeKey(window ui.Window) bool {
	native, ok := window.(*component.Window)
	return ok && component.CanBecomeKey(native)
}
