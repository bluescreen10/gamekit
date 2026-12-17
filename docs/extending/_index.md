---
title: Extending GameKit
weight: 10
---

GameKit is low-level on purpose. It opens windows, reads input, records GPU
commands, and plays samples, and it needs nothing outside the Go standard
library. File decoders, 2D drawing, text, physics, and similar features go in
separate packages that use the public API. Anyone can write such a package
and publish it as an ordinary Go module.

There are two kinds of extension:

| | Library | Backend |
| --- | --- | --- |
| What it does | Adds a feature on top of the public API | Adds a new implementation of an API |
| Examples | An MP3 decoder, a sprite batcher, a dialog made of widgets | A new sound server, a gamepad source, a GPU API, a UI toolkit |
| How it connects | Implements a small interface, such as `audio.Stream`, or calls `gpu`, `ui`, or `audio` | Implements a backend interface and registers it by name |
| What the application changes | Calls the library | Adds a blank import and, if necessary, sets `Config.Backend` |

## Put an extension in its own module

Give the extension its own `go.mod`. Its dependencies are then dependencies of
the extension, not of GameKit or of applications that do not use it:

```text
gamekit-ogg/
├── go.mod      module example.com/gamekit-ogg
├── ogg.go      package ogg
└── ogg_test.go
```

```go
module example.com/gamekit-ogg

go 1.27.0

require (
	github.com/bluescreen10/gamekit v0.25.0
	github.com/jfreymuth/oggvorbis v1.0.6
)
```

Some rules make an extension easy to use with other extensions:

- Use only the public packages. Go does not let other modules import the
  `internal` packages of GameKit.
- Do not import a `default` package, such as `audio/default`, from a library.
  The application selects its backends. A library that imports a backend
  forces it on every program that uses the library.
- Receive a `*audio.Mixer`, a `gpu.Backend`, or a `ui.Window` from the caller.
  Do not create them in the library, because an application has only one of
  each.
- Test with the `null` backends, such as `audio/null` and
  `input/gamepad/null`, so that the tests run on machines with no devices.

## Write a library

### Decode a file format

`audio.Stream` has two methods, so a decoder needs only a small type to
connect to GameKit. [Playing music files](../audio/music-files.md) builds
a Stream for Ogg Vorbis, and the
[music example](https://github.com/bluescreen10/gamekit/tree/main/examples/audio/music)
is a complete module that you can copy as the start of a decoder package.

### Change sound with a Stream

A Stream can wrap another Stream. The Player reads the wrapper, and the
wrapper reads its source and changes the samples. This low-pass filter makes
any Stream less bright, for example the music while the game is paused:

```go
package effect

import (
	"io"

	"github.com/bluescreen10/gamekit/audio"
)

// LowPass is a Stream that makes another Stream less bright. It removes high
// frequencies with a one-pole filter.
type LowPass struct {
	// Source is the Stream to filter.
	Source audio.Stream

	// Smoothing goes from 0, which does not change the sound, to almost 1,
	// which removes all but the lowest frequencies.
	Smoothing float32

	previous [2]float32
}

func (f *LowPass) Format() audio.Format {
	return f.Source.Format()
}

func (f *LowPass) Read(samples []float32) (int, error) {
	frames, err := f.Source.Read(samples)
	channels := f.Source.Format().Channels
	for i := range frames * channels {
		channel := i % channels
		f.previous[channel] += (1 - f.Smoothing) * (samples[i] - f.previous[channel])
		samples[i] = f.previous[channel]
	}
	return frames, err
}

// Close closes the source if it can be closed, so that Player.Close still
// closes the file of a decoder.
func (f *LowPass) Close() error {
	closer, ok := f.Source.(io.Closer)
	if !ok {
		return nil
	}
	return closer.Close()
}
```

```go
music, err := mixer.NewPlayer(&effect.LowPass{Source: stream, Smoothing: 0.9})
```

A wrapper hides the methods of its source. Forward `io.Closer`, as above, and
also `io.Seeker` if the Player must loop or seek the result.

### Draw with the GPU

A drawing library, such as a sprite batcher or a 2D shape renderer, uses the
public `gpu` API. These rules let it work inside any renderer:

- Receive the `gpu.Backend` from the application, and create the pipelines and
  buffers of the library once, in a constructor.
- Record into a `gpu.CommandBuffer` and a render pass that the caller gives,
  for example with a `Draw(cmd)` method. Do not acquire backbuffers, submit,
  or present. The application owns the frame.
- Ship shaders for both backends, SPIR-V for Vulkan and a metallib for Metal,
  with `//go:embed`. The
  [triangle example](https://github.com/bluescreen10/gamekit/tree/main/examples/gpu/triangle)
  shows how to compile one GLSL source for both.
- Read data through buffer addresses and the bindless texture heap, as
  [the GPU section](../gpu/_index.md) describes.

### Build controls from widgets

A compound control, such as a color picker or a property grid, creates
ordinary components with the `Create` methods of a `ui.Window` and puts them
in a layout. It works with every UI backend and needs no native code.

## Write a backend

The `audio`, `input/gamepad`, `gpu`, and `ui` packages each keep a registry of
backends. A backend package implements an interface and registers a factory
under a name, usually from `init`:

| Package | Interface | Registration |
| --- | --- | --- |
| `audio` | `audio.Device` | `audio.RegisterBackend(name, func() audio.Device)` |
| `input/gamepad` | `gamepad.Backend` | `gamepad.RegisterBackend(name, func() gamepad.Backend)` |
| `gpu` | `gpu.Backend` | `gpu.RegisterBackend(name, gpu.BackendFactory)` |
| `ui` | `ui.Backend` | `ui.RegisterBackend(name, ui.BackendFactory)` |

An application imports the backend package for its side effect and selects it
by name:

```go
import (
	"github.com/bluescreen10/gamekit/audio"
	"example.com/rawfile"
)

mixer, err := audio.New(&audio.Config{Backend: rawfile.BackendName})
```

If only one backend is registered, `New` uses it with no name. Do not call
`SetDefaultBackend` from a third-party backend: the `default` packages of
GameKit use it to select the platform backend.

### Example: an audio backend that writes a file

`audio.Device` is the smallest backend interface, so it is a good place to
start. A Device opens the output and calls `fill` regularly. `fill` gets the
next interleaved stereo samples from the Mixer.

This backend writes the output to a file instead of a speaker, which is useful
to record a test or to capture the sound of a game. It calls `fill` at the
speed of real time, so Players read their Streams as fast as they would on a
device:

```go
// Package rawfile registers an audio backend that writes the output to a
// file instead of a speaker. The file holds raw 32-bit float stereo samples.
package rawfile

import (
	"encoding/binary"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/audio"
)

// BackendName is the name of the backend in the audio registry.
const BackendName = "rawfile"

// Path is the file that the backend writes.
var Path = "output.raw"

func init() {
	audio.RegisterBackend(BackendName, newDevice)
}

// device writes the output to a file at the speed of real time.
type device struct {
	file       *os.File
	sampleRate int
	latency    time.Duration
	fill       func(out []float32)

	// stop is nil while the device is suspended. Closing it stops the
	// goroutine, which then closes stopped.
	mu      sync.Mutex
	stop    chan struct{}
	stopped chan struct{}
}

func newDevice() audio.Device {
	return &device{}
}

func (d *device) Open(sampleRate int, latency time.Duration, fill func(out []float32)) error {
	if sampleRate == 0 {
		sampleRate = 48000
	}
	if latency == 0 {
		latency = 20 * time.Millisecond
	}
	file, err := os.Create(Path)
	if err != nil {
		return err
	}
	d.file = file
	d.sampleRate = sampleRate
	d.latency = latency
	d.fill = fill
	return d.Resume()
}

func (d *device) SampleRate() int {
	return d.sampleRate
}

// Resume starts a goroutine that gets one buffer from the Mixer at each
// tick and writes it to the file.
func (d *device) Resume() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stop != nil {
		return nil
	}
	d.stop = make(chan struct{})
	d.stopped = make(chan struct{})
	go d.writeOutput(d.stop, d.stopped)
	return nil
}

func (d *device) writeOutput(stop, stopped chan struct{}) {
	defer close(stopped)
	ticker := time.NewTicker(d.latency)
	defer ticker.Stop()

	frames := int(d.latency.Seconds() * float64(d.sampleRate))
	out := make([]float32, frames*2)
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			d.fill(out)
			if err := binary.Write(d.file, binary.LittleEndian, out); err != nil {
				return
			}
		}
	}
}

// Suspend stops the goroutine and waits for it, so that fill is not called
// after Suspend returns.
func (d *device) Suspend() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stop == nil {
		return nil
	}
	close(d.stop)
	<-d.stopped
	d.stop = nil
	return nil
}

func (d *device) Close() error {
	return errors.Join(d.Suspend(), d.file.Close())
}
```

Play the result with FFmpeg:

```sh
ffplay -f f32le -ar 48000 -ac 2 output.raw
```

The contract of `audio.Device` is short, and the Mixer depends on each part:

- `Open` selects a default when `sampleRate` or `latency` is zero.
- `fill` is called from one goroutine at a time, and never after `Suspend` or
  `Close` returns.
- `fill` always gets stereo samples. The Mixer does all mixing, resampling,
  and volume, so the Device only moves samples to the output.

The `audio/null` package is a complete backend of the same size, with a mode
for tests that gives output only when the test asks for it. The `coreaudio`,
`wasapi`, and `pulse` packages show how a Device connects to a real sound
system.

### Larger backends

A gamepad backend finds controllers and returns their `State`. A gamepad that
cannot rumble returns `gamepad.ErrNotSupported` from `Rumble`.

GPU and UI backends are much larger. They must keep the shared contracts of
`gpu.Backend` and `ui.Window` on every platform, and return an error for a
feature that the platform cannot provide instead of failing silently. See
[Advanced topics](../advanced/_index.md) for what these backends must
implement and how GameKit tests them.
