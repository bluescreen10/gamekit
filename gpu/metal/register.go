//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/gpu"

// BackendName identifies the Metal backend in the gpu registry.
const BackendName = "metal"

func init() {
	gpu.RegisterBackend(BackendName, func() gpu.Backend {
		return New()
	})
}
