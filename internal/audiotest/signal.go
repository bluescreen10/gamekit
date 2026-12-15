// Package audiotest checks that an audio backend plays what the mixer gives
// it. A loopback test plays a known signal on a real device, captures what
// the system plays, and measures the capture.
package audiotest

import (
	"math"
	"time"
)

// The parts of the test signal, in the order that they play. Silence
// separates the parts, so that the parts do not overlap in a capture.
const (
	// SweepDuration is the length of the sweep that marks the start of the
	// signal. A sweep has one clear match in a capture.
	SweepDuration = 200 * time.Millisecond

	// GapDuration is the length of the silence between two parts.
	GapDuration = 100 * time.Millisecond

	// SideToneDuration is the length of the tone in one channel.
	SideToneDuration = 300 * time.Millisecond

	// SteadyToneDuration is the length of the tone in both channels, which
	// shows interruptions of the output.
	SteadyToneDuration = 1500 * time.Millisecond
)

// The frequencies and the level of the test signal. Each tone has its own
// frequency, so that a capture shows which part it is.
const (
	SweepStartFrequency = 500.0
	SweepEndFrequency   = 4000.0
	LeftFrequency       = 440.0
	RightFrequency      = 660.0
	SteadyFrequency     = 1000.0

	// Amplitude is the peak value of each part. It leaves headroom, so that
	// the system does not clip the signal.
	Amplitude = 0.5
)

// fadeDuration is the length of the fade at the edges of each part. A part
// that starts at full level makes a click.
const fadeDuration = 5 * time.Millisecond

// Section is a range of frames in a signal, from Start to End.
type Section struct {
	Start int
	End   int
}

// Layout gives the sections of the test signal at a sample rate.
type Layout struct {
	SampleRate int

	Sweep      Section
	LeftTone   Section
	RightTone  Section
	SteadyTone Section
}

// NewLayout returns the sections of the test signal at a sample rate.
func NewLayout(sampleRate int) Layout {
	frames := func(d time.Duration) int {
		return int(int64(sampleRate) * int64(d) / int64(time.Second))
	}
	layout := Layout{SampleRate: sampleRate}

	next := 0
	place := func(d time.Duration) Section {
		section := Section{Start: next, End: next + frames(d)}
		next = section.End + frames(GapDuration)
		return section
	}
	layout.Sweep = place(SweepDuration)
	layout.LeftTone = place(SideToneDuration)
	layout.RightTone = place(SideToneDuration)
	layout.SteadyTone = place(SteadyToneDuration)
	return layout
}

// FrameCount returns the number of frames in the signal.
func (l Layout) FrameCount() int {
	return l.SteadyTone.End
}

// Signal returns the test signal at a sample rate, as interleaved stereo
// samples.
func Signal(sampleRate int) []float32 {
	layout := NewLayout(sampleRate)
	samples := make([]float32, layout.FrameCount()*2)

	sweep := Sweep(sampleRate)
	for i, value := range sweep {
		samples[(layout.Sweep.Start+i)*2] = value
		samples[(layout.Sweep.Start+i)*2+1] = value
	}
	writeTone(samples, layout.LeftTone, LeftFrequency, sampleRate, true, false)
	writeTone(samples, layout.RightTone, RightFrequency, sampleRate, false, true)
	writeTone(samples, layout.SteadyTone, SteadyFrequency, sampleRate, true, true)
	return samples
}

// Sweep returns the sweep that starts the test signal, as mono samples. A
// loopback test searches a capture for it.
func Sweep(sampleRate int) []float32 {
	frameCount := int(int64(sampleRate) * int64(SweepDuration) / int64(time.Second))
	duration := SweepDuration.Seconds()
	rate := float64(sampleRate)

	sweep := make([]float32, frameCount)
	for i := range sweep {
		t := float64(i) / rate
		// The phase of a linear sweep is the integral of its frequency.
		phase := 2 * math.Pi * (SweepStartFrequency*t + (SweepEndFrequency-SweepStartFrequency)*t*t/(2*duration))
		sweep[i] = float32(Amplitude * fade(i, frameCount, sampleRate) * math.Sin(phase))
	}
	return sweep
}

// writeTone writes a sine tone into the selected channels of a section.
func writeTone(samples []float32, section Section, frequency float64, sampleRate int, isLeft, isRight bool) {
	frameCount := section.End - section.Start
	for i := range frameCount {
		phase := 2 * math.Pi * frequency * float64(i) / float64(sampleRate)
		value := float32(Amplitude * fade(i, frameCount, sampleRate) * math.Sin(phase))
		frame := (section.Start + i) * 2
		if isLeft {
			samples[frame] = value
		}
		if isRight {
			samples[frame+1] = value
		}
	}
}

// fade returns the gain of frame i of a part: it rises at the start of the
// part and falls at its end.
func fade(i, frameCount, sampleRate int) float64 {
	fadeFrames := int(int64(sampleRate) * int64(fadeDuration) / int64(time.Second))
	switch {
	case i < fadeFrames:
		return float64(i) / float64(fadeFrames)
	case i >= frameCount-fadeFrames:
		return float64(frameCount-1-i) / float64(fadeFrames)
	}
	return 1
}
