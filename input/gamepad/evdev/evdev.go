//go:build linux

// Package evdev registers the evdev gamepad backend on Linux. It reads the
// event devices in /dev/input directly, so it needs no library and no cgo.
//
//	import _ "github.com/bluescreen10/gamekit/input/gamepad/evdev"
//
// The backend uses the gamepads that the kernel maps to the standard layout
// (Documentation/input/gamepad.rst): an event device with BTN_SOUTH. The
// drivers of Xbox, PlayStation and Nintendo controllers do this. The user must
// be able to read the device. On a desktop with systemd-logind, the user of
// the active seat can. In a sandbox such as Flatpak, the application needs
// access to /dev/input.
//
// The backend finds new gamepads by a scan of /dev/input, at most once each
// second.
package evdev

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/gamepad"
)

// BackendName is the name of the backend in the gamepad registry.
const BackendName = "evdev"

func init() {
	gamepad.RegisterBackend(BackendName, newBackend)
}

// inputDirectory holds the event devices.
const inputDirectory = "/dev/input"

// scanInterval is the shortest time between two scans of inputDirectory.
const scanInterval = time.Second

func newBackend() gamepad.Backend {
	return &Backend{}
}

// Backend is the evdev gamepad backend. Its zero value is ready for Open.
type Backend struct {
	isOpen bool
	// pads holds the open gamepads by device path.
	pads map[string]*pad
	// rejected holds the devices that are not gamepads, so that a scan does
	// not open them again.
	rejected  map[string]bool
	scannedAt time.Time
}

// Open checks that the input directory exists.
func (b *Backend) Open() error {
	if b.isOpen {
		return errors.New("evdev: backend is already open")
	}
	if _, err := os.Stat(inputDirectory); err != nil {
		return fmt.Errorf("evdev: %w", err)
	}
	b.pads = map[string]*pad{}
	b.rejected = map[string]bool{}
	b.isOpen = true
	return nil
}

// Gamepads returns the open gamepads. It scans for new ones when scanInterval
// passed since the previous scan, and removes the ones that disconnected.
func (b *Backend) Gamepads() []gamepad.Gamepad {
	if time.Since(b.scannedAt) >= scanInterval {
		b.scan()
		b.scannedAt = time.Now()
	}
	result := make([]gamepad.Gamepad, 0, len(b.pads))
	for path, pad := range b.pads {
		if !pad.isConnected() {
			pad.close()
			delete(b.pads, path)
			continue
		}
		result = append(result, pad)
	}
	return result
}

// scan opens the event devices that it did not see before.
func (b *Backend) scan() {
	paths, err := filepath.Glob(filepath.Join(inputDirectory, "event*"))
	if err != nil {
		return
	}
	present := map[string]bool{}
	for _, path := range paths {
		present[path] = true
		if b.pads[path] != nil || b.rejected[path] {
			continue
		}
		pad, err := openPad(path)
		switch {
		case err == nil:
			b.pads[path] = pad
		case errors.Is(err, errNotGamepad):
			b.rejected[path] = true
		}
		// Other errors, such as EACCES just after udev made the node, are
		// tried again at the next scan.
	}
	for path := range b.rejected {
		if !present[path] {
			delete(b.rejected, path)
		}
	}
}

// Close closes all gamepads.
func (b *Backend) Close() error {
	for path, pad := range b.pads {
		pad.close()
		delete(b.pads, path)
	}
	b.isOpen = false
	return nil
}

var errNotGamepad = errors.New("evdev: device is not a gamepad")

// pad is one event device of a gamepad.
type pad struct {
	id   int
	name string
	// canRumble is set when the device has FF_RUMBLE and is open for
	// writing.
	canRumble bool
	// swapsNorthWest is set for drivers that report the left face button as
	// BTN_NORTH and the top face button as BTN_WEST.
	swapsNorthWest bool
	// axes holds the range of each absolute axis that the device has.
	axes map[uint16]absInfo

	mu sync.Mutex
	// fd is the open device, or -1 after the device disconnects. The
	// backend keeps a raw descriptor: os.File.Fd would make it blocking.
	fd int
	// keys holds the buttons that are down, by event code.
	keys map[uint16]bool
	// values holds the last value of each absolute axis.
	values map[uint16]int32
	// effectID is the id of the uploaded rumble effect, or -1.
	effectID int16
}

// openPad opens an event device and returns it if it is a gamepad.
func openPad(path string) (*pad, error) {
	canWrite := true
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		canWrite = false
		fd, err = syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	}
	if err != nil {
		return nil, err
	}

	keyBits := make([]byte, keyMax/8+1)
	if ioctl(fd, eviocgbit(evKey, len(keyBits)), unsafe.Pointer(&keyBits[0])) != nil || !hasBit(keyBits, btnSouth) {
		syscall.Close(fd)
		return nil, errNotGamepad
	}

	p := &pad{
		id:             deviceNumber(path),
		name:           deviceName(fd),
		swapsNorthWest: swapsNorthWest(path),
		axes:           map[uint16]absInfo{},
		fd:             fd,
		keys:           map[uint16]bool{},
		values:         map[uint16]int32{},
		effectID:       -1,
	}

	absBits := make([]byte, absMax/8+1)
	if ioctl(fd, eviocgbit(evAbs, len(absBits)), unsafe.Pointer(&absBits[0])) == nil {
		for code := range uint16(absMax + 1) {
			if !hasBit(absBits, int(code)) {
				continue
			}
			var info absInfo
			if ioctl(fd, eviocgabs(code), unsafe.Pointer(&info)) == nil && info.Maximum > info.Minimum {
				p.axes[code] = info
				p.values[code] = info.Value
			}
		}
	}

	keyState := make([]byte, keyMax/8+1)
	if ioctl(fd, eviocgkey(len(keyState)), unsafe.Pointer(&keyState[0])) == nil {
		for code := range uint16(keyMax + 1) {
			if hasBit(keyState, int(code)) {
				p.keys[code] = true
			}
		}
	}

	ffBits := make([]byte, ffMax/8+1)
	if canWrite && ioctl(fd, eviocgbit(evFF, len(ffBits)), unsafe.Pointer(&ffBits[0])) == nil {
		p.canRumble = hasBit(ffBits, ffRumble)
	}
	return p, nil
}

// deviceNumber returns N of /dev/input/eventN. It is unique among the devices
// that are connected.
func deviceNumber(path string) int {
	var number int
	fmt.Sscanf(filepath.Base(path), "event%d", &number)
	return number
}

// deviceName returns the name that the driver reports.
func deviceName(fd int) string {
	name := make([]byte, 256)
	if ioctl(fd, eviocgname(len(name)), unsafe.Pointer(&name[0])) != nil {
		return "Gamepad"
	}
	text, _, _ := strings.Cut(string(name), "\x00")
	if text == "" {
		return "Gamepad"
	}
	return text
}

// swapsNorthWest reports whether the driver of a device uses the old meaning
// of BTN_X and BTN_Y, which are now BTN_NORTH and BTN_WEST. The xpad driver
// reports the X label, the left button, as BTN_X, and the Y label, the top
// button, as BTN_Y.
func swapsNorthWest(path string) bool {
	driver, err := os.Readlink(filepath.Join("/sys/class/input", filepath.Base(path), "device/device/driver"))
	if err != nil {
		return false
	}
	return filepath.Base(driver) == "xpad"
}

func hasBit(bits []byte, bit int) bool {
	return bit/8 < len(bits) && bits[bit/8]&(1<<(bit%8)) != 0
}

// ID returns N of /dev/input/eventN.
func (p *pad) ID() int {
	return p.id
}

// Name returns the name that the driver reports.
func (p *pad) Name() string {
	return p.name
}

// isConnected reads the pending events and reports whether the device is
// still there.
func (p *pad) isConnected() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.readEvents()
	return p.fd >= 0
}

// readEvents applies the pending events of the device. The caller holds mu.
func (p *pad) readEvents() {
	if p.fd < 0 {
		return
	}
	var events [64]inputEvent
	buffer := unsafe.Slice((*byte)(unsafe.Pointer(&events[0])), int(unsafe.Sizeof(events)))
	for {
		n, err := syscall.Read(p.fd, buffer)
		if err != nil || n <= 0 {
			if err != syscall.EAGAIN && err != syscall.EINTR {
				// ENODEV: the gamepad disconnected.
				syscall.Close(p.fd)
				p.fd = -1
			}
			return
		}
		for _, event := range events[:n/int(unsafe.Sizeof(events[0]))] {
			switch event.Type {
			case evKey:
				p.keys[event.Code] = event.Value != 0
			case evAbs:
				p.values[event.Code] = event.Value
			}
		}
	}
}

// State applies the pending events and maps the device to the standard
// layout.
func (p *pad) State() gamepad.State {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.readEvents()
	if p.fd < 0 {
		return gamepad.RestState()
	}

	state := gamepad.RestState()
	west, north := uint16(btnWest), uint16(btnNorth)
	if p.swapsNorthWest {
		west, north = north, west
	}
	codes := [gamepad.ButtonCount]uint16{
		gamepad.ButtonA:           btnSouth,
		gamepad.ButtonB:           btnEast,
		gamepad.ButtonX:           west,
		gamepad.ButtonY:           north,
		gamepad.ButtonLeftBumper:  btnTL,
		gamepad.ButtonRightBumper: btnTR,
		gamepad.ButtonBack:        btnSelect,
		gamepad.ButtonStart:       btnStart,
		gamepad.ButtonGuide:       btnMode,
		gamepad.ButtonLeftThumb:   btnThumbL,
		gamepad.ButtonRightThumb:  btnThumbR,
		gamepad.ButtonDPadUp:      btnDPadUp,
		gamepad.ButtonDPadRight:   btnDPadRight,
		gamepad.ButtonDPadDown:    btnDPadDown,
		gamepad.ButtonDPadLeft:    btnDPadLeft,
	}
	for button, code := range codes {
		if p.keys[code] {
			state.Buttons[button] = gamepad.Pressed
		}
	}

	// Many drivers report the directional pad as a hat, not as buttons.
	if x, ok := p.axis(absHat0X); ok {
		if x < -0.5 {
			state.Buttons[gamepad.ButtonDPadLeft] = gamepad.Pressed
		}
		if x > 0.5 {
			state.Buttons[gamepad.ButtonDPadRight] = gamepad.Pressed
		}
	}
	if y, ok := p.axis(absHat0Y); ok {
		if y < -0.5 {
			state.Buttons[gamepad.ButtonDPadUp] = gamepad.Pressed
		}
		if y > 0.5 {
			state.Buttons[gamepad.ButtonDPadDown] = gamepad.Pressed
		}
	}

	// Evdev and package gamepad both report down as positive.
	sticks := [4]struct {
		axis gamepad.Axis
		code uint16
	}{
		{gamepad.AxisLeftX, absX},
		{gamepad.AxisLeftY, absY},
		{gamepad.AxisRightX, absRX},
		{gamepad.AxisRightY, absRY},
	}
	for _, stick := range sticks {
		if value, ok := p.axis(stick.code); ok {
			state.Axes[stick.axis] = value
		}
	}

	state.Axes[gamepad.AxisLeftTrigger] = p.trigger(absZ, absHat2Y, btnTL2)
	state.Axes[gamepad.AxisRightTrigger] = p.trigger(absRZ, absHat2X, btnTR2)
	return state
}

// axis returns an absolute axis scaled to -1 through 1. The caller holds mu.
func (p *pad) axis(code uint16) (float32, bool) {
	info, ok := p.axes[code]
	if !ok {
		return 0, false
	}
	value := p.values[code]
	scaled := float32(value-info.Minimum)/float32(info.Maximum-info.Minimum)*2 - 1
	return min(max(scaled, -1), 1), true
}

// trigger returns a trigger from the first analog axis that the device has.
// A device without an analog trigger has a digital one. The caller holds mu.
func (p *pad) trigger(code, alternative uint16, button uint16) float32 {
	if value, ok := p.axis(code); ok {
		return value
	}
	if value, ok := p.axis(alternative); ok {
		return value
	}
	if p.keys[button] {
		return 1
	}
	return -1
}

// Rumble uploads an FF_RUMBLE effect and plays it.
func (p *pad) Rumble(low, high float32, duration time.Duration) error {
	if !p.canRumble {
		return gamepad.ErrNotSupported
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fd < 0 {
		return errors.New("evdev: gamepad is disconnected")
	}
	if duration <= 0 || (low <= 0 && high <= 0) {
		return p.play(0)
	}

	effect := ffEffect{
		Type:         ffRumble,
		ID:           p.effectID,
		ReplayLength: uint16(min(duration.Milliseconds(), 0xffff)),
	}
	rumble := (*ffRumbleEffect)(unsafe.Pointer(&effect.union))
	rumble.StrongMagnitude = magnitude(low)
	rumble.WeakMagnitude = magnitude(high)
	if err := ioctl(p.fd, eviocsff, unsafe.Pointer(&effect)); err != nil {
		return fmt.Errorf("evdev: upload rumble: %w", err)
	}
	p.effectID = effect.ID
	return p.play(1)
}

// play starts (1) or stops (0) the uploaded effect. The caller holds mu.
func (p *pad) play(value int32) error {
	if p.effectID < 0 {
		return nil
	}
	event := inputEvent{Type: evFF, Code: uint16(p.effectID), Value: value}
	buffer := unsafe.Slice((*byte)(unsafe.Pointer(&event)), int(unsafe.Sizeof(event)))
	if _, err := syscall.Write(p.fd, buffer); err != nil {
		return fmt.Errorf("evdev: play rumble: %w", err)
	}
	return nil
}

func magnitude(strength float32) uint16 {
	strength = min(max(strength, 0), 1)
	return uint16(strength * 0xffff)
}

// close closes the device. The kernel removes the uploaded effect.
func (p *pad) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.fd >= 0 {
		syscall.Close(p.fd)
		p.fd = -1
	}
}
