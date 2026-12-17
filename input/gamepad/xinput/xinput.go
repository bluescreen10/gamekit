//go:build windows

// Package xinput registers the XInput gamepad backend on Windows. XInput is
// part of Windows, so it needs no installation. It reads Xbox controllers and
// the controllers that work in XInput mode, up to four at a time.
//
//	import _ "github.com/bluescreen10/gamekit/input/gamepad/xinput"
//
// XInput reads the gamepads while another application is active. It has no
// public function for the Guide button, so the backend reads it through the
// undocumented XInputGetStateEx when that function exists.
package xinput

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/gamepad"
)

// BackendName is the name of the backend in the gamepad registry.
const BackendName = "xinput"

func init() {
	gamepad.RegisterBackend(BackendName, newBackend)
}

// Constants of XInput, with the C names.
const (
	xuserMaxCount = 4

	errorSuccess = 0

	xinputGamepadDPadUp        = 0x0001
	xinputGamepadDPadDown      = 0x0002
	xinputGamepadDPadLeft      = 0x0004
	xinputGamepadDPadRight     = 0x0008
	xinputGamepadStart         = 0x0010
	xinputGamepadBack          = 0x0020
	xinputGamepadLeftThumb     = 0x0040
	xinputGamepadRightThumb    = 0x0080
	xinputGamepadLeftShoulder  = 0x0100
	xinputGamepadRightShoulder = 0x0200
	xinputGamepadGuide         = 0x0400 // only from XInputGetStateEx
	xinputGamepadA             = 0x1000
	xinputGamepadB             = 0x2000
	xinputGamepadX             = 0x4000
	xinputGamepadY             = 0x8000

	// xinputGetStateExOrdinal is the export ordinal of XInputGetStateEx.
	xinputGetStateExOrdinal = 100
)

// buttonBits maps the bits of wButtons to the buttons of package gamepad.
var buttonBits = [gamepad.ButtonCount]uint16{
	gamepad.ButtonA:           xinputGamepadA,
	gamepad.ButtonB:           xinputGamepadB,
	gamepad.ButtonX:           xinputGamepadX,
	gamepad.ButtonY:           xinputGamepadY,
	gamepad.ButtonLeftBumper:  xinputGamepadLeftShoulder,
	gamepad.ButtonRightBumper: xinputGamepadRightShoulder,
	gamepad.ButtonBack:        xinputGamepadBack,
	gamepad.ButtonStart:       xinputGamepadStart,
	gamepad.ButtonGuide:       xinputGamepadGuide,
	gamepad.ButtonLeftThumb:   xinputGamepadLeftThumb,
	gamepad.ButtonRightThumb:  xinputGamepadRightThumb,
	gamepad.ButtonDPadUp:      xinputGamepadDPadUp,
	gamepad.ButtonDPadRight:   xinputGamepadDPadRight,
	gamepad.ButtonDPadDown:    xinputGamepadDPadDown,
	gamepad.ButtonDPadLeft:    xinputGamepadDPadLeft,
}

// xinputState is XINPUT_STATE.
type xinputState struct {
	dwPacketNumber uint32
	wButtons       uint16
	bLeftTrigger   uint8
	bRightTrigger  uint8
	sThumbLX       int16
	sThumbLY       int16
	sThumbRX       int16
	sThumbRY       int16
}

// xinputVibration is XINPUT_VIBRATION.
type xinputVibration struct {
	wLeftMotorSpeed  uint16
	wRightMotorSpeed uint16
}

// probeInterval is the time between two checks of an empty slot. XInput can
// take a long time to report that a slot is empty, so the backend does not
// check empty slots on every call.
const probeInterval = time.Second

// library holds the functions of an XInput DLL.
type library struct {
	getState uintptr
	setState uintptr
}

// loadLibrary loads the newest XInput DLL of the system. Windows 8 and later
// have xinput1_4.dll. Windows 7 has xinput9_1_0.dll, which has no
// XInputGetStateEx.
func loadLibrary() (library, error) {
	dll, err := syscall.LoadLibrary("xinput1_4.dll")
	if err != nil {
		dll, err = syscall.LoadLibrary("xinput9_1_0.dll")
	}
	if err != nil {
		return library{}, fmt.Errorf("xinput: load XInput: %w", err)
	}

	var lib library
	lib.getState, err = procAddressByOrdinal(dll, xinputGetStateExOrdinal)
	if err != nil {
		lib.getState, err = syscall.GetProcAddress(dll, "XInputGetState")
	}
	if err != nil {
		return library{}, fmt.Errorf("xinput: find XInputGetState: %w", err)
	}
	lib.setState, err = syscall.GetProcAddress(dll, "XInputSetState")
	if err != nil {
		return library{}, fmt.Errorf("xinput: find XInputSetState: %w", err)
	}
	return lib, nil
}

var procGetProcAddress = syscall.NewLazyDLL("kernel32.dll").NewProc("GetProcAddress")

// procAddressByOrdinal finds an export of a DLL by its ordinal.
// syscall.GetProcAddress takes only a name.
func procAddressByOrdinal(dll syscall.Handle, ordinal uintptr) (uintptr, error) {
	address, _, err := procGetProcAddress.Call(uintptr(dll), ordinal)
	if address == 0 {
		return 0, err
	}
	return address, nil
}

// state reads the state of a slot. It returns false if the slot is empty.
func (lib library) state(slot int) (xinputState, bool) {
	var state xinputState
	result, _, _ := syscall.SyscallN(lib.getState, uintptr(slot), uintptr(unsafe.Pointer(&state)))
	return state, result == errorSuccess
}

// vibrate sets the speeds of the motors of a slot.
func (lib library) vibrate(slot int, low, high float32) error {
	vibration := xinputVibration{
		wLeftMotorSpeed:  motorSpeed(low),
		wRightMotorSpeed: motorSpeed(high),
	}
	result, _, _ := syscall.SyscallN(lib.setState, uintptr(slot), uintptr(unsafe.Pointer(&vibration)))
	if result != errorSuccess {
		return fmt.Errorf("xinput: XInputSetState: %w", syscall.Errno(result))
	}
	return nil
}

func motorSpeed(strength float32) uint16 {
	strength = min(max(strength, 0), 1)
	return uint16(strength * 65535)
}

func newBackend() gamepad.Backend {
	return &Backend{}
}

// Backend is the XInput gamepad backend. Its zero value is ready for Open.
type Backend struct {
	lib      library
	isOpen   bool
	pads     [xuserMaxCount]*pad
	probedAt [xuserMaxCount]time.Time
}

// Open loads XInput.
func (b *Backend) Open() error {
	if b.isOpen {
		return errors.New("xinput: backend is already open")
	}
	lib, err := loadLibrary()
	if err != nil {
		return err
	}
	b.lib = lib
	b.isOpen = true
	return nil
}

// Gamepads returns the controllers in the four XInput slots.
func (b *Backend) Gamepads() []gamepad.Gamepad {
	now := time.Now()
	var result []gamepad.Gamepad
	for slot := range xuserMaxCount {
		if b.pads[slot] == nil && now.Sub(b.probedAt[slot]) < probeInterval {
			continue
		}
		_, connected := b.lib.state(slot)
		switch {
		case connected && b.pads[slot] == nil:
			b.pads[slot] = &pad{lib: b.lib, slot: slot}
		case !connected && b.pads[slot] != nil:
			b.pads[slot].disconnect()
			b.pads[slot] = nil
		}
		if !connected {
			b.probedAt[slot] = now
			continue
		}
		result = append(result, b.pads[slot])
	}
	return result
}

// Close stops the rumble of all controllers.
func (b *Backend) Close() error {
	for slot, pad := range b.pads {
		if pad != nil {
			pad.disconnect()
			b.pads[slot] = nil
		}
	}
	b.isOpen = false
	return nil
}

// pad is the controller in one XInput slot.
type pad struct {
	lib  library
	slot int

	mu sync.Mutex
	// isDisconnected is set when the controller leaves the slot. A new
	// controller in the slot gets a new pad.
	isDisconnected bool
	// rumbleStop ends the rumble that runs.
	rumbleStop *time.Timer
}

// ID returns the slot.
func (p *pad) ID() int {
	return p.slot
}

// Name returns a name with the slot number, because XInput does not report a
// product name.
func (p *pad) Name() string {
	return fmt.Sprintf("XInput Controller %d", p.slot+1)
}

// State reads the slot.
func (p *pad) State() gamepad.State {
	p.mu.Lock()
	isDisconnected := p.isDisconnected
	p.mu.Unlock()
	if isDisconnected {
		return gamepad.RestState()
	}
	raw, ok := p.lib.state(p.slot)
	if !ok {
		return gamepad.RestState()
	}

	var state gamepad.State
	for button, bit := range buttonBits {
		if raw.wButtons&bit != 0 {
			state.Buttons[button] = gamepad.Pressed
		}
	}
	// XInput reports up as positive. Package gamepad reports down as
	// positive, as GLFW does.
	state.Axes[gamepad.AxisLeftX] = stickAxis(raw.sThumbLX)
	state.Axes[gamepad.AxisLeftY] = -stickAxis(raw.sThumbLY)
	state.Axes[gamepad.AxisRightX] = stickAxis(raw.sThumbRX)
	state.Axes[gamepad.AxisRightY] = -stickAxis(raw.sThumbRY)
	state.Axes[gamepad.AxisLeftTrigger] = triggerAxis(raw.bLeftTrigger)
	state.Axes[gamepad.AxisRightTrigger] = triggerAxis(raw.bRightTrigger)
	return state
}

// stickAxis scales a thumbstick value to -1 through 1. The negative range is
// one step longer than the positive range.
func stickAxis(value int16) float32 {
	return max(float32(value)/32767, -1)
}

// triggerAxis scales a trigger value of 0 through 255 to -1 through 1.
func triggerAxis(value uint8) float32 {
	return float32(value)/255*2 - 1
}

// Rumble sets the motor speeds and starts a timer that stops them. XInput has
// no duration of its own.
func (p *pad) Rumble(low, high float32, duration time.Duration) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.isDisconnected {
		return errors.New("xinput: gamepad is disconnected")
	}
	if p.rumbleStop != nil {
		p.rumbleStop.Stop()
		p.rumbleStop = nil
	}
	if duration <= 0 {
		low, high = 0, 0
	}
	if err := p.lib.vibrate(p.slot, low, high); err != nil {
		return err
	}
	if low <= 0 && high <= 0 {
		return nil
	}
	var timer *time.Timer
	timer = time.AfterFunc(duration, func() {
		p.stopRumble(timer)
	})
	p.rumbleStop = timer
	return nil
}

// stopRumble stops the motors, unless a newer call to Rumble replaced the
// timer.
func (p *pad) stopRumble(timer *time.Timer) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rumbleStop != timer || p.isDisconnected {
		return
	}
	p.rumbleStop = nil
	_ = p.lib.vibrate(p.slot, 0, 0)
}

// disconnect marks the pad as gone and stops its rumble.
func (p *pad) disconnect() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rumbleStop != nil {
		p.rumbleStop.Stop()
		p.rumbleStop = nil
		_ = p.lib.vibrate(p.slot, 0, 0)
	}
	p.isDisconnected = true
}
