//go:build windows

// Package wasapi registers the audio backend of Windows. It plays through a
// shared-mode stream of the Windows Audio Session API on the default output
// device, with no C code and nothing to install. When the user changes the
// default output device, for example to headphones, the stream moves to it.
// Import the package for its side effect, or import audio/default:
//
//	import _ "github.com/bluescreen10/gamekit/audio/wasapi"
package wasapi

import (
	"errors"
	"runtime"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/audio"
)

// BackendName is the name of the backend in the audio registry.
const BackendName = "wasapi"

const (
	// defaultLatency is the latency when Open gets zero.
	defaultLatency = 30 * time.Millisecond

	// channelCount is the number of channels of the output: stereo.
	channelCount = 2

	// retryTime is the time between two tries to open a stream when no
	// output device exists.
	retryTime = 500 * time.Millisecond
)

func init() {
	audio.RegisterBackend(BackendName, func() audio.Device {
		return New()
	})
}

// Device is the default audio output device of Windows. COM objects of a
// stream are used on one goroutine, which keeps its operating system thread.
// The methods of a Device send commands to that goroutine, and they are safe
// for concurrent use.
type Device struct {
	mu         sync.Mutex
	isOpen     bool
	sampleRate int

	commands     chan command
	commandEvent handle
	done         chan struct{}
}

// command is a request to the stream goroutine.
type command struct {
	kind  commandKind
	reply chan error
}

type commandKind int

const (
	commandSuspend commandKind = iota
	commandResume
	commandClose
)

// New returns a Device that is not open.
func New() *Device {
	return &Device{}
}

// Open starts the stream goroutine, which opens a stream on the default
// output device. A sampleRate of zero selects the rate that the audio engine
// mixes in. Windows converts the samples to the format of the device.
func (d *Device) Open(sampleRate int, latency time.Duration, fill func(out []float32)) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.isOpen {
		return errors.New("audio/wasapi: device is already open")
	}
	if latency <= 0 {
		latency = defaultLatency
	}

	commandEvent, err := win32CreateEvent()
	if err != nil {
		return err
	}
	d.commands = make(chan command, 1)
	d.commandEvent = commandEvent
	d.done = make(chan struct{})

	s := &stream{
		requestedRate: sampleRate,
		latency:       latency,
		fill:          fill,
		commands:      d.commands,
		commandEvent:  commandEvent,
	}
	ready := make(chan error, 1)
	go s.run(ready, d.done)
	if err := <-ready; err != nil {
		<-d.done
		win32CloseHandle(commandEvent)
		return err
	}

	d.sampleRate = s.sampleRate
	d.isOpen = true
	return nil
}

// SampleRate returns the sample rate that Open selected.
func (d *Device) SampleRate() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sampleRate
}

// Suspend stops the stream. Windows asks for no samples until Resume.
func (d *Device) Suspend() error {
	return d.send(commandSuspend)
}

// Resume starts the stream again after Suspend.
func (d *Device) Resume() error {
	return d.send(commandResume)
}

// Close stops the stream, releases it and stops the stream goroutine. After
// Close returns, the device does not call fill.
func (d *Device) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}
	d.isOpen = false

	err := d.sendLocked(commandClose)
	<-d.done
	win32CloseHandle(d.commandEvent)
	return err
}

// send sends a command to the stream goroutine and waits for its result.
func (d *Device) send(kind commandKind) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.isOpen {
		return nil
	}
	return d.sendLocked(kind)
}

// sendLocked sends a command. The caller holds mu.
func (d *Device) sendLocked(kind commandKind) error {
	reply := make(chan error, 1)
	d.commands <- command{kind: kind, reply: reply}
	win32SetEvent(d.commandEvent)
	return <-reply
}

// stream is the state of the stream goroutine. Only that goroutine uses it
// after run starts.
type stream struct {
	requestedRate int
	latency       time.Duration
	fill          func(out []float32)
	commands      chan command
	commandEvent  handle

	sampleRate  int
	isSuspended bool

	// isCOMInitialized tells that release must uninitialize COM.
	isCOMInitialized bool

	enumerator     comObject
	notification   *notificationClient
	defaultChanged handle
	bufferEvent    handle

	// The objects of the open stream. client is 0 when no stream is open,
	// for example when no output device exists.
	device       comObject
	client       comObject
	render       comObject
	bufferFrames uint32
}

// run opens the stream and plays it until a close command. It sends the
// result of the open on ready, and closes done when it returns.
func (s *stream) run(ready chan<- error, done chan<- struct{}) {
	defer close(done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := s.start(); err != nil {
		s.release()
		ready <- err
		return
	}
	ready <- nil
	defer s.release()

	events := []handle{s.bufferEvent, s.commandEvent, s.defaultChanged}
	for {
		switch win32WaitForMultipleObjects(events, uint32(retryTime/time.Millisecond)) {
		case 0:
			s.writeAvailable()
		case 1:
			if s.handleCommands() {
				return
			}
		case 2:
			s.reopenStream()
		default:
			if s.client == 0 {
				s.reopenStream()
			}
		}
	}
}

// start initializes COM, watches the default device and opens the first
// stream.
func (s *stream) start() error {
	if result := win32CoInitializeEx(coinitMultithreaded); result.failed() {
		return result.check("CoInitializeEx")
	}
	s.isCOMInitialized = true

	var err error
	if s.bufferEvent, err = win32CreateEvent(); err != nil {
		return err
	}
	if s.defaultChanged, err = win32CreateEvent(); err != nil {
		return err
	}

	var result hresult
	s.enumerator, result = win32CoCreateInstance(clsidMMDeviceEnumerator, clsctxAll, iidIMMDeviceEnumerator)
	if err := result.check("CoCreateInstance(MMDeviceEnumerator)"); err != nil {
		return err
	}
	s.notification = newNotificationClient(s.defaultChanged)
	result = win32MMDeviceEnumeratorRegisterEndpointNotificationCallback(s.enumerator, s.notification.com())
	if err := result.check("RegisterEndpointNotificationCallback"); err != nil {
		s.notification = nil
		return err
	}

	return s.openStream()
}

// openStream opens a stream on the default output device, fills its buffer
// with silence and starts it, unless the stream is suspended.
func (s *stream) openStream() error {
	var result hresult
	s.device, result = win32MMDeviceEnumeratorGetDefaultAudioEndpoint(s.enumerator, eRender, eConsole)
	if err := result.check("GetDefaultAudioEndpoint"); err != nil {
		return err
	}
	s.client, result = win32MMDeviceActivate(s.device, iidIAudioClient, clsctxAll)
	if err := result.check("Activate(IAudioClient)"); err != nil {
		return err
	}

	if s.sampleRate == 0 {
		s.sampleRate = s.requestedRate
		if s.sampleRate <= 0 {
			mixRate, result := win32AudioClientGetMixFormat(s.client)
			if err := result.check("GetMixFormat"); err != nil {
				return err
			}
			s.sampleRate = int(mixRate)
		}
	}

	if err := s.initializeClient(); err != nil {
		return err
	}
	if err := s.writeSilence(); err != nil {
		return err
	}
	if s.isSuspended {
		return nil
	}
	return win32AudioClientStart(s.client).check("IAudioClient.Start")
}

// initializeClient sets the format, the buffer and the event of the client,
// and gets its render client. The format stays the same for every device,
// and Windows converts it, so the rate of the Mixer never changes.
func (s *stream) initializeClient() error {
	format := waveFormatEx{
		formatTag:      waveFormatIEEEFloat,
		channels:       channelCount,
		samplesPerSec:  uint32(s.sampleRate),
		avgBytesPerSec: uint32(s.sampleRate * channelCount * 4),
		blockAlign:     channelCount * 4,
		bitsPerSample:  32,
	}
	flags := uint32(audclntStreamflagsEventcallback | audclntStreamflagsAutoconvertPCM |
		audclntStreamflagsSrcDefaultQuality)
	// The buffer duration is in units of 100 nanoseconds.
	bufferDuration := int64(s.latency / 100)

	result := win32AudioClientInitialize(s.client, audclntSharemodeShared, flags, bufferDuration, 0, &format)
	if err := result.check("IAudioClient.Initialize"); err != nil {
		return err
	}
	if err := win32AudioClientSetEventHandle(s.client, s.bufferEvent).check("SetEventHandle"); err != nil {
		return err
	}

	s.bufferFrames, result = win32AudioClientGetBufferSize(s.client)
	if err := result.check("GetBufferSize"); err != nil {
		return err
	}
	s.render, result = win32AudioClientGetService(s.client, iidIAudioRenderClient)
	return result.check("GetService(IAudioRenderClient)")
}

// writeSilence fills the whole buffer with silence, so that the stream
// starts without a glitch.
func (s *stream) writeSilence() error {
	_, result := win32AudioRenderClientGetBuffer(s.render, s.bufferFrames, channelCount)
	if err := result.check("GetBuffer"); err != nil {
		return err
	}
	return win32AudioRenderClientReleaseBuffer(s.render, s.bufferFrames, audclntBufferflagsSilent).check("ReleaseBuffer")
}

// writeAvailable fills the free part of the buffer with the output of the
// Mixer. If the device is gone, it opens a stream on the new default device.
func (s *stream) writeAvailable() {
	if s.client == 0 {
		return
	}

	padding, result := win32AudioClientGetCurrentPadding(s.client)
	if result.failed() {
		s.reopenStream()
		return
	}
	available := s.bufferFrames - padding
	if available == 0 {
		return
	}

	samples, result := win32AudioRenderClientGetBuffer(s.render, available, channelCount)
	if result.failed() {
		s.reopenStream()
		return
	}
	s.fill(samples)
	if win32AudioRenderClientReleaseBuffer(s.render, available, 0).failed() {
		s.reopenStream()
	}
}

// reopenStream closes the stream and opens one on the default device. If no
// device exists, the loop tries again later.
func (s *stream) reopenStream() {
	s.closeStream()
	if s.openStream() != nil {
		s.closeStream()
	}
}

// handleCommands runs the commands that wait. It returns true after a close
// command.
func (s *stream) handleCommands() bool {
	for {
		select {
		case c := <-s.commands:
			if s.runCommand(c) {
				return true
			}
		default:
			return false
		}
	}
}

// runCommand runs one command and sends its result. It returns true for a
// close command.
func (s *stream) runCommand(c command) bool {
	switch c.kind {
	case commandSuspend:
		s.isSuspended = true
		c.reply <- s.stopClient()
	case commandResume:
		s.isSuspended = false
		c.reply <- s.startClient()
	case commandClose:
		c.reply <- s.stopClient()
		return true
	}
	return false
}

func (s *stream) startClient() error {
	if s.client == 0 {
		return nil
	}
	return win32AudioClientStart(s.client).check("IAudioClient.Start")
}

func (s *stream) stopClient() error {
	if s.client == 0 {
		return nil
	}
	return win32AudioClientStop(s.client).check("IAudioClient.Stop")
}

// closeStream stops and releases the objects of the stream.
func (s *stream) closeStream() {
	if s.client != 0 {
		win32AudioClientStop(s.client)
	}
	for _, object := range []*comObject{&s.render, &s.client, &s.device} {
		if *object != 0 {
			win32UnknownRelease(*object)
			*object = 0
		}
	}
}

// release closes the stream, stops the notifications and releases COM.
func (s *stream) release() {
	s.closeStream()
	if s.notification != nil {
		win32MMDeviceEnumeratorUnregisterEndpointNotificationCallback(s.enumerator, s.notification.com())
		s.notification = nil
	}
	if s.enumerator != 0 {
		win32UnknownRelease(s.enumerator)
		s.enumerator = 0
	}
	for _, event := range []*handle{&s.bufferEvent, &s.defaultChanged} {
		if *event != 0 {
			win32CloseHandle(*event)
			*event = 0
		}
	}
	if s.isCOMInitialized {
		win32CoUninitialize()
		s.isCOMInitialized = false
	}
}
