---
title: UI
weight: 4
---

The `ui` package provides native windows and controls through a common Go
interface. GameKit uses Cocoa on macOS, Win32 on Windows, and GTK on Linux.

Applications normally select the platform backend with a blank import:

```go
import _ "github.com/bluescreen10/gamekit/ui/default"
```

Then create the backend and a window:

```go
backend, err := ui.New(nil)
if err != nil {
	return err
}

window, err := backend.CreateWindow(ui.WindowOptions{
	Title:     "My application",
	Size:      ui.Size{Width: 960, Height: 640},
	Resizable: true,
})
```

## In this section

- [Windows](windows.md) covers window lifecycle and geometry.
- [Widgets and events](widgets-and-events.md) explains the common widget model.
- [Layout](layout.md) explains rows, columns, sizing, growth, and nesting.
- [Controls](controls.md) groups the available native controls by use case.
- [Appearance and accessibility](appearance-and-accessibility.md) covers themes,
  styling, focus, and assistive technology.
- [Dialogs and platform services](dialogs-and-services.md) covers native
  integration outside the window.
- [Canvas](canvas.md) covers custom and GPU-rendered content.

For exact constructors, options, and methods, see the
[`ui` API reference](https://pkg.go.dev/github.com/bluescreen10/gamekit/ui).
