//go:build cgo && (darwin || linux || windows)

package defaultgamekit_test

import (
	"testing"

	_ "github.com/bluescreen10/gamekit/default"
	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/ui"
)

// The import registers a default backend for each subsystem.
func TestRegistersAllSubsystems(t *testing.T) {
	if _, err := ui.New(nil); err != nil {
		t.Errorf("ui.New(nil): %v", err)
	}
	if _, err := gpu.New(nil); err != nil {
		t.Errorf("gpu.New(nil): %v", err)
	}
}
