---
title: Windows
weight: 1
---

A `ui.Window` is a native top-level window and the owner of the controls and
services created through it.

## Creating a window

`WindowOptions` describes the initial window state. `Size` is the content size
in logical pixels; it does not include the title bar or frame.

```go
window, err := backend.CreateWindow(ui.WindowOptions{
	Title:       "Level editor",
	Size:        ui.Size{Width: 1280, Height: 800},
	MinimumSize: ui.Size{Width: 800, Height: 500},
	Resizable:   true,
	Theme:       ui.ThemeSystem,
})
```

Use a normal window for an independent application window. Use a utility
window for an owned tool, inspector, or palette that should remain associated
with another window.

## Content

`SetContent` installs one root widget. That widget is usually a layout or
another container holding the rest of the interface.

```go
content, err := window.CreateLayout(ui.Column(
	ui.Item(toolbar),
	ui.Item(editor).Grow(1),
))
if err != nil {
	return err
}
if err := window.SetContent(content); err != nil {
	return err
}
```

## Lifecycle

Poll events while the window remains open:

```go
for !window.ShouldClose() {
	window.PollEvents()
}
```

`OnCloseRequest` can accept or reject a close initiated by the user. This is
the place to ask about unsaved work. Calling `Close` releases the window and
the objects it owns.

## Geometry and display changes

Window size and position use logical pixels. `Screen` reports display bounds,
work area, scale factor, DPI, and refresh rate. Subscribe to resize events
rather than assuming the initial size remains valid.

Use `MinimumSize` and `MaximumSize` to express useful limits. A zero maximum
dimension means unconstrained.

## Fullscreen and window state

Windows can be minimized, maximized, restored, or made fullscreen. Fullscreen
changes may complete asynchronously; use `OnFullscreenChange` when application
state must follow the completed transition.

Borderless, always-on-top, transparent-framebuffer, and utility windows are
useful for launchers and tools, but their exact presentation remains native to
each platform.

## Themes and preferences

`ThemeSystem` follows the user's operating-system setting. A window can also
request a light or dark appearance. `SystemPreferences` reports accessibility
and appearance preferences such as high contrast, reduced motion, and reduced
transparency.
