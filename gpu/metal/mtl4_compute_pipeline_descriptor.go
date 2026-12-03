//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4ComputePipelineDescriptor id

func (d mtl4ComputePipelineDescriptor) release() {
	release(d)
}

func (d mtl4ComputePipelineDescriptor) setLabel(label string) {
	setLabel(d, label)
}

func newMTL4ComputePipelineDescriptor() mtl4ComputePipelineDescriptor {
	return mtl4ComputePipelineDescriptor(newObject(classMTL4ComputePipelineDescriptor))
}

func (d mtl4ComputePipelineDescriptor) setComputeFunctionDescriptor(f mtl4SpecializedFunctionDescriptor) {
	objc.SendVO(objc.ID(d), selSetComputeFunctionDescriptor, uintptr(f))
}

func (d mtl4ComputePipelineDescriptor) setOptions(p id) {
	objc.SendVO(objc.ID(d), selSetOptions, uintptr(p))
}
