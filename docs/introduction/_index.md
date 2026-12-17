---
title: Introduction
weight: 1
---

GameKit gives a Go program direct access to the parts of the operating system
and GPU that games and graphical tools commonly need. It is a library rather
than an engine: it does not impose a scene graph, game loop, entity system, or
asset format.

## What GameKit provides

- Native application windows and utility windows.
- Native controls through Cocoa on macOS, Win32 on Windows, and GTK on Linux.
- Portable keyboard, text, pointer, touch, pen, and gesture input.
- Gamepads with one button and axis layout on every platform, and rumble.
- GPU rendering and compute through Vulkan and Metal.
- Audio playback that mixes sounds, music, and generated audio.
- Native dialogs and services such as the clipboard, notifications, menus,
  printing, and the system tray.
- A canvas that embeds GPU-rendered content in a native interface.

## Packages

The public API is divided by responsibility:

- `ui` defines windows, controls, layout, events, and platform services.
- `ui/default` selects the native UI backend for the current platform.
- `input/keyboard` defines portable physical keys and keyboard state.
- `input/pointer` defines portable pointer buttons and pointer modes.
- `input/gamepad` reads gamepads, with or without a window;
  `input/gamepad/default` selects the gamepad backend for the current
  platform.
- `gpu` defines the backend-neutral rendering hardware interface.
- `gpu/vulkan` and `gpu/metal` provide the GPU implementations.
- `audio` plays and mixes sound; `audio/default` selects the audio backend for
  the current platform.

Most applications should import `ui/default` and should not need to know how UI
backends are registered.

## Native UI and rendered content

GameKit supports three common application shapes:

1. A native application made entirely from platform controls.
2. A game that renders into an entire window.
3. A graphical tool that combines native controls with one or more rendered
   canvases.

The same `ui.Window` can create controls and GPU presentation targets. This
keeps windowing, input, and display scaling consistent between the UI and the
renderer.

## Deliberately low-level

GameKit exposes explicit lifetimes, event polling, command recording, GPU
synchronization, and native platform behavior. Applications remain responsible
for their update loop, renderer architecture, application state, and asset
pipeline.

Features above this level, such as file decoders, 2D drawing, and text, go in
separate packages that use the public API. See
[Extending GameKit](../extending/_index.md).

Continue with [Getting started](../getting-started/_index.md) to create a window and a
small native UI.
