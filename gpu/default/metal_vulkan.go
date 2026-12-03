//go:build darwin && cgo && gamekit_vulkan

package defaultgpu

// With the gamekit_vulkan tag, Vulkan is the default on macOS, and Metal stays
// available by name.
import _ "github.com/bluescreen10/gamekit/gpu/metal"
