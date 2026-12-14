package audio

import (
	"errors"
	"io"
	"time"
)

const (
	// chunkFrames is the number of frames in one chunk.
	chunkFrames = 1024

	// readAheadTime is the time of output that the read-ahead goroutine
	// keeps ready.
	readAheadTime = 100 * time.Millisecond
)

// chunk is a block of samples from a stream.
type chunk struct {
	samples []float32
	frames  int

	// startFrame is the stream frame of the first frame in the chunk.
	startFrame int64

	// isLast tells that the stream ends after this chunk.
	isLast bool

	// generation is the seek generation of the read-ahead goroutine when
	// it filled the chunk. A seek makes older chunks stale.
	generation uint64
}

// newChunk returns an empty chunk for a format.
func newChunk(format Format) *chunk {
	return &chunk{samples: make([]float32, chunkFrames*format.Channels)}
}

// loop holds the loop settings of a Player for one read.
type loop struct {
	isLooping  bool
	startFrame int64
}

// source reads chunks from a stream and keeps the frame of the next read.
type source struct {
	stream   Stream
	seeker   io.Seeker
	channels int
	frame    int64
}

// seek moves the stream to a frame.
func (s *source) seek(frame int64) error {
	if _, err := s.seeker.Seek(frame, io.SeekStart); err != nil {
		return err
	}
	s.frame = frame
	return nil
}

// fill reads stream frames into a chunk until the chunk is full or the
// stream ends. At the end of a loop, fill seeks to the loop start and
// returns the chunk, so that a chunk never holds the end and the start of a
// loop. A read error other than io.EOF ends the stream.
func (s *source) fill(c *chunk, loop loop) {
	c.frames = 0
	c.isLast = false
	c.startFrame = s.frame

	for c.frames*s.channels < len(c.samples) {
		frames, err := s.stream.Read(c.samples[c.frames*s.channels:])
		c.frames += frames
		s.frame += int64(frames)

		if err == nil {
			if frames == 0 {
				return
			}
			continue
		}

		if !errors.Is(err, io.EOF) || !loop.isLooping {
			c.isLast = true
			return
		}

		// The stream gives io.EOF again at the loop start: the loop is
		// empty, so end the stream instead of a loop with no frames.
		wasAtLoopStart := c.frames == 0 && s.frame == loop.startFrame
		if wasAtLoopStart || s.seek(loop.startFrame) != nil {
			c.isLast = true
			return
		}
		if c.frames > 0 {
			return
		}
		c.startFrame = s.frame
	}
}

// readAhead holds the state that a Player shares with its read-ahead
// goroutine. The goroutine reads the stream into chunks and sends them on
// chunks. The device callback receives them without a wait.
type readAhead struct {
	chunks chan *chunk
	free   chan *chunk
	format Format

	// wake tells the goroutine that a seek is pending.
	wake chan struct{}

	// done closes when the Player closes, and exited closes when the
	// goroutine has stopped.
	done   chan struct{}
	exited chan struct{}

	// The fields below are guarded by mixer.mu.

	generation    uint64
	seekFrame     int64
	isSeekPending bool
}

// newReadAhead returns the read-ahead state for a stream format.
func newReadAhead(format Format) *readAhead {
	framesAhead := int64(format.SampleRate) * int64(readAheadTime) / int64(time.Second)
	chunkCount := max(2, int((framesAhead+chunkFrames-1)/chunkFrames))
	return &readAhead{
		chunks: make(chan *chunk, chunkCount),
		free:   make(chan *chunk, chunkCount+2),
		format: format,
		wake:   make(chan struct{}, 1),
		done:   make(chan struct{}),
		exited: make(chan struct{}),
	}
}

// requestSeek asks the goroutine to seek to a frame. Chunks that the
// goroutine read before the seek become stale. The caller holds mixer.mu.
func (r *readAhead) requestSeek(frame int64) {
	r.generation++
	r.seekFrame = frame
	r.isSeekPending = true
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// receiveChunk returns the next chunk that is not stale, or nil if no chunk
// is ready. It does not wait. The caller holds mixer.mu.
func (r *readAhead) receiveChunk() *chunk {
	for {
		select {
		case c := <-r.chunks:
			if c.generation == r.generation {
				return c
			}
			r.recycleChunk(c)
		default:
			return nil
		}
	}
}

// recycleChunk keeps a chunk for the goroutine to fill again.
func (r *readAhead) recycleChunk(c *chunk) {
	select {
	case r.free <- c:
	default:
	}
}

// takeFreeChunk returns a recycled chunk, or a new chunk if none is free.
func (r *readAhead) takeFreeChunk() *chunk {
	select {
	case c := <-r.free:
		return c
	default:
		return newChunk(r.format)
	}
}

// readAheadLoop reads the stream into chunks until the Player closes. It is
// the only code that uses p.source after newPlayer.
func (p *Player) readAheadLoop() {
	r := p.readAhead
	defer close(r.exited)

	isStreamEnded := false
	for {
		generation, loop, hasSeeked := p.takeSeekRequest()
		if hasSeeked {
			isStreamEnded = false
		}

		if isStreamEnded {
			select {
			case <-r.wake:
				continue
			case <-r.done:
				return
			}
		}

		c := r.takeFreeChunk()
		p.source.fill(c, loop)
		c.generation = generation
		isStreamEnded = c.isLast

		if !p.sendChunk(c) {
			// A seek made the chunk stale, or the Player closed.
			r.recycleChunk(c)
			isStreamEnded = false
		}

		select {
		case <-r.done:
			return
		default:
		}
	}
}

// takeSeekRequest does a pending seek and returns the generation and the
// loop settings for the next chunk.
func (p *Player) takeSeekRequest() (generation uint64, loop loop, hasSeeked bool) {
	r := p.readAhead

	p.mixer.mu.Lock()
	generation = r.generation
	loop = p.loop()
	seekFrame := r.seekFrame
	hasSeeked = r.isSeekPending
	r.isSeekPending = false
	p.mixer.mu.Unlock()

	if hasSeeked {
		// A failed seek leaves the stream where it was. The next chunks
		// continue from there.
		p.source.seek(seekFrame)
	}
	return generation, loop, hasSeeked
}

// sendChunk waits until the device callback has space for a chunk and sends
// it. It returns false without a send if a seek makes the chunk stale or the
// Player closes.
func (p *Player) sendChunk(c *chunk) bool {
	r := p.readAhead
	for {
		select {
		case r.chunks <- c:
			return true
		case <-r.wake:
			if p.isStale(c) {
				// Wake again, so that the loop takes the seek request.
				select {
				case r.wake <- struct{}{}:
				default:
				}
				return false
			}
		case <-r.done:
			return false
		}
	}
}

// isStale reports whether a seek happened after the goroutine filled a
// chunk.
func (p *Player) isStale(c *chunk) bool {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	return c.generation != p.readAhead.generation
}
