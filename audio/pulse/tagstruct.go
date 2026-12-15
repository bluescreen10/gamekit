//go:build linux

package pulse

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

// A tag struct is the encoding of the arguments of a command of the
// PulseAudio protocol. Each value starts with a byte that tells its type.
// Integers are big-endian.
const (
	tagString      = 't'
	tagNullString  = 'N'
	tagU32         = 'L'
	tagU8          = 'B'
	tagU64         = 'R'
	tagArbitrary   = 'x'
	tagTrue        = '1'
	tagFalse       = '0'
	tagSampleSpec  = 'a'
	tagChannelMap  = 'm'
	tagCVolume     = 'v'
	tagPropertyMap = 'P'
)

// tagWriter encodes the values of a tag struct.
type tagWriter struct {
	bytes []byte
}

func (w *tagWriter) putU32(value uint32) {
	w.bytes = append(w.bytes, tagU32)
	w.bytes = binary.BigEndian.AppendUint32(w.bytes, value)
}

func (w *tagWriter) putU8(value uint8) {
	w.bytes = append(w.bytes, tagU8, value)
}

func (w *tagWriter) putBool(value bool) {
	if value {
		w.bytes = append(w.bytes, tagTrue)
		return
	}
	w.bytes = append(w.bytes, tagFalse)
}

// putString encodes a string that is not null.
func (w *tagWriter) putString(value string) {
	w.bytes = append(w.bytes, tagString)
	w.bytes = append(w.bytes, value...)
	w.bytes = append(w.bytes, 0)
}

// putNullString encodes the null string, which selects a default, such as
// the default sink.
func (w *tagWriter) putNullString() {
	w.bytes = append(w.bytes, tagNullString)
}

// putArbitrary encodes a block of bytes with its length.
func (w *tagWriter) putArbitrary(value []byte) {
	w.bytes = append(w.bytes, tagArbitrary)
	w.bytes = binary.BigEndian.AppendUint32(w.bytes, uint32(len(value)))
	w.bytes = append(w.bytes, value...)
}

func (w *tagWriter) putSampleSpec(spec sampleSpec) {
	w.bytes = append(w.bytes, tagSampleSpec, spec.format, spec.channels)
	w.bytes = binary.BigEndian.AppendUint32(w.bytes, spec.rate)
}

func (w *tagWriter) putChannelMap(positions []uint8) {
	w.bytes = append(w.bytes, tagChannelMap, uint8(len(positions)))
	w.bytes = append(w.bytes, positions...)
}

// putCVolume encodes the same volume for a number of channels.
func (w *tagWriter) putCVolume(channels int, volume uint32) {
	w.bytes = append(w.bytes, tagCVolume, uint8(channels))
	for range channels {
		w.bytes = binary.BigEndian.AppendUint32(w.bytes, volume)
	}
}

// putPropertyMap encodes a property list of strings. The protocol stores a
// string value with its terminating zero byte.
func (w *tagWriter) putPropertyMap(properties map[string]string) {
	w.bytes = append(w.bytes, tagPropertyMap)
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	for _, key := range keys {
		value := append([]byte(properties[key]), 0)
		w.putString(key)
		w.putU32(uint32(len(value)))
		w.putArbitrary(value)
	}
	w.putNullString()
}

// errShortTagStruct is the error for a tag struct that ends inside a value.
var errShortTagStruct = errors.New("audio/pulse: tag struct is too short")

// tagReader decodes the values of a tag struct. After the first error, every
// method returns a zero value, and err keeps the first error.
type tagReader struct {
	bytes []byte
	err   error
}

// take returns the next n bytes after a type byte, or nil after an error.
func (r *tagReader) take(tag byte, n int) []byte {
	if r.err != nil {
		return nil
	}
	if len(r.bytes) < 1+n {
		r.err = errShortTagStruct
		return nil
	}
	if r.bytes[0] != tag {
		r.err = fmt.Errorf("audio/pulse: tag struct has type %q, want %q", r.bytes[0], tag)
		return nil
	}
	value := r.bytes[1 : 1+n]
	r.bytes = r.bytes[1+n:]
	return value
}

func (r *tagReader) u32() uint32 {
	value := r.take(tagU32, 4)
	if value == nil {
		return 0
	}
	return binary.BigEndian.Uint32(value)
}

func (r *tagReader) u8() uint8 {
	value := r.take(tagU8, 1)
	if value == nil {
		return 0
	}
	return value[0]
}

func (r *tagReader) bool() bool {
	if r.err == nil && len(r.bytes) > 0 && r.bytes[0] == tagTrue {
		r.bytes = r.bytes[1:]
		return true
	}
	r.take(tagFalse, 0)
	return false
}

// string returns a string, or "" for the null string.
func (r *tagReader) string() string {
	if r.err != nil {
		return ""
	}
	if len(r.bytes) > 0 && r.bytes[0] == tagNullString {
		r.bytes = r.bytes[1:]
		return ""
	}
	if len(r.bytes) == 0 || r.bytes[0] != tagString {
		r.take(tagString, 0)
		return ""
	}

	for i := 1; i < len(r.bytes); i++ {
		if r.bytes[i] == 0 {
			value := string(r.bytes[1:i])
			r.bytes = r.bytes[i+1:]
			return value
		}
	}
	r.err = errShortTagStruct
	return ""
}

func (r *tagReader) arbitrary() []byte {
	header := r.take(tagArbitrary, 4)
	if header == nil {
		return nil
	}
	length := int(binary.BigEndian.Uint32(header))
	if len(r.bytes) < length {
		r.err = errShortTagStruct
		return nil
	}
	value := r.bytes[:length]
	r.bytes = r.bytes[length:]
	return value
}

func (r *tagReader) sampleSpec() sampleSpec {
	value := r.take(tagSampleSpec, 6)
	if value == nil {
		return sampleSpec{}
	}
	return sampleSpec{format: value[0], channels: value[1], rate: binary.BigEndian.Uint32(value[2:])}
}

func (r *tagReader) channelMap() []uint8 {
	header := r.take(tagChannelMap, 1)
	if header == nil {
		return nil
	}
	count := int(header[0])
	if len(r.bytes) < count {
		r.err = errShortTagStruct
		return nil
	}
	positions := r.bytes[:count]
	r.bytes = r.bytes[count:]
	return positions
}

// cVolume returns the volume of the first channel.
func (r *tagReader) cVolume() uint32 {
	header := r.take(tagCVolume, 1)
	if header == nil {
		return 0
	}
	count := int(header[0])
	if len(r.bytes) < count*4 {
		r.err = errShortTagStruct
		return 0
	}
	volumes := r.bytes[:count*4]
	r.bytes = r.bytes[count*4:]
	if count == 0 {
		return 0
	}
	return binary.BigEndian.Uint32(volumes)
}

// propertyMap returns a property list of strings, without the terminating
// zero bytes.
func (r *tagReader) propertyMap() map[string]string {
	if r.take(tagPropertyMap, 0) == nil && r.err != nil {
		return nil
	}

	properties := map[string]string{}
	for r.err == nil {
		if len(r.bytes) > 0 && r.bytes[0] == tagNullString {
			r.bytes = r.bytes[1:]
			return properties
		}
		key := r.string()
		r.u32()
		value := r.arbitrary()
		if len(value) > 0 && value[len(value)-1] == 0 {
			value = value[:len(value)-1]
		}
		properties[key] = string(value)
	}
	return nil
}
