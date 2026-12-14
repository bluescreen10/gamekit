// Package null registers an audio backend that plays no sound. Use it for
// tests and for machines without an audio device:
//
//	import _ "github.com/bluescreen10/gamekit/audio/null"
//
//	mixer, err := audio.New(&audio.Config{Backend: null.BackendName})
//
// The registered device uses the output at the speed of real time, so
// Players end after the length of their streams. A test that must control
// the output uses New and Render instead.
package null

import (
	"errors"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/audio"
)

// BackendName is the name of the backend in the audio registry.
const BackendName = "null"

// DefaultSampleRate is the sample rate of a Device when Open gets zero.
const DefaultSampleRate = 48000

// tickTime is the time between two outputs of a Device that uses real time.
const tickTime = 10 * time.Millisecond

func init() {
	audio.RegisterBackend(BackendName, newRealTime)
}

// Device is an audio output device that plays no sound. The methods of a
// Device are safe for concurrent use.
type Device struct {
	isRealTime bool

	mu          sync.Mutex
	sampleRate  int
	fill        func(out []float32)
	isOpen      bool
	isSuspended bool

	// stop closes to stop the real-time goroutine, and stopped closes
	// when it has stopped.
	stop    chan struct{}
	stopped chan struct{}
}

// New returns a Device that gives output only when Render is called. Tests
// use it to control the output frame by frame.
func New() *Device {
	return &Device{}
}

// newRealTime returns a Device that uses the output at the speed of real
// time.
func newRealTime() audio.Device {
	return &Device{isRealTime: true}
}

// Open starts the device. A sampleRate of zero selects DefaultSampleRate.
// The device ignores latency.
func (d *Device) Open(sampleRate int, latency time.Duration, fill func(out []float32)) error {
	if sampleRate == 0 {
		sampleRate = DefaultSampleRate
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.isOpen {
		return errors.New("audio/null: device is already open")
	}
	d.sampleRate = sampleRate
	d.fill = fill
	d.isOpen = true
	d.startClock()
	return nil
}

// SampleRate returns the sample rate that Open selected.
func (d *Device) SampleRate() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sampleRate
}

// Suspend stops the output until Resume.
func (d *Device) Suspend() error {
	d.mu.Lock()
	d.isSuspended = true
	d.mu.Unlock()

	d.stopClock()
	return nil
}

// Resume starts the output again after Suspend.
func (d *Device) Resume() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.isSuspended = false
	d.startClock()
	return nil
}

// Close stops the device. After Close, Render returns silence.
func (d *Device) Close() error {
	d.mu.Lock()
	d.isOpen = false
	d.mu.Unlock()

	d.stopClock()
	return nil
}

// Render gets a number of frames from the Mixer and returns them as
// interleaved stereo samples. If the device is not open or is suspended,
// Render returns silence.
func (d *Device) Render(frames int) []float32 {
	out := make([]float32, frames*2)

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.isOpen && !d.isSuspended {
		d.fill(out)
	}
	return out
}

// startClock starts the real-time goroutine if the device uses real time
// and plays. The caller holds mu.
func (d *Device) startClock() {
	if !d.isRealTime || !d.isOpen || d.isSuspended || d.stop != nil {
		return
	}
	d.stop = make(chan struct{})
	d.stopped = make(chan struct{})
	go d.runClock(d.stop, d.stopped, d.sampleRate*int(tickTime)/int(time.Second))
}

// stopClock stops the real-time goroutine and waits until it has stopped.
func (d *Device) stopClock() {
	d.mu.Lock()
	stop, stopped := d.stop, d.stopped
	d.stop = nil
	d.stopped = nil
	d.mu.Unlock()

	if stop == nil {
		return
	}
	close(stop)
	<-stopped
}

// runClock renders the output of each tick until stop closes.
func (d *Device) runClock(stop, stopped chan struct{}, framesPerTick int) {
	defer close(stopped)

	ticker := time.NewTicker(tickTime)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			d.Render(framesPerTick)
		case <-stop:
			return
		}
	}
}
