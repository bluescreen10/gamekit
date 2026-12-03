//go:build darwin && cgo

package metal

type mtl4CompilerDescriptor id

func newMTL4CompilerDescriptor() mtl4CompilerDescriptor {
	return mtl4CompilerDescriptor(newObject(classMTL4CompilerDescriptor))
}
