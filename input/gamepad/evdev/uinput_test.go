//go:build linux

package evdev

import (
	"errors"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/gamepad"
)

// The test in this file makes a virtual gamepad with uinput and reads it
// through the backend. It needs write access to /dev/uinput and read access
// to the event device that uinput makes. Without them, it skips.

// Constants of linux/uinput.h, with the C names.
const (
	evSyn    = 0x00
	evUinput = 0x0101

	uiFFUpload = 1
	uiFFErase  = 2

	busUSB = 0x03
)

// uinputSetup is struct uinput_setup.
type uinputSetup struct {
	Bustype, Vendor, Product, Version uint16
	Name                              [80]byte
	FFEffectsMax                      uint32
}

// uinputAbsSetup is struct uinput_abs_setup.
type uinputAbsSetup struct {
	Code uint16
	_    uint16
	Info absInfo
}

// uinputFFUpload is struct uinput_ff_upload.
type uinputFFUpload struct {
	RequestID uint32
	Retval    int32
	Effect    ffEffect
	Old       ffEffect
}

// uinputFFErase is struct uinput_ff_erase.
type uinputFFErase struct {
	RequestID uint32
	Retval    int32
	EffectID  uint32
}

// uiIoc encodes an ioctl number of uinput, which has the type 'U'.
func uiIoc(direction, number, size uintptr) uintptr {
	return direction<<iocDirShift | 'U'<<iocTypeShift | number<<iocNRShift | size<<iocSizeShift
}

var (
	uiDevCreate      = uiIoc(0, 1, 0)
	uiDevDestroy     = uiIoc(0, 2, 0)
	uiDevSetup       = uiIoc(iocWrite, 3, unsafe.Sizeof(uinputSetup{}))
	uiAbsSetup       = uiIoc(iocWrite, 4, unsafe.Sizeof(uinputAbsSetup{}))
	uiSetEvBit       = uiIoc(iocWrite, 100, 4)
	uiSetKeyBit      = uiIoc(iocWrite, 101, 4)
	uiSetAbsBit      = uiIoc(iocWrite, 103, 4)
	uiSetFFBit       = uiIoc(iocWrite, 107, 4)
	uiBeginFFUpload  = uiIoc(iocRead|iocWrite, 200, unsafe.Sizeof(uinputFFUpload{}))
	uiEndFFUpload    = uiIoc(iocWrite, 201, unsafe.Sizeof(uinputFFUpload{}))
	uiBeginFFErase   = uiIoc(iocRead|iocWrite, 202, unsafe.Sizeof(uinputFFErase{}))
	uiEndFFErase     = uiIoc(iocWrite, 203, unsafe.Sizeof(uinputFFErase{}))
	virtualPadName   = "gamekit test gamepad"
	virtualPadButton = []uint16{
		btnSouth, btnEast, btnNorth, btnWest, btnTL, btnTR, btnTL2, btnTR2,
		btnSelect, btnStart, btnMode, btnThumbL, btnThumbR,
	}
)

// ioctlValue calls an ioctl that takes an integer, not a pointer.
func ioctlValue(fd int, request, value uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), request, value)
	if errno != 0 {
		return errno
	}
	return nil
}

// virtualPad is a gamepad that uinput makes. It answers the rumble requests
// of the kernel and records them.
type virtualPad struct {
	fd   int
	stop chan struct{}
	done chan struct{}

	mu sync.Mutex
	// uploads holds the rumble effects that the kernel uploaded.
	uploads []ffEffect
	// plays holds the values of the EV_FF events: 1 to play, 0 to stop.
	plays []int32
}

// newVirtualPad makes a virtual gamepad with two sticks, analog triggers, a
// hat and FF_RUMBLE. It skips the test when uinput is not available.
func newVirtualPad(t *testing.T) *virtualPad {
	t.Helper()
	fd, err := syscall.Open("/dev/uinput", syscall.O_RDWR|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		t.Skipf("uinput is not available: %v", err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			syscall.Close(fd)
			t.Fatal(err)
		}
	}
	for _, event := range []uintptr{evKey, evAbs, evFF} {
		must(ioctlValue(fd, uiSetEvBit, event))
	}
	for _, button := range virtualPadButton {
		must(ioctlValue(fd, uiSetKeyBit, uintptr(button)))
	}
	must(ioctlValue(fd, uiSetFFBit, ffRumble))
	axes := map[uint16]absInfo{
		absX: {Minimum: -32768, Maximum: 32767}, absY: {Minimum: -32768, Maximum: 32767},
		absRX: {Minimum: -32768, Maximum: 32767}, absRY: {Minimum: -32768, Maximum: 32767},
		absZ: {Minimum: 0, Maximum: 255}, absRZ: {Minimum: 0, Maximum: 255},
		absHat0X: {Minimum: -1, Maximum: 1}, absHat0Y: {Minimum: -1, Maximum: 1},
	}
	for code, info := range axes {
		must(ioctlValue(fd, uiSetAbsBit, uintptr(code)))
		setup := uinputAbsSetup{Code: code, Info: info}
		must(ioctl(fd, uiAbsSetup, unsafe.Pointer(&setup)))
	}
	setup := uinputSetup{Bustype: busUSB, Vendor: 0x1209, Product: 0x0001, Version: 1, FFEffectsMax: 4}
	copy(setup.Name[:], virtualPadName)
	must(ioctl(fd, uiDevSetup, unsafe.Pointer(&setup)))
	must(ioctlValue(fd, uiDevCreate, 0))

	v := &virtualPad{fd: fd, stop: make(chan struct{}), done: make(chan struct{})}
	go v.serve()
	t.Cleanup(v.destroy)
	return v
}

// serve answers the requests of the kernel until stop closes. An upload
// waits for the answer, so the backend's ioctl returns only then.
func (v *virtualPad) serve() {
	defer close(v.done)
	var events [16]inputEvent
	buffer := unsafe.Slice((*byte)(unsafe.Pointer(&events[0])), int(unsafe.Sizeof(events)))
	for {
		select {
		case <-v.stop:
			return
		default:
		}
		n, err := syscall.Read(v.fd, buffer)
		if err != nil || n <= 0 {
			time.Sleep(time.Millisecond)
			continue
		}
		for _, event := range events[:n/int(unsafe.Sizeof(events[0]))] {
			switch {
			case event.Type == evUinput && event.Code == uiFFUpload:
				upload := uinputFFUpload{RequestID: uint32(event.Value)}
				if ioctl(v.fd, uiBeginFFUpload, unsafe.Pointer(&upload)) == nil {
					v.mu.Lock()
					v.uploads = append(v.uploads, upload.Effect)
					v.mu.Unlock()
					upload.Retval = 0
					ioctl(v.fd, uiEndFFUpload, unsafe.Pointer(&upload))
				}
			case event.Type == evUinput && event.Code == uiFFErase:
				erase := uinputFFErase{RequestID: uint32(event.Value)}
				if ioctl(v.fd, uiBeginFFErase, unsafe.Pointer(&erase)) == nil {
					erase.Retval = 0
					ioctl(v.fd, uiEndFFErase, unsafe.Pointer(&erase))
				}
			case event.Type == evFF:
				v.mu.Lock()
				v.plays = append(v.plays, event.Value)
				v.mu.Unlock()
			}
		}
	}
}

// send writes events and a SYN_REPORT.
func (v *virtualPad) send(t *testing.T, events ...inputEvent) {
	t.Helper()
	writeEvents(t, v.fd, append(events, inputEvent{Type: evSyn})...)
}

// unplug removes the device.
func (v *virtualPad) unplug() {
	ioctlValue(v.fd, uiDevDestroy, 0)
}

// destroy removes the device and stops serve.
func (v *virtualPad) destroy() {
	v.unplug()
	close(v.stop)
	<-v.done
	syscall.Close(v.fd)
}

func (v *virtualPad) recorded() ([]ffEffect, []int32) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]ffEffect(nil), v.uploads...), append([]int32(nil), v.plays...)
}

// waitFor calls condition until it returns true or 5 seconds pass.
func waitFor(condition func() bool) bool {
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

// findPad scans until the backend reports the virtual gamepad.
func findPad(backend *Backend) gamepad.Gamepad {
	var found gamepad.Gamepad
	waitFor(func() bool {
		backend.scannedAt = time.Time{}
		for _, pad := range backend.Gamepads() {
			if pad.Name() == virtualPadName {
				found = pad
				return true
			}
		}
		return false
	})
	return found
}

func TestVirtualPad(t *testing.T) {
	virtual := newVirtualPad(t)
	backend := &Backend{}
	if err := backend.Open(); err != nil {
		t.Fatal(err)
	}
	defer backend.Close()

	pad := findPad(backend)
	if pad == nil {
		t.Fatalf("the backend did not find %q: the event device may not be readable", virtualPadName)
	}
	if pad.ID() < 0 {
		t.Errorf("ID = %d, want 0 or more", pad.ID())
	}

	virtual.send(t,
		inputEvent{Type: evKey, Code: btnSouth, Value: 1},
		inputEvent{Type: evAbs, Code: absX, Value: 32767},
		inputEvent{Type: evAbs, Code: absHat0Y, Value: -1},
		inputEvent{Type: evAbs, Code: absZ, Value: 255},
	)
	var state gamepad.State
	if !waitFor(func() bool {
		state = pad.State()
		return state.Buttons[gamepad.ButtonA] == gamepad.Pressed
	}) {
		t.Fatalf("button A did not go down: %+v", state)
	}
	if state.Buttons[gamepad.ButtonDPadUp] != gamepad.Pressed {
		t.Error("the hat did not press up")
	}
	if state.Axes[gamepad.AxisLeftX] != 1 || state.Axes[gamepad.AxisLeftTrigger] != 1 || state.Axes[gamepad.AxisRightTrigger] != -1 {
		t.Errorf("axes = %v", state.Axes)
	}

	if err := pad.Rumble(0.5, 1, 250*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	// The second rumble replaces the effect that the first uploaded.
	if err := pad.Rumble(1, 0, 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if err := pad.Rumble(0, 0, 0); err != nil {
		t.Fatal(err)
	}
	var uploads []ffEffect
	var plays []int32
	if !waitFor(func() bool {
		uploads, plays = virtual.recorded()
		return len(plays) >= 3
	}) {
		t.Fatalf("got %d plays, want 3", len(plays))
	}
	if len(uploads) != 2 {
		t.Fatalf("got %d uploads, want 2", len(uploads))
	}
	first := (*ffRumbleEffect)(unsafe.Pointer(&uploads[0].union))
	if uploads[0].Type != ffRumble || uploads[0].ReplayLength != 250 || first.StrongMagnitude != 0x7fff || first.WeakMagnitude != 0xffff {
		t.Errorf("first upload = %+v %+v", uploads[0], *first)
	}
	if uploads[1].ID != uploads[0].ID {
		t.Errorf("second upload has id %d, want %d", uploads[1].ID, uploads[0].ID)
	}
	if plays[0] != 1 || plays[1] != 1 || plays[2] != 0 {
		t.Errorf("plays = %v, want [1 1 0]", plays)
	}

	virtual.unplug()
	if !waitFor(func() bool { return len(backend.Gamepads()) == 0 || !containsPad(backend.Gamepads(), pad) }) {
		t.Fatal("the backend still reports the gamepad after it went away")
	}
	if err := pad.Rumble(1, 1, time.Second); err == nil || errors.Is(err, gamepad.ErrNotSupported) {
		t.Errorf("Rumble after disconnect = %v, want an error", err)
	}
}

func containsPad(pads []gamepad.Gamepad, pad gamepad.Gamepad) bool {
	for _, p := range pads {
		if p == pad {
			return true
		}
	}
	return false
}
