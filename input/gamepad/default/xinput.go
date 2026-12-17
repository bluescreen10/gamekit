//go:build windows

package defaultgamepad

import (
	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/input/gamepad/xinput"
)

func init() {
	gamepad.SetDefaultBackend(xinput.BackendName)
}
