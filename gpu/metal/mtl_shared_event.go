//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlSharedEvent id

func (e mtlSharedEvent) release() {
	release(e)
}

func (e mtlSharedEvent) waitUntilSignaledValue(value uint64, timeoutMS uint) bool {
	return objc.SendBOO(objc.ID(e), selWaitUntilSignaledValueTimeoutMS, uintptr(value), uintptr(timeoutMS))
}
