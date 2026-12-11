// Package gamekit is a low-level library for games and graphical applications
// in Go. It provides native windows and controls, portable input, and a
// bindless GPU interface over Vulkan and Metal, on macOS, Windows, and Linux.
//
// This package holds no code. It is the entry point to the documentation; the
// library lives in the packages below.
//
// # Packages
//
// Platform selection:
//
//   - [github.com/bluescreen10/gamekit/default] selects the default backends
//     of all subsystems. It imports ui/default and gpu/default.
//
// Native user interface:
//
//   - [github.com/bluescreen10/gamekit/ui] defines windows, widgets, layout,
//     dialogs, input events, and accessibility, independent of the platform.
//   - [github.com/bluescreen10/gamekit/ui/default] selects the native backend
//     of the platform: Cocoa on macOS, Win32 on Windows, and GTK 4 on Linux.
//   - [github.com/bluescreen10/gamekit/ui/cocoa],
//     [github.com/bluescreen10/gamekit/ui/win32], and
//     [github.com/bluescreen10/gamekit/ui/gtk] are those backends, for programs
//     that select one by name.
//
// Rendering:
//
//   - [github.com/bluescreen10/gamekit/gpu] is the rendering hardware
//     interface: buffers with device addresses, bindless textures and
//     samplers, pipelines, commands, and presentation.
//   - [github.com/bluescreen10/gamekit/gpu/default] selects the GPU backend of
//     the platform: Metal on macOS, and Vulkan on Windows and Linux.
//   - [github.com/bluescreen10/gamekit/gpu/metal] and
//     [github.com/bluescreen10/gamekit/gpu/vulkan] are those backends.
//
// Input:
//
//   - [github.com/bluescreen10/gamekit/keyboard] defines portable keys and key
//     actions.
//   - [github.com/bluescreen10/gamekit/pointer] defines the buttons, actions,
//     and modifiers of mice, touch, and pens.
//
// # Getting started
//
// A program imports ui and gpu for their interfaces, and the default packages
// for the platform backends. A program that uses only native UI imports
// ui/default. A program that also renders imports default, which selects the
// backends of all subsystems. Native UI must run on the thread where main
// began, so main locks it first:
//
//	import (
//		"runtime"
//
//		"github.com/bluescreen10/gamekit/ui"
//		_ "github.com/bluescreen10/gamekit/ui/default"
//	)
//
//	func main() {
//		runtime.LockOSThread()
//
//		backend, err := ui.New(nil)
//		if err != nil {
//			panic(err)
//		}
//		window, err := backend.CreateWindow(ui.WindowOptions{
//			Title: "Hello, GameKit",
//			Size:  ui.Size{Width: 480, Height: 240},
//		})
//		if err != nil {
//			panic(err)
//		}
//		defer window.Close()
//
//		for !window.ShouldClose() {
//			window.PollEvents()
//		}
//	}
//
// A window is also a GPU drawable: pass it to gpu.Backend.CreateSurface to
// render into it. The examples directory of the repository has complete
// programs, among them a native calculator and a GPU triangle.
//
// # Requirements
//
// GameKit needs Go 1.27 or later, cgo, and a C compiler. Linux also needs the
// GTK 4 development files. GPU programs need a Vulkan driver, or Metal on
// macOS 26 or later.
//
// The guides at https://game-kit.dev cover concepts, platforms, and the
// structure of programs that combine native UI with rendering.
package gamekit
