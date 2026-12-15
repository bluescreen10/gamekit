//go:build linux

package pulse

import "github.com/bluescreen10/gamekit/audio"

func init() {
	audio.RegisterBackend(BackendName, func() audio.Device {
		return New()
	})
}
