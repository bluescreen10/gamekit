// Package audio plays sound through the audio output device of the platform.
//
// A Mixer owns the output device. It adds the sound of all its Players into
// one output stream. A Player plays one Stream. A Stream makes samples when
// the Player asks for them, for example from a decoded file, a network
// connection, or a synthesizer. A Sound holds decoded samples in memory. Many
// Players can play one Sound at the same time, so use a Sound for short
// effects.
//
// A backend package registers the device of a platform. Import a backend
// package for its side effect, or import audio/default to select the
// platform default:
//
//	mixer, err := audio.New(nil)
//	if err != nil {
//		return err
//	}
//	defer mixer.Close()
//	mixer.Play(jump)
//
// Samples are float32 values from -1 to 1. Stereo samples are interleaved:
// left, then right. A frame is one sample for each channel.
package audio
