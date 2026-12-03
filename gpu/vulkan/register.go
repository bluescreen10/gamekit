//go:build cgo && (!darwin || gamekit_vulkan)

package vulkan

import "github.com/bluescreen10/gamekit/gpu"

// BackendName identifies the Vulkan backend in the gpu registry.
const BackendName = "vulkan"

// The backend enables the surface extensions of the platform, so that a
// window can take a surface after Init.
func init() {
	gpu.RegisterBackend(BackendName, func() gpu.Backend {
		return New(defaultInstanceExtensions()...)
	})
}
