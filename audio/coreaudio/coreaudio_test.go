//go:build darwin && cgo

package coreaudio_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/audio/coreaudio"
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
	device := coreaudio.New()
	var calls atomic.Int64
	var frameCounts atomic.Int64
	err := device.Open(0, 0, func(out []float32) {
		calls.Add(1)
		frameCounts.Store(int64(len(out) / 2))
	})
	if err != nil {
		t.Skipf("no output device: %v", err)
	}
	if device.SampleRate() <= 0 {
		t.Errorf("SampleRate() = %d, want a positive rate", device.SampleRate())
	}

	waitForCalls(t, &calls, 5)
	if frameCounts.Load() < 256 {
		t.Errorf("fill got %d frames, want 256 or more", frameCounts.Load())
	}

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
	waitForCalls(t, &calls, suspended+3)

	if err := device.Close(); err != nil {
		t.Fatal(err)
	}
	closed := calls.Load()
	time.Sleep(100 * time.Millisecond)
	if calls.Load() != closed {
		t.Errorf("fill ran %d times after Close, want 0", calls.Load()-closed)
	}
}

func TestOpenTwiceFails(t *testing.T) {
	device := coreaudio.New()
	if err := device.Open(48000, 0, func(out []float32) {}); err != nil {
		t.Skipf("no output device: %v", err)
	}
	defer device.Close()

	if err := device.Open(48000, 0, func(out []float32) {}); err == nil {
		t.Error("second Open() = nil error, want an error")
	}
}
