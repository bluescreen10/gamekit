package gpu_test

import "testing"

// TestDeviceOutlivesAnotherUser: the backend is one instance that all its users
// share. So the Destroy of one user must leave the device working for the
// others. An example is two renderers in one process, with one of them closed.
// After that, the shared backend still runs a compute pipeline and reads back
// what it wrote.
func TestDeviceOutlivesAnotherUser(t *testing.T) {
	b := testBackend(t)
	if err := b.Init(); err != nil {
		t.Fatalf("second Init: %v", err)
	}
	b.Destroy()

	got := readComputeConstants(t, nil)
	want := shaderConstants{enabled: 0, offset: -3, count: 7, scale: 0.5}
	if got != want {
		t.Errorf("after another user's Destroy, constants = %+v, want %+v", got, want)
	}
}

func TestBackendReinitializes(t *testing.T) {
	b := testBackend(t)
	b.Destroy()
	if err := b.Init(); err != nil {
		backendErr = err
		t.Fatalf("Init after final Destroy: %v", err)
	}

	got := readComputeConstants(t, nil)
	want := shaderConstants{enabled: 0, offset: -3, count: 7, scale: 0.5}
	if got != want {
		t.Fatalf("after reinitialization, constants = %+v, want %+v", got, want)
	}
}
