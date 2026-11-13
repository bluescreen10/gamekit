//go:build linux && cgo

package gtk

import "unsafe"

// object is a GObject of any class. Each GTK class that the package keeps a
// reference to, or connects a signal to, has the asObject method.
type object interface {
	asObject() *gObject
}

// objectRef adds a reference to an object.
func objectRef(instance object) {
	gObjectRef(unsafe.Pointer(instance.asObject()))
}

// objectRefSink takes the first reference to a new object. GTK gives a new
// widget a floating reference, which the first owner must sink.
func objectRefSink(instance object) {
	gObjectRefSink(unsafe.Pointer(instance.asObject()))
}

// objectUnref removes a reference from an object. GTK frees the object when the
// last reference goes away.
func objectUnref(instance object) {
	gObjectUnref(unsafe.Pointer(instance.asObject()))
}

// isInstance reports whether an object has a class or an interface.
func isInstance(instance object, kind gType) bool {
	pointer := instance.asObject()
	return pointer != nil && gTypeCheckInstanceIsA((*gTypeInstance)(unsafe.Pointer(pointer)), kind) != 0
}
