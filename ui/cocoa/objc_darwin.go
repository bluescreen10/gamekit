//go:build darwin && cgo

//go:generate go run ./internal/shimgen .

package cocoa

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework UserNotifications -framework UniformTypeIdentifiers
#cgo LDFLAGS: -framework AVKit -framework AVFoundation -framework CoreMedia -framework CoreImage -framework WebKit
#cgo LDFLAGS: -framework GameController
#include "objc.h"
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
	"slices"
	"sync"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/strings"
)

// This file and objc_shims_darwin.go are the contact of the package with the
// Objective-C runtime. The other files send messages with the typed functions
// declared here and in objc_shims_darwin.go, and define their own classes
// with defineClass. When cgo bindings replace cgo, these declarations are
// what changes.

// id is an Objective-C object. It is never Go memory. The package retains and
// releases objects as Objective-C without ARC does.
type id uintptr

// sel is a registered selector.
type sel uintptr

// nsPoint, nsSize, nsRect, nsRange and nsEdgeInsets are the Foundation
// structures of the same names.
type (
	nsPoint struct {
		x, y float64
	}
	nsSize struct {
		width, height float64
	}
	nsRect struct {
		origin nsPoint
		size   nsSize
	}
	nsRange struct {
		location, length uint
	}
	nsEdgeInsets struct {
		top, left, bottom, right float64
	}
)

func (p nsPoint) c() C.CGPoint {
	return C.CGPoint{x: C.CGFloat(p.x), y: C.CGFloat(p.y)}
}

func nsPointOf(p C.CGPoint) nsPoint {
	return nsPoint{x: float64(p.x), y: float64(p.y)}
}

func (s nsSize) c() C.CGSize {
	return C.CGSize{width: C.CGFloat(s.width), height: C.CGFloat(s.height)}
}

func nsSizeOf(s C.CGSize) nsSize {
	return nsSize{width: float64(s.width), height: float64(s.height)}
}

func (r nsRect) c() C.CGRect {
	return C.CGRect{origin: r.origin.c(), size: r.size.c()}
}

func nsRectOf(r C.CGRect) nsRect {
	return nsRect{origin: nsPointOf(r.origin), size: nsSizeOf(r.size)}
}

func (r nsRange) c() C.NSRange {
	return C.NSRange{location: C.NSUInteger(r.location), length: C.NSUInteger(r.length)}
}

func nsRangeOf(r C.NSRange) nsRange {
	return nsRange{location: uint(r.location), length: uint(r.length)}
}

// cmTime is the CMTime of CoreMedia: a value in units of 1/timescale seconds.
type cmTime struct {
	value     int64
	timescale int32
	flags     uint32
	epoch     int64
}

func (t cmTime) c() C.CMTime {
	return C.CMTime{value: C.CMTimeValue(t.value), timescale: C.CMTimeScale(t.timescale),
		flags: C.CMTimeFlags(t.flags), epoch: C.CMTimeEpoch(t.epoch)}
}

func cmTimeOf(t C.CMTime) cmTime {
	return cmTime{value: int64(t.value), timescale: int32(t.timescale), flags: uint32(t.flags), epoch: int64(t.epoch)}
}

func (e nsEdgeInsets) c() C.NSEdgeInsets {
	return C.NSEdgeInsets{top: C.CGFloat(e.top), left: C.CGFloat(e.left), bottom: C.CGFloat(e.bottom),
		right: C.CGFloat(e.right)}
}

// makeRect returns the rectangle at x, y with a width and a height.
func makeRect(x, y, width, height float64) nsRect {
	return nsRect{origin: nsPoint{x: x, y: y}, size: nsSize{width: width, height: height}}
}

// ---- Classes, selectors and symbols ----

var (
	namesMu   sync.Mutex
	classes   = map[string]id{}
	selectors = map[string]sel{}
)

// classNamed returns the class with a name, or 0 when no loaded framework has
// it.
func classNamed(name string) id {
	namesMu.Lock()
	defer namesMu.Unlock()
	if class, ok := classes[name]; ok {
		return class
	}
	class := id(C.gk_get_class((*C.char)(unsafe.Pointer(strings.CString(name)))))
	if class != 0 {
		classes[name] = class
	}
	return class
}

// selector returns the registered selector with a name.
func selector(name string) sel {
	namesMu.Lock()
	defer namesMu.Unlock()
	if selector, ok := selectors[name]; ok {
		return selector
	}
	selector := sel(C.gk_register_selector((*C.char)(unsafe.Pointer(strings.CString(name)))))
	selectors[name] = selector
	return selector
}

// classOf returns the class of an object.
func classOf(object id) id {
	return id(C.gk_object_class(C.gk_obj(object)))
}

// setClassOf changes the class of an object to a class with the same
// instance variables, such as a subclass that adds only methods.
func setClassOf(object, class id) {
	C.gk_set_object_class(C.gk_obj(object), C.gk_obj(class))
}

// sendOCatching sends a message that returns an object, and returns 0 when
// the method raises an Objective-C exception.
func sendOCatching(object id, selector sel) uintptr {
	return uintptr(C.gk_send_o_catching(C.gk_obj(object), C.gk_sel(selector)))
}

// superclassOf returns the superclass of a class, or 0 for a root class.
func superclassOf(class id) id {
	return id(C.gk_superclass(C.gk_obj(class)))
}

// symbolObject returns the object that a constant of a framework names, such
// as NSPasteboardTypeString, or 0.
func symbolObject(name string) id {
	return id(C.gk_symbol_object((*C.char)(unsafe.Pointer(strings.CString(name)))))
}

// goStringOf copies a NUL-terminated UTF-8 string of Objective-C.
func goStringOf(text unsafe.Pointer) string {
	if text == nil {
		return ""
	}
	return C.GoString((*C.char)(text))
}

// goBytesOf copies length bytes of Objective-C memory.
func goBytesOf(bytes unsafe.Pointer, length int) []byte {
	if bytes == nil || length == 0 {
		return nil
	}
	return C.GoBytes(bytes, C.int(length))
}

// symbolFloat returns the value of a CGFloat constant of a framework, such as
// NSFontWeightBold, or 0.
func symbolFloat(name string) float64 {
	return float64(C.gk_symbol_double((*C.char)(unsafe.Pointer(strings.CString(name)))))
}

// ---- Autorelease pools ----

// autoreleasePool starts a pool and returns the function that drains it:
//
//	defer autoreleasePool()()
func autoreleasePool() func() {
	pool := C.gk_autorelease_pool_push()
	return func() {
		C.gk_autorelease_pool_pop(pool)
	}
}

// ---- Classes that Go defines ----

// method is a method of a class that Go defines. shape gives its result and
// its arguments, as in the names of the send functions: "v:o" takes an object
// and returns nothing. function is the Go function of the shape, which takes
// the receiver first: func(self id, a uintptr) for "v:o".
type method struct {
	selector string
	shape    string
	function any
}

var (
	implementationsMu sync.RWMutex
	implementations   = map[id]map[sel]any{}
)

// defineClass registers a class with a superclass, the protocols that it
// adopts, and its methods. A method overrides a method of the superclass with
// the same selector. A selector that starts with + is a class method. The
// objects of the class drop their Go state, which bindObject gives them, when
// they go away; a class with its own dealloc unbinds its objects there.
//
// The methods of all the classes that Go defines share their implementations,
// which find the Go function by the class of the receiver. So a method must
// not send a message to super for a selector that a superclass that Go
// defined implements: that message would come back to the method.
func defineClass(name, superclass string, protocols []string, methods ...method) id {
	parent := classNamed(superclass)
	if parent == 0 {
		panic("ui/cocoa: no class " + superclass)
	}
	class := id(C.gk_allocate_class(C.gk_obj(parent), (*C.char)(unsafe.Pointer(strings.CString(name)))))
	if class == 0 {
		panic("ui/cocoa: class " + name + " exists")
	}
	for _, protocol := range protocols {
		C.gk_add_protocol(C.gk_obj(class), (*C.char)(unsafe.Pointer(strings.CString(protocol))))
	}
	// Every object drops its Go state when it goes away. A class with a
	// superclass that Go defined has that dealloc already.
	hasDealloc := slices.ContainsFunc(methods, func(m method) bool {
		return m.selector == "dealloc"
	})
	if !hasGoAncestor(parent) && !hasDealloc {
		methods = append(methods, method{"dealloc", "v:", func(self id) {
			unbindObject(self)
			superSendV(self, parent, selector("dealloc"))
		}})
	}
	// A selector that starts with + is a class method, which the metaclass
	// has.
	metaclass := classOf(class)
	functions := map[id]map[sel]any{class: {}, metaclass: {}}
	for _, m := range methods {
		implementation, ok := implementationShapes[m.shape]
		if !ok {
			panic(fmt.Sprintf("ui/cocoa: no implementation shape %q for %s", m.shape, m.selector))
		}
		owner, name := class, m.selector
		if name[0] == '+' {
			owner, name = metaclass, name[1:]
		}
		selector := selector(name)
		functions[owner][selector] = m.function
		types := typeEncoding(m.shape)
		C.gk_add_method(C.gk_obj(owner), C.gk_sel(selector), C.uintptr_t(implementation()),
			(*C.char)(unsafe.Pointer(strings.CString(types))))
	}
	C.gk_register_class(C.gk_obj(class))
	implementationsMu.Lock()
	implementations[class] = functions[class]
	implementations[metaclass] = functions[metaclass]
	implementationsMu.Unlock()
	namesMu.Lock()
	classes[name] = class
	namesMu.Unlock()
	return class
}

// hasGoAncestor reports whether Go defined a class or one of its
// superclasses.
func hasGoAncestor(class id) bool {
	implementationsMu.RLock()
	defer implementationsMu.RUnlock()
	for ; class != 0; class = superclassOf(class) {
		if _, ok := implementations[class]; ok {
			return true
		}
	}
	return false
}

// typeEncoding returns the Objective-C type encoding of a shape.
func typeEncoding(shape string) string {
	encoding := encodings[shape[0]] + "@:"
	for i := 2; i < len(shape); i++ {
		encoding += encodings[shape[i]]
	}
	return encoding
}

// implementation returns the Go function of a method for its receiver: the
// function of the nearest class that Go defined with the selector.
func implementation(self id, selector sel) any {
	implementationsMu.RLock()
	defer implementationsMu.RUnlock()
	for class := classOf(self); class != 0; class = superclassOf(class) {
		if function, ok := implementations[class][selector]; ok {
			return function
		}
	}
	panic("ui/cocoa: no Go implementation of a method")
}

// ---- AppKit functions ----

// accessibilityPostNotificationWithUserInfo posts an accessibility
// notification of an element, with information or none for nil.
func accessibilityPostNotificationWithUserInfo(element id, name nsString, info nsDictionary) {
	C.gk_accessibility_post_notification(C.gk_obj(element), C.gk_obj(name.id), C.gk_obj(info.id))
}

// ---- CoreGraphics ----

func cgImageGetWidth(image id) int {
	return int(C.gk_cg_image_width(C.uintptr_t(image)))
}

func cgImageGetHeight(image id) int {
	return int(C.gk_cg_image_height(C.uintptr_t(image)))
}

func cgColorSpaceCreateWithName(name id) id {
	return id(C.gk_cg_color_space_create_with_name(C.uintptr_t(name)))
}

func cgColorSpaceRelease(space id) {
	C.gk_cg_color_space_release(C.uintptr_t(space))
}

func cgBitmapContextCreate(width, height, bitsPerComponent, bytesPerRow int, space id, info uint32) id {
	return id(C.gk_cg_bitmap_context_create(C.size_t(width), C.size_t(height), C.size_t(bitsPerComponent),
		C.size_t(bytesPerRow), C.uintptr_t(space), C.uint32_t(info)))
}

// cgBitmapContextGetData returns the pixels of a bitmap context, which the
// context owns.
func cgBitmapContextGetData(context id) unsafe.Pointer {
	return C.gk_cg_bitmap_context_get_data(C.uintptr_t(context))
}

func cgContextDrawImage(context id, rect nsRect, image id) {
	C.gk_cg_context_draw_image(C.uintptr_t(context), rect.c(), C.uintptr_t(image))
}

func cgContextTranslateCTM(context id, x, y float64) {
	C.gk_cg_context_translate_ctm(C.uintptr_t(context), C.double(x), C.double(y))
}

func cgContextScaleCTM(context id, x, y float64) {
	C.gk_cg_context_scale_ctm(C.uintptr_t(context), C.double(x), C.double(y))
}

func cgContextRelease(context id) {
	C.gk_cg_context_release(C.uintptr_t(context))
}

// cgColorSpaceCopyName returns the name of a color space, which the caller
// releases, or 0.
func cgColorSpaceCopyName(space id) nsString {
	return nsString{nsObject{id(C.gk_cg_color_space_copy_name(C.uintptr_t(space)))}}
}

func cgMainDisplayID() uint32 {
	return uint32(C.gk_cg_main_display_id())
}

func cgDisplayIsAsleep(display uint32) bool {
	return C.gk_cg_display_is_asleep(C.uint32_t(display)) != 0
}

// cgDisplayScreenSize returns the size of a display in millimeters.
func cgDisplayScreenSize(display uint32) nsSize {
	return nsSizeOf(C.gk_cg_display_screen_size(C.uint32_t(display)))
}

func cgDisplayPixelsWide(display uint32) int {
	return int(C.gk_cg_display_pixels_wide(C.uint32_t(display)))
}

// cgDisplayCopyDisplayMode returns the mode of a display, which the caller
// releases with cgDisplayModeRelease, or 0.
func cgDisplayCopyDisplayMode(display uint32) id {
	return id(C.gk_cg_display_copy_display_mode(C.uint32_t(display)))
}

func cgDisplayModeGetRefreshRate(mode id) float64 {
	return float64(C.gk_cg_display_mode_get_refresh_rate(C.uintptr_t(mode)))
}

func cgDisplayModeRelease(mode id) {
	C.gk_cg_display_mode_release(C.uintptr_t(mode))
}

// cgSessionCopyCurrentDictionary returns the dictionary of the login
// session, which the caller releases, or nil.
func cgSessionCopyCurrentDictionary() nsDictionary {
	return nsDictionary{nsObject{id(C.gk_cg_session_copy_current_dictionary())}}
}

// cgEventCreate returns an empty event, which the caller releases with
// cfRelease, or 0.
func cgEventCreate() id {
	return id(C.gk_cg_event_create())
}

// cgEventGetLocation returns the position of an event in the global display
// coordinates, from the top left corner of the main display.
func cgEventGetLocation(event id) nsPoint {
	return nsPointOf(C.gk_cg_event_get_location(C.uintptr_t(event)))
}

func cgWarpMouseCursorPosition(point nsPoint) {
	C.gk_cg_warp_mouse_cursor_position(point.c())
}

// cgAssociateMouseAndMouseCursorPosition connects the cursor to the mouse,
// or detaches it so that it stays still while the mouse reports motion.
func cgAssociateMouseAndMouseCursorPosition(connected bool) {
	value := 0
	if connected {
		value = 1
	}
	C.gk_cg_associate_mouse_and_mouse_cursor_position(C.int(value))
}

func cfRelease(object id) {
	C.gk_cf_release(C.uintptr_t(object))
}

// ---- Blocks ----

// newBlock returns a block that calls function with its arguments, which are
// objects or integers. The block lives on the heap; the caller releases it
// with releaseBlock after it passes it on. When once is true, the block may
// run one time.
func newBlock(once bool, function func(a, b, c uintptr)) id {
	call := function
	var handle cgo.Handle
	if once {
		call = func(a, b, c uintptr) {
			handle.Delete()
			function(a, b, c)
		}
	}
	handle = cgo.NewHandle(call)
	return id(C.gk_new_block(C.uintptr_t(handle)))
}

// invokeBlock calls a block of Objective-C that takes one object or integer,
// or none.
func invokeBlock(block id, argument uintptr) {
	C.gk_invoke_block(C.gk_obj(block), C.uintptr_t(argument))
}

// dispatchAfter runs a function on the main thread after a delay.
func dispatchAfter(delay time.Duration, function func()) {
	block := newBlock(true, func(_, _, _ uintptr) {
		function()
	})
	C.gk_dispatch_after(C.int64_t(delay), C.gk_obj(block))
	releaseBlock(block)
}

// dispatchMain runs a function on the main thread, after the current event.
// Any thread may call it.
func dispatchMain(function func()) {
	block := newBlock(true, func(_, _, _ uintptr) {
		function()
	})
	C.gk_dispatch_main(C.gk_obj(block))
	releaseBlock(block)
}

func releaseBlock(block id) {
	C.gk_release_block(C.gk_obj(block))
}

//export gkCocoaBlockCall
func gkCocoaBlockCall(handle, a, b, c C.uintptr_t) {
	cgo.Handle(handle).Value().(func(a, b, c uintptr))(uintptr(a), uintptr(b), uintptr(c))
}
