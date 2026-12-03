package gpu_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bluescreen10/gamekit/gpu"
)

// The registry tests only select backends. They never call their methods.
type registryBackend struct {
	gpu.Backend
	name string
}

func registryFactory(name string) gpu.BackendFactory {
	return func() gpu.Backend {
		return &registryBackend{name: name}
	}
}

func TestBackendRegistration(t *testing.T) {
	t.Cleanup(gpu.IsolateRegistry())
	gpu.RegisterBackend("registry-one", registryFactory("one"))
	selected, err := gpu.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	if name := selected.(*registryBackend).name; name != "one" {
		t.Fatalf("New(nil) with one backend = %q, want one", name)
	}

	gpu.RegisterBackend("registry-two", registryFactory("two"))
	if _, err := gpu.New(nil); err == nil || !strings.Contains(err.Error(), "multiple backends") {
		t.Fatalf("New(nil) error = %v, want a multiple-backends error", err)
	}

	selected, err = gpu.New(&gpu.Config{Backend: "registry-one"})
	if err != nil {
		t.Fatal(err)
	}
	if name := selected.(*registryBackend).name; name != "one" {
		t.Fatalf("New(registry-one) = %q, want one", name)
	}

	gpu.SetDefaultBackend("registry-two")
	selected, err = gpu.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	if name := selected.(*registryBackend).name; name != "two" {
		t.Fatalf("New(nil) with default = %q, want two", name)
	}

	names := gpu.RegisteredBackends()
	if !slices.Contains(names, "registry-one") || !slices.Contains(names, "registry-two") {
		t.Fatalf("RegisteredBackends() = %v, want registry-one and registry-two", names)
	}

	mustPanic(t, func() {
		gpu.RegisterBackend("registry-one", registryFactory("one"))
	})
}

func TestNewRejectsUnknownBackend(t *testing.T) {
	t.Cleanup(gpu.IsolateRegistry())
	_, err := gpu.New(&gpu.Config{Backend: "registry-missing"})
	if err == nil || !strings.Contains(err.Error(), `backend "registry-missing" is not registered`) {
		t.Fatalf("New() error = %v, want a missing-backend error", err)
	}
}
