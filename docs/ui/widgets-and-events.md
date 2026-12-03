---
title: Widgets and events
weight: 2
---

Every native control implements `ui.Widget`. The shared widget methods cover
geometry, visibility, enabled state, focus, size constraints, accessibility,
appearance, and drag and drop.

## Creation and ownership

Create widgets through the window that will own them:

```go
name, err := window.CreateTextField()
if err != nil {
	return err
}

save, err := window.CreateButton("Save")
if err != nil {
	return err
}
```

A widget can belong to one container at a time. Closing a container closes the
widgets it contains. Replacing a layout can detach children without closing
them, allowing those widgets to be placed elsewhere in the same window.

## Common state

All widgets can be shown or hidden and enabled or disabled. Prefer disabling a
temporarily unavailable action over leaving it active and ignoring input.

`PreferredSize` reports the size needed for the widget's native content.
Minimum and maximum sizes constrain what containers may assign, while margins
reserve space outside the widget.

## Events

Event methods begin with `On`:

```go
unsubscribe := name.OnChange(func(text string) {
	save.SetEnabled(text != "")
})
defer unsubscribe()
```

Handlers run while the application processes native events. Keep them short;
start longer work asynchronously so window input remains responsive.

Programmatic changes do not necessarily represent user actions. Structure
application state so a setter and its change handler do not continually update
one another.

## Focus

`Focus` moves keyboard focus to a control and returns an error when the control
cannot receive it. `OnFocus` and `OnBlur` report focus changes. A sensible
native tab order and visible focus are important for both keyboard use and
accessibility.

## Drag and drop

A widget can expose text, files, images, or custom MIME data as a drag source.
A drop target declares accepted formats and operations, and `OnDrop` receives
the chosen operation and content.

Window-level file drops are available separately through `Window.OnFileDrop`.
