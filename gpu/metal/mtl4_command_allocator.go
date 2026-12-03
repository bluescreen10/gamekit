//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4CommandAllocator id

func (a mtl4CommandAllocator) release() {
	release(a)
}

func (a mtl4CommandAllocator) reset() {
	objc.SendV(objc.ID(a), selReset)
}
