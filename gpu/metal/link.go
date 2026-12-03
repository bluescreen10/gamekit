//go:build darwin && cgo

package metal

// The package links the frameworks that it uses, so that their classes and
// symbols exist when package objc looks them up. It has no C code.

/*
#cgo LDFLAGS: -framework Metal -framework Foundation -framework QuartzCore -framework Cocoa
*/
import "C"
