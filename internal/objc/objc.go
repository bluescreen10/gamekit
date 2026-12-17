//go:build darwin && cgo

//go:generate go run ./internal/shimgen .

// Package objc is the binding of the Objective-C runtime that the macOS
// packages of GameKit share: ui/cocoa and gpu/metal. It is their only contact
// with C. They send messages with the typed functions of this package. They
// call the C functions of the frameworks through typed pointers. They define
// their own classes with DefineClass. When cgo bindings replace cgo, this
// package is what changes.
//
// A package that uses objc links its frameworks, so that their classes and
// symbols exist when it looks them up.
package objc

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -lobjc -framework Foundation
#include "objc.h"
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
	"slices"
	"sync"
	"unsafe"

	"github.com/bluescreen10/gamekit/strings"
)

// ID is an Objective-C object. It is never Go memory. The packages retain and
// release objects as Objective-C without ARC does.
type ID uintptr

// Sel is a registered selector.
type Sel uintptr

// Function is the address of a C function, which the Call functions call.
type Function uintptr

// Point, Size, Rect, Range and EdgeInsets are the structures CGPoint, CGSize,
// CGRect, NSRange and NSEdgeInsets.
type (
	Point struct {
		X, Y float64
	}
	Size struct {
		Width, Height float64
	}
	Rect struct {
		Origin Point
		Size   Size
	}
	Range struct {
		Location, Length uint
	}
	EdgeInsets struct {
		Top, Left, Bottom, Right float64
	}
)

// CMTime is the CMTime of CoreMedia: a value in units of 1/Timescale seconds.
type CMTime struct {
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

// MTLSize, MTLOrigin, MTLScissorRect, MTLClearColor and MTLViewport are the
// structures of Metal of the same names.
type (
	MTLSize struct {
		Width, Height, Depth uint
	}
	MTLOrigin struct {
		X, Y, Z uint
	}
	MTLScissorRect struct {
		X, Y, Width, Height uint
	}
	MTLClearColor struct {
		Red, Green, Blue, Alpha float64
	}
	MTLViewport struct {
		OriginX, OriginY, Width, Height, ZNear, ZFar float64
	}
)

// MakeRect returns the rectangle at x, y with a width and a height.
func MakeRect(x, y, width, height float64) Rect {
	return Rect{Origin: Point{X: x, Y: y}, Size: Size{Width: width, Height: height}}
}

func (p Point) c() C.CGPoint {
	return C.CGPoint{x: C.CGFloat(p.X), y: C.CGFloat(p.Y)}
}

func pointOf(p C.CGPoint) Point {
	return Point{X: float64(p.x), Y: float64(p.y)}
}

func (s Size) c() C.CGSize {
	return C.CGSize{width: C.CGFloat(s.Width), height: C.CGFloat(s.Height)}
}

func sizeOf(s C.CGSize) Size {
	return Size{Width: float64(s.width), Height: float64(s.height)}
}

func (r Rect) c() C.CGRect {
	return C.CGRect{origin: r.Origin.c(), size: r.Size.c()}
}

func rectOf(r C.CGRect) Rect {
	return Rect{Origin: pointOf(r.origin), Size: sizeOf(r.size)}
}

func (r Range) c() C.NSRange {
	return C.NSRange{location: C.NSUInteger(r.Location), length: C.NSUInteger(r.Length)}
}

func rangeOf(r C.NSRange) Range {
	return Range{Location: uint(r.location), Length: uint(r.length)}
}

func (e EdgeInsets) c() C.NSEdgeInsets {
	return C.NSEdgeInsets{top: C.CGFloat(e.Top), left: C.CGFloat(e.Left), bottom: C.CGFloat(e.Bottom),
		right: C.CGFloat(e.Right)}
}

func (t CMTime) c() C.CMTime {
	return C.CMTime{value: C.CMTimeValue(t.Value), timescale: C.CMTimeScale(t.Timescale),
		flags: C.CMTimeFlags(t.Flags), epoch: C.CMTimeEpoch(t.Epoch)}
}

func cMTimeOf(t C.CMTime) CMTime {
	return CMTime{Value: int64(t.value), Timescale: int32(t.timescale), Flags: uint32(t.flags), Epoch: int64(t.epoch)}
}

func (s MTLSize) c() C.gk_mtl_size {
	return C.gk_mtl_size{width: C.uintptr_t(s.Width), height: C.uintptr_t(s.Height), depth: C.uintptr_t(s.Depth)}
}

func (o MTLOrigin) c() C.gk_mtl_origin {
	return C.gk_mtl_origin{x: C.uintptr_t(o.X), y: C.uintptr_t(o.Y), z: C.uintptr_t(o.Z)}
}

func (r MTLScissorRect) c() C.gk_mtl_scissor_rect {
	return C.gk_mtl_scissor_rect{x: C.uintptr_t(r.X), y: C.uintptr_t(r.Y), width: C.uintptr_t(r.Width),
		height: C.uintptr_t(r.Height)}
}

func (c MTLClearColor) c() C.gk_mtl_clear_color {
	return C.gk_mtl_clear_color{red: C.double(c.Red), green: C.double(c.Green), blue: C.double(c.Blue),
		alpha: C.double(c.Alpha)}
}

func (v MTLViewport) c() C.gk_mtl_viewport {
	return C.gk_mtl_viewport{originX: C.double(v.OriginX), originY: C.double(v.OriginY), width: C.double(v.Width),
		height: C.double(v.Height), znear: C.double(v.ZNear), zfar: C.double(v.ZFar)}
}

// ---- Classes, selectors and symbols ----

var (
	namesMu   sync.Mutex
	classes   = map[string]ID{}
	selectors = map[string]Sel{}
)

// Class returns the class with a name, or 0 when no loaded framework has it.
func Class(name string) ID {
	namesMu.Lock()
	defer namesMu.Unlock()
	if class, ok := classes[name]; ok {
		return class
	}
	class := ID(C.gk_get_class((*C.char)(unsafe.Pointer(strings.CString(name)))))
	if class != 0 {
		classes[name] = class
	}
	return class
}

// Selector returns the registered selector with a name. It keeps each
// selector after the first lookup. A package keeps the selectors that it
// knows by name in package variables, and calls Selector at run time only
// for a name that it makes, such as the name of a color.
func Selector(name string) Sel {
	namesMu.Lock()
	defer namesMu.Unlock()
	if selector, ok := selectors[name]; ok {
		return selector
	}
	selector := Sel(C.gk_register_selector((*C.char)(unsafe.Pointer(strings.CString(name)))))
	selectors[name] = selector
	return selector
}

// ClassOf returns the class of an object.
func ClassOf(object ID) ID {
	return ID(C.gk_object_class(C.gk_obj(object)))
}

// SetClassOf changes the class of an object to a class with the same
// instance variables, such as a subclass that adds only methods.
func SetClassOf(object, class ID) {
	C.gk_set_object_class(C.gk_obj(object), C.gk_obj(class))
}

// SuperclassOf returns the superclass of a class, or 0 for a root class.
func SuperclassOf(class ID) ID {
	return ID(C.gk_superclass(C.gk_obj(class)))
}

// SendOCatching sends a message that returns an object, and returns 0 when
// the method raises an Objective-C exception.
func SendOCatching(object ID, selector Sel) uintptr {
	return uintptr(C.gk_send_o_catching(C.gk_obj(object), C.gk_sel(selector)))
}

// SendBDOCatching sends a message that takes a float64 and an object and
// returns a BOOL. It returns false when the method raises an Objective-C
// exception.
func SendBDOCatching(object ID, selector Sel, a float64, b uintptr) bool {
	return C.gk_send_b_do_catching(C.gk_obj(object), C.gk_sel(selector), C.double(a), C.gk_obj(b)) != 0
}

// Symbol returns the address of a symbol of the loaded libraries, such as a
// C function, or 0.
func Symbol(name string) uintptr {
	return uintptr(C.gk_symbol((*C.char)(unsafe.Pointer(strings.CString(name)))))
}

// FunctionNamed returns the C function with a name in the loaded libraries,
// or 0.
func FunctionNamed(name string) Function {
	return Function(Symbol(name))
}

// SymbolObject returns the object that a constant of a framework names, such
// as NSPasteboardTypeString, or 0.
func SymbolObject(name string) ID {
	return ID(C.gk_symbol_object((*C.char)(unsafe.Pointer(strings.CString(name)))))
}

// SymbolFloat returns the value of a CGFloat constant of a framework, such as
// NSFontWeightBold, or 0.
func SymbolFloat(name string) float64 {
	return float64(C.gk_symbol_double((*C.char)(unsafe.Pointer(strings.CString(name)))))
}

// GoString copies a NUL-terminated UTF-8 string of Objective-C.
func GoString(text unsafe.Pointer) string {
	if text == nil {
		return ""
	}
	return C.GoString((*C.char)(text))
}

// GoBytes copies length bytes of Objective-C memory.
func GoBytes(bytes unsafe.Pointer, length int) []byte {
	if bytes == nil || length == 0 {
		return nil
	}
	return C.GoBytes(bytes, C.int(length))
}

// ---- Autorelease pools ----

// AutoreleasePool starts a pool and returns the function that drains it:
//
//	defer objc.AutoreleasePool()()
func AutoreleasePool() func() {
	pool := C.gk_autorelease_pool_push()
	return func() {
		C.gk_autorelease_pool_pop(pool)
	}
}

// ---- Classes that Go defines ----

// Method is a method of a class that Go defines. Shape gives its result and
// its arguments, as in the names of the send functions: "v:o" takes an object
// and returns nothing. Function is the Go function of the shape, which takes
// the receiver first: func(self ID, a uintptr) for "v:o".
type Method struct {
	Selector string
	Shape    string
	Function any
}

var (
	implementationsMu sync.RWMutex
	implementations   = map[ID]map[Sel]any{}
)

// DefineClass registers a class with a superclass, the protocols that it
// adopts, and its methods. A method overrides a method of the superclass with
// the same selector. A selector that starts with + is a class method. The
// objects of the class drop their Go state, which Bind gives them, when they go
// away. A class with its own dealloc unbinds its objects there.
//
// The methods of all the classes that Go defines share their implementations.
// An implementation finds the Go function by the class of the receiver. So a
// method must not send a message to super for a selector that a superclass from
// Go implements. That message comes back to the method.
//
// DefineClass panics for a superclass that does not exist, a class that exists,
// or a shape that has no implementation. These are mistakes in the program.
func DefineClass(name, superclass string, protocols []string, methods ...Method) ID {
	parent := Class(superclass)
	if parent == 0 {
		panic("objc: no class " + superclass)
	}
	class := ID(C.gk_allocate_class(C.gk_obj(parent), (*C.char)(unsafe.Pointer(strings.CString(name)))))
	if class == 0 {
		panic("objc: class " + name + " exists")
	}
	for _, protocol := range protocols {
		C.gk_add_protocol(C.gk_obj(class), (*C.char)(unsafe.Pointer(strings.CString(protocol))))
	}
	// Every object drops its Go state when it goes away. A class with a
	// superclass that Go defined has that dealloc already.
	hasDealloc := slices.ContainsFunc(methods, func(m Method) bool {
		return m.Selector == "dealloc"
	})
	if !hasGoAncestor(parent) && !hasDealloc {
		methods = append(methods, Method{"dealloc", "v:", func(self ID) {
			Unbind(self)
			SuperSendV(self, parent, Selector("dealloc"))
		}})
	}
	// A selector that starts with + is a class method, which the metaclass
	// has.
	metaclass := ClassOf(class)
	functions := map[ID]map[Sel]any{class: {}, metaclass: {}}
	for _, m := range methods {
		implementation, ok := implementationShapes[m.Shape]
		if !ok {
			panic(fmt.Sprintf("objc: no implementation shape %q for %s", m.Shape, m.Selector))
		}
		owner, name := class, m.Selector
		if name[0] == '+' {
			owner, name = metaclass, name[1:]
		}
		selector := Selector(name)
		functions[owner][selector] = m.Function
		types := typeEncoding(m.Shape)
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
func hasGoAncestor(class ID) bool {
	implementationsMu.RLock()
	defer implementationsMu.RUnlock()
	for ; class != 0; class = SuperclassOf(class) {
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
func implementation(self ID, selector Sel) any {
	implementationsMu.RLock()
	defer implementationsMu.RUnlock()
	for class := ClassOf(self); class != 0; class = SuperclassOf(class) {
		if function, ok := implementations[class][selector]; ok {
			return function
		}
	}
	panic("objc: no Go implementation of a method")
}

// ---- The Go state of objects ----

// The objects of the classes that Go defines keep their Go state here, by
// object. A method of such a class finds its state with Bound.
var (
	boundMu sync.RWMutex
	bound   = map[ID]any{}
)

// Bind gives an object its Go state.
func Bind(object ID, state any) {
	boundMu.Lock()
	bound[object] = state
	boundMu.Unlock()
}

// Unbind removes the Go state of an object, before it goes away.
func Unbind(object ID) {
	boundMu.Lock()
	delete(bound, object)
	boundMu.Unlock()
}

// Bound returns the Go state of an object, or nil.
func Bound(object ID) any {
	boundMu.RLock()
	defer boundMu.RUnlock()
	return bound[object]
}

// ---- Blocks ----

// NewBlock returns a block that calls function with its arguments, which are
// objects or integers. The block lives on the heap; the caller releases it
// with ReleaseBlock after it passes it on. When once is true, the block may
// run one time.
func NewBlock(once bool, function func(a, b, c uintptr)) ID {
	call := function
	var handle cgo.Handle
	if once {
		call = func(a, b, c uintptr) {
			handle.Delete()
			function(a, b, c)
		}
	}
	handle = cgo.NewHandle(call)
	return ID(C.gk_new_block(C.uintptr_t(handle)))
}

// InvokeBlock calls a block of Objective-C that takes one object or integer,
// or none.
func InvokeBlock(block ID, argument uintptr) {
	C.gk_invoke_block(C.gk_obj(block), C.uintptr_t(argument))
}

// ReleaseBlock releases a block that NewBlock returned.
func ReleaseBlock(block ID) {
	C.gk_release_block(C.gk_obj(block))
}

//export gkObjCBlockCall
func gkObjCBlockCall(handle, a, b, c C.uintptr_t) {
	cgo.Handle(handle).Value().(func(a, b, c uintptr))(uintptr(a), uintptr(b), uintptr(c))
}
