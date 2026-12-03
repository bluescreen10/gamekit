//go:build darwin && cgo

package metal

import (
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

type mtlBuffer id

func (b mtlBuffer) release() {
	release(b)
}

func (b mtlBuffer) setLabel(label string) {
	setLabel(b, label)
}

func (b mtlBuffer) contents() unsafe.Pointer {
	return objc.SendU(objc.ID(b), selContents)
}

func (b mtlBuffer) gpuAddress() uint64 {
	return uint64(objc.SendO(objc.ID(b), selGPUAddress))
}
