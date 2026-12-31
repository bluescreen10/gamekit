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

On macOS, a held letter key repeats in a window and in a canvas. In a native text
field, it opens the menu of accented letters, as in other Mac applications.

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

## Gamepads

The `input/gamepad` package reads game controllers. Its buttons, axes, and
their numbering follow the gamepad API of GLFW, so the same code works with
Xbox, PlayStation, and other controllers on every platform:

| Platform | Backend |
| --- | --- |
| macOS | `input/gamepad/gamecontroller`, with rumble through Core Haptics |
| Windows | `input/gamepad/xinput` |
| Linux | `input/gamepad/evdev` |
| Any | `input/gamepad/null`, with no gamepads, for tests |

A window gives the gamepads that are connected now. Read their state once in
each frame:

```go
for _, pad := range window.Gamepads() {
	state := pad.State()
	if state.Buttons[gamepad.ButtonA] == gamepad.Pressed {
		jump()
	}
	steer(state.Axes[gamepad.AxisLeftX])
}
```

- Buttons are positional: `ButtonA` is the bottom face button, which is Cross
  on a PlayStation controller. `ButtonCross`, `ButtonCircle`, `ButtonSquare`,
  and `ButtonTriangle` are aliases.
- Axes go from -1 to 1. On the sticks, Y is positive down. The triggers rest
  at -1 and go to 1 when fully pressed.
- `State` is a value. Keep the State of the previous frame and compare it with
  the new one to find presses and releases.
- `pad.Rumble(low, high, duration)` turns the motors. It returns
  `gamepad.ErrNotSupported` if the gamepad has no motors.
- The state stays current while another application is active.
- A connected or disconnected gamepad sends a device-change event with
  `ui.DeviceGamepad`. Its device ID is the `ID` of the gamepad.

A program without a window, such as a tool or a test, opens the gamepads
directly:

```go
import (
	"github.com/bluescreen10/gamekit/input/gamepad"
	_ "github.com/bluescreen10/gamekit/input/gamepad/default"
)

input, err := gamepad.New(nil)
if err != nil {
	return err
}
defer input.Close()
pads := input.Gamepads()
```

## Device changes

Device-change events report keyboards, pointers, touch devices, pens, and game
controllers connecting or disconnecting. Device IDs are useful when the
platform distinguishes multiple devices; applications should not assume every
platform does.
