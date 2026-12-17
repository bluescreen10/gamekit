---
title: GameKit
layout: gamekit-home
lede: >-
  Low-level library for games and graphical apps in Go. Native windows, input,
  gamepads, GPU and audio on macOS, Windows and Linux.
features:
  - title: Native UI
    icon: window
    text: >-
      Windows, widgets, layout, dialogs and accessibility using each
      platform's own controls: Cocoa, Win32 and GTK 4.
    link: UI docs
    page: /docs/ui
  - title: Portable input
    icon: gamepad
    text: >-
      Keyboard, text entry, pointer, touch, pen and gestures through one set of
      events, and gamepads with one layout and rumble on every platform.
    link: Input docs
    page: /docs/input
  - title: Bindless GPU
    icon: chip
    text: >-
      Resources, shaders, pipelines, commands and presentation in one bindless
      model over Vulkan and Metal.
    link: GPU docs
    page: /docs/gpu
  - title: Audio
    icon: speaker
    text: >-
      A mixer for sounds, music and generated audio over CoreAudio, WASAPI and
      PulseAudio, with loops, seeking, volume and pan.
    link: Audio docs
    page: /docs/audio
extend:
  title: Extend it
  text: >-
    The core needs nothing outside the Go standard library. Decoders for WAV,
    Ogg and MP3, 2D drawing and new backends go in your own packages, on top
    of the public API.
  link: Extending GameKit
  page: /docs/extending
requirements: >-
  Requires Go 1.27+, cgo and a C compiler. GPU apps need a Vulkan SDK, or
  Metal on macOS. Audio and gamepads use only system components.
platforms:
  - macOS · Cocoa + Metal + CoreAudio
  - Windows · Win32 + Vulkan + WASAPI
  - Linux · GTK 4 + Vulkan + PulseAudio
---
