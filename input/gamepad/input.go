package gamepad

import (
	"errors"
	"sync"

	"github.com/bluescreen10/gamekit/internal/registry"
)

// Config selects the backend that New opens. A nil *Config is the same as an
// empty Config.
type Config struct {
	// Backend is the name that the backend used with RegisterBackend. An
	// empty Backend uses the registered default. If no default exists, New
	// uses the only registered backend.
	Backend string
}

// Backend finds the gamepads of a platform. A backend package implements
// Backend. Applications use an Input and do not call a Backend. Input calls
// the methods of a Backend from one goroutine at a time.
type Backend interface {
	// Open starts the backend. It returns an error if the platform cannot
	// read gamepads.
	Open() error

	// Gamepads returns the gamepads that are connected now. It finds the
	// gamepads that connected and disconnected since the previous call.
	Gamepads() []Gamepad

	// Close stops the backend and releases its gamepads.
	Close() error
}

var backends = registry.Registry[Backend]{Package: "gamepad"}

// RegisterBackend makes a backend available to New. Backend packages usually
// call it from init, so applications only need a blank import. The factory
// returns a new Backend that is not open. RegisterBackend panics if name is
// empty, factory is nil, or name is already registered. These are mistakes in
// the program, not conditions to handle.
func RegisterBackend(name string, factory func() Backend) {
	if err := backends.Register(name, factory); err != nil {
		panic(err)
	}
}

// SetDefaultBackend selects the backend that New uses when Config.Backend is
// empty. Platform-selection packages such as input/gamepad/default normally
// call it. It panics for an empty name.
func SetDefaultBackend(name string) {
	if err := backends.SetDefault(name); err != nil {
		panic(err)
	}
}

// RegisteredBackends returns the registered backend names in sorted order.
func RegisteredBackends() []string {
	return backends.Names()
}

var errInputClosed = errors.New("gamepad: input is closed")

// Input reads the gamepads of the platform through a backend. The methods of
// an Input are safe for concurrent use.
type Input struct {
	mu       sync.Mutex
	backend  Backend
	isClosed bool
}

// New opens the selected backend and returns an Input that reads its
// gamepads. Import a backend package for its registration side effect, or
// import input/gamepad/default to select the platform default.
func New(config *Config) (*Input, error) {
	if config == nil {
		config = &Config{}
	}
	backend, err := backends.New(config.Backend)
	if err != nil {
		return nil, err
	}
	if err := backend.Open(); err != nil {
		return nil, err
	}
	return &Input{backend: backend}, nil
}

// Gamepads returns the gamepads that are connected now. Call it again to find
// gamepads that connect later: a gamepad that disconnects is not in the next
// result. After Close, Gamepads returns nil.
func (in *Input) Gamepads() []Gamepad {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.isClosed {
		return nil
	}
	return in.backend.Gamepads()
}

// Close stops the backend. The gamepads that the Input returned then report
// RestState. Close returns an error if the Input is already closed.
func (in *Input) Close() error {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.isClosed {
		return errInputClosed
	}
	in.isClosed = true
	return in.backend.Close()
}
