//go:build !darwin || !cgo

package cocoa

import "github.com/bluescreen10/gamekit/ui"

// newWindow returns ErrNotSupported. The backend runs only on its own system.
func newWindow(ui.WindowOptions) (ui.Window, error) {
	return nil, ui.ErrNotSupported
}
