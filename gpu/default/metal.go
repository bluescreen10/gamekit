//go:build darwin && cgo && !gamekit_vulkan

package defaultgpu

import (
	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/gpu/metal"
)

func init() {
	gpu.SetDefaultBackend(metal.BackendName)
}
