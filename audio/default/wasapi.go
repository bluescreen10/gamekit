//go:build windows

package defaultaudio

import (
	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/audio/wasapi"
)

func init() {
	audio.SetDefaultBackend(wasapi.BackendName)
}
