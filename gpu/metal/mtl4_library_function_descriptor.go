//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4LibraryFunctionDescriptor id

func newMTL4LibraryFunctionDescriptor() mtl4LibraryFunctionDescriptor {
	return mtl4LibraryFunctionDescriptor(newObject(classMTL4LibraryFunctionDescriptor))
}

func (d mtl4LibraryFunctionDescriptor) setLibrary(l mtlLibrary) {
	objc.SendVO(objc.ID(d), selSetLibrary, uintptr(l))
}

func (d mtl4LibraryFunctionDescriptor) setName(name id) {
	objc.SendVO(objc.ID(d), selSetName, uintptr(name))
}
