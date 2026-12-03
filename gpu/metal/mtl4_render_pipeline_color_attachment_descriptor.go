//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4RenderPipelineColorAttachmentDescriptor id

func (d mtl4RenderPipelineColorAttachmentDescriptor) setPixelFormat(v mtlPixelFormat) {
	objc.SendVO(objc.ID(d), selSetPixelFormat, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setWriteMask(v mtlColorWriteMask) {
	objc.SendVO(objc.ID(d), selSetWriteMask, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setBlendingState(v mtl4BlendState) {
	objc.SendVO(objc.ID(d), selSetBlendingState, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setSourceRGBBlendFactor(v mtlBlendFactor) {
	objc.SendVO(objc.ID(d), selSetSourceRGBBlendFactor, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setDestinationRGBBlendFactor(v mtlBlendFactor) {
	objc.SendVO(objc.ID(d), selSetDestinationRGBBlendFactor, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setRgbBlendOperation(v mtlBlendOperation) {
	objc.SendVO(objc.ID(d), selSetRgbBlendOperation, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setSourceAlphaBlendFactor(v mtlBlendFactor) {
	objc.SendVO(objc.ID(d), selSetSourceAlphaBlendFactor, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setDestinationAlphaBlendFactor(v mtlBlendFactor) {
	objc.SendVO(objc.ID(d), selSetDestinationAlphaBlendFactor, uintptr(v))
}

func (d mtl4RenderPipelineColorAttachmentDescriptor) setAlphaBlendOperation(v mtlBlendOperation) {
	objc.SendVO(objc.ID(d), selSetAlphaBlendOperation, uintptr(v))
}
