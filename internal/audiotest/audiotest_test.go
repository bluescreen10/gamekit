package audiotest_test

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/internal/audiotest"
)

const sampleRate = 48000

// sine returns a mono sine tone.
func sine(frequency float64, frameCount int) []float32 {
	samples := make([]float32, frameCount)
	for i := range samples {
		samples[i] = float32(0.5 * math.Sin(2*math.Pi*frequency*float64(i)/sampleRate))
	}
	return samples
}

func TestLocateFindsTheSweepAtAnyLevel(t *testing.T) {
	sweep := audiotest.Sweep(sampleRate)
	samples := make([]float32, 10000+len(sweep)+5000)
	for i, value := range sweep {
		samples[10000+i] = 0.3 * value
	}

	start, correlation := audiotest.Locate(samples, sweep)

	if start != 10000 || correlation < 0.999 {
		t.Errorf("Locate() = %d, %.4f, want 10000 and a correlation of 0.999 or more", start, correlation)
	}
}

func TestLocateDoesNotMatchATone(t *testing.T) {
	samples := sine(1000, sampleRate)

	_, correlation := audiotest.Locate(samples, audiotest.Sweep(sampleRate))

	if correlation > 0.5 {
		t.Errorf("Locate() correlation = %.4f for a tone, want 0.5 or less", correlation)
	}
}

func TestFrequencyOfATone(t *testing.T) {
	got := audiotest.Frequency(sine(440, sampleRate*3/10), sampleRate)

	if math.Abs(got-440) > 0.01 {
		t.Errorf("Frequency() = %.4f, want 440", got)
	}
}

func TestLargestGlitch(t *testing.T) {
	tests := []struct {
		name    string
		damage  func(samples []float32) []float32
		atLeast float64
		atMost  float64
	}{
		{"clean tone", func(samples []float32) []float32 { return samples }, 0, 1e-4},
		{"lost buffer", func(samples []float32) []float32 {
			clear(samples[10000:10048])
			return samples
		}, 0.5, math.Inf(1)},
		{"repeated buffer", func(samples []float32) []float32 {
			return append(samples[:10250:10250], samples[10000:]...)
		}, 0.1, math.Inf(1)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			samples := test.damage(sine(1000, sampleRate))

			got := audiotest.LargestGlitch(samples, 1000, sampleRate)

			if got < test.atLeast || got > test.atMost {
				t.Errorf("LargestGlitch() = %.6f, want between %g and %g", got, test.atLeast, test.atMost)
			}
		})
	}
}

func TestSignalPutsEachToneInItsChannels(t *testing.T) {
	signal := audiotest.Signal(sampleRate)
	layout := audiotest.NewLayout(sampleRate)
	part := func(section audiotest.Section) []float32 {
		return signal[section.Start*2 : section.End*2]
	}

	tones := []struct {
		name            string
		section         audiotest.Section
		frequency       float64
		isLeft, isRight bool
	}{
		{"left tone", layout.LeftTone, audiotest.LeftFrequency, true, false},
		{"right tone", layout.RightTone, audiotest.RightFrequency, false, true},
		{"steady tone", layout.SteadyTone, audiotest.SteadyFrequency, true, true},
	}
	for _, tone := range tones {
		for channel, isPlaying := range []bool{tone.isLeft, tone.isRight} {
			samples := audiotest.Channel(part(tone.section), channel)
			frequency := audiotest.Frequency(samples, sampleRate)
			switch {
			case isPlaying && math.Abs(frequency-tone.frequency) > 0.5:
				t.Errorf("%s, channel %d: frequency %.2f, want %.0f", tone.name, channel, frequency, tone.frequency)
			case !isPlaying && audiotest.RMS(samples) != 0:
				t.Errorf("%s, channel %d: level %.4f, want silence", tone.name, channel, audiotest.RMS(samples))
			}
		}
	}

	start, correlation := audiotest.Locate(audiotest.Mono(signal), audiotest.Sweep(sampleRate))
	if start != layout.Sweep.Start || correlation < 0.999 {
		t.Errorf("Locate(signal) = %d, %.4f, want %d", start, correlation, layout.Sweep.Start)
	}
}

// fakeSystem is the sound system of a computer. Each 10 ms, it takes the
// output of the open device, or silence, and records it, as the monitor of
// a sound server does.
type fakeSystem struct {
	mu      sync.Mutex
	fill    func(out []float32)
	samples []float32
	stop    chan struct{}
	stopped chan struct{}
}

// fakeSystemTick is the time between two outputs of a fakeSystem.
const fakeSystemTick = 10 * time.Millisecond

func startFakeSystem() *fakeSystem {
	system := &fakeSystem{stop: make(chan struct{}), stopped: make(chan struct{})}
	go system.run()
	return system
}

func (s *fakeSystem) run() {
	defer close(s.stopped)
	ticker := time.NewTicker(fakeSystemTick)
	defer ticker.Stop()
	out := make([]float32, sampleRate/100*2)
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
		}
		s.mu.Lock()
		clear(out)
		if s.fill != nil {
			s.fill(out)
		}
		s.samples = append(s.samples, out...)
		s.mu.Unlock()
	}
}

func (s *fakeSystem) setFill(fill func(out []float32)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fill = fill
}

func (s *fakeSystem) SampleRate() int {
	return sampleRate
}

func (s *fakeSystem) FrameCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.samples) / 2
}

func (s *fakeSystem) Samples() []float32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]float32{}, s.samples...)
}

func (s *fakeSystem) Close() error {
	close(s.stop)
	<-s.stopped
	return nil
}

// fakeDevice is an audio.Device that plays on a fakeSystem.
type fakeDevice struct {
	system *fakeSystem
}

func (d *fakeDevice) Open(sampleRate int, latency time.Duration, fill func(out []float32)) error {
	d.system.setFill(fill)
	return nil
}

func (d *fakeDevice) SampleRate() int {
	return sampleRate
}

func (d *fakeDevice) Suspend() error {
	return nil
}

func (d *fakeDevice) Resume() error {
	return nil
}

func (d *fakeDevice) Close() error {
	d.system.setFill(nil)
	return nil
}

func TestLoopbackPassesOnACleanOutput(t *testing.T) {
	t.Setenv(audiotest.LoopbackVariable, "1")
	var system *fakeSystem
	audio.RegisterBackend("fake", func() audio.Device {
		return &fakeDevice{system: system}
	})

	audiotest.TestLoopback(t, "fake", func() (audiotest.Capture, error) {
		system = startFakeSystem()
		return system, nil
	})
}
