package component

import (
	"sync"
	"sync/atomic"

	"github.com/bluescreen10/gamekit/input/gamepad"
	_ "github.com/bluescreen10/gamekit/input/gamepad/default"
	"github.com/bluescreen10/gamekit/ui"
)

// gamepads is the gamepad input that all windows share. Gamepads belong to
// the process, not to a window. It opens when a window first asks for
// gamepads or for device changes, so that an application without gamepads
// does not scan for them.
var gamepads struct {
	once sync.Once
	// input is nil until the input opens, and stays nil when the platform
	// has no gamepad backend.
	input atomic.Pointer[gamepad.Input]

	mu sync.Mutex
	// known holds the IDs of the gamepads of the previous poll, to find the
	// ones that connect and disconnect.
	known map[int]string
}

// gamepadConfig selects the backend of the shared gamepad input. It is nil,
// the platform default, except in tests.
var gamepadConfig *gamepad.Config

// openGamepads opens the shared gamepad input and returns it, or nil when the
// platform has no gamepad backend.
func openGamepads() *gamepad.Input {
	gamepads.once.Do(func() {
		input, err := gamepad.New(gamepadConfig)
		if err != nil {
			return
		}
		gamepads.mu.Lock()
		gamepads.known = map[int]string{}
		for _, pad := range input.Gamepads() {
			gamepads.known[pad.ID()] = pad.Name()
		}
		gamepads.mu.Unlock()
		gamepads.input.Store(input)
	})
	return gamepads.input.Load()
}

// Gamepads implements ui.Window.Gamepads.
func (w *Window) Gamepads() []gamepad.Gamepad {
	input := openGamepads()
	if input == nil {
		return nil
	}
	return input.Gamepads()
}

// pollGamepads sends a ui.DeviceChangeEvent to every window for each gamepad
// that connected or disconnected since the previous poll. It does nothing
// until the shared gamepad input opens.
func pollGamepads() {
	input := gamepads.input.Load()
	if input == nil {
		return
	}
	pads := input.Gamepads()

	gamepads.mu.Lock()
	var events []ui.DeviceChangeEvent
	present := map[int]bool{}
	for _, pad := range pads {
		present[pad.ID()] = true
		if _, ok := gamepads.known[pad.ID()]; !ok {
			gamepads.known[pad.ID()] = pad.Name()
			events = append(events, ui.DeviceChangeEvent{
				Kind:      ui.DeviceGamepad,
				DeviceID:  pad.ID(),
				Name:      pad.Name(),
				Connected: true,
			})
		}
	}
	for id, name := range gamepads.known {
		if !present[id] {
			delete(gamepads.known, id)
			events = append(events, ui.DeviceChangeEvent{
				Kind:     ui.DeviceGamepad,
				DeviceID: id,
				Name:     name,
			})
		}
	}
	gamepads.mu.Unlock()

	for _, event := range events {
		for _, window := range liveWindows() {
			each(&window.events.devices, func(handler ui.DeviceChangeHandler) {
				handler(event)
			})
		}
	}
}
