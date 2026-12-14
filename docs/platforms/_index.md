---
title: Platforms and support
weight: 9
---

GameKit presents one UI interface using the native toolkit of each desktop
platform.

| Platform | UI backend | GPU backend | Audio backend |
| --- | --- | --- | --- |
| macOS | Cocoa | Metal, with Vulkan as an optional alternative | CoreAudio |
| Windows | Win32 | Vulkan | WASAPI |
| Linux | GTK | Vulkan | PulseAudio protocol |

Applications should normally import `ui/default` and let GameKit select Cocoa,
Win32, or GTK.

## macOS

The Cocoa backend provides native AppKit windows, controls, menus, dialogs, and
services. Metal is the normal GPU backend. Building native features requires
cgo and the macOS development tools.

Some services, including notifications and file associations, require a
properly bundled application with an identity and declared capabilities.

Audio plays through an AudioQueue on the default output device. When the user
changes the output, for example to headphones, the sound follows.

## Windows

The Win32 backend provides the native Windows interface with the common
controls of Windows 10 and 11, in the light or dark theme of the system. It
uses only components that are part of Windows, so an application is a single
executable that users run without installing anything. Building it requires
cgo and a Clang C++ compiler for MinGW, such as llvm-mingw.

Audio plays through WASAPI, which is part of Windows, so it needs nothing to
install. When the user changes the default output device, the sound moves to
it.

Web views use the WebView2 Runtime that Windows 11 and current versions of
Windows 10 include. Vulkan applications also need a compatible driver and
loader.

## Linux

The GTK backend requires GTK 4 development files at build time and GTK 4 at
runtime. Vulkan rendering requires Vulkan headers while building, a loader,
and a compatible driver.

Audio connects to the PulseAudio protocol of the session. PipeWire, the sound
server of current distributions, serves the same protocol through
pipewire-pulse, so audio needs no library and no cgo. A system without a sound
server, such as a minimal installation with only ALSA, has no audio output.

Desktop services vary more between Linux environments than between versions of
one proprietary desktop. Applications should handle optional integrations such
as notifications and tray items being unavailable.

## Cross-platform expectations

The common API gives controls the same purpose and state, not identical pixels.
Spacing, typography, shortcuts, menu placement, dialog behavior, and control
appearance follow the host platform.

Test all three backends when a feature is intended to ship on all three. In
particular, verify:

- Layout under different native preferred sizes.
- Keyboard navigation and shortcuts.
- Light, dark, and high-contrast modes.
- File dialogs and system services.
- DPI changes and mixed-density displays.
- GPU formats and presentation modes.

## Feature availability

Optional platform features can return an error wrapping `ui.ErrNotSupported`.
Treat that as a capability result for nonessential integrations and provide a
reasonable fallback.

A detailed, versioned feature matrix should live alongside these docs so users
can distinguish implemented behavior from the full interface contract.
