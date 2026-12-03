//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlTextureDescriptor id

func (d mtlTextureDescriptor) release() {
	release(d)
}

func newMTLTextureDescriptor() mtlTextureDescriptor {
	return mtlTextureDescriptor(newObject(classMTLTextureDescriptor))
}

func (d mtlTextureDescriptor) setTextureType(v mtlTextureType) {
	objc.SendVO(objc.ID(d), selSetTextureType, uintptr(v))
}

func (d mtlTextureDescriptor) setWidth(v uint) {
	objc.SendVO(objc.ID(d), selSetWidth, uintptr(v))
}

func (d mtlTextureDescriptor) setHeight(v uint) {
	objc.SendVO(objc.ID(d), selSetHeight, uintptr(v))
}

func (d mtlTextureDescriptor) setDepth(v uint) {
	objc.SendVO(objc.ID(d), selSetDepth, uintptr(v))
}

func (d mtlTextureDescriptor) setArrayLength(v uint) {
	objc.SendVO(objc.ID(d), selSetArrayLength, uintptr(v))
}

func (d mtlTextureDescriptor) setMipmapLevelCount(v uint) {
	objc.SendVO(objc.ID(d), selSetMipmapLevelCount, uintptr(v))
}

func (d mtlTextureDescriptor) setPixelFormat(v mtlPixelFormat) {
	objc.SendVO(objc.ID(d), selSetPixelFormat, uintptr(v))
}

func (d mtlTextureDescriptor) setSampleCount(v uint) {
	objc.SendVO(objc.ID(d), selSetSampleCount, uintptr(v))
}

func (d mtlTextureDescriptor) setStorageMode(v mtlStorageMode) {
	objc.SendVO(objc.ID(d), selSetStorageMode, uintptr(v))
}

func (d mtlTextureDescriptor) setUsage(v mtlTextureUsage) {
	objc.SendVO(objc.ID(d), selSetUsage, uintptr(v))
}
