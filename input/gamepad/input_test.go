package gamepad_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/input/gamepad/null"
)

// testPad is a gamepad of testBackend.
type testPad struct{}

func (testPad) ID() int                                      { return 3 }
func (testPad) Name() string                                 { return "Test" }
func (testPad) State() gamepad.State                         { return gamepad.RestState() }
func (testPad) Rumble(float32, float32, time.Duration) error { return nil }

// testBackend reports one gamepad. Open fails when failOpen is set.
type testBackend struct {
	failOpen bool
	closed   *bool
}

func (b testBackend) Open() error {
	if b.failOpen {
		return errors.New("no gamepads here")
	}
	return nil
}
func (testBackend) Gamepads() []gamepad.Gamepad { return []gamepad.Gamepad{testPad{}} }
func (b testBackend) Close() error {
	*b.closed = true
	return nil
}

var testClosed bool

func init() {
	gamepad.RegisterBackend("test", func() gamepad.Backend { return testBackend{closed: &testClosed} })
	gamepad.RegisterBackend("test-fail", func() gamepad.Backend { return testBackend{failOpen: true} })
}

func TestRestState(t *testing.T) {
	state := gamepad.RestState()
	for button, action := range state.Buttons {
		if action != gamepad.Released {
			t.Errorf("button %d = %d, want Released", button, action)
		}
	}
	want := [gamepad.AxisCount]float32{0, 0, 0, 0, -1, -1}
	if state.Axes != want {
		t.Errorf("axes = %v, want %v", state.Axes, want)
	}
}

func TestFaceButtonAliases(t *testing.T) {
	if gamepad.ButtonCross != gamepad.ButtonA || gamepad.ButtonCircle != gamepad.ButtonB ||
		gamepad.ButtonSquare != gamepad.ButtonX || gamepad.ButtonTriangle != gamepad.ButtonY {
		t.Error("the PlayStation names are not the positions of the face buttons")
	}
}

func TestInput(t *testing.T) {
	input, err := gamepad.New(&gamepad.Config{Backend: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if pads := input.Gamepads(); len(pads) != 1 || pads[0].Name() != "Test" {
		t.Fatalf("Gamepads = %v, want the test gamepad", pads)
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	if !testClosed {
		t.Error("Close did not close the backend")
	}
	if pads := input.Gamepads(); pads != nil {
		t.Errorf("Gamepads after Close = %v, want nil", pads)
	}
	if err := input.Close(); err == nil {
		t.Error("second Close returned no error")
	}
}

func TestNewErrors(t *testing.T) {
	if _, err := gamepad.New(&gamepad.Config{Backend: "test-fail"}); err == nil {
		t.Error("New with a backend that does not open returned no error")
	}
	if _, err := gamepad.New(&gamepad.Config{Backend: "no-such-backend"}); err == nil {
		t.Error("New with an unknown backend returned no error")
	}
}

func TestRegisteredBackends(t *testing.T) {
	names := gamepad.RegisteredBackends()
	for _, name := range []string{null.BackendName, "test", "test-fail"} {
		if !slices.Contains(names, name) {
			t.Errorf("RegisteredBackends = %v, want %q in it", names, name)
		}
	}
}

func TestRegisterBackendPanics(t *testing.T) {
	for name, register := range map[string]func(){
		"duplicate":     func() { gamepad.RegisterBackend("test", func() gamepad.Backend { return testBackend{} }) },
		"empty name":    func() { gamepad.RegisterBackend("", func() gamepad.Backend { return testBackend{} }) },
		"empty default": func() { gamepad.SetDefaultBackend("") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			register()
		})
	}
}

func TestNullBackend(t *testing.T) {
	input, err := gamepad.New(&gamepad.Config{Backend: null.BackendName})
	if err != nil {
		t.Fatal(err)
	}
	if pads := input.Gamepads(); len(pads) != 0 {
		t.Errorf("null Gamepads = %v, want none", pads)
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
}
