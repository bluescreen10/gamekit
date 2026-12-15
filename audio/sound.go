package audio

import (
	"errors"
	"fmt"
	"io"
	"time"
)

// Sound holds decoded samples in memory. A Sound does not change, so any
// number of Players can play it at the same time.
type Sound struct {
	format  Format
	samples []float32
}

// NewSound makes a Sound from interleaved samples. The Sound uses samples
// directly and does not copy them, so do not change samples after the call.
// NewSound panics if the format is not valid or if the length of samples is
// not a multiple of the number of channels.
func NewSound(format Format, samples []float32) *Sound {
	if err := format.validate(); err != nil {
		panic(err)
	}
	if len(samples)%format.Channels != 0 {
		panic(fmt.Sprintf("audio: %d samples are not a multiple of %d channels", len(samples), format.Channels))
	}
	return &Sound{format: format, samples: samples}
}

// Load reads a stream until io.EOF and returns its samples as a Sound. Load
// does not close the stream.
func Load(stream Stream) (*Sound, error) {
	format := stream.Format()
	if err := format.validate(); err != nil {
		return nil, err
	}

	var samples []float32
	buffer := make([]float32, 4096*format.Channels)
	for {
		frames, err := stream.Read(buffer)
		samples = append(samples, buffer[:frames*format.Channels]...)
		if errors.Is(err, io.EOF) {
			return &Sound{format: format, samples: samples}, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// Format returns the format of the samples.
func (s *Sound) Format() Format {
	return s.format
}

// Duration returns the time that the Sound plays.
func (s *Sound) Duration() time.Duration {
	return s.format.duration(s.frameCount())
}

// Stream returns a new Stream that reads the samples from the start. The
// Stream implements io.Seeker. Each call returns a Stream with its own
// position, and all of them share the samples.
func (s *Sound) Stream() Stream {
	return &soundStream{sound: s}
}

// frameCount returns the number of frames in the Sound.
func (s *Sound) frameCount() int64 {
	return int64(len(s.samples) / s.format.Channels)
}

// soundStream reads the samples of a Sound from a position.
type soundStream struct {
	sound *Sound
	frame int64
}

// Format returns the format of the Sound.
func (s *soundStream) Format() Format {
	return s.sound.format
}

// Read copies the samples at the position and moves the position after them.
func (s *soundStream) Read(samples []float32) (int, error) {
	channels := s.sound.format.Channels
	if s.frame >= s.sound.frameCount() {
		return 0, io.EOF
	}

	copied := copy(samples, s.sound.samples[s.frame*int64(channels):])
	frames := copied / channels
	s.frame += int64(frames)
	return frames, nil
}

// Seek sets the position in frames, as io.Seeker does.
func (s *soundStream) Seek(offset int64, whence int) (int64, error) {
	frame := offset
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		frame += s.frame
	case io.SeekEnd:
		frame += s.sound.frameCount()
	default:
		return s.frame, fmt.Errorf("audio: seek whence %d is not valid", whence)
	}

	if frame < 0 {
		return s.frame, fmt.Errorf("audio: seek to frame %d is before the start", frame)
	}
	s.frame = frame
	return frame, nil
}
