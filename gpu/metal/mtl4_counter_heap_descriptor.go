//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4CounterHeapDescriptor id

func newMTL4CounterHeapDescriptor() mtl4CounterHeapDescriptor {
	return mtl4CounterHeapDescriptor(newObject(classMTL4CounterHeapDescriptor))
}

func (d mtl4CounterHeapDescriptor) setType(v mtl4CounterHeapType) {
	objc.SendVO(objc.ID(d), selSetType, uintptr(v))
}

func (d mtl4CounterHeapDescriptor) setCount(v uint) {
	objc.SendVO(objc.ID(d), selSetCount, uintptr(v))
}
