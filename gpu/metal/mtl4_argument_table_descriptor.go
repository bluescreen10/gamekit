//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4ArgumentTableDescriptor id

func newMTL4ArgumentTableDescriptor() mtl4ArgumentTableDescriptor {
	return mtl4ArgumentTableDescriptor(newObject(classMTL4ArgumentTableDescriptor))
}

func (d mtl4ArgumentTableDescriptor) setMaxBufferBindCount(n uint) {
	objc.SendVO(objc.ID(d), selSetMaxBufferBindCount, uintptr(n))
}
