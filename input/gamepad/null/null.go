// Package null registers a gamepad backend that finds no gamepads. Use it for
// tests and for platforms without a backend:
//
//	import _ "github.com/bluescreen10/gamekit/input/gamepad/null"
//
//	input, err := gamepad.New(&gamepad.Config{Backend: null.BackendName})
package null

import "github.com/bluescreen10/gamekit/input/gamepad"

// BackendName is the name of the backend in the gamepad registry.
const BackendName = "null"

func init() {
	gamepad.RegisterBackend(BackendName, newBackend)
}

func newBackend() gamepad.Backend {
	return Backend{}
}

// Backend is a gamepad backend without gamepads. Its zero value is ready for
// use.
type Backend struct{}

// Open does nothing and returns nil.
func (Backend) Open() error {
	return nil
}

// Gamepads returns nil.
func (Backend) Gamepads() []gamepad.Gamepad {
	return nil
}

// Close does nothing and returns nil.
func (Backend) Close() error {
	return nil
}
