//go:build linux

package evdev

import (
	"syscall"
	"unsafe"
)

// Constants of linux/input.h and linux/input-event-codes.h, with the C names.
const (
	evKey = 0x01
	evAbs = 0x03
	evFF  = 0x15

	keyMax = 0x2ff
	absMax = 0x3f
	ffMax  = 0x7f

	btnSouth     = 0x130
	btnEast      = 0x131
	btnNorth     = 0x133
	btnWest      = 0x134
	btnTL        = 0x136
	btnTR        = 0x137
	btnTL2       = 0x138
	btnTR2       = 0x139
	btnSelect    = 0x13a
	btnStart     = 0x13b
	btnMode      = 0x13c
	btnThumbL    = 0x13d
	btnThumbR    = 0x13e
	btnDPadUp    = 0x220
	btnDPadDown  = 0x221
	btnDPadLeft  = 0x222
	btnDPadRight = 0x223

	absX     = 0x00
	absY     = 0x01
	absZ     = 0x02
	absRX    = 0x03
	absRY    = 0x04
	absRZ    = 0x05
	absHat0X = 0x10
	absHat0Y = 0x11
	absHat2X = 0x14
	absHat2Y = 0x15

	ffRumble = 0x50
)

// inputEvent is struct input_event. The time is a struct timeval of two longs.
type inputEvent struct {
	Sec   int
	Usec  int
	Type  uint16
	Code  uint16
	Value int32
}

// absInfo is struct input_absinfo.
type absInfo struct {
	Value      int32
	Minimum    int32
	Maximum    int32
	Fuzz       int32
	Flat       int32
	Resolution int32
}

// ffEffect is struct ff_effect. The union is as large as its largest member,
// struct ff_periodic_effect, which ends with a pointer.
type ffEffect struct {
	Type            uint16
	ID              int16
	Direction       uint16
	TriggerButton   uint16
	TriggerInterval uint16
	ReplayLength    uint16
	ReplayDelay     uint16
	union           struct {
		data    [6]uint32
		pointer uintptr
	}
}

// ffRumbleEffect is struct ff_rumble_effect, a member of the union of
// ffEffect.
type ffRumbleEffect struct {
	StrongMagnitude uint16
	WeakMagnitude   uint16
}

// Encoding of the ioctl numbers of linux/ioctl.h.
const (
	iocWrite = 1
	iocRead  = 2

	iocNRShift   = 0
	iocTypeShift = 8
	iocSizeShift = 16
	iocDirShift  = 30
)

func ioc(direction, number, size uintptr) uintptr {
	return direction<<iocDirShift | 'E'<<iocTypeShift | number<<iocNRShift | size<<iocSizeShift
}

// eviocgname is EVIOCGNAME(len).
func eviocgname(length int) uintptr {
	return ioc(iocRead, 0x06, uintptr(length))
}

// eviocgkey is EVIOCGKEY(len).
func eviocgkey(length int) uintptr {
	return ioc(iocRead, 0x18, uintptr(length))
}

// eviocgbit is EVIOCGBIT(ev, len).
func eviocgbit(event, length int) uintptr {
	return ioc(iocRead, uintptr(0x20+event), uintptr(length))
}

// eviocgabs is EVIOCGABS(abs).
func eviocgabs(axis uint16) uintptr {
	return ioc(iocRead, uintptr(0x40+axis), unsafe.Sizeof(absInfo{}))
}

// eviocsff is EVIOCSFF.
var eviocsff = ioc(iocWrite, 0x80, unsafe.Sizeof(ffEffect{}))

func ioctl(fd int, request uintptr, argument unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), request, uintptr(argument))
	if errno != 0 {
		return errno
	}
	return nil
}
