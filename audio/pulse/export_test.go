//go:build linux

package pulse

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"time"
)

// Commands of the protocol that only the Recorder uses.
const (
	commandCreateRecordStream = 5
	commandDeleteRecordStream = 6
)

const (
	// defaultMonitorSource is the name of the monitor of the default sink
	// in PulseAudio and PipeWire.
	defaultMonitorSource = "@DEFAULT_MONITOR@"

	// recordFragmentDuration is the time of the samples in one packet of
	// the record stream. A short fragment keeps the latency of the
	// capture low.
	recordFragmentDuration = 10 * time.Millisecond
)

// Recorder records the monitor of the default sink: the sound that the server
// plays. Loopback tests use it to check what the Device plays.
type Recorder struct {
	connection *connection
	sampleRate int
	channel    uint32

	mu      sync.Mutex
	samples []float32
}

// StartRecorder connects to the server and starts to record the monitor of
// the default sink, at the default sample rate of the server.
func StartRecorder() (*Recorder, error) {
	socket, err := dialServer()
	if err != nil {
		return nil, err
	}
	r := &Recorder{}
	r.connection = newConnection(socket, streamHandlers{samples: r.receiveSamples})

	if err := r.start(); err != nil {
		r.connection.close()
		return nil, err
	}
	return r, nil
}

// start starts the session and the record stream.
func (r *Recorder) start() error {
	if err := r.connection.startSession(); err != nil {
		return err
	}
	sampleRate, err := r.connection.serverSampleRate()
	if err != nil {
		return err
	}
	r.sampleRate = sampleRate
	return r.createRecordStream()
}

// createRecordStream creates a stereo float32 record stream on the monitor of
// the default sink.
func (r *Recorder) createRecordStream() error {
	fragmentBytes := uint32(int64(r.sampleRate)*int64(recordFragmentDuration)/int64(time.Second)) * frameSizeBytes

	arguments := &tagWriter{}
	arguments.putSampleSpec(sampleSpec{format: sampleFloat32LE, channels: channelCount, rate: uint32(r.sampleRate)})
	arguments.putChannelMap([]uint8{channelFrontLeft, channelFrontRight})
	arguments.putU32(invalidIndex) // source index: the source name selects it
	arguments.putString(defaultMonitorSource)
	arguments.putU32(defaultBufferSetting) // maximum length
	arguments.putBool(false)               // start corked
	arguments.putU32(fragmentBytes)        // fragment size

	// Version 12: no remap, no remix, fix format, fix rate, fix channels,
	// no move, variable rate.
	for range 7 {
		arguments.putBool(false)
	}
	// Version 13: peak detect, adjust latency, properties, direct on input.
	arguments.putBool(false)
	arguments.putBool(true)
	arguments.putPropertyMap(map[string]string{"media.name": applicationName() + " loopback"})
	arguments.putU32(invalidIndex)
	// Version 14: early requests. Version 15: do not inhibit auto suspend,
	// fail on suspend.
	arguments.putBool(false)
	arguments.putBool(false)
	arguments.putBool(false)
	// Version 22: no formats, volume, start muted, volume set, muted set,
	// relative volume, passthrough.
	if r.connection.version >= 22 {
		arguments.putU8(0)
		arguments.putCVolume(channelCount, volumeNorm)
		for range 5 {
			arguments.putBool(false)
		}
	}

	answer, err := r.connection.command(commandCreateRecordStream, arguments)
	if err != nil {
		return fmt.Errorf("audio/pulse: cannot create a record stream: %w", err)
	}
	r.channel = answer.u32()
	return answer.err
}

// receiveSamples runs on the read goroutine for each packet of samples. The
// connection has one stream only, so every packet is from the record stream.
func (r *Recorder) receiveSamples(channel uint32, samples []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; i+4 <= len(samples); i += 4 {
		r.samples = append(r.samples, math.Float32frombits(binary.LittleEndian.Uint32(samples[i:])))
	}
}

// SampleRate returns the number of frames in one second of the recording.
func (r *Recorder) SampleRate() int {
	return r.sampleRate
}

// FrameCount returns the number of frames that the Recorder recorded since it
// started.
func (r *Recorder) FrameCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.samples) / channelCount
}

// Samples returns a copy of the interleaved stereo samples that the Recorder
// recorded since it started.
func (r *Recorder) Samples() []float32 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]float32{}, r.samples...)
}

// Close deletes the record stream and closes the connection.
func (r *Recorder) Close() error {
	arguments := &tagWriter{}
	arguments.putU32(r.channel)
	_, err := r.connection.command(commandDeleteRecordStream, arguments)
	if closeErr := r.connection.close(); err == nil {
		err = closeErr
	}
	return err
}
