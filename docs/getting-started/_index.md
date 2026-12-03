---
title: Getting started
weight: 2
---

This guide creates a native GameKit window, adds a label and a button, and
processes events until the window closes.

## Requirements

You need Go 1.27 or a compatible later release, cgo, and a C compiler. Linux
also needs the GTK 4 development files. GPU applications need either a Vulkan
SDK and compatible driver or a supported version of Metal on macOS.

See [Platforms and support](../platforms/_index.md) for platform-specific setup.

## Install GameKit

Add GameKit to your module:

```sh
go get github.com/bluescreen10/gamekit@latest
```

## Create an application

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

	window, err := backend.CreateWindow(ui.WindowOptions{
		Title:     "Hello, GameKit",
		Size:      ui.Size{Width: 480, Height: 240},
		Resizable: true,
	})
	if err != nil {
		panic(err)
	}
	defer window.Close()

	label, err := window.CreateLabel("Ready")
	if err != nil {
		panic(err)
	}

	button, err := window.CreateButton("Say hello")
	if err != nil {
		panic(err)
	}
	button.OnClick(func() {
		label.SetText("Hello from GameKit")
	})

	content, err := window.CreateLayout(
		ui.Column(
			ui.Item(label),
			ui.Item(button),
		).
			WithPadding(ui.UniformInsets(20)).
			WithGap(12),
	)
	if err != nil {
		panic(err)
	}
	if err := window.SetContent(content); err != nil {
		panic(err)
	}

	for !window.ShouldClose() {
		window.PollEvents()
		time.Sleep(time.Second / 120)
	}
}
```

Run it with:

```sh
go run .
```

## What the program does

`runtime.LockOSThread` keeps native UI work on the thread where `main` began.
The blank import of `ui/default` selects Cocoa, Win32, or GTK for the current
platform. Controls are created by their owning window and placed in a column
layout. `PollEvents` dispatches native events and runs handlers such as the
button callback.

## Next steps

- Learn how sizing and growth work in [Layout](../ui/layout.md).
- Learn about keyboard and pointer events in [Input](../input/_index.md).
- Read the [GPU overview](../gpu/_index.md) before adding rendered content.
- Run the complete programs in [Examples](../examples/_index.md).
