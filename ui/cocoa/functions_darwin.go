//go:build darwin && cgo

package cocoa

import (
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// The package calls the C functions of the frameworks through package objc, by
// their symbols. On arm64, the upper half of the result register is undefined
// for a 32-bit result. So the wrapper of such a function keeps the lower 32
// bits.

// lower32 returns the lower 32 bits of the result of a C function.
func lower32(value uintptr) uint32 {
	return uint32(value & 0xffffffff)
}

// ---- AppKit ----

var accessibilityPostNotificationWithUserInfoFunction = objc.FunctionNamed("NSAccessibilityPostNotificationWithUserInfo")

// accessibilityPostNotificationWithUserInfo posts an accessibility
// notification of an element, with information or none for nil.
func accessibilityPostNotificationWithUserInfo(element id, name nsString, info nsDictionary) {
	objc.CallVOOO(accessibilityPostNotificationWithUserInfoFunction, uintptr(element), uintptr(name.id),
		uintptr(info.id))
}

// ---- CoreGraphics and CoreFoundation ----

var (
	cgImageGetWidthFunction                        = objc.FunctionNamed("CGImageGetWidth")
	cgImageGetHeightFunction                       = objc.FunctionNamed("CGImageGetHeight")
	cgColorSpaceCreateWithNameFunction             = objc.FunctionNamed("CGColorSpaceCreateWithName")
	cgColorSpaceReleaseFunction                    = objc.FunctionNamed("CGColorSpaceRelease")
	cgColorSpaceCopyNameFunction                   = objc.FunctionNamed("CGColorSpaceCopyName")
	cgBitmapContextCreateFunction                  = objc.FunctionNamed("CGBitmapContextCreate")
	cgBitmapContextGetDataFunction                 = objc.FunctionNamed("CGBitmapContextGetData")
	cgContextDrawImageFunction                     = objc.FunctionNamed("CGContextDrawImage")
	cgContextTranslateCTMFunction                  = objc.FunctionNamed("CGContextTranslateCTM")
	cgContextReleaseFunction                       = objc.FunctionNamed("CGContextRelease")
	cgMainDisplayIDFunction                        = objc.FunctionNamed("CGMainDisplayID")
	cgDisplayIsAsleepFunction                      = objc.FunctionNamed("CGDisplayIsAsleep")
	cgDisplayScreenSizeFunction                    = objc.FunctionNamed("CGDisplayScreenSize")
	cgDisplayPixelsWideFunction                    = objc.FunctionNamed("CGDisplayPixelsWide")
	cgDisplayCopyDisplayModeFunction               = objc.FunctionNamed("CGDisplayCopyDisplayMode")
	cgDisplayModeGetRefreshRateFunction            = objc.FunctionNamed("CGDisplayModeGetRefreshRate")
	cgDisplayModeReleaseFunction                   = objc.FunctionNamed("CGDisplayModeRelease")
	cgSessionCopyCurrentDictionaryFunction         = objc.FunctionNamed("CGSessionCopyCurrentDictionary")
	cgEventCreateFunction                          = objc.FunctionNamed("CGEventCreate")
	cgEventGetLocationFunction                     = objc.FunctionNamed("CGEventGetLocation")
	cgWarpMouseCursorPositionFunction              = objc.FunctionNamed("CGWarpMouseCursorPosition")
	cgAssociateMouseAndMouseCursorPositionFunction = objc.FunctionNamed("CGAssociateMouseAndMouseCursorPosition")
	cfReleaseFunction                              = objc.FunctionNamed("CFRelease")
)

func cgImageGetWidth(image id) int {
	return int(objc.CallOO(cgImageGetWidthFunction, uintptr(image)))
}

func cgImageGetHeight(image id) int {
	return int(objc.CallOO(cgImageGetHeightFunction, uintptr(image)))
}

func cgColorSpaceCreateWithName(name id) id {
	return id(objc.CallOO(cgColorSpaceCreateWithNameFunction, uintptr(name)))
}

func cgColorSpaceRelease(space id) {
	objc.CallVO(cgColorSpaceReleaseFunction, uintptr(space))
}

// cgColorSpaceCopyName returns the name of a color space, which the caller
// releases, or 0.
func cgColorSpaceCopyName(space id) nsString {
	return nsString{nsObject{id(objc.CallOO(cgColorSpaceCopyNameFunction, uintptr(space)))}}
}

func cgBitmapContextCreate(width, height, bitsPerComponent, bytesPerRow int, space id, info uint32) id {
	return id(objc.CallOUOOOOOO(cgBitmapContextCreateFunction, nil, uintptr(width), uintptr(height),
		uintptr(bitsPerComponent), uintptr(bytesPerRow), uintptr(space), uintptr(info)))
}

// cgBitmapContextGetData returns the pixels of a bitmap context, which the
// context owns.
func cgBitmapContextGetData(context id) unsafe.Pointer {
	return objc.CallUO(cgBitmapContextGetDataFunction, uintptr(context))
}

func cgContextDrawImage(context id, rect nsRect, image id) {
	objc.CallVORO(cgContextDrawImageFunction, uintptr(context), rect, uintptr(image))
}

func cgContextTranslateCTM(context id, x, y float64) {
	objc.CallVODD(cgContextTranslateCTMFunction, uintptr(context), x, y)
}

func cgContextRelease(context id) {
	objc.CallVO(cgContextReleaseFunction, uintptr(context))
}

func cgMainDisplayID() uint32 {
	return lower32(objc.CallO(cgMainDisplayIDFunction))
}

func cgDisplayIsAsleep(display uint32) bool {
	return lower32(objc.CallOO(cgDisplayIsAsleepFunction, uintptr(display))) != 0
}

// cgDisplayScreenSize returns the size of a display in millimeters.
func cgDisplayScreenSize(display uint32) nsSize {
	return objc.CallSO(cgDisplayScreenSizeFunction, uintptr(display))
}

func cgDisplayPixelsWide(display uint32) int {
	return int(objc.CallOO(cgDisplayPixelsWideFunction, uintptr(display)))
}

// cgDisplayCopyDisplayMode returns the mode of a display, which the caller
// releases with cgDisplayModeRelease, or 0.
func cgDisplayCopyDisplayMode(display uint32) id {
	return id(objc.CallOO(cgDisplayCopyDisplayModeFunction, uintptr(display)))
}

func cgDisplayModeGetRefreshRate(mode id) float64 {
	return objc.CallDO(cgDisplayModeGetRefreshRateFunction, uintptr(mode))
}

func cgDisplayModeRelease(mode id) {
	objc.CallVO(cgDisplayModeReleaseFunction, uintptr(mode))
}

// cgSessionCopyCurrentDictionary returns the dictionary of the login
// session, which the caller releases, or nil.
func cgSessionCopyCurrentDictionary() nsDictionary {
	return nsDictionary{nsObject{id(objc.CallO(cgSessionCopyCurrentDictionaryFunction))}}
}

// cgEventCreate returns an empty event, which the caller releases with
// cfRelease, or 0.
func cgEventCreate() id {
	return id(objc.CallOO(cgEventCreateFunction, 0))
}

// cgEventGetLocation returns the position of an event in the global display
// coordinates, from the top left corner of the main display.
func cgEventGetLocation(event id) nsPoint {
	return objc.CallPO(cgEventGetLocationFunction, uintptr(event))
}

func cgWarpMouseCursorPosition(point nsPoint) {
	objc.CallOP(cgWarpMouseCursorPositionFunction, point)
}

// cgAssociateMouseAndMouseCursorPosition connects the cursor to the mouse,
// or detaches it so that it stays still while the mouse reports motion.
func cgAssociateMouseAndMouseCursorPosition(connected bool) {
	objc.CallOO(cgAssociateMouseAndMouseCursorPositionFunction, boolArgument(connected))
}

func cfRelease(object id) {
	objc.CallVO(cfReleaseFunction, uintptr(object))
}

// ---- Dispatch ----

var (
	dispatchAsyncFunction = objc.FunctionNamed("dispatch_async")
	dispatchAfterFunction = objc.FunctionNamed("dispatch_after")
	dispatchTimeFunction  = objc.FunctionNamed("dispatch_time")
	// mainQueue is the main dispatch queue, which the macro
	// dispatch_get_main_queue gives in C.
	mainQueue = objc.Symbol("_dispatch_main_q")
)

// dispatchMain runs a function on the main thread, after the current event.
// Any thread may call it.
func dispatchMain(function func()) {
	block := objc.NewBlock(true, func(_, _, _ uintptr) {
		function()
	})
	objc.CallVOO(dispatchAsyncFunction, mainQueue, uintptr(block))
	objc.ReleaseBlock(block)
}

// dispatchAfter runs a function on the main thread after a delay.
func dispatchAfter(delay time.Duration, function func()) {
	block := objc.NewBlock(true, func(_, _, _ uintptr) {
		function()
	})
	const dispatchTimeNow = 0
	when := objc.CallOOO(dispatchTimeFunction, dispatchTimeNow, uintptr(delay))
	objc.CallVOOO(dispatchAfterFunction, when, mainQueue, uintptr(block))
	objc.ReleaseBlock(block)
}
