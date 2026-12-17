---
title: Examples
weight: 8
---

Examples are complete programs that you can run, read, and change. Each one is
a short `main` package in the `examples` directory of the repository, with a
README that explains what it shows.

Run an example from the root of a clone of the repository:

```sh
git clone https://github.com/bluescreen10/gamekit
cd gamekit
go run ./examples/ui/calculator
```

The examples need the same tools as any GameKit program: Go, cgo, and a C
compiler, plus the GTK 4 development files on Linux. See
[Getting started](../getting-started/_index.md).

## Calculator

```sh
go run ./examples/ui/calculator
```

A pocket calculator made of native buttons and a label, in one file. It is the
best first example to read for the `ui` package.

It shows how to:

- Create a window and set its theme.
- Build a keypad with a loop: a column of rows, where every row and button
  grows to fill the window.
- Handle button clicks, typed text, and keys such as Return and Escape.
- Style widgets with a font, a corner radius, and colors.
- Make the result a live region that screen readers announce.

Source: [`examples/ui/calculator`](https://github.com/bluescreen10/gamekit/tree/main/examples/ui/calculator)

## Tone

```sh
go run ./examples/audio/tone
```

A short program that plays generated beeps and tones, to check the audio
output by listening. It needs no audio files. Read it with the
[Audio](../audio/_index.md) section.

It shows how to:

- Open a Mixer with the default audio backend.
- Make a Sound from generated samples and play it many times with
  `mixer.Play`.
- Play two Players at the same time.
- Write a Stream that generates a tone, and pan it while it plays.

Source: [`examples/audio/tone`](https://github.com/bluescreen10/gamekit/tree/main/examples/audio/tone)

## Music

```sh
cd examples/audio/music
go run .
```

Plays a music track from an Ogg Vorbis file. The intro plays once and the rest
repeats, and commands on the standard input pause, restart, and change the
volume. GameKit made the track from generated waves, so it has no third-party
rights. Read it with [Playing music files](../audio/music-files.md).

The example is a separate Go module, so its decoder is not a dependency of
GameKit. For this reason, run it from its own directory.

It shows how to:

- Connect a pure-Go Ogg Vorbis decoder to GameKit, and decode the file while
  it plays.
- Implement `io.Seeker` on a Stream, so that the Player can loop and seek.
- Implement `io.Closer`, so that `player.Close` closes the file.
- Loop music after an intro with `SetLoopStart`.

Source: [`examples/audio/music`](https://github.com/bluescreen10/gamekit/tree/main/examples/audio/music)

## Triangle

```sh
go run ./examples/gpu/triangle
```

The smallest complete GPU program: one `main` function that opens a window and
draws a colored triangle into it with Metal on macOS, or Vulkan on Windows and
Linux. Read it before the [GPU](../gpu/_index.md) section, or alongside it.

It shows how to:

- Create the default GPU backend.
- Make a surface and a swapchain from a window, and resize the swapchain with
  the window.
- Create a graphics pipeline with no vertex layout: the vertex shader reads the
  vertices through a buffer address.
- Pass that address as the draw's root data.
- Acquire a backbuffer, record a render pass, and present it.

Its shaders are written once in GLSL and compiled for both backends; the README
explains how to regenerate them.

Source: [`examples/gpu/triangle`](https://github.com/bluescreen10/gamekit/tree/main/examples/gpu/triangle)

## Widget gallery

```sh
go run ./examples/ui/widget_gallery
```

Every component of the `ui` package on the current platform, grouped into
pages such as buttons, layouts, data, and dialogs. Each component has controls
that change its state, so you can see how the native toolkit draws and behaves
in each case. A status bar and an event log show the events that the components
send.

Use it to find a component and see it working before you read its API. It is
also a tool for checking a backend:

- `-page dialogs` opens a page first. The README lists the page IDs.
- `-smoke` builds every page, prints each event, and exits with status 1 when
  the backend does not support a component.

Source: [`examples/ui/widget_gallery`](https://github.com/bluescreen10/gamekit/tree/main/examples/ui/widget_gallery)
