package audio

import (
	"time"

	"github.com/bluescreen10/gamekit/internal/registry"
)

// Config selects and configures the output device that New opens. A nil
// *Config is the same as an empty Config.
type Config struct {
	// Backend is the name that the backend used with RegisterBackend. An
	// empty Backend uses the registered default. If no default exists, New
	// uses the only registered backend.
	Backend string

	// SampleRate is the number of frames in one second that the device
	// plays. Zero uses the native rate of the device.
	SampleRate int

	// Latency is the time from a change in a Player to the sound of that
	// change. A low latency is good for games and uses more CPU. Zero uses
	// the default of the backend.
	Latency time.Duration
}

// Device is the audio output device of a platform. A backend package
// implements Device. Applications use a Mixer and do not call a Device.
type Device interface {
	// Open starts the device. A sampleRate of zero selects the native rate
	// of the device, and a latency of zero selects the default of the
	// backend. While the device plays, it calls fill from one goroutine at a
	// time. fill writes interleaved stereo samples into out. Open returns
	// an error if the platform has no output device.
	Open(sampleRate int, latency time.Duration, fill func(out []float32)) error

	// SampleRate returns the number of frames in one second that the device
	// plays. It is valid after Open.
	SampleRate() int

	// Suspend stops the output and the calls to fill.
	Suspend() error

	// Resume starts the output and the calls to fill again after Suspend.
	Resume() error

	// Close stops the device and releases it. After Close returns, the
	// device does not call fill.
	Close() error
}

var backends = registry.Registry[Device]{Package: "audio"}

// RegisterBackend makes a backend available to New. Backend packages usually
// call it from init, so applications only need a blank import. The factory
// returns a new Device that is not open. RegisterBackend panics if name is
// empty, factory is nil, or name is already registered. These are mistakes in
// the program, not conditions to handle.
func RegisterBackend(name string, factory func() Device) {
	if err := backends.Register(name, factory); err != nil {
		panic(err)
	}
}

// SetDefaultBackend selects the backend that New uses when Config.Backend is
// empty. Platform-selection packages such as audio/default normally call it.
// It panics for an empty name.
func SetDefaultBackend(name string) {
	if err := backends.SetDefault(name); err != nil {
		panic(err)
	}
}

// RegisteredBackends returns the registered backend names in sorted order.
func RegisteredBackends() []string {
	return backends.Names()
}
