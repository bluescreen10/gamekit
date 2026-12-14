// Command tone plays generated sounds through the default audio backend, to
// check the output by listening:
//
//  1. Three short beeps, one each 300ms.
//  2. Two beeps that overlap, a fifth apart.
//  3. A tone of 2 seconds from a Stream that moves from left to right.
package main

import (
	"io"
	"log"
	"math"
	"time"

	"github.com/bluescreen10/gamekit/audio"
	_ "github.com/bluescreen10/gamekit/audio/default"
)

const sampleRate = 48000

func main() {
	mixer, err := audio.New(nil)
	if err != nil {
		log.Fatal(err)
	}
	defer mixer.Close()
	log.Printf("output at %d Hz", mixer.SampleRate())

	beep := newBeep(880, 150*time.Millisecond)
	for range 3 {
		mixer.Play(beep)
		time.Sleep(300 * time.Millisecond)
	}

	time.Sleep(300 * time.Millisecond)
	mixer.Play(newBeep(440, 600*time.Millisecond))
	time.Sleep(200 * time.Millisecond)
	waitUntilDone(mixer.Play(newBeep(660, 600*time.Millisecond)))

	time.Sleep(300 * time.Millisecond)
	playSweep(mixer)
}

// newBeep returns a sine tone with a short fade at both ends, so that it does
// not click.
func newBeep(frequency float64, length time.Duration) *audio.Sound {
	frames := int(length.Seconds() * sampleRate)
	fadeFrames := sampleRate / 200
	samples := make([]float32, frames)
	for i := range samples {
		fade := min(1, float64(i)/float64(fadeFrames), float64(frames-i)/float64(fadeFrames))
		samples[i] = float32(0.3 * fade * math.Sin(2*math.Pi*frequency*float64(i)/sampleRate))
	}
	return audio.NewSound(audio.Format{SampleRate: sampleRate, Channels: 1}, samples)
}

// sine is a Stream that makes a sine tone for a number of frames.
type sine struct {
	frequency float64
	frame     int
	lastFrame int
}

func (s *sine) Format() audio.Format {
	return audio.Format{SampleRate: sampleRate, Channels: 1}
}

func (s *sine) Read(samples []float32) (int, error) {
	frames := 0
	for frames < len(samples) && s.frame < s.lastFrame {
		samples[frames] = float32(0.3 * math.Sin(2*math.Pi*s.frequency*float64(s.frame)/sampleRate))
		s.frame++
		frames++
	}
	if s.frame == s.lastFrame {
		return frames, io.EOF
	}
	return frames, nil
}

// playSweep plays a tone of 2 seconds and moves it from left to right.
func playSweep(mixer *audio.Mixer) {
	player, err := mixer.NewPlayer(&sine{frequency: 330, lastFrame: 2 * sampleRate})
	if err != nil {
		log.Fatal(err)
	}
	defer player.Close()

	player.SetPan(-1)
	player.Play()
	start := time.Now()
	for player.IsPlaying() {
		elapsed := time.Since(start).Seconds()
		player.SetPan(float32(min(1, elapsed-1)))
		time.Sleep(10 * time.Millisecond)
	}
}

// waitUntilDone waits until a Player stops.
func waitUntilDone(player *audio.Player) {
	for player.IsPlaying() {
		time.Sleep(10 * time.Millisecond)
	}
}
