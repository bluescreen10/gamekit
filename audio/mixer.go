package audio

import (
	"errors"
	"sync"
)

var errMixerClosed = errors.New("audio: mixer is closed")

// Mixer plays Players on an audio output device. It adds the sound of all
// its playing Players into one output stream. The methods of a Mixer are safe
// for concurrent use.
type Mixer struct {
	device     Device
	sampleRate int

	mu       sync.Mutex
	volume   float32
	isClosed bool

	// active holds the Players that the device callback mixes. A Player
	// leaves it when it pauses or ends.
	active []*Player

	// readAheadPlayers holds the Players with a read-ahead goroutine, so
	// that Close can stop them.
	readAheadPlayers map[*Player]struct{}
}

// New opens the output device of the selected backend and returns a Mixer
// that plays on it. Import a backend package for its registration side
// effect, or import audio/default to select the platform default.
func New(config *Config) (*Mixer, error) {
	if config == nil {
		config = &Config{}
	}

	device, err := backends.New(config.Backend)
	if err != nil {
		return nil, err
	}
	return open(device, config)
}

// open opens a device and returns a Mixer that plays on it.
func open(device Device, config *Config) (*Mixer, error) {
	m := &Mixer{
		device:           device,
		volume:           1,
		readAheadPlayers: map[*Player]struct{}{},
	}
	if err := device.Open(config.SampleRate, config.Latency, m.fill); err != nil {
		return nil, err
	}
	m.sampleRate = device.SampleRate()
	return m, nil
}

// Play starts a new Player for a Sound and returns it. Each call makes a new
// Player, so calls can play the same Sound at the same time. Play does not
// need cleanup: the Player stops at the end of the Sound, and the garbage
// collector releases it when no reference remains.
func (m *Mixer) Play(sound *Sound) *Player {
	// The stream of a Sound always seeks, so newPlayer cannot fail.
	player, _ := newPlayer(m, sound.Stream(), sound.format)
	player.Play()
	return player
}

// NewPlayer returns a paused Player for a stream. A Player of a Stream that
// is not from Sound.Stream reads the stream ahead of the output in its own
// goroutine. Call Close on the Player to stop the goroutine. NewPlayer returns
// an error if the format of the stream is not valid or the Mixer is closed.
func (m *Mixer) NewPlayer(stream Stream) (*Player, error) {
	format := stream.Format()
	if err := format.validate(); err != nil {
		return nil, err
	}

	player, err := newPlayer(m, stream, format)
	if err != nil {
		return nil, err
	}

	if player.readAhead == nil {
		return player, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.isClosed {
		return nil, errMixerClosed
	}
	m.readAheadPlayers[player] = struct{}{}
	go player.readAheadLoop()
	return player, nil
}

// SampleRate returns the number of frames in one second that the device
// plays.
func (m *Mixer) SampleRate() int {
	return m.sampleRate
}

// SetVolume sets the volume of all Players, from 0 for silence to 1 for full
// volume. The default is 1.
func (m *Mixer) SetVolume(volume float32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.volume = clamp(volume, 0, 1)
}

// Volume returns the volume of all Players.
func (m *Mixer) Volume() float32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.volume
}

// Suspend stops the output device, for example when the application goes to
// the background. Players keep their state and continue after Resume.
func (m *Mixer) Suspend() error {
	return m.device.Suspend()
}

// Resume starts the output device again after Suspend.
func (m *Mixer) Resume() error {
	return m.device.Resume()
}

// Close stops all Players, closes them and closes the output device. After
// Close, Play returns a Player that does not play, and NewPlayer returns an
// error.
func (m *Mixer) Close() error {
	m.mu.Lock()
	if m.isClosed {
		m.mu.Unlock()
		return nil
	}
	m.isClosed = true
	for _, player := range m.active {
		player.isInMix = false
	}
	m.active = nil
	players := make([]*Player, 0, len(m.readAheadPlayers))
	for player := range m.readAheadPlayers {
		players = append(players, player)
	}
	m.mu.Unlock()

	// The device can wait for its callback, and the callback locks mu, so
	// close the device without the lock.
	err := m.device.Close()
	for _, player := range players {
		player.Close()
	}
	return err
}

// fill is the device callback. It writes the sum of the active Players into
// out as interleaved stereo samples.
func (m *Mixer) fill(out []float32) {
	clear(out)

	m.mu.Lock()
	defer m.mu.Unlock()

	kept := m.active[:0]
	for _, player := range m.active {
		if player.isPlaying {
			player.mix(out, m.volume)
		}
		if player.isPlaying {
			kept = append(kept, player)
		} else {
			player.isInMix = false
		}
	}
	clear(m.active[len(kept):])
	m.active = kept

	for i, sample := range out {
		out[i] = clamp(sample, -1, 1)
	}
}

// addToMix makes the device callback mix a Player. The caller holds mu.
func (m *Mixer) addToMix(player *Player) {
	if player.isInMix {
		return
	}
	player.isInMix = true
	m.active = append(m.active, player)
}

// clamp limits a value to the range from low to high.
func clamp(value, low, high float32) float32 {
	return min(max(value, low), high)
}
