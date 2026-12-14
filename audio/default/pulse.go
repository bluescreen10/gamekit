//go:build linux

package defaultaudio

import (
	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/audio/pulse"
)

func init() {
	audio.SetDefaultBackend(pulse.BackendName)
}
