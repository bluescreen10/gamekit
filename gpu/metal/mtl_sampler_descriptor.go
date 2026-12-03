//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlSamplerDescriptor id

func (d mtlSamplerDescriptor) release() {
	release(d)
}

func (d mtlSamplerDescriptor) setLabel(label string) {
	setLabel(d, label)
}

func newMTLSamplerDescriptor() mtlSamplerDescriptor {
	return mtlSamplerDescriptor(newObject(classMTLSamplerDescriptor))
}

func (d mtlSamplerDescriptor) setMinFilter(v mtlSamplerMinMagFilter) {
	objc.SendVO(objc.ID(d), selSetMinFilter, uintptr(v))
}

func (d mtlSamplerDescriptor) setMagFilter(v mtlSamplerMinMagFilter) {
	objc.SendVO(objc.ID(d), selSetMagFilter, uintptr(v))
}

func (d mtlSamplerDescriptor) setMipFilter(v mtlSamplerMipFilter) {
	objc.SendVO(objc.ID(d), selSetMipFilter, uintptr(v))
}

func (d mtlSamplerDescriptor) setSAddressMode(v mtlSamplerAddressMode) {
	objc.SendVO(objc.ID(d), selSetSAddressMode, uintptr(v))
}

func (d mtlSamplerDescriptor) setTAddressMode(v mtlSamplerAddressMode) {
	objc.SendVO(objc.ID(d), selSetTAddressMode, uintptr(v))
}

func (d mtlSamplerDescriptor) setRAddressMode(v mtlSamplerAddressMode) {
	objc.SendVO(objc.ID(d), selSetRAddressMode, uintptr(v))
}

func (d mtlSamplerDescriptor) setCompareFunction(v mtlCompareFunction) {
	objc.SendVO(objc.ID(d), selSetCompareFunction, uintptr(v))
}

func (d mtlSamplerDescriptor) setMaxAnisotropy(v uint) {
	objc.SendVO(objc.ID(d), selSetMaxAnisotropy, uintptr(v))
}

func (d mtlSamplerDescriptor) setSupportArgumentBuffers(v bool) {
	objc.SendVO(objc.ID(d), selSetSupportArgumentBuffers, boolArgument(v))
}
