//go:build darwin && cgo

package coreaudio

// The package links the frameworks that it uses, so that their symbols exist
// when package objc looks them up. It has no C code.

/*
#cgo LDFLAGS: -framework AudioToolbox -framework CoreAudio
*/
import "C"
