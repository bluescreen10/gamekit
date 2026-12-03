---
title: Input
weight: 5
---

GameKit separates physical input from the text and gestures produced by the
operating system. This distinction makes controls, games, shortcuts, and
international text input behave correctly.

## Keyboard input

`OnKey` reports physical-key transitions, including the portable key identity,
platform scancode, modifiers, and repeat state. Use key events for commands,
shortcuts, and game controls.

```go
window.OnKey(func(event ui.KeyEvent) {
	if event.Key == keyboard.KeyEscape &&
		event.Action == keyboard.KeyPressed {
		window.SetShouldClose(true)
	}
})
```

`KeyState` polls the most recently observed state. Polling is convenient for
continuous movement; events are necessary for transitions that can begin and
end between frames.

## Text input

`OnText` reports characters after the operating system applies the active
keyboard layout, modifiers, and dead keys. Use it for typing. A physical key
such as `KeyA` does not always produce the character `a`.

`OnIME` reports composition for languages and input methods that build text in
several stages. An editor should display marked text during composition and
commit only the final result.

## Pointer input

Pointer events cover mouse, trackpad, trackball, stylus-emulated pointer, and
similar devices:

- Button press and release.
- Position and relative motion.
- Enter and leave.
- High-resolution scrolling.

Coordinates use logical pixels from the top-left of the window or canvas.

## Pointer modes

- Normal mode shows the cursor and allows it to leave the window.
- Hidden mode hides it while it is over the window.
- Disabled mode captures it and reports unbounded relative motion.

Disabled mode is intended for first-person camera control. Restore normal mode
when the user opens a menu, changes focus, or leaves gameplay.

## Window and canvas input

Window handlers see input across the entire window. Canvas handlers see input
associated with that canvas. A press beginning on a native control does not
become a canvas drag merely because the pointer later crosses the canvas.

## Touch, pen, and gestures

Touch and pen events have began, moved, ended, and cancelled phases. Pen input
can include pressure, tilt, rotation, eraser state, and the barrel button.

Gesture events describe platform-recognized magnification, rotation, swipes,
smart magnification, and panning. Prefer them over inventing gesture
recognition from raw pointer input when native behavior is desired.

## Device changes

Device-change events report keyboards, pointers, touch devices, pens, and game
controllers connecting or disconnecting. Device IDs are useful when the
platform distinguishes multiple devices; applications should not assume every
platform does.
