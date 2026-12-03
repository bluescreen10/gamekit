//go:build darwin && cgo

package metal

type mtl4CommandAllocatorDescriptor id

func newMTL4CommandAllocatorDescriptor() mtl4CommandAllocatorDescriptor {
	return mtl4CommandAllocatorDescriptor(newObject(classMTL4CommandAllocatorDescriptor))
}
