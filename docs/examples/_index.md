---
title: Examples
weight: 8
---

Examples are complete programs that can be built, changed, and debugged. They
are the preferred place for end-to-end GameKit code; concept pages use shorter
fragments only to explain one idea.

## Native UI examples

### Calculator

Run:

```sh
go run ./examples/ui/calculator
```

The calculator demonstrates:

- Creating a native window.
- Nested row and column layouts.
- Growth, padding, gaps, and minimum sizes.
- Button and keyboard input.
- Widget styling.
- Live accessibility output.

Source: `examples/ui/calculator`

### Widget gallery

Run:

```sh
go run ./examples/ui/widget_gallery
```

The gallery shows every component of the `ui` package on the current
platform, grouped into pages such as buttons, layouts, and dialogs, with
controls that change the state of each component. Use `-page dialogs` to open
a page first, and `-smoke` to build every page and report the components that
the backend does not support.

Source: `examples/ui/widget_gallery`

## Example set to provide

The documentation should grow alongside these focused, runnable examples:

### Fundamentals

- Empty window and lifecycle events.
- Keyboard, text, and pointer input.
- Multiple windows and a utility window.

### UI

- Layout gallery.
- Form and validation.
- Menus, commands, and dialogs.
- List, table, and tree data.
- Drag and drop.
- System tray and notifications.

### GPU

- Triangle.
- Indexed geometry.
- Textured quad.
- Depth buffering and MSAA.
- Compute dispatch.
- Compute followed by rendering with a barrier.
- Indirect drawing.
- Texture upload and screenshot readback.
- GPU timestamp queries.

### UI and GPU

- Full-window rendering.
- GPU canvas inside a native layout.
- Tool panel beside a viewport.
- Multiple canvases sharing GPU resources.

## Expectations for every example

Every example should include a short README covering:

- What it demonstrates.
- How to run it.
- Platform requirements.
- The important concepts in the source.
- A screenshot when the visual result matters.

Examples should favor clarity over framework-like abstraction. Shared helpers
are useful only when they do not hide the GameKit operations being taught.
