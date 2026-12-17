---
title: Audio
weight: 7
---

The `audio` package plays sound through the output device of the platform. It
is small on purpose: it mixes and plays samples, and it leaves file formats,
effects, and 3D sound to the application.

## The short version

- A `Mixer` owns the output device. Create one for each program.
- A `Sound` holds decoded samples in memory. Use it for short effects.
- A `Stream` makes samples on demand: from a file, a network connection, or a
  synthesizer. Use it for music and long audio.
- A `Player` plays one stream. Any number of Players play at the same time.
- `mixer.Play(sound)` plays a Sound once and needs no cleanup.

```go
import (
	"github.com/bluescreen10/gamekit/audio"
	_ "github.com/bluescreen10/gamekit/audio/default"
)

mixer, err := audio.New(nil)
if err != nil {
	return err
}
defer mixer.Close()

mixer.Play(jump) // jump is an *audio.Sound
```

## In this section

- [Playing sound](playing-sound.md) covers the Mixer, Sounds, and Players.
- [Streams](streams.md) covers streamed and generated audio, seeking, loops,
  and how to connect a decoder.
- [Playing music files](music-files.md) plays Ogg Vorbis files with a pure-Go
  decoder.

## Backends

| Platform | Backend | Notes |
| --- | --- | --- |
| macOS | `audio/coreaudio` | AudioQueue on the default output device. Requires cgo. |
| Windows | `audio/wasapi` | A shared-mode WASAPI stream on the default output device. No cgo. |
| Linux | `audio/pulse` | The PulseAudio protocol, in Go. Works with PulseAudio and PipeWire. |
| Any | `audio/null` | Plays no sound. For tests and headless machines. |

Import `audio/default` to register the backend of the platform. On a platform
without a backend, `audio.New` returns an error. To select a backend by name,
import its package and set `Config.Backend`, as with `gpu` and `ui`.

The complete symbol reference is available in the
[`audio` package documentation](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio).
