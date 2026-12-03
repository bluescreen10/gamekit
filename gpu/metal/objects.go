//go:build darwin && cgo

package metal

import (
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/strings"
)

// Metal wrapper types keep the SDK's MTL or MTL4 name with a lowercase mtl prefix.
// Direct methods use the selector's first component. Overloaded methods join all
// selector components in order, without colons. Helpers such as clone and enrol
// perform additional work.

// Helpers over the messages of NSObject and NSString.

// newObject returns [[class alloc] init], owned by the caller.
func newObject(class objc.ID) id {
	return id(objc.SendO(class, selNew))
}

func release[T ~uintptr](x T) {
	if x != 0 {
		objc.SendV(objc.ID(x), selRelease)
	}
}

func retain(x id) id {
	if x != 0 {
		objc.SendO(objc.ID(x), selRetain)
	}

	return x
}

// nsString returns s as a new NSString, which the caller releases.
func nsString(s string) id {
	str := id(objc.SendO(classNSString, selAlloc))
	if len(s) == 0 {
		return id(objc.SendO(objc.ID(str), selInit))
	}

	b := []byte(s)

	return id(objc.SendOUOO(objc.ID(str), selInitWithBytesLengthEncoding, unsafe.Pointer(&b[0]), uintptr(uint(len(b))), uintptr(nsUTF8StringEncoding)))
}

// stringOf returns an NSString's contents.
func stringOf(s id) string {
	if s == 0 {
		return ""
	}

	return strings.GoString((*byte)(objc.SendU(objc.ID(s), selUTF8String)))
}

// errorText returns an NSError's description, or fallback when there is no error.
func errorText(err id, fallback string) string {
	if err == 0 {
		return fallback
	}

	return stringOf(id(objc.SendO(objc.ID(err), selLocalizedDescription)))
}

// setLabel names a Metal object for tools like the Metal debugger.
func setLabel[T ~uintptr](x T, label string) {
	if label == "" {
		return
	}

	s := nsString(label)
	objc.SendVO(objc.ID(x), selSetLabel, uintptr(s))
	release(s)
}

// unsafeBytes is n bytes of native memory at p+off.
func unsafeBytes(p unsafe.Pointer, off uint64, n int) []byte {
	return unsafe.Slice((*byte)(unsafe.Add(p, off)), n)
}
