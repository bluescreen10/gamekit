//go:build linux

package pulse_test

import (
	"testing"

	"github.com/bluescreen10/gamekit/audio/pulse"
	"github.com/bluescreen10/gamekit/internal/audiotest"
)

// TestLoopback plays the test signal on the server and records the monitor of
// the default sink. It runs only with GAMEKIT_AUDIO_LOOPBACK=1, because it
// plays sound on the default sink.
func TestLoopback(t *testing.T) {
	audiotest.TestLoopback(t, pulse.BackendName, func() (audiotest.Capture, error) {
		recorder, err := pulse.StartRecorder()
		if err != nil {
			return nil, err
		}
		return recorder, nil
	})
}
