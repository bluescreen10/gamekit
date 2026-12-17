//go:build !linux && !windows && !(darwin && cgo)

package defaultgamepad

import (
	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/input/gamepad/null"
)

func init() {
	gamepad.SetDefaultBackend(null.BackendName)
}
