//go:build linux && cgo

package gtk

import (
	"unsafe"

	cstrings "github.com/bluescreen10/gamekit/strings"
)

// stringPointer uses Go storage. The native call must copy the string before
// returning; native APIs that retain pointers need separately owned storage.
func stringPointer(value string) *cChar {
	return (*cChar)(unsafe.Pointer(cstrings.CString(value)))
}

func goString(value *cChar) string {
	return cstrings.GoString((*byte)(unsafe.Pointer(value)))
}

func takeString(value *cChar) string {
	defer gFree(unsafe.Pointer(value))
	return goString(value)
}

// Native string vectors are used by APIs that accept a char**. Allocating both
// the vector and strings here avoids passing Go pointers in native storage.
func nativeStringVector(values []string) (**cChar, func()) {
	data := gMalloc(gSize((len(values) + 1) * int(unsafe.Sizeof(uintptr(0)))))
	vector := unsafe.Slice((**cChar)(data), len(values)+1)
	for i, value := range values {
		vector[i] = gStrdup(stringPointer(value))
	}
	vector[len(values)] = nil
	return (**cChar)(data), func() {
		for _, value := range vector[:len(values)] {
			gFree(unsafe.Pointer(value))
		}
		gFree(data)
	}
}

func goBytes(pointer unsafe.Pointer, size cInt) []byte {
	if pointer == nil || size <= 0 {
		return nil
	}
	return append([]byte(nil), unsafe.Slice((*byte)(pointer), int(size))...)
}

// cString returns a C copy of value that the caller must free.
func cString(value string) *cChar {
	return gStrdup(stringPointer(value))
}

// goStringFree converts a malloc'd C string and frees it.
func goStringFree(value *cChar) string {
	if value == nil {
		return ""
	}
	defer gFree(unsafe.Pointer(value))
	return goString(value)
}

// joinNul joins values into a NUL-separated buffer, as the GTK layer
// expects for string lists.
func joinNul(values []string) []byte {
	var buffer []byte
	for _, value := range values {
		buffer = append(buffer, value...)
		buffer = append(buffer, 0)
	}
	return buffer
}

// splitNul splits a NUL-separated buffer of size bytes.
func splitNul(buffer unsafe.Pointer, size cSize) []string {
	if buffer == nil || size == 0 {
		return nil
	}
	data := goBytes(buffer, cInt(size))
	var values []string
	start := 0
	for i, b := range data {
		if b == 0 {
			values = append(values, string(data[start:i]))
			start = i + 1
		}
	}
	if start < len(data) {
		values = append(values, string(data[start:]))
	}
	return values
}

// bytesPointer returns a C pointer to the first byte of buffer, or nil.
func bytesPointer(buffer []byte) *cChar {
	if len(buffer) == 0 {
		return nil
	}
	return (*cChar)(unsafe.Pointer(&buffer[0]))
}
