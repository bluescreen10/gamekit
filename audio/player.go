package audio

import (
	"io"
	"time"
)

// Player plays one Stream on a Mixer. A new Player is paused, at the
// position of its Stream. The methods of a Player are safe for concurrent
// use.
type Player struct {
	mixer  *Mixer
	stream Stream
	format Format

	// seeker is nil if the stream does not implement io.Seeker.
	seeker io.Seeker

	// frameCount is the length of the stream, or -1 if it is not known.
	frameCount int64

	// step is the number of stream frames for one output frame.
	step float64

	// readAhead is nil for the stream of a Sound. The device callback reads
	// that stream directly, through source.
	readAhead *readAhead

	// source reads the stream. The device callback uses it for the stream
	// of a Sound, and the read-ahead goroutine uses it for other streams.
	source *source

	// The fields below are guarded by mixer.mu.

	isPlaying  bool
	isInMix    bool
	isFinished bool
	isClosed   bool

	volume float32
	pan    float32

	isLooping      bool
	loopStartFrame int64

	// position is the stream frame after the frame that the output played
	// last.
	position int64

	// chunk holds the samples that the device callback reads next, from
	// chunkOffset.
	chunk       *chunk
	chunkOffset int

	// soundChunk is the one chunk that the device callback fills again and
	// again for the stream of a Sound.
	soundChunk *chunk

	resampler resampler
}

// newPlayer returns a paused Player for a stream with a valid format. It
// does not start the read-ahead goroutine.
func newPlayer(m *Mixer, stream Stream, format Format) (*Player, error) {
	p := &Player{
		mixer:      m,
		stream:     stream,
		format:     format,
		frameCount: -1,
		step:       float64(format.SampleRate) / float64(m.sampleRate),
		volume:     1,
		resampler:  newResampler(),
	}

	start := int64(0)
	if seeker, ok := stream.(io.Seeker); ok {
		var err error
		start, p.frameCount, err = measureStream(seeker)
		if err != nil {
			return nil, err
		}
		p.seeker = seeker
	}
	p.position = start
	p.source = &source{stream: stream, seeker: p.seeker, channels: format.Channels, frame: start}

	if _, ok := stream.(*soundStream); !ok {
		p.readAhead = newReadAhead(format)
	}
	return p, nil
}

// measureStream returns the position and the length of a stream in frames.
// It leaves the stream at its position.
func measureStream(seeker io.Seeker) (start, frameCount int64, err error) {
	start, err = seeker.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, 0, err
	}
	frameCount, err = seeker.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, 0, err
	}
	if _, err := seeker.Seek(start, io.SeekStart); err != nil {
		return 0, 0, err
	}
	return start, frameCount, nil
}

// Play starts or continues the playback. If the Player is at the end of a
// stream that can seek, Play starts again from the start. Play does nothing
// if the Player or its Mixer is closed.
func (p *Player) Play() {
	m := p.mixer
	m.mu.Lock()
	defer m.mu.Unlock()

	if p.isClosed || m.isClosed {
		return
	}
	if p.isFinished {
		if p.seekFrame(0) != nil {
			return
		}
	}
	p.isPlaying = true
	m.addToMix(p)
}

// Pause stops the playback at the current position. Play continues it.
func (p *Player) Pause() {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	p.isPlaying = false
}

// Stop stops the playback and moves the position to the start. If the
// stream cannot seek, Stop only pauses.
func (p *Player) Stop() {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	p.isPlaying = false
	if p.seeker != nil {
		p.seekFrame(0)
	}
}

// IsPlaying reports whether the Player plays. It is false after Pause and
// after the end of the stream.
func (p *Player) IsPlaying() bool {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	return p.isPlaying
}

// Seek moves the playback to a position from the start of the stream. A
// position after the end moves to the end. Seek returns ErrNotSeekable if
// the stream does not implement io.Seeker.
func (p *Player) Seek(position time.Duration) error {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	return p.seekFrame(p.format.frames(position))
}

// Position returns the position of the playback from the start of the
// stream.
func (p *Player) Position() time.Duration {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	return p.format.duration(p.position)
}

// Duration returns the length of the stream. It is 0 if the stream does not
// implement io.Seeker.
func (p *Player) Duration() time.Duration {
	if p.frameCount < 0 {
		return 0
	}
	return p.format.duration(p.frameCount)
}

// SetLoop sets whether the playback starts again at the loop start after the
// end of the stream. SetLoop(true) returns ErrNotSeekable if the stream does
// not implement io.Seeker.
func (p *Player) SetLoop(loop bool) error {
	if loop && p.seeker == nil {
		return ErrNotSeekable
	}

	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	p.isLooping = loop
	return nil
}

// SetLoopStart sets the position where a loop starts again, for example
// after the intro of a song. The default is the start of the stream.
// SetLoopStart returns ErrNotSeekable if the stream does not implement
// io.Seeker.
func (p *Player) SetLoopStart(position time.Duration) error {
	if p.seeker == nil {
		return ErrNotSeekable
	}

	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	p.loopStartFrame = p.clampFrame(p.format.frames(position))
	return nil
}

// SetVolume sets the volume of the Player, from 0 for silence to 1 for full
// volume. The default is 1.
func (p *Player) SetVolume(volume float32) {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	p.volume = clamp(volume, 0, 1)
}

// SetPan sets the balance between the left and the right channel, from -1
// for only left to 1 for only right. The default 0 plays both channels at
// full volume.
func (p *Player) SetPan(pan float32) {
	p.mixer.mu.Lock()
	defer p.mixer.mu.Unlock()
	p.pan = clamp(pan, -1, 1)
}

// Close stops the Player and releases it. If the stream implements
// io.Closer, Close closes the stream and returns its error. A closed Player
// does not play again.
func (p *Player) Close() error {
	m := p.mixer
	m.mu.Lock()
	if p.isClosed {
		m.mu.Unlock()
		return nil
	}
	p.isClosed = true
	p.isPlaying = false
	delete(m.readAheadPlayers, p)
	m.mu.Unlock()

	if p.readAhead != nil {
		close(p.readAhead.done)
	}

	// Close the stream before the wait: that stops a Read that blocks.
	var err error
	if closer, ok := p.stream.(io.Closer); ok {
		err = closer.Close()
	}

	if p.readAhead != nil {
		<-p.readAhead.exited
	}
	return err
}

// seekFrame moves the playback to a frame. The caller holds mixer.mu.
func (p *Player) seekFrame(frame int64) error {
	if p.seeker == nil {
		return ErrNotSeekable
	}

	frame = p.clampFrame(frame)
	if p.readAhead == nil {
		if err := p.source.seek(frame); err != nil {
			return err
		}
	} else {
		p.readAhead.requestSeek(frame)
	}

	p.releaseChunk()
	p.resampler = newResampler()
	p.position = frame
	p.isFinished = false
	return nil
}

// clampFrame limits a frame to the range of the stream.
func (p *Player) clampFrame(frame int64) int64 {
	frame = max(frame, 0)
	if p.frameCount >= 0 {
		frame = min(frame, p.frameCount)
	}
	return frame
}

// loop returns the loop settings for the next read. The caller holds
// mixer.mu.
func (p *Player) loop() loop {
	return loop{
		isLooping:  p.isLooping && p.seeker != nil,
		startFrame: p.loopStartFrame,
	}
}

// mix adds the output of the Player to out, as interleaved stereo samples at
// the rate of the Mixer. The caller holds mixer.mu.
func (p *Player) mix(out []float32, masterVolume float32) {
	volume := p.volume * masterVolume
	leftGain := volume * (1 - max(p.pan, 0))
	rightGain := volume * (1 + min(p.pan, 0))

	r := &p.resampler
	for i := 0; i < len(out); i += 2 {
		for r.phase >= 1 {
			if !p.advance() {
				return
			}
		}

		phase := float32(r.phase)
		left := r.current[0] + (r.next[0]-r.current[0])*phase
		right := r.current[1] + (r.next[1]-r.current[1])*phase
		out[i] += left * leftGain
		out[i+1] += right * rightGain
		p.position = r.currentFrame + 1
		r.phase += p.step
	}
}

// advance moves the resampler forward by one stream frame. It returns false
// if no frame is available now, or if the stream ended. The caller holds
// mixer.mu.
func (p *Player) advance() bool {
	r := &p.resampler
	if r.isStreamEnded {
		p.finish()
		return false
	}

	frame, index, status := p.readFrame()
	switch status {
	case frameStarved:
		return false
	case frameEnded:
		// Play the last frame before the end.
		r.isStreamEnded = true
		r.current, r.currentFrame = r.next, r.nextFrame
	case frameRead:
		r.current, r.currentFrame = r.next, r.nextFrame
		r.next, r.nextFrame = frame, index
	}
	r.phase--
	return true
}

// finish stops the Player at the end of the stream. The caller holds
// mixer.mu.
func (p *Player) finish() {
	p.isPlaying = false
	p.isFinished = true
}

// frameStatus tells the result of readFrame.
type frameStatus int

const (
	// frameRead tells that readFrame returned a frame.
	frameRead frameStatus = iota

	// frameStarved tells that the read-ahead goroutine has no samples
	// ready. The output is silent until it has.
	frameStarved

	// frameEnded tells that the stream has no more frames.
	frameEnded
)

// readFrame returns the next stream frame as a stereo frame, and its index
// in the stream. The caller holds mixer.mu.
func (p *Player) readFrame() (frame [2]float32, index int64, status frameStatus) {
	for p.chunk == nil || p.chunkOffset >= p.chunk.frames {
		if p.chunk != nil && p.chunk.isLast {
			return frame, 0, frameEnded
		}
		p.releaseChunk()

		next := p.nextChunk()
		if next == nil {
			return frame, 0, frameStarved
		}
		p.chunk = next
		p.chunkOffset = 0
	}

	c := p.chunk
	i := p.chunkOffset * p.format.Channels
	frame = [2]float32{c.samples[i], c.samples[i]}
	if p.format.Channels == 2 {
		frame[1] = c.samples[i+1]
	}
	index = c.startFrame + int64(p.chunkOffset)
	p.chunkOffset++
	return frame, index, frameRead
}

// nextChunk returns the next chunk of samples, or nil if none is ready. The
// caller holds mixer.mu.
func (p *Player) nextChunk() *chunk {
	if p.readAhead != nil {
		return p.readAhead.receiveChunk()
	}

	if p.soundChunk == nil {
		p.soundChunk = newChunk(p.format)
	}
	c := p.soundChunk
	p.source.fill(c, p.loop())
	if c.frames == 0 && !c.isLast {
		return nil
	}
	return c
}

// releaseChunk gives the current chunk back for reuse. The caller holds
// mixer.mu.
func (p *Player) releaseChunk() {
	if p.chunk != nil && p.readAhead != nil {
		p.readAhead.recycleChunk(p.chunk)
	}
	p.chunk = nil
	p.chunkOffset = 0
}

// resampler converts stream frames to output frames by linear
// interpolation between two stream frames.
type resampler struct {
	current [2]float32
	next    [2]float32

	// currentFrame and nextFrame are the stream indexes of current and
	// next.
	currentFrame int64
	nextFrame    int64

	// phase is the position of the output between current and next, from 0
	// at current to 1 at next.
	phase float64

	isStreamEnded bool
}

// newResampler returns a resampler that reads two frames before its first
// output, so that the first output is the first stream frame.
func newResampler() resampler {
	return resampler{phase: 2}
}
