package audiotest

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/audio"
)

// LoopbackVariable is the environment variable that enables loopback tests.
// A loopback test plays sound on the real output device, so it runs only
// when the variable is "1".
const LoopbackVariable = "GAMEKIT_AUDIO_LOOPBACK"

// Limits of a loopback test.
const (
	// MaximumLatency is the longest time from Play to the start of the
	// signal in the capture. It includes the latency of the capture.
	MaximumLatency = 500 * time.Millisecond

	// playbackLatency is the latency of the mixer. The test checks that the
	// backend plays the right samples, not that a computer keeps a short
	// buffer full. At 30ms, PulseAudio in a virtual machine missed samples
	// in 1 of 40 runs, and its own client pacat did too.
	playbackLatency = 100 * time.Millisecond

	// minimumCorrelation is the lowest correlation of the sweep that counts
	// as a match.
	minimumCorrelation = 0.9

	// frequencyTolerance is the largest error of a measured frequency, as a
	// fraction. A wrong sample rate gives a much larger error.
	frequencyTolerance = 0.01

	// maximumLeak is the largest level of a tone in the other channel, as a
	// fraction of its level in its own channel.
	maximumLeak = 0.02

	// maximumGlitch is the largest error of the steady tone from a sine, as
	// a fraction of its amplitude. A clean tone gives less than 0.001 after
	// conversion to 16-bit samples.
	maximumGlitch = 0.02

	// levelTolerance is the largest difference between the levels of two
	// tones of the same amplitude, as a fraction.
	levelTolerance = 0.1

	// minimumGain is the lowest ratio of the captured level to the played
	// level. A lower gain is a muted or almost muted output.
	minimumGain = 0.05

	// edgeDuration is the time that the checks skip at each edge of a
	// section, where the fades are and where the alignment is not exact.
	edgeDuration = 20 * time.Millisecond

	// waitTimeout is the longest time that the test waits for the capture.
	waitTimeout = 10 * time.Second
)

// Capture records what the system plays.
type Capture interface {
	// SampleRate returns the number of frames in one second of the
	// capture.
	SampleRate() int

	// FrameCount returns the number of frames that the capture recorded
	// since it started. The test calls it while the signal plays, so it
	// must not copy the samples.
	FrameCount() int

	// Samples returns a copy of the interleaved stereo samples that the
	// capture recorded since it started.
	Samples() []float32

	// Close stops the capture.
	Close() error
}

// TestLoopback plays the test signal through the mixer on a backend and
// checks the signal in a capture of the system output. startCapture starts
// the capture. TestLoopback skips the test if LoopbackVariable is not "1".
func TestLoopback(t *testing.T, backendName string, startCapture func() (Capture, error)) {
	if os.Getenv(LoopbackVariable) != "1" {
		t.Skipf("set %s=1 to play sound on the output device", LoopbackVariable)
	}

	capture := openCapture(t, startCapture)
	mixer := openMixer(t, backendName)
	playStart := playSignal(t, mixer, capture)

	recording := waitForSignal(t, capture, playStart)
	signal := locateSignal(t, recording, capture.SampleRate())

	layout := NewLayout(capture.SampleRate())
	leftLevel := checkSideTone(t, "left tone", sectionSamples(signal, layout.LeftTone, layout), 0, LeftFrequency,
		layout.SampleRate)
	rightLevel := checkSideTone(t, "right tone", sectionSamples(signal, layout.RightTone, layout), 1,
		RightFrequency, layout.SampleRate)
	checkSteadyTone(t, sectionSamples(signal, layout.SteadyTone, layout), leftLevel, rightLevel, layout.SampleRate)
}

// openCapture starts the capture and waits until it records.
func openCapture(t *testing.T, startCapture func() (Capture, error)) Capture {
	t.Helper()
	capture, err := startCapture()
	if err != nil {
		t.Fatalf("start capture: %v", err)
	}
	t.Cleanup(func() {
		capture.Close()
	})

	waitForFrames(t, capture, capture.SampleRate()/20)
	return capture
}

// openMixer opens a Mixer on the backend at the native rate of the device.
func openMixer(t *testing.T, backendName string) *audio.Mixer {
	t.Helper()
	mixer, err := audio.New(&audio.Config{Backend: backendName, Latency: playbackLatency})
	if err != nil {
		t.Fatalf("audio.New(%q): %v", backendName, err)
	}
	t.Cleanup(func() {
		mixer.Close()
	})
	return mixer
}

// playSignal plays the test signal at the rate of the mixer. It returns the
// number of frames that the capture had when the signal started to play.
func playSignal(t *testing.T, mixer *audio.Mixer, capture Capture) (playStart int) {
	t.Helper()
	rate := mixer.SampleRate()
	sound := audio.NewSound(audio.Format{SampleRate: rate, Channels: 2}, Signal(rate))
	t.Logf("mixer rate %d Hz, capture rate %d Hz", rate, capture.SampleRate())

	playStart = capture.FrameCount()
	mixer.Play(sound)
	return playStart
}

// waitForSignal waits until the capture has the whole signal, after the
// longest latency. It returns the samples from playStart.
func waitForSignal(t *testing.T, capture Capture, playStart int) []float32 {
	t.Helper()
	rate := capture.SampleRate()
	latencyFrames := int(int64(rate) * int64(MaximumLatency) / int64(time.Second))
	waitForFrames(t, capture, playStart+latencyFrames+NewLayout(rate).FrameCount())
	return capture.Samples()[playStart*2:]
}

// waitForFrames waits until the capture has a number of frames. It polls
// FrameCount: a copy of the samples at each poll makes enough garbage to delay
// the device, and a device that is late misses samples.
func waitForFrames(t *testing.T, capture Capture, frameCount int) {
	t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for {
		recorded := capture.FrameCount()
		if recorded >= frameCount {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("capture has %d frames after %v, want %d", recorded, waitTimeout, frameCount)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// locateSignal finds the sweep in the recording and checks the latency. It
// returns the recording from the start of the signal.
func locateSignal(t *testing.T, recording []float32, sampleRate int) []float32 {
	t.Helper()
	start, correlation := Locate(Mono(recording), Sweep(sampleRate))
	if correlation < minimumCorrelation {
		t.Fatalf("sweep not found in the capture: best correlation %.3f, want %.2f or more", correlation,
			minimumCorrelation)
	}

	latency := time.Duration(start) * time.Second / time.Duration(sampleRate)
	t.Logf("sweep found after %v, correlation %.4f", latency, correlation)
	if latency > MaximumLatency {
		t.Errorf("latency = %v, want %v or less", latency, MaximumLatency)
	}
	return recording[start*2:]
}

// sectionSamples returns the stereo samples of a section, without its edges.
func sectionSamples(signal []float32, section Section, layout Layout) []float32 {
	edge := int(int64(layout.SampleRate) * int64(edgeDuration) / int64(time.Second))
	return signal[(section.Start+edge)*2 : (section.End-edge)*2]
}

// checkSideTone checks a tone that plays in one channel only. It returns the
// level of the tone.
func checkSideTone(t *testing.T, name string, stereo []float32, channel int, frequency float64,
	sampleRate int) float64 {
	t.Helper()
	tone := Channel(stereo, channel)
	other := Channel(stereo, 1-channel)

	checkFrequency(t, name, tone, frequency, sampleRate)
	level, leak := RMS(tone), RMS(other)
	if leak > maximumLeak*level {
		t.Errorf("%s: level %.4f in the other channel, want %.4f or less", name, leak, maximumLeak*level)
	}
	return level
}

// checkSteadyTone checks the tone in both channels: its frequency, its
// level, and that it has no interruptions.
func checkSteadyTone(t *testing.T, stereo []float32, leftLevel, rightLevel float64, sampleRate int) {
	t.Helper()
	playedLevel := Amplitude / math.Sqrt2
	sides := []struct {
		name      string
		channel   int
		sideLevel float64
	}{
		{"steady tone, left", 0, leftLevel},
		{"steady tone, right", 1, rightLevel},
	}

	for _, side := range sides {
		tone := Channel(stereo, side.channel)
		checkFrequency(t, side.name, tone, SteadyFrequency, sampleRate)

		level := RMS(tone)
		t.Logf("%s: gain %.3f", side.name, level/playedLevel)
		if level < minimumGain*playedLevel {
			t.Errorf("%s: level %.4f, want %.4f or more", side.name, level, minimumGain*playedLevel)
		}
		if math.Abs(level-side.sideLevel) > levelTolerance*level {
			t.Errorf("%s: level %.4f, but the side tone has %.4f", side.name, level, side.sideLevel)
		}

		if glitch := LargestGlitch(tone, SteadyFrequency, sampleRate); glitch > maximumGlitch {
			t.Errorf("%s: largest glitch %.4f of the amplitude, want %.2f or less", side.name, glitch,
				maximumGlitch)
		}
	}
}

// checkFrequency checks that samples hold a tone at a frequency.
func checkFrequency(t *testing.T, name string, samples []float32, frequency float64, sampleRate int) {
	t.Helper()
	measured := Frequency(samples, sampleRate)
	if math.Abs(measured-frequency) > frequencyTolerance*frequency {
		t.Errorf("%s: frequency %.2f Hz, want %.0f Hz", name, measured, frequency)
	}
}
