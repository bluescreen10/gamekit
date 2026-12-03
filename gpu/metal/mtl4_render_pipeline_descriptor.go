//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4RenderPipelineDescriptor id

func (d mtl4RenderPipelineDescriptor) release() {
	release(d)
}

func (d mtl4RenderPipelineDescriptor) setLabel(label string) {
	setLabel(d, label)
}

func newMTL4RenderPipelineDescriptor() mtl4RenderPipelineDescriptor {
	return mtl4RenderPipelineDescriptor(newObject(classMTL4RenderPipelineDescriptor))
}

func (d mtl4RenderPipelineDescriptor) setVertexFunctionDescriptor(f mtl4SpecializedFunctionDescriptor) {
	objc.SendVO(objc.ID(d), selSetVertexFunctionDescriptor, uintptr(f))
}

func (d mtl4RenderPipelineDescriptor) setFragmentFunctionDescriptor(f mtl4SpecializedFunctionDescriptor) {
	objc.SendVO(objc.ID(d), selSetFragmentFunctionDescriptor, uintptr(f))
}

func (d mtl4RenderPipelineDescriptor) setRasterSampleCount(v uint) {
	objc.SendVO(objc.ID(d), selSetRasterSampleCount, uintptr(v))
}

func (d mtl4RenderPipelineDescriptor) setOptions(p id) {
	objc.SendVO(objc.ID(d), selSetOptions, uintptr(p))
}

func (d mtl4RenderPipelineDescriptor) colorAttachments() id {
	return id(objc.SendO(objc.ID(d), selColorAttachments))
}
