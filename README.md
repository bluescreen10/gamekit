<p align="center">
  <img src="logo/gamekit-logo.svg" alt="GameKit" width="560">
</p>

<p align="center">
  <a href="https://github.com/bluescreen10/gamekit/actions/workflows/test.yml"><img src="https://github.com/bluescreen10/gamekit/actions/workflows/test.yml/badge.svg" alt="Build status"></a>
  <a href="https://codecov.io/gh/bluescreen10/gamekit"><img src="https://codecov.io/gh/bluescreen10/gamekit/graph/badge.svg?branch=main" alt="Code coverage"></a>
</p>

GameKit is a low-level, cross-platform Go library for games and graphical tools.
It supplies native windows, input, UI controls, a bindless GPU interface, and
audio playback.

## Features

- Create native windows and controls with Cocoa, Win32, or GTK 4.
- Receive portable keyboard, pointer, text, and scroll input.
- Read gamepads with one button layout on every platform, with rumble.
- Use one UI interface on all supported platforms.
- Send graphics work to Vulkan 1.3 or Metal 4.
- Use GPU addresses and a global bindless texture heap.
- Play and mix sounds, music, and generated audio.
- Extend it with your own packages: file decoders, drawing libraries, and
  backends build on the public API.

The GPU design follows Sebastian Aaltonen's
[No Graphics API](https://www.sebastianaaltonen.com/blog/no-graphics-api)
proposal.

## Requirements

- Install Go 1.27 or a later compatible version.
- Enable cgo and install a C compiler for native features.
- On Linux, install the X11 and GTK 4 development files.
- Use macOS 26 or later for the Metal backend.

The Vulkan backend also needs Vulkan headers, a loader, and a compatible
driver.

## Install

Add GameKit to your Go module:

```sh
go get github.com/bluescreen10/gamekit@latest
```

## Create a window

This example creates a native window and processes its events:

```go
package main

import (
	"runtime"
	"time"

	"github.com/bluescreen10/gamekit/ui"
	_ "github.com/bluescreen10/gamekit/ui/default"
)

func main() {
	runtime.LockOSThread()

	backend, err := ui.New(nil)
	if err != nil {
		panic(err)
	}
	win, err := backend.CreateWindow(ui.WindowOptions{
		Title:     "GameKit",
		Size:      ui.Size{Width: 1280, Height: 720},
		Resizable: true,
	})
	if err != nil {
		panic(err)
	}
	defer win.Close()

	for !win.ShouldClose() {
		win.PollEvents()
		time.Sleep(time.Second / 120)
	}
}
```

The `ui/default` package registers Cocoa on macOS, Win32 on Windows, and GTK 4
on Linux. Import a backend package directly to select it by name:

```go
import (
	"github.com/bluescreen10/gamekit/ui"
	_ "github.com/bluescreen10/gamekit/ui/gtk"
)

backend, err := ui.New(&ui.Config{Backend: "gtk"})
```

Run the examples:

```sh
go run ./examples/ui/calculator
go run ./examples/gpu/triangle
go run ./examples/ui/widget_gallery
go run ./examples/audio/tone
go run ./examples/input
go run ./examples/snake
```

The music example plays an Ogg Vorbis file. It is a separate module, so that its
decoder is not a dependency of GameKit. Run it from its directory:

```sh
cd examples/audio/music && go run .
```

Linux requires the GTK 4 development package.

## Packages

| Package | Purpose |
| --- | --- |
| [`default`](https://pkg.go.dev/github.com/bluescreen10/gamekit/default) | Registers the default UI, GPU, and audio backends for the target platform. |
| [`audio`](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio) | Plays and mixes sounds and streams. |
| [`audio/default`](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio/default) | Registers the default audio backend for the target platform. |
| [`audio/coreaudio`](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio/coreaudio) | Implements the CoreAudio backend on macOS. |
| [`audio/pulse`](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio/pulse) | Implements the PulseAudio protocol backend on Linux, for PulseAudio and PipeWire. |
| [`audio/wasapi`](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio/wasapi) | Implements the WASAPI backend on Windows. |
| [`audio/null`](https://pkg.go.dev/github.com/bluescreen10/gamekit/audio/null) | Implements a backend that plays no sound, for tests. |
| [`gpu`](https://pkg.go.dev/github.com/bluescreen10/gamekit/gpu) | Provides the bindless GPU interface. |
| [`gpu/vulkan`](https://pkg.go.dev/github.com/bluescreen10/gamekit/gpu/vulkan) | Implements the Vulkan backend. |
| [`gpu/metal`](https://pkg.go.dev/github.com/bluescreen10/gamekit/gpu/metal) | Implements the Metal backend. |
| [`ui`](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui) | Defines the common native UI interface and layout types. |
| [`ui/default`](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui/default) | Registers the default UI backend for the target platform. |
| [`ui/cocoa`](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui/cocoa) | Implements Cocoa windows and controls on macOS. |
| [`ui/win32`](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui/win32) | Implements Win32 windows and native controls on Windows. |
| [`ui/window`](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui/window) | Implements basic X11 windows. |
| [`ui/gtk`](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui/gtk) | Implements GTK 4 controls on Linux. |
| [`input/keyboard`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/keyboard) | Defines portable keys and keyboard events. |
| [`input/pointer`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/pointer) | Defines portable pointer buttons and actions. |
| [`input/gamepad`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/gamepad) | Reads gamepads with the GLFW gamepad layout, without a window. |
| [`input/gamepad/default`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/gamepad/default) | Registers the default gamepad backend for the target platform. |
| [`input/gamepad/gamecontroller`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/gamepad/gamecontroller) | Implements the GameController backend on macOS, with rumble through Core Haptics. |
| [`input/gamepad/xinput`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/gamepad/xinput) | Implements the XInput backend on Windows. |
| [`input/gamepad/evdev`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/gamepad/evdev) | Implements the evdev backend on Linux. |
| [`input/gamepad/null`](https://pkg.go.dev/github.com/bluescreen10/gamekit/input/gamepad/null) | Implements a backend without gamepads, for tests. |

See the [API reference](https://pkg.go.dev/github.com/bluescreen10/gamekit) for
all public types and functions, and
[Extending GameKit](https://game-kit.dev/latest/docs/extending/) to write your
own libraries and backends.

## Test

Run all tests:

```sh
go test ./...
```

The UI conformance tests intentionally keep this command failing while UI
requirements are missing. Missing APIs fail during compilation. Implemented
APIs can still fail their behavior tests. To run the UI package tests, use:

```sh
go test ./ui -v
```

## Format

Format the Go code with `gofmt` and the C and Objective-C cgo bridges with
`clang-format`, which reads its rules from `.clang-format`:

```sh
make fmt
```

To check the formatting without changing files, use:

```sh
make fmt-check
```

Install `clang-format` with `brew install clang-format` on macOS or
`apt install clang-format` on Debian and Ubuntu. Different versions can format
the same code differently; the files are formatted with clang-format 23. To use
a different binary, set `CLANG_FORMAT`, for example
`make fmt CLANG_FORMAT=clang-format-23`.

## License

GameKit is released under the MIT License. See [LICENSE](LICENSE).
