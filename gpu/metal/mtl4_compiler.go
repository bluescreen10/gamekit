//go:build darwin && cgo

package metal

import (
	"errors"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

type mtl4Compiler id

func (c mtl4Compiler) release() {
	release(c)
}

func (c mtl4Compiler) newComputePipelineState(descriptor mtl4ComputePipelineDescriptor, options id) (mtlComputePipelineState, error) {
	var nativeError id
	object := mtlComputePipelineState(objc.SendOOOU(objc.ID(c), selNewComputePipelineStateWithDescriptorCompilerTaskOptionsError, uintptr(descriptor), uintptr(options), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "compute pipeline creation failed"))
	}

	return object, nil
}

func (c mtl4Compiler) newRenderPipelineState(descriptor mtl4RenderPipelineDescriptor, options id) (mtlRenderPipelineState, error) {
	var nativeError id
	object := mtlRenderPipelineState(objc.SendOOOU(objc.ID(c), selNewRenderPipelineStateWithDescriptorCompilerTaskOptionsError, uintptr(descriptor), uintptr(options), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "render pipeline creation failed"))
	}

	return object, nil
}
