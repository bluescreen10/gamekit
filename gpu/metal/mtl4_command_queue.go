//go:build darwin && cgo

package metal

import (
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// mtl4CommandQueue is a Metal command queue. Its methods send
// their messages through package objc.
type mtl4CommandQueue id

func (q mtl4CommandQueue) release() {
	release(q)
}

func (q mtl4CommandQueue) addResidencySet(set mtlResidencySet) {
	objc.SendVO(objc.ID(q), selAddResidencySet, uintptr(set))
}

func (q mtl4CommandQueue) commit(buffers *mtl4CommandBuffer, count uint, options id) {
	objc.SendVUOO(objc.ID(q), selCommitCountOptions, unsafe.Pointer(buffers), uintptr(count), uintptr(options))
}

func (q mtl4CommandQueue) signalDrawable(drawable mtlDrawable) {
	objc.SendVO(objc.ID(q), selSignalDrawable, uintptr(drawable))
}

func (q mtl4CommandQueue) signalEvent(event mtlSharedEvent, value uint64) {
	objc.SendVOO(objc.ID(q), selSignalEventValue, uintptr(event), uintptr(value))
}
