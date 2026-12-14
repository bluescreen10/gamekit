//go:build windows

package wasapi

import (
	"fmt"
	"syscall"
	"unsafe"
)

// This file is the contact of the package with Windows. It follows the naming
// convention of ui/win32: a function is win32 and its Windows name, a COM
// method is win32, its interface without the I, and the method, and a
// constant or a struct is its Windows name in camel case.

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	procCreateEvent            = kernel32.NewProc("CreateEventW")
	procSetEvent               = kernel32.NewProc("SetEvent")
	procWaitForMultipleObjects = kernel32.NewProc("WaitForMultipleObjects")
	procCloseHandle            = kernel32.NewProc("CloseHandle")
	procCoInitializeEx         = ole32.NewProc("CoInitializeEx")
	procCoUninitialize         = ole32.NewProc("CoUninitialize")
	procCoCreateInstance       = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree          = ole32.NewProc("CoTaskMemFree")
)

const (
	coinitMultithreaded = 0x0
	clsctxAll           = 0x17
	waitObject0         = 0x0
	waitTimeout         = 0x102

	eRender  = 0
	eConsole = 0

	audclntSharemodeShared              = 0
	audclntStreamflagsEventcallback     = 0x00040000
	audclntStreamflagsAutoconvertPCM    = 0x80000000
	audclntStreamflagsSrcDefaultQuality = 0x08000000
	audclntBufferflagsSilent            = 0x2

	waveFormatIEEEFloat = 3

	sOK    = 0
	sFalse = 1
)

// guid is the GUID of Windows.
type guid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

var (
	clsidMMDeviceEnumerator  = &guid{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
	iidIMMDeviceEnumerator   = &guid{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
	iidIAudioClient          = &guid{0x1cb9ad4c, 0xdbfa, 0x4c32, [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
	iidIAudioRenderClient    = &guid{0xf294acfc, 0x3146, 0x4483, [8]byte{0xa7, 0xbf, 0xad, 0xdc, 0xa7, 0xc2, 0x60, 0xe2}}
	iidIMMNotificationClient = &guid{0x7991eec9, 0x7e89, 0x4d85, [8]byte{0x83, 0x90, 0x6c, 0x70, 0x3c, 0xec, 0x60, 0xc0}}
	iidIUnknown              = &guid{0x00000000, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

// waveFormatEx is the WAVEFORMATEX of Windows. Windows reads its first 18
// bytes. The Go struct has 2 more bytes of padding at the end.
type waveFormatEx struct {
	formatTag      uint16
	channels       uint16
	samplesPerSec  uint32
	avgBytesPerSec uint32
	blockAlign     uint16
	bitsPerSample  uint16
	size           uint16
}

// hresult is the result of a COM method or function.
type hresult uint32

func (h hresult) failed() bool {
	return int32(h) < 0
}

// check returns an error for a failed result, or nil.
func (h hresult) check(function string) error {
	if !h.failed() {
		return nil
	}
	return fmt.Errorf("audio/wasapi: %s failed with HRESULT 0x%08x", function, uint32(h))
}

// handle is a handle of Windows.
type handle uintptr

// comObject is a pointer to a COM interface. Its first word points at the
// table of the methods of the interface.
type comObject uintptr

// memoryAt returns an address that Windows gave as a pointer. Windows
// memory does not move, so the conversion is safe.
func memoryAt(address uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}

// comCall calls the method at an index in the method table of an object.
//
//go:uintptrescapes
func comCall(object comObject, index int, args ...uintptr) hresult {
	table := *(*uintptr)(memoryAt(uintptr(object)))
	method := *(*uintptr)(memoryAt(table + uintptr(index)*unsafe.Sizeof(uintptr(0))))

	all := append([]uintptr{uintptr(object)}, args...)
	result, _, _ := syscall.SyscallN(method, all...)
	return hresult(result)
}

// int64Args returns the argument slots of a 64-bit value: one slot on 64-bit
// Windows, and two on 32-bit Windows.
func int64Args(value int64) []uintptr {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		return []uintptr{uintptr(value)}
	}
	return []uintptr{uintptr(uint32(value)), uintptr(uint32(uint64(value) >> 32))}
}

// ---- Functions ----

func win32CreateEvent() (handle, error) {
	event, _, err := procCreateEvent.Call(0, 0, 0, 0)
	if event == 0 {
		return 0, fmt.Errorf("audio/wasapi: CreateEvent failed: %w", err)
	}
	return handle(event), nil
}

func win32SetEvent(event handle) {
	procSetEvent.Call(uintptr(event))
}

// win32WaitForMultipleObjects waits until one of the events is signaled, or
// until the timeout in milliseconds. It returns the index of the event, or -1
// for the timeout.
func win32WaitForMultipleObjects(events []handle, timeoutMS uint32) int {
	result, _, _ := procWaitForMultipleObjects.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), 0,
		uintptr(timeoutMS))
	if result >= waitObject0 && result < waitObject0+uintptr(len(events)) {
		return int(result - waitObject0)
	}
	return -1
}

func win32CloseHandle(object handle) {
	procCloseHandle.Call(uintptr(object))
}

func win32CoInitializeEx(flags uint32) hresult {
	result, _, _ := procCoInitializeEx.Call(0, uintptr(flags))
	return hresult(result)
}

func win32CoUninitialize() {
	procCoUninitialize.Call()
}

func win32CoCreateInstance(clsid *guid, context uint32, iid *guid) (comObject, hresult) {
	var object comObject
	result, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(clsid)), 0, uintptr(context),
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&object)))
	return object, hresult(result)
}

func win32CoTaskMemFree(memory unsafe.Pointer) {
	procCoTaskMemFree.Call(uintptr(memory))
}

// ---- COM methods ----

func win32UnknownRelease(object comObject) {
	comCall(object, 2)
}

func win32MMDeviceEnumeratorGetDefaultAudioEndpoint(enumerator comObject, flow, role uint32) (comObject, hresult) {
	var device comObject
	result := comCall(enumerator, 4, uintptr(flow), uintptr(role), uintptr(unsafe.Pointer(&device)))
	return device, result
}

func win32MMDeviceEnumeratorRegisterEndpointNotificationCallback(enumerator, client comObject) hresult {
	return comCall(enumerator, 6, uintptr(client))
}

func win32MMDeviceEnumeratorUnregisterEndpointNotificationCallback(enumerator, client comObject) hresult {
	return comCall(enumerator, 7, uintptr(client))
}

func win32MMDeviceActivate(device comObject, iid *guid, context uint32) (comObject, hresult) {
	var object comObject
	result := comCall(device, 3, uintptr(unsafe.Pointer(iid)), uintptr(context), 0, uintptr(unsafe.Pointer(&object)))
	return object, result
}

func win32AudioClientInitialize(client comObject, shareMode, flags uint32, bufferDuration, periodicity int64,
	format *waveFormatEx) hresult {
	args := []uintptr{uintptr(shareMode), uintptr(flags)}
	args = append(args, int64Args(bufferDuration)...)
	args = append(args, int64Args(periodicity)...)
	args = append(args, uintptr(unsafe.Pointer(format)), 0)
	return comCall(client, 3, args...)
}

func win32AudioClientGetBufferSize(client comObject) (uint32, hresult) {
	var frames uint32
	result := comCall(client, 4, uintptr(unsafe.Pointer(&frames)))
	return frames, result
}

func win32AudioClientGetCurrentPadding(client comObject) (uint32, hresult) {
	var frames uint32
	result := comCall(client, 6, uintptr(unsafe.Pointer(&frames)))
	return frames, result
}

// win32AudioClientGetMixFormat returns the sample rate of the format that the
// audio engine mixes in.
func win32AudioClientGetMixFormat(client comObject) (uint32, hresult) {
	var format *waveFormatEx
	result := comCall(client, 8, uintptr(unsafe.Pointer(&format)))
	if result.failed() {
		return 0, result
	}
	sampleRate := format.samplesPerSec
	win32CoTaskMemFree(unsafe.Pointer(format))
	return sampleRate, result
}

func win32AudioClientStart(client comObject) hresult {
	return comCall(client, 10)
}

func win32AudioClientStop(client comObject) hresult {
	return comCall(client, 11)
}

func win32AudioClientSetEventHandle(client comObject, event handle) hresult {
	return comCall(client, 13, uintptr(event))
}

func win32AudioClientGetService(client comObject, iid *guid) (comObject, hresult) {
	var service comObject
	result := comCall(client, 14, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&service)))
	return service, result
}

// win32AudioRenderClientGetBuffer returns the buffer for a number of frames
// as interleaved samples.
func win32AudioRenderClientGetBuffer(render comObject, frames, channels uint32) ([]float32, hresult) {
	var data *float32
	result := comCall(render, 3, uintptr(frames), uintptr(unsafe.Pointer(&data)))
	if result.failed() {
		return nil, result
	}
	return unsafe.Slice(data, frames*channels), result
}

func win32AudioRenderClientReleaseBuffer(render comObject, frames, flags uint32) hresult {
	return comCall(render, 4, uintptr(frames), uintptr(flags))
}

// ---- The notification client, a COM object implemented in Go ----

// notificationClient is an IMMNotificationClient. Windows holds it by the
// address of its first word, which points at its method table. It lives in
// Go memory, which the garbage collector does not move, and the Device keeps
// it alive while it is registered.
type notificationClient struct {
	vtable *uintptr

	// defaultChanged is the event that the client signals when the default
	// output device changes.
	defaultChanged handle
}

var notificationMethods = []uintptr{
	syscall.NewCallback(notificationQueryInterface),
	syscall.NewCallback(notificationAddRef),
	syscall.NewCallback(notificationRelease),
	syscall.NewCallback(notificationOnDeviceStateChanged),
	syscall.NewCallback(notificationOnDeviceAdded),
	syscall.NewCallback(notificationOnDeviceRemoved),
	syscall.NewCallback(notificationOnDefaultDeviceChanged),
	propertyValueChangedCallback(),
}

func newNotificationClient(defaultChanged handle) *notificationClient {
	return &notificationClient{vtable: &notificationMethods[0], defaultChanged: defaultChanged}
}

func (c *notificationClient) com() comObject {
	return comObject(unsafe.Pointer(c))
}

func notificationQueryInterface(this, iid, result uintptr) uintptr {
	out := (*uintptr)(memoryAt(result))
	requested := *(*guid)(memoryAt(iid))
	if requested == *iidIUnknown || requested == *iidIMMNotificationClient {
		*out = this
		return sOK
	}
	*out = 0
	return 0x80004002 // E_NOINTERFACE
}

// notificationAddRef and notificationRelease count no references: the
// Device owns the object and unregisters it before it releases it.
func notificationAddRef(this uintptr) uintptr {
	return 1
}

func notificationRelease(this uintptr) uintptr {
	return 1
}

func notificationOnDeviceStateChanged(this, deviceID, state uintptr) uintptr {
	return sOK
}

func notificationOnDeviceAdded(this, deviceID uintptr) uintptr {
	return sOK
}

func notificationOnDeviceRemoved(this, deviceID uintptr) uintptr {
	return sOK
}

func notificationOnDefaultDeviceChanged(this, flow, role, deviceID uintptr) uintptr {
	if flow == eRender && role == eConsole {
		client := (*notificationClient)(memoryAt(this))
		win32SetEvent(client.defaultChanged)
	}
	return sOK
}

// propertyValueChangedCallback returns the callback of
// OnPropertyValueChanged. It takes a PROPERTYKEY of 20 bytes by value. 64-bit
// Windows passes it by reference in one slot. 32-bit Windows copies it to the
// stack in five slots, and the callee removes them, so the callback must take
// them all.
func propertyValueChangedCallback() uintptr {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		return syscall.NewCallback(notificationOnPropertyValueChanged)
	}
	return syscall.NewCallback(notificationOnPropertyValueChanged32)
}

func notificationOnPropertyValueChanged(this, deviceID, key uintptr) uintptr {
	return sOK
}

func notificationOnPropertyValueChanged32(this, deviceID, key0, key1, key2, key3, key4 uintptr) uintptr {
	return sOK
}
