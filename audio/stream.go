package audio

import (
	"errors"
	"fmt"
	"time"
)

// ErrNotSeekable is the error from Player methods that must move the position
// of a Stream that does not implement io.Seeker.
var ErrNotSeekable = errors.New("audio: stream is not seekable")

// Format describes the samples of a Stream.
type Format struct {
	// SampleRate is the number of frames in one second.
	SampleRate int

	// Channels is the number of samples in one frame: 1 for mono or 2 for
	// stereo.
	Channels int
}

// Stream makes samples when a Player asks for them.
//
// A Stream that can move its position also implements io.Seeker. Its offsets
// are in frames, not bytes. A Player uses io.Seeker for Seek, SetLoop and
// Duration. A Stream that also implements io.Closer is closed by
// Player.Close.
//
// A Player calls the methods of its Stream from one goroutine at a time, so
// a Stream does not have to be safe for concurrent use. Read can block: the
// Player reads ahead of the output.
type Stream interface {
	// Format returns the format of the samples. The format must not change.
	Format() Format

	// Read writes interleaved samples into samples and returns the number of
	// frames that it wrote. The length of samples is a multiple of the
	// number of channels. At the end of the stream, Read returns io.EOF. Read
	// can return frames and io.EOF in the same call.
	Read(samples []float32) (frames int, err error)
}

// validate returns an error if the format cannot be played.
func (f Format) validate() error {
	if f.SampleRate <= 0 {
		return fmt.Errorf("audio: sample rate %d is not positive", f.SampleRate)
	}
	if f.Channels != 1 && f.Channels != 2 {
		return fmt.Errorf("audio: %d channels are not supported, use 1 or 2", f.Channels)
	}
	return nil
}

// duration returns the time that a number of frames plays in this format.
func (f Format) duration(frames int64) time.Duration {
	return time.Duration(frames) * time.Second / time.Duration(f.SampleRate)
}

// frames returns the number of frames that play in a duration in this format.
func (f Format) frames(d time.Duration) int64 {
	return int64(d) * int64(f.SampleRate) / int64(time.Second)
}
