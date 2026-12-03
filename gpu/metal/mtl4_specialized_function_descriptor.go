//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4SpecializedFunctionDescriptor id

func newMTL4SpecializedFunctionDescriptor() mtl4SpecializedFunctionDescriptor {
	return mtl4SpecializedFunctionDescriptor(newObject(classMTL4SpecializedFunctionDescriptor))
}

func (d mtl4SpecializedFunctionDescriptor) setFunctionDescriptor(f mtl4LibraryFunctionDescriptor) {
	objc.SendVO(objc.ID(d), selSetFunctionDescriptor, uintptr(f))
}

func (d mtl4SpecializedFunctionDescriptor) setConstantValues(v id) {
	objc.SendVO(objc.ID(d), selSetConstantValues, uintptr(v))
}
