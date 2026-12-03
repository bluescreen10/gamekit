//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

// mtl4ComputeCommandEncoder is a Metal compute encoder. Its methods send
// their messages through package objc.
type mtl4ComputeCommandEncoder id

func (e mtl4ComputeCommandEncoder) release() {
	release(e)
}

func (e mtl4ComputeCommandEncoder) endEncoding() {
	objc.SendV(objc.ID(e), selEndEncoding)
}

func (e mtl4ComputeCommandEncoder) updateFence(fence mtlFence, stages mtlStages) {
	objc.SendVOO(objc.ID(e), selUpdateFenceAfterEncoderStages, uintptr(fence), uintptr(stages))
}

func (e mtl4ComputeCommandEncoder) waitForFence(fence mtlFence, stages mtlStages) {
	objc.SendVOO(objc.ID(e), selWaitForFenceBeforeEncoderStages, uintptr(fence), uintptr(stages))
}

func (e mtl4ComputeCommandEncoder) setArgumentTable(table mtl4ArgumentTable) {
	objc.SendVO(objc.ID(e), selSetArgumentTable, uintptr(table))
}

func (e mtl4ComputeCommandEncoder) setComputePipelineState(pipeline mtlComputePipelineState) {
	objc.SendVO(objc.ID(e), selSetComputePipelineState, uintptr(pipeline))
}

func (e mtl4ComputeCommandEncoder) dispatchThreadgroups(groups, threads [3]uint) {
	objc.SendVMM(objc.ID(e), selDispatchThreadgroupsThreadsPerThreadgroup, mtlSize(groups), mtlSize(threads))
}

func (e mtl4ComputeCommandEncoder) dispatchThreadgroupsWithIndirectBuffer(address uint64, threads [3]uint) {
	objc.SendVOM(objc.ID(e), selDispatchThreadgroupsWithIndirectBufferThreadsPerThreadgroup, uintptr(address), mtlSize(threads))
}

func (e mtl4ComputeCommandEncoder) copyFromBufferSourceOffsetToBufferDestinationOffsetSize(src mtlBuffer, srcOffset uint, dst mtlBuffer, dstOffset, size uint) {
	objc.SendVOOOOO(objc.ID(e), selCopyFromBufferSourceOffsetToBufferDestinationOffsetSize, uintptr(src), uintptr(srcOffset), uintptr(dst), uintptr(dstOffset), uintptr(size))
}

func (e mtl4ComputeCommandEncoder) copyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(src mtlBuffer, srcOffset, bytesPerRow, bytesPerImage uint, size [3]uint,
	dst mtlTexture, slice, level uint, origin [3]uint) {
	objc.SendVOOOOMOOOG(objc.ID(e), selCopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin, uintptr(src), uintptr(srcOffset), uintptr(bytesPerRow), uintptr(bytesPerImage), mtlSize(size), uintptr(dst), uintptr(slice), uintptr(level), mtlOrigin(origin))
}

func (e mtl4ComputeCommandEncoder) copyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage(src mtlTexture, slice, level uint, origin, size [3]uint,
	dst mtlBuffer, dstOffset, bytesPerRow, bytesPerImage uint) {
	objc.SendVOOOGMOOOO(objc.ID(e), selCopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage, uintptr(src), uintptr(slice), uintptr(level), mtlOrigin(origin), mtlSize(size), uintptr(dst), uintptr(dstOffset), uintptr(bytesPerRow), uintptr(bytesPerImage))
}

func (e mtl4ComputeCommandEncoder) copyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin(src mtlTexture, srcSlice, srcLevel uint, srcOrigin, size [3]uint,
	dst mtlTexture, dstSlice, dstLevel uint, dstOrigin [3]uint) {
	objc.SendVOOOGMOOOG(objc.ID(e), selCopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin, uintptr(src), uintptr(srcSlice), uintptr(srcLevel), mtlOrigin(srcOrigin), mtlSize(size), uintptr(dst), uintptr(dstSlice), uintptr(dstLevel), mtlOrigin(dstOrigin))
}

func (e mtl4ComputeCommandEncoder) writeTimestampWithGranularity(granularity mtl4TimestampGranularity, heap mtl4CounterHeap, index uint) {
	objc.SendVOOO(objc.ID(e), selWriteTimestampWithGranularityIntoHeapAtIndex, uintptr(granularity), uintptr(heap), uintptr(index))
}
