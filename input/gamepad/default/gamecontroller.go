//go:build darwin && cgo

package defaultgamepad

import (
	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/input/gamepad/gamecontroller"
)

func init() {
	gamepad.SetDefaultBackend(gamecontroller.BackendName)
}
