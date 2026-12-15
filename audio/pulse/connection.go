//go:build linux

package pulse

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

// Commands of the PulseAudio protocol, with the numbers of PA_COMMAND_*.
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
	commandPlaybackStreamKilled = 64
)

const (
	// protocolVersion is the version of the protocol that the client
	// speaks. The connection uses the lower of it and the server version.
	protocolVersion = 32

	// minimumProtocolVersion is the oldest server version that the client
	// supports. From version 21, the arguments of a playback stream do not
	// change.
	minimumProtocolVersion = 21

	// protocolVersionMask selects the version from a version with flags.
	protocolVersionMask = 0xffff

	// controlChannel is the channel of the packets that carry commands.
	// Other packets carry samples of a stream.
	controlChannel = 0xffffffff

	// descriptorSize is the size of the header of a packet: its length,
	// channel, offset and flags, as big-endian 32-bit values.
	descriptorSize = 20

	// maximumPacketSize limits the packets that the client accepts.
	maximumPacketSize = 16 << 20

	// noTag is the tag of a command that the server sends without a
	// request.
	noTag = 0xffffffff
)

// errConnectionClosed is the error of a command when the connection closes
// before its reply.
var errConnectionClosed = errors.New("audio/pulse: connection closed")

// connection is a client connection to a PulseAudio or PipeWire server. One
// goroutine reads all packets. It sends a reply to the caller that waits for
// it, and it gives the events of the streams to the stream handlers.
type connection struct {
	socket  net.Conn
	version uint32

	writeMu sync.Mutex

	handlers streamHandlers

	mu        sync.Mutex
	nextTag   uint32
	replies   map[uint32]chan reply
	readError error

	readerDone chan struct{}
}

// streamHandlers receive the events of the streams of a connection. They run
// on the read goroutine. A nil handler ignores its event.
type streamHandlers struct {
	// request runs when the server asks for a number of bytes of a
	// playback stream.
	request func(channel, sizeBytes uint32)

	// killed runs when the server removes a playback stream, for example
	// when its sink disappears.
	killed func(channel uint32)

	// samples runs when the server sends the samples of a record stream.
	// The handler must not keep samples after it returns.
	samples func(channel uint32, samples []byte)
}

// reply is the answer of the server to a command.
type reply struct {
	payload *tagReader
	err     error
}

// serverError is an error code that the server sent for a command.
type serverError uint32

func (e serverError) Error() string {
	return fmt.Sprintf("audio/pulse: server error %d", uint32(e))
}

// newConnection starts the read goroutine on a socket. The goroutine gives
// the events of the streams to handlers.
func newConnection(socket net.Conn, handlers streamHandlers) *connection {
	c := &connection{
		socket:     socket,
		handlers:   handlers,
		replies:    map[uint32]chan reply{},
		readerDone: make(chan struct{}),
	}
	go c.readPackets()
	return c
}

// close closes the socket and waits until the read goroutine stops.
func (c *connection) close() error {
	err := c.socket.Close()
	<-c.readerDone
	return err
}

// startSession authenticates and names the client. A new connection must
// start a session before other commands.
func (c *connection) startSession() error {
	if err := c.authenticate(); err != nil {
		return err
	}
	return c.setClientName()
}

// authenticate sends the protocol version and the cookie, with the
// credentials of the process, and keeps the version of the connection.
func (c *connection) authenticate() error {
	arguments := &tagWriter{}
	arguments.putU32(protocolVersion)
	arguments.putArbitrary(readCookie())

	answer, err := c.commandWithCredentials(commandAuth, arguments, true)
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
	c.version = min(serverVersion, protocolVersion)
	return nil
}

// setClientName gives the server the name of the application, which the
// volume control of the desktop shows.
func (c *connection) setClientName() error {
	arguments := &tagWriter{}
	arguments.putPropertyMap(map[string]string{
		"application.name":       applicationName(),
		"application.process.id": fmt.Sprint(os.Getpid()),
	})
	_, err := c.command(commandSetClientName, arguments)
	return err
}

// serverSampleRate returns the default sample rate of the server.
func (c *connection) serverSampleRate() (int, error) {
	answer, err := c.command(commandGetServerInfo, &tagWriter{})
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

// command sends a command with its arguments and waits for the reply.
func (c *connection) command(command uint32, arguments *tagWriter) (*tagReader, error) {
	return c.commandWithCredentials(command, arguments, false)
}

// commandWithCredentials sends a command and waits for the reply. With
// credentials, the packet carries the process credentials, which the server
// uses to accept a client of the same user.
func (c *connection) commandWithCredentials(command uint32, arguments *tagWriter, credentials bool) (*tagReader, error) {
	waiting := make(chan reply, 1)
	c.mu.Lock()
	if c.readError != nil {
		c.mu.Unlock()
		return nil, c.readError
	}
	tag := c.nextTag
	c.nextTag++
	c.replies[tag] = waiting
	c.mu.Unlock()

	packet := &tagWriter{}
	packet.putU32(command)
	packet.putU32(tag)
	packet.bytes = append(packet.bytes, arguments.bytes...)

	if err := c.writePacket(controlChannel, packet.bytes, credentials); err != nil {
		c.mu.Lock()
		delete(c.replies, tag)
		c.mu.Unlock()
		return nil, err
	}

	answer := <-waiting
	return answer.payload, answer.err
}

// writeSamples sends bytes of samples to a stream.
func (c *connection) writeSamples(channel uint32, samples []byte) error {
	return c.writePacket(channel, samples, false)
}

// writePacket sends one packet: a descriptor and its payload.
func (c *connection) writePacket(channel uint32, payload []byte, credentials bool) error {
	packet := make([]byte, descriptorSize, descriptorSize+len(payload))
	binary.BigEndian.PutUint32(packet[0:], uint32(len(payload)))
	binary.BigEndian.PutUint32(packet[4:], channel)
	packet = append(packet, payload...)

	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if credentials {
		return writeWithCredentials(c.socket, packet)
	}
	_, err := c.socket.Write(packet)
	return err
}

// readPackets reads packets until the socket closes or fails. Then it ends
// the commands that wait for a reply.
func (c *connection) readPackets() {
	defer close(c.readerDone)

	var err error
	for err == nil {
		err = c.readPacket()
	}

	c.mu.Lock()
	c.readError = fmt.Errorf("%w: %v", errConnectionClosed, err)
	for tag, waiting := range c.replies {
		waiting <- reply{err: c.readError}
		delete(c.replies, tag)
	}
	c.mu.Unlock()
}

// readPacket reads one packet and handles it.
func (c *connection) readPacket() error {
	var descriptor [descriptorSize]byte
	if _, err := io.ReadFull(c.socket, descriptor[:]); err != nil {
		return err
	}
	length := binary.BigEndian.Uint32(descriptor[0:])
	channel := binary.BigEndian.Uint32(descriptor[4:])
	if length > maximumPacketSize {
		return fmt.Errorf("audio/pulse: packet of %d bytes is too large", length)
	}

	payload := make([]byte, length)
	if _, err := io.ReadFull(c.socket, payload); err != nil {
		return err
	}

	if channel != controlChannel {
		if c.handlers.samples != nil {
			c.handlers.samples(channel, payload)
		}
		return nil
	}
	return c.handleCommand(&tagReader{bytes: payload})
}

// handleCommand handles a command packet from the server.
func (c *connection) handleCommand(packet *tagReader) error {
	command := packet.u32()
	tag := packet.u32()
	if packet.err != nil {
		return packet.err
	}

	switch command {
	case commandReply:
		c.deliverReply(tag, reply{payload: packet})
	case commandError:
		c.deliverReply(tag, reply{err: serverError(packet.u32())})
	case commandRequest:
		channel := packet.u32()
		sizeBytes := packet.u32()
		if packet.err == nil && c.handlers.request != nil {
			c.handlers.request(channel, sizeBytes)
		}
	case commandPlaybackStreamKilled:
		channel := packet.u32()
		if packet.err == nil && c.handlers.killed != nil {
			c.handlers.killed(channel)
		}
	}
	// The client ignores the other commands, such as stream events.
	return nil
}

// deliverReply sends a reply to the command that waits for it.
func (c *connection) deliverReply(tag uint32, answer reply) {
	c.mu.Lock()
	waiting, ok := c.replies[tag]
	delete(c.replies, tag)
	c.mu.Unlock()

	if ok {
		waiting <- answer
	}
}
