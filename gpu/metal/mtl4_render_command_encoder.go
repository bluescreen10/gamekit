//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

// mtl4RenderCommandEncoder is a Metal render encoder. Its methods send their
// messages through package objc.
type mtl4RenderCommandEncoder id

func (e mtl4RenderCommandEncoder) release() {
	release(e)
}

func (e mtl4RenderCommandEncoder) endEncoding() {
	objc.SendV(objc.ID(e), selEndEncoding)
}

func (e mtl4RenderCommandEncoder) updateFence(fence mtlFence, stages mtlStages) {
	objc.SendVOO(objc.ID(e), selUpdateFenceAfterEncoderStages, uintptr(fence), uintptr(stages))
}

func (e mtl4RenderCommandEncoder) waitForFence(fence mtlFence, stages mtlStages) {
	objc.SendVOO(objc.ID(e), selWaitForFenceBeforeEncoderStages, uintptr(fence), uintptr(stages))
}

func (e mtl4RenderCommandEncoder) setArgumentTable(table mtl4ArgumentTable, stages mtlRenderStages) {
	objc.SendVOO(objc.ID(e), selSetArgumentTableAtStages, uintptr(table), uintptr(stages))
}

func (e mtl4RenderCommandEncoder) setViewport(x, y, width, height, znear, zfar float64) {
	objc.SendVW(objc.ID(e), selSetViewport, objc.MTLViewport{OriginX: x, OriginY: y, Width: width, Height: height, ZNear: znear, ZFar: zfar})
}

func (e mtl4RenderCommandEncoder) setScissorRect(x, y, width, height uint) {
	objc.SendVX(objc.ID(e), selSetScissorRect, objc.MTLScissorRect{X: x, Y: y, Width: width, Height: height})
}

func (e mtl4RenderCommandEncoder) setColorStoreAction(action mtlStoreAction, index uint) {
	objc.SendVOO(objc.ID(e), selSetColorStoreActionAtIndex, uintptr(action), uintptr(index))
}

func (e mtl4RenderCommandEncoder) setDepthStoreAction(action mtlStoreAction) {
	objc.SendVO(objc.ID(e), selSetDepthStoreAction, uintptr(action))
}

func (e mtl4RenderCommandEncoder) setRenderPipelineState(pipeline mtlRenderPipelineState) {
	objc.SendVO(objc.ID(e), selSetRenderPipelineState, uintptr(pipeline))
}

func (e mtl4RenderCommandEncoder) setDepthStencilState(state mtlDepthStencilState) {
	objc.SendVO(objc.ID(e), selSetDepthStencilState, uintptr(state))
}

func (e mtl4RenderCommandEncoder) setCullMode(mode mtlCullMode) {
	objc.SendVO(objc.ID(e), selSetCullMode, uintptr(mode))
}

func (e mtl4RenderCommandEncoder) setFrontFacingWinding(winding mtlWinding) {
	objc.SendVO(objc.ID(e), selSetFrontFacingWinding, uintptr(winding))
}

func (e mtl4RenderCommandEncoder) setDepthBias(bias, slope, clamp float32) {
	objc.SendVFFF(objc.ID(e), selSetDepthBiasSlopeScaleClamp, bias, slope, clamp)
}

func (e mtl4RenderCommandEncoder) drawPrimitives(primitive mtlPrimitiveType, vertexStart, vertexCount, instanceCount, baseInstance uint) {
	objc.SendVOOOOO(objc.ID(e), selDrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance, uintptr(primitive), uintptr(vertexStart), uintptr(vertexCount), uintptr(instanceCount), uintptr(baseInstance))
}

func (e mtl4RenderCommandEncoder) drawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance(primitive mtlPrimitiveType, indexCount uint, indexType mtlIndexType, indexBuffer uint64, indexBufferLength, instanceCount uint, baseVertex int, baseInstance uint) {
	objc.SendVOOOOOOOO(objc.ID(e), selDrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance, uintptr(primitive), uintptr(indexCount), uintptr(indexType), uintptr(indexBuffer), uintptr(indexBufferLength), uintptr(instanceCount), uintptr(baseVertex), uintptr(baseInstance))
}

func (e mtl4RenderCommandEncoder) drawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer(primitive mtlPrimitiveType, indexType mtlIndexType, indexBuffer uint64, indexBufferLength uint, indirectBuffer uint64) {
	objc.SendVOOOOO(objc.ID(e), selDrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer, uintptr(primitive), uintptr(indexType), uintptr(indexBuffer), uintptr(indexBufferLength), uintptr(indirectBuffer))
}

func (e mtl4RenderCommandEncoder) writeTimestampWithGranularity(granularity mtl4TimestampGranularity, stage mtlRenderStages, heap mtl4CounterHeap, index uint) {
	objc.SendVOOOO(objc.ID(e), selWriteTimestampWithGranularityAfterStageIntoHeapAtIndex, uintptr(granularity), uintptr(stage), uintptr(heap), uintptr(index))
}
