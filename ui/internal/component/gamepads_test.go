package component

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/ui"
)

// testPad is a gamepad of testBackend.
type testPad struct {
	id   int
	name string
}

func (p *testPad) ID() int              { return p.id }
func (p *testPad) Name() string         { return p.name }
func (p *testPad) State() gamepad.State { return gamepad.RestState() }
func (p *testPad) Rumble(low, high float32, duration time.Duration) error {
	return gamepad.ErrNotSupported
}

// testBackend reports the gamepads in testPads.
type testBackend struct{}

var (
	testPadsMu sync.Mutex
	testPads   []gamepad.Gamepad
)

func setTestPads(pads ...gamepad.Gamepad) {
	testPadsMu.Lock()
	defer testPadsMu.Unlock()
	testPads = pads
}

func (testBackend) Open() error { return nil }
func (testBackend) Gamepads() []gamepad.Gamepad {
	testPadsMu.Lock()
	defer testPadsMu.Unlock()
	return slices.Clone(testPads)
}
func (testBackend) Close() error { return nil }

func init() {
	gamepad.RegisterBackend("component-test", func() gamepad.Backend { return testBackend{} })
	gamepadConfig = &gamepad.Config{Backend: "component-test"}
}

// TestGamepadDeviceChanges checks that the windows get an event when a
// gamepad connects and when it disconnects. The gamepads that are there when
// the input opens send no event.
func TestGamepadDeviceChanges(t *testing.T) {
	first := &testPad{id: 1, name: "First"}
	setTestPads(first)

	w := &Window{children: map[*Window]struct{}{}}
	windowsMu.Lock()
	windows[w] = struct{}{}
	windowsMu.Unlock()
	t.Cleanup(func() {
		windowsMu.Lock()
		delete(windows, w)
		windowsMu.Unlock()
	})

	var events []ui.DeviceChangeEvent
	unsubscribe := w.OnDeviceChange(func(event ui.DeviceChangeEvent) {
		events = append(events, event)
	})
	defer unsubscribe()

	if pads := w.Gamepads(); len(pads) != 1 || pads[0] != first {
		t.Fatalf("Gamepads = %v, want the first gamepad", pads)
	}
	pollGamepads()
	if len(events) != 0 {
		t.Fatalf("got %v for the gamepad that was there at the start, want no event", events)
	}

	second := &testPad{id: 2, name: "Second"}
	setTestPads(first, second)
	pollGamepads()
	setTestPads(second)
	pollGamepads()

	want := []ui.DeviceChangeEvent{
		{Kind: ui.DeviceGamepad, DeviceID: 2, Name: "Second", Connected: true},
		{Kind: ui.DeviceGamepad, DeviceID: 1, Name: "First"},
	}
	if !slices.Equal(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
}
