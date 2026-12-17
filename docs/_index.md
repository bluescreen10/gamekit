---
title: Documentation
---

GameKit is a low-level, cross-platform Go library for games and graphical
tools. It provides native windows and controls, portable input and gamepads,
a bindless GPU interface over Vulkan and Metal, and audio playback.

These guides explain the concepts and workflows needed to build with GameKit.
For the complete list of types, methods, and options, use the
[API reference](https://pkg.go.dev/github.com/bluescreen10/gamekit).

## Start here

- [Introduction](introduction/_index.md) explains what GameKit provides and how its
  packages fit together.
- [Getting started](getting-started/_index.md) builds a small native application.
- [UI](ui/_index.md) covers windows, widgets, layout, accessibility, and platform
  services.
- [Input](input/_index.md) covers keyboard, text, pointer, touch, pen, gestures,
  and gamepads.
- [GPU](gpu/_index.md) introduces GameKit's bindless rendering model.
- [UI and GPU together](ui-and-gpu/_index.md) explains how to put native tools around a
  rendered viewport.
- [Audio](audio/_index.md) covers playing sounds, music files, and generated
  audio.
- [Examples](examples/_index.md) contains complete programs to read and run.
- [Extending GameKit](extending/_index.md) explains how to write libraries and
  backends that build on GameKit.

## Other resources

- [Core concepts](core-concepts/_index.md)
- [Platforms and support](platforms/_index.md)
- [Help and troubleshooting](help/_index.md)
- [Advanced topics](advanced/_index.md)

> This documentation is an initial draft. Examples and platform notes will be
> expanded as the corresponding implementations settle.
