//go:build linux

package defaultgamepad

import (
	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/input/gamepad/evdev"
)

func init() {
	gamepad.SetDefaultBackend(evdev.BackendName)
}
