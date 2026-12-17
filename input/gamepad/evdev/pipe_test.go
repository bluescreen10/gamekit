//go:build linux

package evdev

import (
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/gamepad"
)

// newPipePad returns a pad that reads its events from a pipe, and the end of
// the pipe that writes them. The pad has the axes of an Xbox controller,
// without the hat.
func newPipePad(t *testing.T) (*pad, int) {
	t.Helper()
	var fds [2]int
	if err := syscall.Pipe2(fds[:], syscall.O_NONBLOCK|syscall.O_CLOEXEC); err != nil {
		t.Fatal(err)
	}
	p := &pad{
		id:   7,
		name: "Pipe Pad",
		axes: map[uint16]absInfo{
			absX:  {Minimum: -32767, Maximum: 32767},
			absY:  {Minimum: -32767, Maximum: 32767},
			absRX: {Minimum: -32767, Maximum: 32767},
			absRY: {Minimum: -32767, Maximum: 32767},
		},
		fd:       fds[0],
		keys:     map[uint16]bool{},
		values:   map[uint16]int32{},
		effectID: -1,
	}
	t.Cleanup(func() {
		p.close()
		syscall.Close(fds[1])
	})
	return p, fds[1]
}

// writeEvents writes input events to a file descriptor.
func writeEvents(t *testing.T, fd int, events ...inputEvent) {
	t.Helper()
	buffer := unsafe.Slice((*byte)(unsafe.Pointer(&events[0])), len(events)*int(unsafe.Sizeof(events[0])))
	if _, err := syscall.Write(fd, buffer); err != nil {
		t.Fatal(err)
	}
}

func TestPipeState(t *testing.T) {
	p, events := newPipePad(t)
	if p.ID() != 7 || p.Name() != "Pipe Pad" {
		t.Errorf("pad is %d %q, want 7 %q", p.ID(), p.Name(), "Pipe Pad")
	}
	if got := p.State(); got != gamepad.RestState() {
		t.Errorf("State without events = %+v, want RestState", got)
	}

	writeEvents(t, events,
		inputEvent{Type: evKey, Code: btnSouth, Value: 1},
		inputEvent{Type: evKey, Code: btnNorth, Value: 1},
		inputEvent{Type: evKey, Code: btnDPadUp, Value: 1},
		inputEvent{Type: evKey, Code: btnTL2, Value: 1},
		inputEvent{Type: evAbs, Code: absX, Value: 32767},
		inputEvent{Type: evAbs, Code: absY, Value: -32768},
		inputEvent{Type: evAbs, Code: absRX, Value: 100000}, // out of range
	)
	state := p.State()
	for button, want := range map[gamepad.Button]gamepad.ButtonAction{
		gamepad.ButtonA:      gamepad.Pressed,
		gamepad.ButtonY:      gamepad.Pressed,
		gamepad.ButtonX:      gamepad.Released,
		gamepad.ButtonDPadUp: gamepad.Pressed,
	} {
		if state.Buttons[button] != want {
			t.Errorf("button %d = %d, want %d", button, state.Buttons[button], want)
		}
	}
	// A digital trigger is 1 when it is down. Evdev and package gamepad both
	// report down as positive.
	wantAxes := [gamepad.AxisCount]float32{1, -1, 1, 0, 1, -1}
	if state.Axes != wantAxes {
		t.Errorf("axes = %v, want %v", state.Axes, wantAxes)
	}

	// A button that goes up.
	writeEvents(t, events, inputEvent{Type: evKey, Code: btnSouth, Value: 0})
	if state := p.State(); state.Buttons[gamepad.ButtonA] != gamepad.Released {
		t.Error("button A did not go up")
	}
}

func TestPipeSwapsNorthWest(t *testing.T) {
	p, events := newPipePad(t)
	p.swapsNorthWest = true
	writeEvents(t, events, inputEvent{Type: evKey, Code: btnNorth, Value: 1})
	state := p.State()
	if state.Buttons[gamepad.ButtonX] != gamepad.Pressed || state.Buttons[gamepad.ButtonY] != gamepad.Released {
		t.Errorf("BTN_NORTH of xpad should be X: %v", state.Buttons)
	}
}

func TestPipeHatAndAnalogTriggers(t *testing.T) {
	p, events := newPipePad(t)
	p.axes[absHat0X] = absInfo{Minimum: -1, Maximum: 1}
	p.axes[absHat0Y] = absInfo{Minimum: -1, Maximum: 1}
	p.axes[absZ] = absInfo{Minimum: 0, Maximum: 255}
	// Some drivers report the right trigger on ABS_HAT2X.
	p.axes[absHat2X] = absInfo{Minimum: 0, Maximum: 255}

	for _, test := range []struct {
		x, y         int32
		left, right  gamepad.ButtonAction
		up, downward gamepad.ButtonAction
	}{
		{-1, -1, gamepad.Pressed, gamepad.Released, gamepad.Pressed, gamepad.Released},
		{1, 1, gamepad.Released, gamepad.Pressed, gamepad.Released, gamepad.Pressed},
		{0, 0, gamepad.Released, gamepad.Released, gamepad.Released, gamepad.Released},
	} {
		writeEvents(t, events,
			inputEvent{Type: evAbs, Code: absHat0X, Value: test.x},
			inputEvent{Type: evAbs, Code: absHat0Y, Value: test.y},
			inputEvent{Type: evAbs, Code: absZ, Value: 255},
			inputEvent{Type: evAbs, Code: absHat2X, Value: 0},
		)
		state := p.State()
		got := [4]gamepad.ButtonAction{state.Buttons[gamepad.ButtonDPadLeft], state.Buttons[gamepad.ButtonDPadRight],
			state.Buttons[gamepad.ButtonDPadUp], state.Buttons[gamepad.ButtonDPadDown]}
		want := [4]gamepad.ButtonAction{test.left, test.right, test.up, test.downward}
		if got != want {
			t.Errorf("hat %d, %d: left, right, up, down = %v, want %v", test.x, test.y, got, want)
		}
		if state.Axes[gamepad.AxisLeftTrigger] != 1 || state.Axes[gamepad.AxisRightTrigger] != -1 {
			t.Errorf("triggers = %v, %v, want 1, -1", state.Axes[gamepad.AxisLeftTrigger], state.Axes[gamepad.AxisRightTrigger])
		}
	}
}

func TestPipeDisconnect(t *testing.T) {
	p, events := newPipePad(t)
	if !p.isConnected() {
		t.Fatal("pad is not connected")
	}
	// The end of the pipe is the end of the device.
	syscall.Close(events)
	if p.isConnected() {
		t.Fatal("pad is connected after the device went away")
	}
	if got := p.State(); got != gamepad.RestState() {
		t.Errorf("State after disconnect = %+v, want RestState", got)
	}
	p.canRumble = true
	if err := p.Rumble(1, 1, time.Second); err == nil {
		t.Error("Rumble after disconnect returned no error")
	}
}

func TestPipeRumbleNotSupported(t *testing.T) {
	p, _ := newPipePad(t)
	if err := p.Rumble(1, 1, time.Second); err != gamepad.ErrNotSupported {
		t.Errorf("Rumble without FF_RUMBLE = %v, want ErrNotSupported", err)
	}
}

func TestMagnitude(t *testing.T) {
	for strength, want := range map[float32]uint16{-1: 0, 0: 0, 0.5: 0x7fff, 1: 0xffff, 2: 0xffff} {
		if got := magnitude(strength); got != want {
			t.Errorf("magnitude(%v) = %#x, want %#x", strength, got, want)
		}
	}
}

func TestDeviceNumber(t *testing.T) {
	if got := deviceNumber("/dev/input/event12"); got != 12 {
		t.Errorf("deviceNumber = %d, want 12", got)
	}
}

func TestOpenTwice(t *testing.T) {
	backend := &Backend{}
	if err := backend.Open(); err != nil {
		t.Skip(err)
	}
	defer backend.Close()
	if err := backend.Open(); err == nil {
		t.Fatal("second Open returned no error")
	}
}
