//go:build darwin && cgo

package metal

import (
	"errors"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// mtlDevice is a Metal device that creates resources and command objects. Its methods
// send their messages through package objc.
type mtlDevice id

func (d mtlDevice) release() {
	release(d)
}

func (d mtlDevice) argumentBuffersSupport() mtlArgumentBuffersTier {
	return mtlArgumentBuffersTier(objc.SendO(objc.ID(d), selArgumentBuffersSupport))
}

func (d mtlDevice) hasUnifiedMemory() bool {
	return objc.SendB(objc.ID(d), selHasUnifiedMemory)
}

func (d mtlDevice) supportsFamily(family mtlGPUFamily) bool {
	return objc.SendBO(objc.ID(d), selSupportsFamily, uintptr(family))
}

func (d mtlDevice) maxBufferLength() uint {
	return uint(objc.SendO(objc.ID(d), selMaxBufferLength))
}

func (d mtlDevice) maxArgumentBufferSamplerCount() uint {
	return uint(objc.SendO(objc.ID(d), selMaxArgumentBufferSamplerCount))
}

func (d mtlDevice) newMTL4CommandQueue() mtl4CommandQueue {
	return mtl4CommandQueue(objc.SendO(objc.ID(d), selNewMTL4CommandQueue))
}

func (d mtlDevice) newSharedEvent() mtlSharedEvent {
	return mtlSharedEvent(objc.SendO(objc.ID(d), selNewSharedEvent))
}

func (d mtlDevice) newFence() mtlFence {
	return mtlFence(objc.SendO(objc.ID(d), selNewFence))
}

func (d mtlDevice) newCommandBuffer() mtl4CommandBuffer {
	return mtl4CommandBuffer(objc.SendO(objc.ID(d), selNewCommandBuffer))
}

// newCompiler creates a compiler with a default descriptor and reports Go errors.
func (d mtlDevice) newCompiler() (mtl4Compiler, error) {
	return newWithDescriptor(d.newCompilerWithDescriptor, newMTL4CompilerDescriptor, nil)
}

func (d mtlDevice) newCompilerWithDescriptor(descriptor mtl4CompilerDescriptor) (mtl4Compiler, error) {
	var nativeError id
	object := mtl4Compiler(objc.SendOOU(objc.ID(d), selNewCompilerWithDescriptorError, uintptr(descriptor), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "cannot create Metal 4 compiler"))
	}

	return object, nil
}

// newResidencySet creates and labels the backend's residency set.
func (d mtlDevice) newResidencySet() (mtlResidencySet, error) {
	return newWithDescriptor(d.newResidencySetWithDescriptor, newMTLResidencySetDescriptor,
		func(descriptor mtlResidencySetDescriptor) {
			descriptor.setLabel("gamekit.residency")
		})
}

func (d mtlDevice) newResidencySetWithDescriptor(descriptor mtlResidencySetDescriptor) (mtlResidencySet, error) {
	var nativeError id
	object := mtlResidencySet(id(objc.SendOOU(objc.ID(d), selNewResidencySetWithDescriptorError, uintptr(descriptor), unsafe.Pointer((&nativeError)))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "cannot create residency set"))
	}

	return object, nil
}

// newCommandAllocator creates an allocator with a default descriptor and reports Go errors.
func (d mtlDevice) newCommandAllocator() (mtl4CommandAllocator, error) {
	return newWithDescriptor(d.newCommandAllocatorWithDescriptor, newMTL4CommandAllocatorDescriptor, nil)
}

func (d mtlDevice) newCommandAllocatorWithDescriptor(descriptor mtl4CommandAllocatorDescriptor) (mtl4CommandAllocator, error) {
	var nativeError id
	object := mtl4CommandAllocator(objc.SendOOU(objc.ID(d), selNewCommandAllocatorWithDescriptorError, uintptr(descriptor), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "cannot create command allocator"))
	}

	return object, nil
}

// newArgumentTable configures the buffer count and reports Go errors.
func (d mtlDevice) newArgumentTable(maxBufferBindCount uint) (mtl4ArgumentTable, error) {
	return newWithDescriptor(d.newArgumentTableWithDescriptor, newMTL4ArgumentTableDescriptor,
		func(descriptor mtl4ArgumentTableDescriptor) {
			descriptor.setMaxBufferBindCount(maxBufferBindCount)
		})
}

func (d mtlDevice) newArgumentTableWithDescriptor(descriptor mtl4ArgumentTableDescriptor) (mtl4ArgumentTable, error) {
	var nativeError id
	object := mtl4ArgumentTable(objc.SendOOU(objc.ID(d), selNewArgumentTableWithDescriptorError, uintptr(descriptor), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "cannot create argument table"))
	}

	return object, nil
}

func (d mtlDevice) newCounterHeap(descriptor mtl4CounterHeapDescriptor) (mtl4CounterHeap, error) {
	var nativeError id
	object := mtl4CounterHeap(objc.SendOOU(objc.ID(d), selNewCounterHeapWithDescriptorError, uintptr(descriptor), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "cannot create counter heap"))
	}

	return object, nil
}

func (d mtlDevice) newBuffer(length uint, options mtlResourceOptions) mtlBuffer {
	return mtlBuffer(objc.SendOOO(objc.ID(d), selNewBufferWithLengthOptions, uintptr(length), uintptr(options)))
}

func (d mtlDevice) newTexture(descriptor mtlTextureDescriptor) mtlTexture {
	return mtlTexture(objc.SendOO(objc.ID(d), selNewTextureWithDescriptor, uintptr(descriptor)))
}

func (d mtlDevice) newSamplerState(descriptor mtlSamplerDescriptor) mtlSamplerState {
	return mtlSamplerState(objc.SendOO(objc.ID(d), selNewSamplerStateWithDescriptor, uintptr(descriptor)))
}

func (d mtlDevice) newDepthStencilState(descriptor mtlDepthStencilDescriptor) mtlDepthStencilState {
	return mtlDepthStencilState(objc.SendOO(objc.ID(d), selNewDepthStencilStateWithDescriptor, uintptr(descriptor)))
}

func (d mtlDevice) newLibraryWithData(data id) (mtlLibrary, error) {
	var nativeError id
	object := mtlLibrary(objc.SendOOU(objc.ID(d), selNewLibraryWithDataError, uintptr(data), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "shader compilation failed"))
	}

	return object, nil
}

func (d mtlDevice) newLibraryWithSource(source, options id) (mtlLibrary, error) {
	var nativeError id
	object := mtlLibrary(objc.SendOOOU(objc.ID(d), selNewLibraryWithSourceOptionsError, uintptr(source), uintptr(options), unsafe.Pointer((&nativeError))))
	if object == 0 {
		return 0, errors.New(errorText(nativeError, "shader compilation failed"))
	}

	return object, nil
}

func (d mtlDevice) sampleTimestamps(cpu, gpu *uint64) {
	objc.SendVUU(objc.ID(d), selSampleTimestampsGPUTimestamp, unsafe.Pointer(cpu), unsafe.Pointer(gpu))
}
