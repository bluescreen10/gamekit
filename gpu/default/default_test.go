//go:build cgo && (darwin || linux || windows)

package defaultgpu_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/bluescreen10/gamekit/gpu"
	_ "github.com/bluescreen10/gamekit/gpu/default"
)

// The default is Metal on macOS and Vulkan elsewhere. The gamekit_vulkan tag
// makes Vulkan the default on macOS, and that test build expects Vulkan.
func TestRegistersPlatformDefault(t *testing.T) {
	want := "*vulkan.Backend"
	if runtime.GOOS == "darwin" && !vulkanTag {
		want = "*metal.Backend"
	}
	backend, err := gpu.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%T", backend); got != want {
		t.Errorf("New(nil) = %s, want %s", got, want)
	}
}
