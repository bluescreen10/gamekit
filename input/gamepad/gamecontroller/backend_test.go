//go:build darwin && cgo

package gamecontroller

import "testing"

// TestOpen opens the backend, lists the gamepads and closes it. The test
// machine needs no gamepad. With gamepads, it checks their state.
func TestOpen(t *testing.T) {
	backend := &Backend{}
	if err := backend.Open(); err != nil {
		t.Fatal(err)
	}
	for _, pad := range backend.Gamepads() {
		state := pad.State()
		t.Logf("gamepad %d %q: %+v", pad.ID(), pad.Name(), state)
	}
	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
	if err := backend.Open(); err != nil {
		t.Fatalf("open after close: %v", err)
	}
	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
}
