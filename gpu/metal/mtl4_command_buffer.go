//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

// mtl4CommandBuffer is a Metal command buffer. Its methods send
// their messages through package objc.
type mtl4CommandBuffer id

func (b mtl4CommandBuffer) release() {
	release(b)
}

func (b mtl4CommandBuffer) beginCommandBufferWithAllocator(allocator mtl4CommandAllocator) {
	objc.SendVO(objc.ID(b), selBeginCommandBufferWithAllocator, uintptr(allocator))
}

func (b mtl4CommandBuffer) endCommandBuffer() {
	objc.SendV(objc.ID(b), selEndCommandBuffer)
}

func (b mtl4CommandBuffer) computeCommandEncoder() mtl4ComputeCommandEncoder {
	return mtl4ComputeCommandEncoder(objc.SendO(objc.ID(b), selComputeCommandEncoder))
}

func (b mtl4CommandBuffer) renderCommandEncoder(descriptor mtl4RenderPassDescriptor) mtl4RenderCommandEncoder {
	return mtl4RenderCommandEncoder(objc.SendOO(objc.ID(b), selRenderCommandEncoderWithDescriptor, uintptr(descriptor)))
}
