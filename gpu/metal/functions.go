//go:build darwin && cgo

package metal

import (
	"runtime"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// id is an Objective-C object. It is never Go memory, and the package retains and
// releases it as Objective-C without ARC would.
type id uintptr

// sel is a registered selector.
type sel = objc.Sel

// The C functions that the package calls, through package objc, by their
// symbols.
var (
	mtlCreateSystemDefaultDeviceFunction = objc.FunctionNamed("MTLCreateSystemDefaultDevice")
	machAbsoluteTimeFunction             = objc.FunctionNamed("mach_absolute_time")
	machTimebaseInfoFunction             = objc.FunctionNamed("mach_timebase_info")
	caCurrentMediaTimeFunction           = objc.FunctionNamed("CACurrentMediaTime")
	dispatchDataCreateFunction           = objc.FunctionNamed("dispatch_data_create")
)

func mtlCreateSystemDefaultDevice() mtlDevice {
	return mtlDevice(objc.CallO(mtlCreateSystemDefaultDeviceFunction))
}

// dispatchDataCreate copies n bytes at p into new dispatch data, which the caller
// releases.
func dispatchDataCreate(p unsafe.Pointer, n int) id {
	// A nil queue and the default destructor make dispatch_data_create copy
	// the bytes.
	return id(objc.CallOUOOO(dispatchDataCreateFunction, p, uintptr(n), 0, 0))
}

func machAbsoluteTime() uint64 {
	return uint64(objc.CallO(machAbsoluteTimeFunction))
}

func machTimebaseInfo() (numer, denom uint32) {
	var info struct {
		numer, denom uint32
	}
	objc.CallOU(machTimebaseInfoFunction, unsafe.Pointer(&info))
	return info.numer, info.denom
}

func caCurrentMediaTime() float64 {
	return objc.CallD(caCurrentMediaTimeFunction)
}

// autoreleasePool collects the autoreleased objects of a stretch of messages, which
// would otherwise leak: threads Go creates have no pool of their own. It holds the
// goroutine on its thread until drained, as a pool belongs to one thread.
type autoreleasePool struct {
	pop func()
}

func pushPool() autoreleasePool {
	runtime.LockOSThread()

	return autoreleasePool{pop: objc.AutoreleasePool()}
}

func (p autoreleasePool) drain() {
	p.pop()
	runtime.UnlockOSThread()
}

func mtlSize(v [3]uint) objc.MTLSize {
	return objc.MTLSize{Width: v[0], Height: v[1], Depth: v[2]}
}

func mtlOrigin(v [3]uint) objc.MTLOrigin {
	return objc.MTLOrigin{X: v[0], Y: v[1], Z: v[2]}
}

// boolArgument returns a BOOL argument of a message.
func boolArgument(value bool) uintptr {
	if value {
		return 1
	}
	return 0
}
