//go:build windows

package wasapi_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/audio/wasapi"
)

func waitForCalls(t *testing.T, calls *atomic.Int64, want int64) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for calls.Load() < want {
		if time.Now().After(deadline) {
			t.Fatalf("fill ran %d times in 2s, want %d or more", calls.Load(), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestDeviceCallsFillUntilClose(t *testing.T) {
	device := wasapi.New()
	var calls atomic.Int64
	err := device.Open(0, 0, func(out []float32) {
		calls.Add(1)
		clear(out)
	})
	if err != nil {
		t.Skipf("no output device: %v", err)
	}
	t.Logf("sample rate %d", device.SampleRate())
	if device.SampleRate() <= 0 {
		t.Errorf("SampleRate() = %d, want a positive rate", device.SampleRate())
	}
	waitForCalls(t, &calls, 10)

	if err := device.Suspend(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	suspended := calls.Load()
	time.Sleep(100 * time.Millisecond)
	if calls.Load() != suspended {
		t.Errorf("fill ran %d times after Suspend, want 0", calls.Load()-suspended)
	}

	if err := device.Resume(); err != nil {
		t.Fatal(err)
	}
	waitForCalls(t, &calls, suspended+5)

	if err := device.Close(); err != nil {
		t.Fatal(err)
	}
	closed := calls.Load()
	time.Sleep(100 * time.Millisecond)
	if calls.Load() != closed {
		t.Errorf("fill ran %d times after Close, want 0", calls.Load()-closed)
	}
}

func TestDeviceWithRequestedRate(t *testing.T) {
	device := wasapi.New()
	var calls atomic.Int64
	if err := device.Open(44100, 20*time.Millisecond, func(out []float32) {
		calls.Add(1)
		clear(out)
	}); err != nil {
		t.Skipf("no output device: %v", err)
	}
	defer device.Close()

	if device.SampleRate() != 44100 {
		t.Errorf("SampleRate() = %d, want 44100", device.SampleRate())
	}
	waitForCalls(t, &calls, 10)
}
