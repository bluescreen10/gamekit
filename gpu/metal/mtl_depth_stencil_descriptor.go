//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlDepthStencilDescriptor id

func (d mtlDepthStencilDescriptor) release() {
	release(d)
}

func newMTLDepthStencilDescriptor() mtlDepthStencilDescriptor {
	return mtlDepthStencilDescriptor(newObject(classMTLDepthStencilDescriptor))
}

func (d mtlDepthStencilDescriptor) setDepthCompareFunction(v mtlCompareFunction) {
	objc.SendVO(objc.ID(d), selSetDepthCompareFunction, uintptr(v))
}

func (d mtlDepthStencilDescriptor) setDepthWriteEnabled(v bool) {
	objc.SendVO(objc.ID(d), selSetDepthWriteEnabled, boolArgument(v))
}
