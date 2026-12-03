package test

import "github.com/bluescreen10/gamekit/gpu"

// BackendName identifies the test backend in the gpu registry.
const BackendName = "test"

func init() {
	gpu.RegisterBackend(BackendName, func() gpu.Backend {
		return New()
	})
}
