package gpu

import "github.com/bluescreen10/gamekit/internal/registry"

// Config selects the GPU backend that New creates. An empty Backend uses the
// registered default. If no default exists, New uses the only registered
// backend.
type Config struct {
	// Backend is the name that the backend used with RegisterBackend.
	Backend string
}

// BackendFactory creates an independent GPU backend. The backend creates no
// device until its Init method runs.
type BackendFactory func() Backend

var backends = registry.Registry[Backend]{Package: "gpu"}

// RegisterBackend makes a backend available to New. Backend packages usually
// call it from init, so applications only need a blank import. RegisterBackend
// panics if name is empty, factory is nil, or name is already registered, as
// http.Handle does. These are mistakes in the program, not conditions to
// handle.
func RegisterBackend(name string, factory BackendFactory) {
	if err := backends.Register(name, factory); err != nil {
		panic(err)
	}
}

// SetDefaultBackend selects the backend that New uses when Config.Backend is
// empty. Platform-selection packages such as gpu/default normally call it. It
// panics for an empty name.
func SetDefaultBackend(name string) {
	if err := backends.SetDefault(name); err != nil {
		panic(err)
	}
}

// New creates the selected GPU backend. Import a backend package for its
// registration side effect, or import gpu/default to select the platform
// default. A nil config is equivalent to an empty Config.
func New(config *Config) (Backend, error) {
	name := ""
	if config != nil {
		name = config.Backend
	}
	return backends.New(name)
}

// RegisteredBackends returns the registered backend names in sorted order.
func RegisteredBackends() []string {
	return backends.Names()
}
