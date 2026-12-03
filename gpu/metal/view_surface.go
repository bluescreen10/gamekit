//go:build darwin && cgo

package metal

import (
	"errors"
	"fmt"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/internal/objc"
)

// CocoaViewMetalLayer installs and returns a CAMetalLayer on a Cocoa view.
// It is exported for the Vulkan backend's VK_EXT_metal_surface path.
func CocoaViewMetalLayer(view uintptr) uintptr {
	if view == 0 {
		return 0
	}

	pool := pushPool()
	defer pool.drain()

	v := id(view)
	layer := caMetalLayer(id(objc.SendO(objc.ID(v), selLayer)))
	if !objc.SendBO(objc.ID(layer), selIsKindOfClass, uintptr(id(classCAMetalLayer))) {
		objc.SendVO(objc.ID(v), selSetWantsLayer, boolArgument(true))

		layer = newCAMetalLayer()
		objc.SendVO(objc.ID(v), selSetLayer, uintptr(id(layer)))
	}

	scale := float64(1)
	if window := id(objc.SendO(objc.ID(v), selWindow)); window != 0 {
		scale = objc.SendD(objc.ID(window), selBackingScaleFactor)
	}

	layer.setContentsScale(scale)

	bounds := objc.SendR(objc.ID(v), selBounds)
	layer.setDrawableSize(bounds.Size.Width*scale, bounds.Size.Height*scale)

	return uintptr(layer)
}

// CocoaWindowMetalLayer installs and returns a CAMetalLayer on a Cocoa window's
// content view. It is exported for the Vulkan backend's Metal surface path.
func CocoaWindowMetalLayer(window uintptr) uintptr {
	if window == 0 {
		return 0
	}

	return CocoaViewMetalLayer(uintptr(id(objc.SendO(objc.ID(window), selContentView))))
}

// CreateSurface creates a CAMetalLayer presentation surface for a native target.
func (b *Backend) CreateSurface(target gpu.SurfaceTarget) (gpu.Surface, error) {
	if target == nil {
		return 0, errors.New("gpu/metal: nil surface target")
	}

	native := target.NativeSurface()
	var layer uintptr
	switch native.Kind {
	case gpu.NativeSurfaceCocoaWindow:
		layer = CocoaWindowMetalLayer(native.Handle)
	case gpu.NativeSurfaceCocoaView:
		layer = CocoaViewMetalLayer(native.Handle)
	default:
		return 0, fmt.Errorf("gpu/metal: unsupported native surface kind %d", native.Kind)
	}

	if layer == 0 {
		return 0, errors.New("gpu/metal: surface target is closed or invalid")
	}

	return gpu.Surface(layer), nil
}
