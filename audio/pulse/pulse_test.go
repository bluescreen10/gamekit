//go:build linux

package pulse_test

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/audio/pulse"
)

// The fake server decodes the packets of the client with its own decoder, so
// that a mistake in the encoder of the package does not hide in the test.

const (
	commandError                = 0
	commandReply                = 2
	commandCreatePlaybackStream = 3
	commandDeletePlaybackStream = 4
	commandAuth                 = 8
	commandSetClientName        = 9
	commandGetServerInfo        = 20
	commandCorkPlaybackStream   = 41
	commandRequest              = 61

	controlChannel = 0xffffffff
	streamChannel  = 3
	serverRate     = 44100
)

// value is a decoded value of a tag struct.
type value struct {
	tag   byte
	value any
}

// sampleSpec is a decoded sample spec.
type sampleSpec struct {
	format, channels uint8
	rate             uint32
}

// decodeTagStruct decodes all the values of a tag struct.
func decodeTagStruct(t *testing.T, data []byte) []value {
	t.Helper()
	var values []value
	for len(data) > 0 {
		tag := data[0]
		data = data[1:]
		switch tag {
		case 'L':
			values = append(values, value{tag, binary.BigEndian.Uint32(data)})
			data = data[4:]
		case 'B':
			values = append(values, value{tag, data[0]})
			data = data[1:]
		case '0', '1':
			values = append(values, value{tag, tag == '1'})
		case 'N':
			values = append(values, value{tag, nil})
		case 't':
			end := 0
			for data[end] != 0 {
				end++
			}
			values = append(values, value{tag, string(data[:end])})
			data = data[end+1:]
		case 'x':
			length := binary.BigEndian.Uint32(data)
			values = append(values, value{tag, data[4 : 4+length]})
			data = data[4+length:]
		case 'a':
			values = append(values, value{tag, sampleSpec{data[0], data[1], binary.BigEndian.Uint32(data[2:])}})
			data = data[6:]
		case 'm':
			count := int(data[0])
			values = append(values, value{tag, append([]byte{}, data[1:1+count]...)})
			data = data[1+count:]
		case 'v':
			count := int(data[0])
			volumes := make([]uint32, count)
			for i := range volumes {
				volumes[i] = binary.BigEndian.Uint32(data[1+4*i:])
			}
			values = append(values, value{tag, volumes})
			data = data[1+4*count:]
		case 'P':
			properties := map[string]string{}
			for data[0] != 'N' {
				keyEnd := 1
				for data[keyEnd] != 0 {
					keyEnd++
				}
				key := string(data[1:keyEnd])
				data = data[keyEnd+1+5:] // the key, then the length as 'L'
				length := binary.BigEndian.Uint32(data[1:])
				properties[key] = string(data[5 : 5+length-1])
				data = data[5+length:]
			}
			data = data[1:]
			values = append(values, value{tag, properties})
		default:
			t.Fatalf("unknown tag %q", tag)
		}
	}
	return values
}

// encode builds a tag struct from u32, string and sampleSpec values.
func encode(values ...any) []byte {
	var data []byte
	for _, v := range values {
		switch v := v.(type) {
		case uint32:
			data = append(data, 'L')
			data = binary.BigEndian.AppendUint32(data, v)
		case string:
			data = append(data, 't')
			data = append(data, v...)
			data = append(data, 0)
		case sampleSpec:
			data = append(data, 'a', v.format, v.channels)
			data = binary.BigEndian.AppendUint32(data, v.rate)
		}
	}
	return data
}

// command is a command that the fake server received.
type command struct {
	number    uint32
	arguments []value
}

// fakeServer answers the commands of one client and keeps what it received.
type fakeServer struct {
	t        *testing.T
	listener net.Listener

	// failCreate makes the server answer the creation of a stream with an
	// error.
	failCreate bool

	mu       sync.Mutex
	socket   net.Conn
	commands []command
	samples  []float32
	received chan struct{}
}

func startFakeServer(t *testing.T) *fakeServer {
	t.Helper()
	// A Unix socket path is limited to about 100 bytes, so the socket
	// goes in a short directory.
	dir, err := os.MkdirTemp("/tmp", "pulse")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "native")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PULSE_SERVER", "unix:"+path)
	t.Setenv("PULSE_COOKIE", filepath.Join(dir, "missing-cookie"))

	server := &fakeServer{t: t, listener: listener, received: make(chan struct{}, 100)}
	t.Cleanup(func() {
		listener.Close()
		os.RemoveAll(dir)
	})
	go server.serve()
	return server
}

func (s *fakeServer) serve() {
	socket, err := s.listener.Accept()
	if err != nil {
		return
	}
	s.mu.Lock()
	s.socket = socket
	s.mu.Unlock()
	defer socket.Close()

	for {
		var descriptor [20]byte
		if _, err := io.ReadFull(socket, descriptor[:]); err != nil {
			return
		}
		payload := make([]byte, binary.BigEndian.Uint32(descriptor[0:]))
		if _, err := io.ReadFull(socket, payload); err != nil {
			return
		}

		if channel := binary.BigEndian.Uint32(descriptor[4:]); channel != controlChannel {
			s.receiveSamples(channel, payload)
			continue
		}
		s.answer(decodeTagStruct(s.t, payload))
	}
}

func (s *fakeServer) receiveSamples(channel uint32, payload []byte) {
	if channel != streamChannel {
		s.t.Errorf("samples on channel %d, want %d", channel, streamChannel)
	}
	s.mu.Lock()
	for i := 0; i+4 <= len(payload); i += 4 {
		s.samples = append(s.samples, math.Float32frombits(binary.LittleEndian.Uint32(payload[i:])))
	}
	s.mu.Unlock()
	s.received <- struct{}{}
}

func (s *fakeServer) answer(values []value) {
	number := values[0].value.(uint32)
	tag := values[1].value.(uint32)
	s.mu.Lock()
	s.commands = append(s.commands, command{number: number, arguments: values[2:]})
	s.mu.Unlock()

	switch number {
	case commandAuth:
		s.send(encode(uint32(commandReply), tag, uint32(35|0x80000000)))
	case commandSetClientName:
		s.send(encode(uint32(commandReply), tag, uint32(7)))
	case commandGetServerInfo:
		s.send(encode(uint32(commandReply), tag, "user", "host", "15.0", "fake",
			sampleSpec{format: 5, channels: 2, rate: serverRate}, "sink", "source", uint32(1)))
	case commandCreatePlaybackStream:
		if s.failCreate {
			s.send(encode(uint32(commandError), tag, uint32(3)))
			return
		}
		// 100 frames of 8 bytes are missing at the start.
		s.send(encode(uint32(commandReply), tag, uint32(streamChannel), uint32(9), uint32(800)))
	default:
		s.send(encode(uint32(commandReply), tag))
	}
}

func (s *fakeServer) send(payload []byte) {
	packet := make([]byte, 20, 20+len(payload))
	binary.BigEndian.PutUint32(packet[0:], uint32(len(payload)))
	binary.BigEndian.PutUint32(packet[4:], controlChannel)
	packet = append(packet, payload...)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.socket.Write(packet); err != nil {
		s.t.Errorf("server write: %v", err)
	}
}

// waitForSamples waits until the server has a number of samples.
func (s *fakeServer) waitForSamples(t *testing.T, count int) []float32 {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		s.mu.Lock()
		samples := append([]float32{}, s.samples...)
		s.mu.Unlock()
		if len(samples) >= count {
			return samples
		}
		select {
		case <-s.received:
		case <-deadline:
			t.Fatalf("server has %d samples, want %d", len(samples), count)
		}
	}
}

// commandArguments returns the arguments of the commands with a number.
func (s *fakeServer) commandArguments(number uint32) [][]value {
	s.mu.Lock()
	defer s.mu.Unlock()
	var arguments [][]value
	for _, c := range s.commands {
		if c.number == number {
			arguments = append(arguments, c.arguments)
		}
	}
	return arguments
}

func TestDevicePlaysThroughTheServer(t *testing.T) {
	server := startFakeServer(t)
	device := pulse.New()
	var fillCalls atomic.Int64
	err := device.Open(0, 30*time.Millisecond, func(out []float32) {
		fillCalls.Add(1)
		for i := range out {
			out[i] = 0.25
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	if device.SampleRate() != serverRate {
		t.Errorf("SampleRate() = %d, want %d", device.SampleRate(), serverRate)
	}
	samples := server.waitForSamples(t, 200)
	if len(samples) != 200 || samples[0] != 0.25 || samples[199] != 0.25 {
		t.Errorf("server got %d samples, want 200 of 0.25", len(samples))
	}

	request := encode(uint32(commandRequest), uint32(0xffffffff), uint32(streamChannel), uint32(1600))
	server.send(request)
	server.waitForSamples(t, 600)

	if err := device.Suspend(); err != nil {
		t.Fatal(err)
	}
	if err := device.Resume(); err != nil {
		t.Fatal(err)
	}
	if err := device.Close(); err != nil {
		t.Fatal(err)
	}
	calls := fillCalls.Load()
	time.Sleep(20 * time.Millisecond)
	if fillCalls.Load() != calls {
		t.Error("fill ran after Close")
	}

	assertAuth(t, server)
	assertCreateArguments(t, server)
	assertCorkArguments(t, server)
	if deletes := server.commandArguments(commandDeletePlaybackStream); len(deletes) != 1 ||
		deletes[0][0].value != uint32(streamChannel) {
		t.Errorf("delete commands = %v, want one for channel %d", deletes, streamChannel)
	}
}

func assertAuth(t *testing.T, server *fakeServer) {
	t.Helper()
	auth := server.commandArguments(commandAuth)
	if len(auth) != 1 || auth[0][0].value != uint32(32) || len(auth[0][1].value.([]byte)) != 256 {
		t.Errorf("auth = %v, want version 32 and a cookie of 256 bytes", auth)
	}
	names := server.commandArguments(commandSetClientName)
	if len(names) != 1 || names[0][0].value.(map[string]string)["application.name"] == "" {
		t.Errorf("client name = %v, want an application.name property", names)
	}
}

func assertCreateArguments(t *testing.T, server *fakeServer) {
	t.Helper()
	creates := server.commandArguments(commandCreatePlaybackStream)
	if len(creates) != 1 {
		t.Fatalf("got %d create commands, want 1", len(creates))
	}
	arguments := creates[0]
	// The arguments of protocol version 21 and later: 29 values.
	if len(arguments) != 29 {
		t.Fatalf("create has %d arguments, want 29: %v", len(arguments), arguments)
	}

	wantTargetBytes := uint32(serverRate * 30 / 1000 * 8)
	checks := []struct {
		name  string
		index int
		want  string
	}{
		{"sample spec", 0, fmt.Sprint(sampleSpec{format: 5, channels: 2, rate: serverRate})},
		{"channel map", 1, fmt.Sprint([]byte{1, 2})},
		{"sink index", 2, fmt.Sprint(uint32(0xffffffff))},
		{"sink name", 3, fmt.Sprint(nil)},
		{"corked", 5, "false"},
		{"target length", 6, fmt.Sprint(wantTargetBytes)},
		{"volume", 10, fmt.Sprint([]uint32{0x10000, 0x10000})},
		{"adjust latency", 19, "true"},
		{"format count", 28, fmt.Sprint(uint8(0))},
	}
	for _, check := range checks {
		if got := fmt.Sprint(arguments[check.index].value); got != check.want {
			t.Errorf("%s = %s, want %s", check.name, got, check.want)
		}
	}
	if properties, ok := arguments[20].value.(map[string]string); !ok || properties["media.name"] == "" {
		t.Errorf("properties = %v, want media.name", arguments[20].value)
	}
}

func assertCorkArguments(t *testing.T, server *fakeServer) {
	t.Helper()
	corks := server.commandArguments(commandCorkPlaybackStream)
	if len(corks) != 2 || corks[0][1].value != true || corks[1][1].value != false {
		t.Errorf("cork commands = %v, want cork then uncork", corks)
	}
}

func TestOpenReportsAServerError(t *testing.T) {
	server := startFakeServer(t)
	server.failCreate = true

	err := pulse.New().Open(0, 0, func(out []float32) {})

	if err == nil {
		t.Fatal("Open() = nil error, want the error of the server")
	}
}

func TestOpenWithoutAServerFails(t *testing.T) {
	// The backend always tries the socket of the user's runtime directory.
	if _, err := os.Stat(fmt.Sprintf("/run/user/%d/pulse/native", os.Getuid())); err == nil {
		t.Skip("a server runs at the default path")
	}
	t.Setenv("PULSE_SERVER", "unix:/nonexistent/pulse/native")
	t.Setenv("XDG_RUNTIME_DIR", "/nonexistent")

	err := pulse.New().Open(0, 0, func(out []float32) {})

	var opError *net.OpError
	if !errors.As(err, &opError) {
		t.Errorf("Open() = %v, want a connection error", err)
	}
}

// TestRealServer plays silence on the server of the session, if one runs.
func TestRealServer(t *testing.T) {
	device := pulse.New()
	var fillCalls atomic.Int64
	err := device.Open(0, 0, func(out []float32) {
		fillCalls.Add(1)
		clear(out)
	})
	if err != nil {
		t.Skipf("no PulseAudio or PipeWire server: %v", err)
	}
	defer device.Close()
	t.Logf("sample rate %d", device.SampleRate())

	// The null sink of PulseAudio, which CI uses, renders blocks of up to
	// 2s while it has no streams. It asks a new stream for samples only at
	// the end of the current block: in a test, the first request came 1.5s
	// after Open.
	const timeout = 5 * time.Second
	deadline := time.Now().Add(timeout)
	for fillCalls.Load() < 10 {
		if time.Now().After(deadline) {
			t.Fatalf("fill ran %d times in %v, want 10 or more", fillCalls.Load(), timeout)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := device.Suspend(); err != nil {
		t.Fatal(err)
	}
	if err := device.Resume(); err != nil {
		t.Fatal(err)
	}
}
