//go:build darwin && cgo

package gamecontroller

// The package links the frameworks that it uses, so that their classes and
// symbols exist when package objc looks them up. It has no C code.

/*
#cgo LDFLAGS: -framework GameController -framework CoreHaptics
*/
import "C"
