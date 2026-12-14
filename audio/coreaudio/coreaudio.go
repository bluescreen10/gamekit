//go:build darwin && cgo

// Package coreaudio registers the audio backend of macOS. It plays through an
// AudioQueue of AudioToolbox on the default output device, and it follows the
// default device when the user changes it. Import the package for its side
// effect, or import audio/default:
//
//	import _ "github.com/bluescreen10/gamekit/audio/coreaudio"
package coreaudio

import (
	"errors"
	"sync"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/audio"
	"github.com/bluescreen10/gamekit/internal/objc"
)

// BackendName is the name of the backend in the audio registry.
const BackendName = "coreaudio"

const (
	// defaultSampleRate is the sample rate if the device does not tell its
	// rate.
	defaultSampleRate = 48000

	// defaultLatency is the latency when Open gets zero.
	defaultLatency = 30 * time.Millisecond

	// bufferCount is the number of buffers in the audio queue. The device
	// fills one buffer while the queue plays the others.
	bufferCount = 3

	// minimumBufferFrames is the smallest buffer, in frames.
	minimumBufferFrames = 256

	// channelCount is the number of channels of the output: stereo.
	channelCount = 2
)

func init() {
	audio.RegisterBackend(BackendName, func() audio.Device {
		return New()
	})
}

// Device is the default audio output device of macOS. The methods of a Device
// are safe for concurrent use.
type Device struct {
	mu         sync.Mutex
	sampleRate int
	fill       func(out []float32)
	isOpen     bool

	// audioQueue plays the buffers, and it calls block on dispatchQueue
	// when it needs a buffer.
	audioQueue    uintptr
	dispatchQueue uintptr
	block         objc.ID
	buffers       []*audioQueueBuffer
	bufferFrames  int
}

// New returns a Device that is not open.
func New() *Device {
	return &Device{}
}

// Open starts the output. A sampleRate of zero selects the nominal rate of
// the default output device. If the rate differs from the rate of the
// device, the audio queue converts the samples.
func (d *Device) Open(sampleRate int, latency time.Duration, fill func(out []float32)) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.isOpen {
		return errors.New("audio/coreaudio: device is already open")
	}

	d.sampleRate = selectSampleRate(sampleRate)
	d.bufferFrames = bufferFrames(d.sampleRate, latency)
	d.fill = fill

	if err := d.createAudioQueue(); err != nil {
		d.release()
		return err
	}
	if err := d.enqueueSilence(); err != nil {
		d.release()
		return err
	}
	if err := audioQueueStart(d.audioQueue); err != nil {
		d.release()
		return err
	}
	d.isOpen = true
	return nil
}

// selectSampleRate returns the requested rate, or the rate of the default
// output device for zero.
func selectSampleRate(sampleRate int) int {
	if sampleRate > 0 {
		return sampleRate
	}
	deviceRate, err := defaultOutputSampleRate()
	if err != nil || deviceRate <= 0 {
		return defaultSampleRate
	}
	return deviceRate
}

// bufferFrames returns the frames of one buffer, so that all the buffers
// together hold the latency.
func bufferFrames(sampleRate int, latency time.Duration) int {
	if latency <= 0 {
		latency = defaultLatency
	}
	frames := int(int64(sampleRate) * int64(latency) / int64(time.Second) / bufferCount)
	return max(frames, minimumBufferFrames)
}

// createAudioQueue makes the audio queue, its dispatch queue, its callback
// block and its buffers. The caller holds mu.
func (d *Device) createAudioQueue() error {
	format := audioStreamBasicDescription{
		sampleRate:       float64(d.sampleRate),
		formatID:         kAudioFormatLinearPCM,
		formatFlags:      kAudioFormatFlagIsFloat | kAudioFormatFlagIsPacked,
		bytesPerPacket:   channelCount * 4,
		framesPerPacket:  1,
		bytesPerFrame:    channelCount * 4,
		channelsPerFrame: channelCount,
		bitsPerChannel:   32,
	}

	d.dispatchQueue = newSerialDispatchQueue()
	d.block = objc.NewBlock(false, func(audioQueue, buffer, _ uintptr) {
		d.fillBuffer(buffer)
	})

	var err error
	d.audioQueue, err = audioQueueNewOutputWithDispatchQueue(&format, d.dispatchQueue, uintptr(d.block))
	if err != nil {
		return err
	}

	for range bufferCount {
		buffer, err := audioQueueAllocateBuffer(d.audioQueue, d.bufferFrames*channelCount*4)
		if err != nil {
			return err
		}
		d.buffers = append(d.buffers, buffer)
	}
	return nil
}

// enqueueSilence gives all the buffers to the audio queue with silence, so
// that the queue asks for samples when it starts. The caller holds mu.
func (d *Device) enqueueSilence() error {
	for _, buffer := range d.buffers {
		clear(bufferSamples(buffer, d.bufferFrames))
		buffer.audioDataByteSize = uint32(d.bufferFrames * channelCount * 4)
		if err := audioQueueEnqueueBuffer(d.audioQueue, buffer); err != nil {
			return err
		}
	}
	return nil
}

// fillBuffer is the callback of the audio queue. It fills a buffer with the
// output of the Mixer and gives it back to the queue. It runs on the serial
// dispatch queue, so only one call runs at a time.
func (d *Device) fillBuffer(bufferAddress uintptr) {
	buffer := d.findBuffer(bufferAddress)
	if buffer == nil {
		return
	}

	d.fill(bufferSamples(buffer, d.bufferFrames))
	buffer.audioDataByteSize = uint32(d.bufferFrames * channelCount * 4)
	// After Close stops the queue, the enqueue fails. No sound is lost.
	audioQueueEnqueueBuffer(d.audioQueue, buffer)
}

// findBuffer returns the buffer at an address that the audio queue gave, or
// nil if the address is not a buffer of the device. The buffers do not change
// while the queue plays.
func (d *Device) findBuffer(address uintptr) *audioQueueBuffer {
	for _, buffer := range d.buffers {
		if uintptr(unsafe.Pointer(buffer)) == address {
			return buffer
		}
	}
	return nil
}

// bufferSamples returns the memory of a buffer as interleaved stereo
// samples.
func bufferSamples(buffer *audioQueueBuffer, frames int) []float32 {
	return unsafe.Slice((*float32)(buffer.audioData), frames*channelCount)
}

// SampleRate returns the sample rate that Open selected.
func (d *Device) SampleRate() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sampleRate
}

// Suspend pauses the audio queue. It keeps the buffers.
func (d *Device) Suspend() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}
	return audioQueuePause(d.audioQueue)
}

// Resume starts the audio queue again after Suspend.
func (d *Device) Resume() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}
	return audioQueueStart(d.audioQueue)
}

// Close stops the audio queue and releases it. It waits for a callback that
// runs, so the device does not call fill after Close returns.
func (d *Device) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}
	d.isOpen = false
	err := audioQueueStop(d.audioQueue)
	d.release()
	return err
}

// release disposes of the audio queue and waits for its last callback, then
// releases the block and the dispatch queue. The caller holds mu.
func (d *Device) release() {
	if d.audioQueue != 0 {
		audioQueueDispose(d.audioQueue)
		d.audioQueue = 0
	}
	if d.dispatchQueue != 0 {
		dispatchSync(d.dispatchQueue, func() {})
		dispatchRelease(d.dispatchQueue)
		d.dispatchQueue = 0
	}
	if d.block != 0 {
		objc.ReleaseBlock(d.block)
		d.block = 0
	}
	d.buffers = nil
}
