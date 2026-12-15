//go:build darwin && cgo

package coreaudio

import (
	"fmt"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// The package calls the C functions of AudioToolbox, CoreAudio and libdispatch
// through package objc, by their symbols. An OSStatus result is 32 bits, and
// on arm64 the upper half of the result register is undefined, so status
// keeps the lower 32 bits.

// Constants of CoreAudio, with the C names. A four-character code is the
// big-endian value of its characters.
const (
	kAudioFormatLinearPCM    = 0x6c70636d // 'lpcm'
	kAudioFormatFlagIsFloat  = 1 << 0
	kAudioFormatFlagIsPacked = 1 << 3

	kAudioObjectSystemObject                  = 1
	kAudioHardwarePropertyDefaultOutputDevice = 0x644f7574 // 'dOut'
	kAudioDevicePropertyNominalSampleRate     = 0x6e737274 // 'nsrt'
	kAudioObjectPropertyScopeGlobal           = 0x676c6f62 // 'glob'
	kAudioObjectPropertyElementMain           = 0
	qosClassUserInteractive                   = 0x21
)

var (
	audioQueueNewOutputWithDispatchQueueFunction = objc.FunctionNamed("AudioQueueNewOutputWithDispatchQueue")
	audioQueueAllocateBufferFunction             = objc.FunctionNamed("AudioQueueAllocateBuffer")
	audioQueueEnqueueBufferFunction              = objc.FunctionNamed("AudioQueueEnqueueBuffer")
	audioQueueStartFunction                      = objc.FunctionNamed("AudioQueueStart")
	audioQueuePauseFunction                      = objc.FunctionNamed("AudioQueuePause")
	audioQueueStopFunction                       = objc.FunctionNamed("AudioQueueStop")
	audioQueueDisposeFunction                    = objc.FunctionNamed("AudioQueueDispose")
	audioObjectGetPropertyDataFunction           = objc.FunctionNamed("AudioObjectGetPropertyData")
	dispatchQueueAttrMakeWithQOSClassFunction    = objc.FunctionNamed("dispatch_queue_attr_make_with_qos_class")
	dispatchQueueCreateFunction                  = objc.FunctionNamed("dispatch_queue_create")
	dispatchSyncFunction                         = objc.FunctionNamed("dispatch_sync")
	dispatchReleaseFunction                      = objc.FunctionNamed("dispatch_release")
)

// audioStreamBasicDescription is the AudioStreamBasicDescription of
// CoreAudio.
type audioStreamBasicDescription struct {
	sampleRate       float64
	formatID         uint32
	formatFlags      uint32
	bytesPerPacket   uint32
	framesPerPacket  uint32
	bytesPerFrame    uint32
	channelsPerFrame uint32
	bitsPerChannel   uint32
	reserved         uint32
}

// audioQueueBuffer is the AudioQueueBuffer of AudioToolbox. The audio queue
// owns its memory.
type audioQueueBuffer struct {
	audioDataBytesCapacity    uint32
	audioData                 unsafe.Pointer
	audioDataByteSize         uint32
	packetDescriptions        unsafe.Pointer
	packetDescriptionCapacity uint32
	packetDescriptionCount    uint32
}

// audioObjectPropertyAddress is the AudioObjectPropertyAddress of CoreAudio.
type audioObjectPropertyAddress struct {
	selector uint32
	scope    uint32
	element  uint32
}

// statusError returns an error for an OSStatus that is not zero, or nil.
func statusError(function string, result uintptr) error {
	status := int32(uint32(result & 0xffffffff))
	if status == 0 {
		return nil
	}
	return fmt.Errorf("audio/coreaudio: %s failed with status %d", function, status)
}

// audioQueueNewOutputWithDispatchQueue makes an output audio queue that calls
// a block on a dispatch queue when it needs a buffer.
func audioQueueNewOutputWithDispatchQueue(format *audioStreamBasicDescription, queue, block uintptr) (uintptr, error) {
	var audioQueue uintptr
	result := objc.CallOUUOOO(audioQueueNewOutputWithDispatchQueueFunction, unsafe.Pointer(&audioQueue),
		unsafe.Pointer(format), 0, queue, block)
	return audioQueue, statusError("AudioQueueNewOutputWithDispatchQueue", result)
}

// audioQueueAllocateBuffer makes a buffer of a size in bytes for an audio
// queue.
func audioQueueAllocateBuffer(audioQueue uintptr, sizeBytes int) (*audioQueueBuffer, error) {
	var buffer *audioQueueBuffer
	result := objc.CallOOOU(audioQueueAllocateBufferFunction, audioQueue, uintptr(sizeBytes),
		unsafe.Pointer(&buffer))
	return buffer, statusError("AudioQueueAllocateBuffer", result)
}

// audioQueueEnqueueBuffer gives a filled buffer to an audio queue.
func audioQueueEnqueueBuffer(audioQueue uintptr, buffer *audioQueueBuffer) error {
	result := objc.CallOOOOO(audioQueueEnqueueBufferFunction, audioQueue, uintptr(unsafe.Pointer(buffer)), 0, 0)
	return statusError("AudioQueueEnqueueBuffer", result)
}

// audioQueueStart starts or continues the playback of an audio queue.
func audioQueueStart(audioQueue uintptr) error {
	return statusError("AudioQueueStart", objc.CallOOO(audioQueueStartFunction, audioQueue, 0))
}

// audioQueuePause pauses the playback of an audio queue.
func audioQueuePause(audioQueue uintptr) error {
	return statusError("AudioQueuePause", objc.CallOO(audioQueuePauseFunction, audioQueue))
}

// audioQueueStop stops the playback of an audio queue at once.
func audioQueueStop(audioQueue uintptr) error {
	return statusError("AudioQueueStop", objc.CallOOO(audioQueueStopFunction, audioQueue, 1))
}

// audioQueueDispose releases an audio queue and its buffers at once.
func audioQueueDispose(audioQueue uintptr) error {
	return statusError("AudioQueueDispose", objc.CallOOO(audioQueueDisposeFunction, audioQueue, 1))
}

// defaultOutputSampleRate returns the nominal sample rate of the default
// output device.
func defaultOutputSampleRate() (int, error) {
	var device uint32
	address := audioObjectPropertyAddress{
		selector: kAudioHardwarePropertyDefaultOutputDevice,
		scope:    kAudioObjectPropertyScopeGlobal,
		element:  kAudioObjectPropertyElementMain,
	}
	if err := audioObjectGetPropertyData(kAudioObjectSystemObject, &address, unsafe.Pointer(&device),
		unsafe.Sizeof(device)); err != nil {
		return 0, err
	}

	var sampleRate float64
	address.selector = kAudioDevicePropertyNominalSampleRate
	if err := audioObjectGetPropertyData(uintptr(device), &address, unsafe.Pointer(&sampleRate),
		unsafe.Sizeof(sampleRate)); err != nil {
		return 0, err
	}
	return int(sampleRate), nil
}

// audioObjectGetPropertyData reads a property of an audio object into data,
// which has a size in bytes.
func audioObjectGetPropertyData(object uintptr, address *audioObjectPropertyAddress, data unsafe.Pointer,
	sizeBytes uintptr) error {
	size := uint32(sizeBytes)
	result := objc.CallOOUOOUU(audioObjectGetPropertyDataFunction, object, unsafe.Pointer(address), 0, 0,
		unsafe.Pointer(&size), data)
	return statusError("AudioObjectGetPropertyData", result)
}

// queueLabel is the label of the dispatch queues of the package. It is a C
// string that lives as long as the program.
var queueLabel = []byte("com.bluescreen10.gamekit.audio\x00")

// newSerialDispatchQueue makes a serial dispatch queue that runs at the
// priority of user interaction, which audio needs.
func newSerialDispatchQueue() uintptr {
	attributes := objc.CallOOOO(dispatchQueueAttrMakeWithQOSClassFunction, 0, qosClassUserInteractive, 0)
	return objc.CallOUO(dispatchQueueCreateFunction, unsafe.Pointer(&queueLabel[0]), attributes)
}

// dispatchSync runs a function on a dispatch queue and waits until it
// returns.
func dispatchSync(queue uintptr, function func()) {
	block := objc.NewBlock(true, func(a, b, c uintptr) {
		function()
	})
	defer objc.ReleaseBlock(block)
	objc.CallVOO(dispatchSyncFunction, queue, uintptr(block))
}

// dispatchRelease releases a dispatch queue.
func dispatchRelease(queue uintptr) {
	objc.CallVO(dispatchReleaseFunction, queue)
}
