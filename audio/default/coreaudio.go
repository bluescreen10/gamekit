//go:build darwin && cgo

package defaultaudio

import (
	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/audio/coreaudio"
)

func init() {
	audio.SetDefaultBackend(coreaudio.BackendName)
}
