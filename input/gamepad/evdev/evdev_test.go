//go:build linux

package evdev

import (
	"testing"
	"unsafe"
)

// TestStructSizes checks the sizes that the ioctl numbers encode against the
// sizes of the kernel structures.
func TestStructSizes(t *testing.T) {
	pointerSize := unsafe.Sizeof(uintptr(0))
	wantEffect := uintptr(48)
	wantEvent := uintptr(24)
	if pointerSize == 4 {
		wantEffect = 44
		wantEvent = 16
	}
	if got := unsafe.Sizeof(ffEffect{}); got != wantEffect {
		t.Errorf("sizeof(struct ff_effect) = %d, want %d", got, wantEffect)
	}
	if got := unsafe.Offsetof(ffEffect{}.union); got != 16 {
		t.Errorf("offsetof(struct ff_effect, u) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(inputEvent{}); got != wantEvent {
		t.Errorf("sizeof(struct input_event) = %d, want %d", got, wantEvent)
	}
	if got := unsafe.Sizeof(absInfo{}); got != 24 {
		t.Errorf("sizeof(struct input_absinfo) = %d, want 24", got)
	}
}

// TestIoctlNumbers checks the encoded requests against the values of the C
// macros on x86-64.
func TestIoctlNumbers(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("the expected values are for 64-bit platforms")
	}
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"EVIOCGNAME(256)", eviocgname(256), 0x81004506},
		{"EVIOCGBIT(EV_KEY, 96)", eviocgbit(evKey, 96), 0x80604521},
		{"EVIOCGABS(ABS_X)", eviocgabs(absX), 0x80184540},
		{"EVIOCSFF", eviocsff, 0x40304580},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s = %#x, want %#x", test.name, test.got, test.want)
		}
	}
}
