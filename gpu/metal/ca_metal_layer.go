//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type caMetalLayer id

// newCAMetalLayer returns an autoreleased layer from CAMetalLayer.layer.
func newCAMetalLayer() caMetalLayer {
	return caMetalLayer(objc.SendO(classCAMetalLayer, selLayer))
}

func (l caMetalLayer) release() {
	release(l)
}

func (l caMetalLayer) retain() caMetalLayer {
	return caMetalLayer(retain(id(l)))
}

func (l caMetalLayer) setDevice(device mtlDevice) {
	objc.SendVO(objc.ID(l), selSetDevice, uintptr(device))
}

func (l caMetalLayer) setPixelFormat(format mtlPixelFormat) {
	objc.SendVO(objc.ID(l), selSetPixelFormat, uintptr(format))
}

func (l caMetalLayer) setFramebufferOnly(enabled bool) {
	objc.SendVO(objc.ID(l), selSetFramebufferOnly, boolArgument(enabled))
}

func (l caMetalLayer) setDisplaySyncEnabled(enabled bool) {
	objc.SendVO(objc.ID(l), selSetDisplaySyncEnabled, boolArgument(enabled))
}

func (l caMetalLayer) setContentsScale(scale float64) {
	objc.SendVD(objc.ID(l), selSetContentsScale, scale)
}

func (l caMetalLayer) setDrawableSize(width, height float64) {
	objc.SendVS(objc.ID(l), selSetDrawableSize, objc.Size{Width: width, Height: height})
}

func (l caMetalLayer) drawableSize() (width, height float64) {
	size := objc.SendS(objc.ID(l), selDrawableSize)
	return size.Width, size.Height
}

func (l caMetalLayer) nextDrawable() mtlDrawable {
	return mtlDrawable(objc.SendO(objc.ID(l), selNextDrawable))
}
