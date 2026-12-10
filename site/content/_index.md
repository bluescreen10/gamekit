---
title: GameKit
layout: gamekit-home
lede: >-
  Low-level library for games and graphical apps in Go. Native windows, input
  and GPU on macOS, Windows and Linux.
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
      events on every platform.
    link: Input docs
    page: /docs/input
  - title: Bindless GPU
    icon: chip
    text: >-
      Resources, shaders, pipelines, commands and presentation in one bindless
      model over Vulkan and Metal.
    link: GPU docs
    page: /docs/gpu
requirements: >-
  Requires Go 1.27+, cgo and a C compiler. GPU apps need a Vulkan SDK, or
  Metal on macOS.
platforms:
  - macOS · Cocoa + Metal
  - Windows · Win32 + Vulkan
  - Linux · GTK 4 + Vulkan
---
