//go:build !cgo || !linux

package window

import "github.com/bluescreen10/gamekit/gpu"

// NativeSurface returns an empty surface: this build has no native windows.
func (w *Window) NativeSurface() gpu.NativeSurface {
	return gpu.NativeSurface{}
}
