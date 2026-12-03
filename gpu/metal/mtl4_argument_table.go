//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4ArgumentTable id

func (t mtl4ArgumentTable) release() {
	release(t)
}

func (t mtl4ArgumentTable) setAddress(address uint64, index uint) {
	objc.SendVOO(objc.ID(t), selSetAddressAtIndex, uintptr(address), uintptr(index))
}
