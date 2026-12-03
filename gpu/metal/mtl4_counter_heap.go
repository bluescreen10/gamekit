//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4CounterHeap id

func (h mtl4CounterHeap) invalidateCounterRange(location, length uint) {
	objc.SendVN(objc.ID(h), selInvalidateCounterRange, objc.Range{Location: location, Length: length})
}

func (h mtl4CounterHeap) resolveCounterRange(location, length uint) id {
	return id(objc.SendON(objc.ID(h), selResolveCounterRange, objc.Range{Location: location, Length: length}))
}
