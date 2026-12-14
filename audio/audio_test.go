package audio_test

import (
	"errors"
	"io"
	"math"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/audio/null"
)

// testRate is the sample rate of most tests. At 1000 frames in one second,
// one frame is one millisecond.
const testRate = 1000

func newTestMixer(t *testing.T, sampleRate int) (*audio.Mixer, *null.Device) {
	t.Helper()
	device := null.New()
	mixer, err := audio.OpenDevice(device, &audio.Config{SampleRate: sampleRate})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		mixer.Close()
	})
	return mixer, device
}

func monoSound(sampleRate int, samples ...float32) *audio.Sound {
	return audio.NewSound(audio.Format{SampleRate: sampleRate, Channels: 1}, samples)
}

// stereo returns the stereo output of mono samples on both channels.
func stereo(samples ...float32) []float32 {
	out := make([]float32, 0, len(samples)*2)
	for _, sample := range samples {
		out = append(out, sample, sample)
	}
	return out
}

func assertSamples(t *testing.T, got, want []float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d samples %v, want %d samples %v", len(got), got, len(want), want)
	}
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 1e-6 {
			t.Fatalf("got %v, want %v (sample %d differs)", got, want, i)
		}
	}
}

func TestPlayWritesTheSamplesOfASound(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	sound := audio.NewSound(audio.Format{SampleRate: testRate, Channels: 2}, []float32{0.1, 0.2, 0.3, 0.4})

	mixer.Play(sound)

	assertSamples(t, device.Render(3), []float32{0.1, 0.2, 0.3, 0.4, 0, 0})
}

func TestMonoPlaysOnBothChannels(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)

	mixer.Play(monoSound(testRate, 0.1, 0.2))

	assertSamples(t, device.Render(2), stereo(0.1, 0.2))
}

func TestOverlappingPlaysAdd(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	sound := monoSound(testRate, 0.1, 0.2, 0.3)

	mixer.Play(sound)
	device.Render(1)
	mixer.Play(sound)

	assertSamples(t, device.Render(3), stereo(0.2+0.1, 0.3+0.2, 0.3))
}

func TestPlayerStopsAtTheEnd(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player := mixer.Play(monoSound(testRate, 0.1, 0.2, 0.3))

	assertSamples(t, device.Render(5), stereo(0.1, 0.2, 0.3, 0, 0))

	if player.IsPlaying() {
		t.Error("IsPlaying() = true after the end, want false")
	}
	if player.Position() != player.Duration() || player.Duration() != 3*time.Millisecond {
		t.Errorf("Position() = %v, Duration() = %v, want both 3ms", player.Position(), player.Duration())
	}
}

func TestPlayAfterTheEndStartsAgain(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player := mixer.Play(monoSound(testRate, 0.1, 0.2))
	device.Render(3)

	player.Play()

	assertSamples(t, device.Render(2), stereo(0.1, 0.2))
}

func TestLoopStartsAgainAtTheLoopStart(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player, err := mixer.NewPlayer(monoSound(testRate, 0.1, 0.2, 0.3, 0.4).Stream())
	if err != nil {
		t.Fatal(err)
	}
	if err := player.SetLoop(true); err != nil {
		t.Fatal(err)
	}
	if err := player.SetLoopStart(2 * time.Millisecond); err != nil {
		t.Fatal(err)
	}

	player.Play()

	assertSamples(t, device.Render(8), stereo(0.1, 0.2, 0.3, 0.4, 0.3, 0.4, 0.3, 0.4))
	if !player.IsPlaying() {
		t.Error("IsPlaying() = false for a loop, want true")
	}
}

func TestLoopOfAnEmptySoundEnds(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player, err := mixer.NewPlayer(monoSound(testRate).Stream())
	if err != nil {
		t.Fatal(err)
	}
	player.SetLoop(true)

	player.Play()
	device.Render(4)

	if player.IsPlaying() {
		t.Error("IsPlaying() = true for a loop with no frames, want false")
	}
}

func TestVolumeAndPan(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	sound := monoSound(testRate, 0.8)

	player := mixer.Play(sound)
	player.SetVolume(0.5)
	player.SetPan(0.5)

	assertSamples(t, device.Render(1), []float32{0.2, 0.4})

	mixer.SetVolume(0.5)
	player = mixer.Play(sound)
	player.SetPan(-1)

	assertSamples(t, device.Render(1), []float32{0.4, 0})
}

func TestOutputIsClamped(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	sound := monoSound(testRate, 0.75, -0.75)

	mixer.Play(sound)
	mixer.Play(sound)

	assertSamples(t, device.Render(2), stereo(1, -1))
}

func TestSeekStopAndPosition(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player := mixer.Play(monoSound(testRate, 0.1, 0.2, 0.3, 0.4))

	if err := player.Seek(2 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	assertSamples(t, device.Render(1), stereo(0.3))
	if player.Position() != 3*time.Millisecond {
		t.Errorf("Position() = %v, want 3ms", player.Position())
	}

	player.Stop()
	if player.IsPlaying() || player.Position() != 0 {
		t.Errorf("after Stop: IsPlaying() = %v, Position() = %v; want false, 0", player.IsPlaying(), player.Position())
	}
	assertSamples(t, device.Render(1), stereo(0))

	player.Play()
	assertSamples(t, device.Render(1), stereo(0.1))
}

func TestPauseKeepsThePosition(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player := mixer.Play(monoSound(testRate, 0.1, 0.2, 0.3))
	device.Render(1)

	player.Pause()
	assertSamples(t, device.Render(1), stereo(0))
	player.Play()

	assertSamples(t, device.Render(2), stereo(0.2, 0.3))
}

func TestStreamIsResampledToTheMixerRate(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)

	mixer.Play(monoSound(testRate/2, 0, 0.2, 0.4))

	assertSamples(t, device.Render(7), stereo(0, 0.1, 0.2, 0.3, 0.4, 0.4, 0))
}

// countingStream makes the samples 1, 2, 3... divided by 10000, at the test
// rate. It does not implement io.Seeker.
type countingStream struct {
	frame     int
	lastFrame int
	isClosed  bool
}

func (s *countingStream) Format() audio.Format {
	return audio.Format{SampleRate: testRate, Channels: 1}
}

func (s *countingStream) Read(samples []float32) (int, error) {
	frames := 0
	for frames < len(samples) && s.frame < s.lastFrame {
		s.frame++
		samples[frames] = float32(s.frame) / 10000
		frames++
	}
	if s.frame == s.lastFrame {
		return frames, io.EOF
	}
	return frames, nil
}

func (s *countingStream) Close() error {
	s.isClosed = true
	return nil
}

// renderSound renders output until it has a number of frames that are not
// silent, and returns their left channel. The read-ahead goroutine can make
// the first outputs silent.
func renderSound(t *testing.T, device *null.Device, frames int) []float32 {
	t.Helper()
	var sound []float32
	deadline := time.Now().Add(5 * time.Second)
	for len(sound) < frames {
		if time.Now().After(deadline) {
			t.Fatalf("got %d frames that are not silent, want %d", len(sound), frames)
		}
		out := device.Render(16)
		for i := 0; i < len(out); i += 2 {
			if out[i] != 0 && len(sound) < frames {
				sound = append(sound, out[i])
			}
		}
		time.Sleep(time.Millisecond)
	}
	return sound
}

func TestStreamPlaysThroughReadAhead(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	stream := &countingStream{lastFrame: 3000}
	player, err := mixer.NewPlayer(stream)
	if err != nil {
		t.Fatal(err)
	}

	player.Play()
	got := renderSound(t, device, 3000)

	for i, sample := range got {
		if want := float32(i+1) / 10000; sample != want {
			t.Fatalf("frame %d = %v, want %v", i, sample, want)
		}
	}
	device.Render(16)
	if player.IsPlaying() {
		t.Error("IsPlaying() = true after the end of the stream, want false")
	}
	if err := player.Close(); err != nil || !stream.isClosed {
		t.Errorf("Close() = %v and the stream is closed = %v, want nil and true", err, stream.isClosed)
	}
}

func TestStreamWithoutSeekerCannotSeek(t *testing.T) {
	mixer, _ := newTestMixer(t, testRate)
	player, err := mixer.NewPlayer(&countingStream{lastFrame: 10})
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()

	if err := player.Seek(0); !errors.Is(err, audio.ErrNotSeekable) {
		t.Errorf("Seek() = %v, want ErrNotSeekable", err)
	}
	if err := player.SetLoop(true); !errors.Is(err, audio.ErrNotSeekable) {
		t.Errorf("SetLoop(true) = %v, want ErrNotSeekable", err)
	}
	if err := player.SetLoop(false); err != nil {
		t.Errorf("SetLoop(false) = %v, want nil", err)
	}
	if player.Duration() != 0 {
		t.Errorf("Duration() = %v, want 0", player.Duration())
	}
}

// seekableStream hides the type of a Sound stream, so that the Player uses
// a read-ahead goroutine for it.
type seekableStream struct {
	audio.Stream
	io.Seeker
}

func newSeekableStream(sound *audio.Sound) seekableStream {
	stream := sound.Stream()
	return seekableStream{Stream: stream, Seeker: stream.(io.Seeker)}
}

func TestSeekThroughReadAhead(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	samples := make([]float32, 5000)
	for i := range samples {
		samples[i] = float32(i+1) / 10000
	}
	player, err := mixer.NewPlayer(newSeekableStream(monoSound(testRate, samples...)))
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()
	if player.Duration() != 5*time.Second {
		t.Errorf("Duration() = %v, want 5s", player.Duration())
	}

	player.Play()
	renderSound(t, device, 10)
	if err := player.Seek(4 * time.Second); err != nil {
		t.Fatal(err)
	}
	got := renderSound(t, device, 10)

	for i, sample := range got {
		if want := float32(4000+i+1) / 10000; sample != want {
			t.Fatalf("frame %d after Seek = %v, want %v", i, sample, want)
		}
	}
}

func TestLoopThroughReadAhead(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	player, err := mixer.NewPlayer(newSeekableStream(monoSound(testRate, 0.1, 0.2, 0.3)))
	if err != nil {
		t.Fatal(err)
	}
	defer player.Close()
	player.SetLoop(true)
	player.SetLoopStart(time.Millisecond)

	player.Play()
	got := renderSound(t, device, 7)

	assertSamples(t, got, []float32{0.1, 0.2, 0.3, 0.2, 0.3, 0.2, 0.3})
}

func TestLoadReadsTheStream(t *testing.T) {
	sound, err := audio.Load(&countingStream{lastFrame: 5000})
	if err != nil {
		t.Fatal(err)
	}
	if sound.Duration() != 5*time.Second {
		t.Errorf("Duration() = %v, want 5s", sound.Duration())
	}
}

func TestClosedMixerDoesNotPlay(t *testing.T) {
	mixer, device := newTestMixer(t, testRate)
	streamed, err := mixer.NewPlayer(&countingStream{lastFrame: 10})
	if err != nil {
		t.Fatal(err)
	}

	mixer.Close()
	player := mixer.Play(monoSound(testRate, 0.1))

	if player.IsPlaying() {
		t.Error("IsPlaying() = true on a closed Mixer, want false")
	}
	assertSamples(t, device.Render(1), stereo(0))
	if _, err := mixer.NewPlayer(&countingStream{}); err == nil {
		t.Error("NewPlayer() on a closed Mixer = nil error, want an error")
	}
	streamed.Play()
	if streamed.IsPlaying() {
		t.Error("IsPlaying() = true for a Player that Mixer.Close closed, want false")
	}
}

func TestNewPlayerRejectsABadFormat(t *testing.T) {
	mixer, _ := newTestMixer(t, testRate)
	if _, err := mixer.NewPlayer(badFormatStream{}); err == nil {
		t.Error("NewPlayer() for 3 channels = nil error, want an error")
	}
}

type badFormatStream struct{}

func (badFormatStream) Format() audio.Format {
	return audio.Format{SampleRate: testRate, Channels: 3}
}

func (badFormatStream) Read(samples []float32) (int, error) {
	return 0, io.EOF
}

func TestNullBackendPlaysInRealTime(t *testing.T) {
	mixer, err := audio.New(&audio.Config{Backend: null.BackendName})
	if err != nil {
		t.Fatal(err)
	}
	defer mixer.Close()
	if mixer.SampleRate() != null.DefaultSampleRate {
		t.Errorf("SampleRate() = %d, want %d", mixer.SampleRate(), null.DefaultSampleRate)
	}

	sound := audio.NewSound(audio.Format{SampleRate: 48000, Channels: 1}, make([]float32, 960))
	player := mixer.Play(sound)

	deadline := time.Now().Add(2 * time.Second)
	for player.IsPlaying() {
		if time.Now().After(deadline) {
			t.Fatal("a 20ms Sound still plays after 2s")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestRegistryUsesTheOnlyBackend(t *testing.T) {
	restore := audio.IsolateRegistry()
	defer restore()

	if _, err := audio.New(nil); err == nil {
		t.Error("New(nil) with no backends = nil error, want an error")
	}
	audio.RegisterBackend("only", func() audio.Device {
		return null.New()
	})
	mixer, err := audio.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	mixer.Close()
}
