//go:build ignore

// Command maketrack writes track.ogg, the music that the example plays. The
// track is made here from square, triangle and noise waves, so it has no
// third-party rights: it has the license of GameKit.
//
// The track is one bar of intro, then four bars that repeat. At 120 beats in
// one minute, a bar is 2 seconds, so the repeated part starts at 2 seconds.
//
// It needs FFmpeg to encode the Ogg Vorbis file:
//
//	go run maketrack.go
package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
)

const (
	sampleRate = 24000

	// stepTime is the length of one step, a sixteenth note at 120 beats in
	// one minute, in seconds.
	stepTime     = 0.125
	stepsInBar   = 16
	introBars    = 1
	repeatedBars = 4
)

// note is a MIDI note number. Zero is a rest.
type note int

// chord holds the bass root and the lead melody of one bar. The melody has
// one note for each step.
type chord struct {
	bassRoot note
	melody   [stepsInBar]note
}

// bars is the repeated part of the track: A minor, F, C, G.
var bars = [repeatedBars]chord{
	{bassRoot: 45, melody: [stepsInBar]note{69, 0, 72, 0, 76, 0, 72, 0, 74, 0, 72, 71, 69, 0, 0, 0}},
	{bassRoot: 41, melody: [stepsInBar]note{65, 0, 69, 0, 72, 0, 69, 0, 72, 0, 74, 0, 72, 0, 69, 0}},
	{bassRoot: 48, melody: [stepsInBar]note{67, 0, 72, 0, 76, 0, 79, 0, 76, 0, 74, 0, 72, 0, 0, 0}},
	{bassRoot: 43, melody: [stepsInBar]note{71, 0, 74, 0, 79, 0, 74, 0, 71, 0, 74, 0, 76, 0, 0, 0}},
}

func main() {
	samples := renderTrack()
	if err := writeOgg("track.ogg", samples); err != nil {
		log.Fatal(err)
	}
}

// renderTrack returns the samples of the intro followed by the repeated part.
func renderTrack() []float64 {
	stepFrames := int(stepTime * sampleRate)
	totalSteps := (introBars + repeatedBars) * stepsInBar
	samples := make([]float64, totalSteps*stepFrames)
	noise := rand.New(rand.NewPCG(1, 2))

	for step := range totalSteps {
		out := samples[step*stepFrames : (step+1)*stepFrames]
		bar := step / stepsInBar
		stepInBar := step % stepsInBar

		if bar < introBars {
			addBass(out, bars[0].bassRoot, stepInBar)
			addDrums(out, stepInBar, noise)
			continue
		}

		current := bars[bar-introBars]
		addBass(out, current.bassRoot, stepInBar)
		addDrums(out, stepInBar, noise)
		addLead(out, current.melody[stepInBar])
	}
	return samples
}

// addBass adds a triangle wave that plays the root on the beat and the
// octave between beats.
func addBass(out []float64, root note, stepInBar int) {
	pitch := root
	if stepInBar%4 == 2 {
		pitch += 12
	}
	frequency := frequencyOf(pitch)
	for i := range out {
		phase := math.Mod(frequency*float64(i)/sampleRate, 1)
		triangle := 4*math.Abs(phase-0.5) - 1
		out[i] += 0.35 * triangle * envelope(i, len(out))
	}
}

// addLead adds a square wave with a duty cycle of one quarter for a note of
// one step. A pitch of zero is a rest.
func addLead(out []float64, pitch note) {
	if pitch == 0 {
		return
	}
	frequency := frequencyOf(pitch)
	for i := range out {
		phase := math.Mod(frequency*float64(i)/sampleRate, 1)
		square := -1.0
		if phase < 0.25 {
			square = 1
		}
		out[i] += 0.18 * square * envelope(i, len(out))
	}
}

// addDrums adds a kick on beats 1 and 3, a snare on beats 2 and 4, and a
// closed hi-hat on every other step.
func addDrums(out []float64, stepInBar int, noise *rand.Rand) {
	switch {
	case stepInBar%8 == 0:
		addKick(out)
	case stepInBar%8 == 4:
		addNoiseBurst(out, 0.35, 0.08, noise)
	case stepInBar%2 == 0:
		addNoiseBurst(out, 0.1, 0.02, noise)
	}
}

// addKick adds a sine wave that falls quickly in pitch.
func addKick(out []float64) {
	phase := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		frequency := 50 + 100*math.Exp(-t*40)
		phase += frequency / sampleRate
		out[i] += 0.6 * math.Sin(2*math.Pi*phase) * math.Exp(-t*18)
	}
}

// addNoiseBurst adds white noise that fades out over decayTime seconds.
func addNoiseBurst(out []float64, volume, decayTime float64, noise *rand.Rand) {
	for i := range out {
		t := float64(i) / sampleRate
		out[i] += volume * (2*noise.Float64() - 1) * math.Exp(-t/decayTime)
	}
}

// envelope returns a gain that fades in and out over 2 ms, so that notes do
// not click.
func envelope(frame, frameCount int) float64 {
	fadeFrames := float64(sampleRate) / 500
	return min(1, float64(frame)/fadeFrames, float64(frameCount-frame)/fadeFrames)
}

// frequencyOf returns the frequency of a MIDI note in hertz.
func frequencyOf(pitch note) float64 {
	return 440 * math.Pow(2, float64(pitch-69)/12)
}

// writeOgg encodes samples to an Ogg Vorbis file with FFmpeg. The FFmpeg
// Vorbis encoder needs two channels, so FFmpeg copies the mono samples to
// both.
func writeOgg(path string, samples []float64) error {
	pcm := make([]float32, len(samples))
	for i, sample := range samples {
		pcm[i] = float32(max(-1, min(1, sample)))
	}
	var input bytes.Buffer
	if err := binary.Write(&input, binary.LittleEndian, pcm); err != nil {
		return err
	}

	ffmpeg := exec.Command("ffmpeg", "-y", "-loglevel", "error",
		"-f", "f32le", "-ar", strconv.Itoa(sampleRate), "-ac", "1", "-i", "-",
		"-c:a", "vorbis", "-strict", "-2", "-ac", "2", path)
	ffmpeg.Stdin = &input
	ffmpeg.Stderr = os.Stderr
	return ffmpeg.Run()
}
