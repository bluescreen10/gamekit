//go:build windows

package xinput

import (
	"errors"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/gamepad"
)

// errorDeviceNotConnected is ERROR_DEVICE_NOT_CONNECTED.
const errorDeviceNotConnected = 1167

// fakeXInput is the state of XInputGetState and XInputSetState for the
// tests. The fake functions are callbacks that the backend calls as it calls
// the functions of the DLL.
var fakeXInput struct {
	mu        sync.Mutex
	connected [xuserMaxCount]bool
	states    [xuserMaxCount]xinputState
	// vibrations holds the motor speeds of each call to XInputSetState.
	vibrations [xuserMaxCount][]xinputVibration
	failSet    bool
}

var fakeLibrary = sync.OnceValue(func() library {
	return library{
		getState: syscall.NewCallback(func(slot uintptr, state *xinputState) uintptr {
			fakeXInput.mu.Lock()
			defer fakeXInput.mu.Unlock()
			if !fakeXInput.connected[slot] {
				return errorDeviceNotConnected
			}
			*state = fakeXInput.states[slot]
			return errorSuccess
		}),
		setState: syscall.NewCallback(func(slot uintptr, vibration *xinputVibration) uintptr {
			fakeXInput.mu.Lock()
			defer fakeXInput.mu.Unlock()
			if fakeXInput.failSet || !fakeXInput.connected[slot] {
				return errorDeviceNotConnected
			}
			fakeXInput.vibrations[slot] = append(fakeXInput.vibrations[slot], *vibration)
			return errorSuccess
		}),
	}
})

// resetFake disconnects all slots.
func resetFake() {
	fakeXInput.mu.Lock()
	defer fakeXInput.mu.Unlock()
	fakeXInput.connected = [xuserMaxCount]bool{}
	fakeXInput.states = [xuserMaxCount]xinputState{}
	fakeXInput.vibrations = [xuserMaxCount][]xinputVibration{}
	fakeXInput.failSet = false
}

func setFake(change func()) {
	fakeXInput.mu.Lock()
	defer fakeXInput.mu.Unlock()
	change()
}

func vibrations(slot int) []xinputVibration {
	fakeXInput.mu.Lock()
	defer fakeXInput.mu.Unlock()
	return append([]xinputVibration(nil), fakeXInput.vibrations[slot]...)
}

// newFakeBackend returns an open backend that calls the fake functions.
func newFakeBackend(t *testing.T) *Backend {
	t.Helper()
	resetFake()
	backend := &Backend{lib: fakeLibrary(), isOpen: true}
	t.Cleanup(func() {
		backend.Close()
		resetFake()
	})
	return backend
}

func TestStateSize(t *testing.T) {
	if size := unsafe.Sizeof(xinputState{}); size != 16 {
		t.Errorf("XINPUT_STATE has %d bytes, want 16", size)
	}
}

func TestOpenTwice(t *testing.T) {
	backend := &Backend{}
	if err := backend.Open(); err != nil {
		t.Fatal(err)
	}
	defer backend.Close()
	if err := backend.Open(); err == nil {
		t.Fatal("second Open returned no error")
	}
}

func TestFakeState(t *testing.T) {
	backend := newFakeBackend(t)
	if pads := backend.Gamepads(); len(pads) != 0 {
		t.Fatalf("got %d gamepads with empty slots, want 0", len(pads))
	}

	// The backend checks an empty slot again after probeInterval.
	setFake(func() { fakeXInput.connected[2] = true })
	if pads := backend.Gamepads(); len(pads) != 0 {
		t.Fatalf("got %d gamepads before probeInterval, want 0", len(pads))
	}
	backend.probedAt = [xuserMaxCount]time.Time{}
	pads := backend.Gamepads()
	if len(pads) != 1 {
		t.Fatalf("got %d gamepads, want 1", len(pads))
	}
	pad := pads[0]
	if pad.ID() != 2 || pad.Name() != "XInput Controller 3" {
		t.Errorf("gamepad is %d %q, want 2 %q", pad.ID(), pad.Name(), "XInput Controller 3")
	}

	setFake(func() {
		fakeXInput.states[2] = xinputState{
			wButtons:      xinputGamepadA | xinputGamepadGuide | xinputGamepadDPadLeft,
			bLeftTrigger:  255,
			bRightTrigger: 0,
			sThumbLX:      32767,
			sThumbLY:      -32768,
			sThumbRY:      32767,
		}
	})
	state := pad.State()
	for button, want := range map[gamepad.Button]gamepad.ButtonAction{
		gamepad.ButtonA:        gamepad.Pressed,
		gamepad.ButtonGuide:    gamepad.Pressed,
		gamepad.ButtonDPadLeft: gamepad.Pressed,
		gamepad.ButtonB:        gamepad.Released,
	} {
		if state.Buttons[button] != want {
			t.Errorf("button %d = %d, want %d", button, state.Buttons[button], want)
		}
	}
	// XInput reports up as positive, and package gamepad down.
	wantAxes := [gamepad.AxisCount]float32{1, 1, 0, -1, 1, -1}
	if state.Axes != wantAxes {
		t.Errorf("axes = %v, want %v", state.Axes, wantAxes)
	}

	// The controller disconnects.
	setFake(func() { fakeXInput.connected[2] = false })
	if got := pad.State(); got != gamepad.RestState() {
		t.Errorf("State of an empty slot = %+v, want RestState", got)
	}
	if pads := backend.Gamepads(); len(pads) != 0 {
		t.Fatalf("got %d gamepads after disconnect, want 0", len(pads))
	}
	if got := pad.State(); got != gamepad.RestState() {
		t.Errorf("State after disconnect = %+v, want RestState", got)
	}
	if err := pad.Rumble(1, 1, time.Second); err == nil {
		t.Error("Rumble after disconnect returned no error")
	}
}

func TestFakeRumble(t *testing.T) {
	backend := newFakeBackend(t)
	setFake(func() { fakeXInput.connected[0] = true })
	pad := backend.Gamepads()[0]

	if err := pad.Rumble(1, 0.5, time.Hour); err != nil {
		t.Fatal(err)
	}
	// A new rumble replaces the timer of the previous one.
	if err := pad.Rumble(0.5, 1, 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(vibrations(0)) < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	want := []xinputVibration{{65535, 32767}, {32767, 65535}, {0, 0}}
	if got := vibrations(0); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("vibrations = %v, want %v", got, want)
	}

	// A duration of zero stops the motors at once.
	if err := pad.Rumble(1, 1, 0); err != nil {
		t.Fatal(err)
	}
	if got := vibrations(0); got[len(got)-1] != (xinputVibration{}) {
		t.Errorf("last vibration = %v, want stop", got[len(got)-1])
	}

	// The disconnect stops a rumble that runs.
	if err := pad.Rumble(1, 1, time.Hour); err != nil {
		t.Fatal(err)
	}
	backend.Close()
	if got := vibrations(0); got[len(got)-1] != (xinputVibration{}) {
		t.Errorf("last vibration after Close = %v, want stop", got[len(got)-1])
	}

	setFake(func() { fakeXInput.failSet = true })
	pad = (&Backend{lib: fakeLibrary()}).Gamepads()[0]
	if err := pad.Rumble(1, 1, time.Second); !errors.Is(err, syscall.Errno(errorDeviceNotConnected)) {
		t.Errorf("Rumble with a failed XInputSetState = %v, want ERROR_DEVICE_NOT_CONNECTED", err)
	}
}
