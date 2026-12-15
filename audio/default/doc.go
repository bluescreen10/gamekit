// Package defaultaudio registers the default audio backend for the target
// platform. Import this package for its side effect:
//
//	import _ "github.com/bluescreen10/gamekit/audio/default"
//
// The default is coreaudio on macOS, which requires cgo, pulse on Linux and
// wasapi on Windows, which do not. On macOS without cgo, and on other
// platforms, this package registers no backend.
//
// Import does not open a device. Call audio.New to open it.
package defaultaudio
