//go:build linux

// Package pulse registers the audio backend of Linux. It speaks the protocol
// of PulseAudio over its Unix socket, in Go, with no C library. PipeWire
// serves the same protocol through pipewire-pulse, so the backend works on
// both servers. The server mixes the output with other applications and moves
// it when the user changes the output device. Import the package for its side
// effect, or import audio/default:
//
//	import _ "github.com/bluescreen10/gamekit/audio/pulse"
//
// The backend finds the server from PULSE_SERVER, then from XDG_RUNTIME_DIR.
// It sends the authentication cookie from PULSE_COOKIE, or from the
// configuration directory of PulseAudio, and the credentials of the process.
package pulse

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// BackendName is the name of the backend in the audio registry.
const BackendName = "pulse"

const (
	// defaultLatency is the latency when Open gets zero.
	defaultLatency = 30 * time.Millisecond

	// channelCount is the number of channels of the output: stereo.
	channelCount = 2

	// frameSizeBytes is the size of one stereo frame of float32 samples.
	frameSizeBytes = channelCount * 4

	// maximumWriteFrames limits the frames of one packet of samples.
	maximumWriteFrames = 4096

	// cookieSize is the size of the authentication cookie.
	cookieSize = 256
)

// Values of the protocol, with the names of PulseAudio.
const (
	sampleFloat32LE      = 5 // PA_SAMPLE_FLOAT32LE
	channelFrontLeft     = 1 // PA_CHANNEL_POSITION_FRONT_LEFT
	channelFrontRight    = 2 // PA_CHANNEL_POSITION_FRONT_RIGHT
	volumeNorm           = 0x10000
	invalidIndex         = 0xffffffff
	defaultBufferSetting = 0xffffffff
)

// sampleSpec is the pa_sample_spec of PulseAudio.
type sampleSpec struct {
	format   uint8
	channels uint8
	rate     uint32
}

// Device is the default output of a PulseAudio or PipeWire server. The
// methods of a Device are safe for concurrent use.
type Device struct {
	mu         sync.Mutex
	connection *connection
	sampleRate int
	isOpen     bool

	// fillMu makes the calls to fill and the writes of samples happen one
	// at a time. The fields below it are guarded by fillMu.
	fillMu         sync.Mutex
	fill           func(out []float32)
	channel        uint32
	isStreamReady  bool
	requestedBytes uint32
	samples        []float32
	encoded        []byte
}

// New returns a Device that is not open.
func New() *Device {
	return &Device{}
}

// Open connects to the server and creates a playback stream on the default
// sink. A sampleRate of zero selects the default rate of the server. If the
// rate differs from the rate of the sink, the server converts the samples.
func (d *Device) Open(sampleRate int, latency time.Duration, fill func(out []float32)) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.isOpen {
		return errors.New("audio/pulse: device is already open")
	}
	if latency <= 0 {
		latency = defaultLatency
	}

	socket, err := dialServer()
	if err != nil {
		return err
	}
	d.fill = fill
	d.connection = newConnection(socket, d.handleRequest, d.handleKilled)

	if err := d.openStream(sampleRate, latency); err != nil {
		d.connection.close()
		d.connection = nil
		return err
	}
	d.isOpen = true
	return nil
}

// openStream authenticates, names the client and creates the stream. The
// caller holds mu.
func (d *Device) openStream(sampleRate int, latency time.Duration) error {
	if err := d.authenticate(); err != nil {
		return err
	}
	if err := d.setClientName(); err != nil {
		return err
	}

	if sampleRate <= 0 {
		var err error
		sampleRate, err = d.serverSampleRate()
		if err != nil {
			return err
		}
	}
	d.sampleRate = sampleRate

	return d.createStream(latency)
}

// authenticate sends the protocol version and the cookie, with the
// credentials of the process, and keeps the version of the connection.
func (d *Device) authenticate() error {
	arguments := &tagWriter{}
	arguments.putU32(protocolVersion)
	arguments.putArbitrary(readCookie())

	answer, err := d.connection.commandWithCredentials(commandAuth, arguments, true)
	if err != nil {
		return fmt.Errorf("audio/pulse: authentication failed: %w", err)
	}
	serverVersion := answer.u32() & protocolVersionMask
	if answer.err != nil {
		return answer.err
	}
	if serverVersion < minimumProtocolVersion {
		return fmt.Errorf("audio/pulse: server protocol version %d is older than %d", serverVersion,
			minimumProtocolVersion)
	}
	d.connection.version = min(serverVersion, protocolVersion)
	return nil
}

// setClientName gives the server the name of the application, which the
// volume control of the desktop shows.
func (d *Device) setClientName() error {
	arguments := &tagWriter{}
	arguments.putPropertyMap(map[string]string{
		"application.name":       applicationName(),
		"application.process.id": fmt.Sprint(os.Getpid()),
	})
	_, err := d.connection.command(commandSetClientName, arguments)
	return err
}

// serverSampleRate returns the default sample rate of the server.
func (d *Device) serverSampleRate() (int, error) {
	answer, err := d.connection.command(commandGetServerInfo, &tagWriter{})
	if err != nil {
		return 0, err
	}
	answer.string() // user name
	answer.string() // host name
	answer.string() // server version
	answer.string() // server name
	spec := answer.sampleSpec()
	if answer.err != nil {
		return 0, answer.err
	}
	if spec.rate == 0 {
		return 0, errors.New("audio/pulse: server has no default sample rate")
	}
	return int(spec.rate), nil
}

// createStream creates a stereo float32 playback stream on the default sink,
// with a target buffer of the latency. Then it fills the buffer that the
// server asks for first.
func (d *Device) createStream(latency time.Duration) error {
	targetBytes := uint32(int64(d.sampleRate)*int64(latency)/int64(time.Second)) * frameSizeBytes

	arguments := &tagWriter{}
	arguments.putSampleSpec(sampleSpec{format: sampleFloat32LE, channels: channelCount, rate: uint32(d.sampleRate)})
	arguments.putChannelMap([]uint8{channelFrontLeft, channelFrontRight})
	arguments.putU32(invalidIndex)         // sink index: the default sink
	arguments.putNullString()              // sink name: the default sink
	arguments.putU32(defaultBufferSetting) // maximum length
	arguments.putBool(false)               // start corked
	arguments.putU32(targetBytes)          // target length
	arguments.putU32(defaultBufferSetting) // prebuffer
	arguments.putU32(defaultBufferSetting) // minimum request
	arguments.putU32(0)                    // sync ID
	arguments.putCVolume(channelCount, volumeNorm)

	// Version 12: no remap, no remix, fix format, fix rate, fix channels,
	// no move, variable rate.
	for range 7 {
		arguments.putBool(false)
	}
	// Version 13: start muted, adjust latency, properties.
	arguments.putBool(false)
	arguments.putBool(true)
	arguments.putPropertyMap(map[string]string{"media.name": applicationName()})
	// Version 14: volume set, early requests.
	arguments.putBool(false)
	arguments.putBool(false)
	// Version 15: muted set, do not inhibit auto suspend, fail on suspend.
	arguments.putBool(false)
	arguments.putBool(false)
	arguments.putBool(false)
	// Version 17: relative volume. Version 18: passthrough.
	arguments.putBool(false)
	arguments.putBool(false)
	// Version 21: no formats, so the server uses the sample spec.
	arguments.putU8(0)

	answer, err := d.connection.command(commandCreatePlaybackStream, arguments)
	if err != nil {
		return fmt.Errorf("audio/pulse: cannot create a playback stream: %w", err)
	}
	channel := answer.u32()
	answer.u32() // sink input index
	missingBytes := answer.u32()
	if answer.err != nil {
		return answer.err
	}

	d.fillMu.Lock()
	defer d.fillMu.Unlock()
	d.channel = channel
	d.isStreamReady = true
	d.requestedBytes += missingBytes
	d.writeRequested()
	return nil
}

// handleRequest runs on the read goroutine when the server asks for bytes of
// samples.
func (d *Device) handleRequest(channel, sizeBytes uint32) {
	d.fillMu.Lock()
	defer d.fillMu.Unlock()

	// A request can arrive before createStream knows the channel. Keep it,
	// and createStream writes it.
	if d.isStreamReady && channel != d.channel {
		return
	}
	d.requestedBytes += sizeBytes
	if d.isStreamReady {
		d.writeRequested()
	}
}

// handleKilled runs on the read goroutine when the server removes a stream,
// for example when its sink disappears.
func (d *Device) handleKilled(channel uint32) {
	d.fillMu.Lock()
	defer d.fillMu.Unlock()
	if channel == d.channel {
		d.isStreamReady = false
	}
}

// writeRequested fills the bytes that the server asked for and sends them.
// The caller holds fillMu.
func (d *Device) writeRequested() {
	for d.requestedBytes >= frameSizeBytes {
		frames := min(int(d.requestedBytes/frameSizeBytes), maximumWriteFrames)
		samples := d.samplesFor(frames)
		d.fill(samples)

		d.encoded = d.encoded[:0]
		for _, sample := range samples {
			d.encoded = binary.LittleEndian.AppendUint32(d.encoded, math.Float32bits(sample))
		}
		if err := d.connection.writeSamples(d.channel, d.encoded); err != nil {
			// The connection is closed. The read goroutine stops too.
			d.isStreamReady = false
			return
		}
		d.requestedBytes -= uint32(frames * frameSizeBytes)
	}
}

// samplesFor returns the sample buffer for a number of stereo frames. The
// caller holds fillMu.
func (d *Device) samplesFor(frames int) []float32 {
	if cap(d.samples) < frames*channelCount {
		d.samples = make([]float32, frames*channelCount)
	}
	return d.samples[:frames*channelCount]
}

// SampleRate returns the sample rate that Open selected.
func (d *Device) SampleRate() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sampleRate
}

// Suspend corks the stream: the server stops it and asks for no samples.
func (d *Device) Suspend() error {
	return d.cork(true)
}

// Resume uncorks the stream after Suspend.
func (d *Device) Resume() error {
	return d.cork(false)
}

// cork stops or starts the stream.
func (d *Device) cork(isCorked bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}

	d.fillMu.Lock()
	channel := d.channel
	d.fillMu.Unlock()

	arguments := &tagWriter{}
	arguments.putU32(channel)
	arguments.putBool(isCorked)
	_, err := d.connection.command(commandCorkPlaybackStream, arguments)
	return err
}

// Close deletes the stream and closes the connection. After Close returns,
// the device does not call fill.
func (d *Device) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}
	d.isOpen = false

	d.fillMu.Lock()
	channel := d.channel
	d.isStreamReady = false
	d.fillMu.Unlock()

	arguments := &tagWriter{}
	arguments.putU32(channel)
	_, err := d.connection.command(commandDeletePlaybackStream, arguments)
	if closeErr := d.connection.close(); err == nil {
		err = closeErr
	}
	d.connection = nil
	return err
}

// dialServer connects to the first server socket that accepts.
func dialServer() (net.Conn, error) {
	paths := serverPaths()
	var errs []error
	for _, path := range paths {
		socket, err := net.Dial("unix", path)
		if err == nil {
			return socket, nil
		}
		errs = append(errs, err)
	}
	if len(errs) == 0 {
		return nil, errors.New("audio/pulse: no server socket is known")
	}
	return nil, fmt.Errorf("audio/pulse: cannot connect to a server: %w", errors.Join(errs...))
}

// serverPaths returns the socket paths to try, in order. PULSE_SERVER is a
// list of servers. The backend uses its Unix sockets, which have the form
// "unix:/path" or "/path", and ignores network servers.
func serverPaths() []string {
	var paths []string
	for _, server := range strings.Fields(os.Getenv("PULSE_SERVER")) {
		// A server can start with the machine ID in braces.
		if end := strings.Index(server, "}"); strings.HasPrefix(server, "{") && end >= 0 {
			server = server[end+1:]
		}
		server = strings.TrimPrefix(server, "unix:")
		if filepath.IsAbs(server) {
			paths = append(paths, server)
		}
	}

	if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
		paths = append(paths, filepath.Join(runtimeDir, "pulse", "native"))
	}
	paths = append(paths, fmt.Sprintf("/run/user/%d/pulse/native", os.Getuid()))
	return paths
}

// readCookie returns the authentication cookie, or zeros if no cookie file
// exists. PipeWire, and PulseAudio with the credentials of the same user, do
// not need the cookie.
func readCookie() []byte {
	var paths []string
	if path := os.Getenv("PULSE_COOKIE"); path != "" {
		paths = append(paths, path)
	}
	if configDir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(configDir, "pulse", "cookie"))
	}
	if homeDir, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(homeDir, ".pulse-cookie"))
	}

	for _, path := range paths {
		cookie, err := os.ReadFile(path)
		if err == nil && len(cookie) >= cookieSize {
			return cookie[:cookieSize]
		}
	}
	return make([]byte, cookieSize)
}

// applicationName returns the name of the program.
func applicationName() string {
	executable, err := os.Executable()
	if err != nil {
		return filepath.Base(os.Args[0])
	}
	return filepath.Base(executable)
}
