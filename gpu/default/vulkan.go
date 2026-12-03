//go:build cgo && (linux || windows || gamekit_vulkan)

package defaultgpu

import (
	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/gpu/vulkan"
)

func init() {
	gpu.SetDefaultBackend(vulkan.BackendName)
}
