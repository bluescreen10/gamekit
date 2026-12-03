//go:build !cgo || !linux

package window

// PointerPosition returns zeroes when native window support is unavailable.
func (w *Window) PointerPosition() (x, y float64) {
	return 0, 0
}
