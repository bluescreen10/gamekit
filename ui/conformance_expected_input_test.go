package ui_test

import (
	"errors"
	"fmt"

	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/ui"
)

func checkExpectedInput(r *recorder, window ui.Window) {
	r.check("input/complete/subscriptions", func() error {
		unsubscribes := []ui.Unsubscribe{
			window.OnKey(func(event ui.KeyEvent) {
				_ = event.IsRepeat
				_ = event.DeviceID
			}),
			window.OnPointerMove(func(ui.PointerMoveEvent) {
			}),
			window.OnPointerEnter(func(ui.PointerCrossingEvent) {
			}),
			window.OnPointerLeave(func(ui.PointerCrossingEvent) {
			}),
			window.OnIME(func(ui.IMEEvent) {
			}),
			window.OnTouch(func(ui.TouchEvent) {
			}),
			window.OnPen(func(ui.PenEvent) {
			}),
			window.OnGesture(func(ui.GestureEvent) {
			}),
			window.OnDeviceChange(func(ui.DeviceChangeEvent) {
			}),
		}
		for _, unsubscribe := range unsubscribes {
			if unsubscribe == nil {
				return errors.New("input subscription returned nil")
			}
			unsubscribe()
			unsubscribe()
		}
		return nil
	})

	r.check("input/complete/gamepads", func() error {
		// A test machine usually has no gamepad, so the check needs none.
		// With a gamepad, it checks the state of each one.
		for _, pad := range window.Gamepads() {
			if pad.Name() == "" {
				return fmt.Errorf("gamepad %d has no name", pad.ID())
			}
			state := pad.State()
			for axis, value := range state.Axes {
				if value < -1 || value > 1 {
					return fmt.Errorf("gamepad %q axis %d is %v, outside -1 through 1", pad.Name(), axis, value)
				}
			}
			for button, action := range state.Buttons {
				if action != gamepad.Released && action != gamepad.Pressed {
					return fmt.Errorf("gamepad %q button %d has action %d", pad.Name(), button, action)
				}
			}
			err := pad.Rumble(0, 0, 0)
			if err != nil && !errors.Is(err, gamepad.ErrNotSupported) {
				return fmt.Errorf("gamepad %q: stop rumble: %w", pad.Name(), err)
			}
		}
		first := window.Gamepads()
		second := window.Gamepads()
		if len(first) != len(second) {
			return fmt.Errorf("two calls of Gamepads returned %d and %d gamepads", len(first), len(second))
		}
		return nil
	})

	canvas, err := window.CreateCanvas()
	r.check("canvas/complete/create", func() error {
		return err
	})
	if canvas == nil {
		return
	}
	defer canvas.Close()

	r.check("canvas/complete/input", func() error {
		unsubscribes := []ui.Unsubscribe{
			canvas.OnKey(func(ui.KeyEvent) {
			}),
			canvas.OnText(func(rune) {
			}),
			canvas.OnPointerMove(func(ui.PointerMoveEvent) {
			}),
			canvas.OnPointerEnter(func(ui.PointerCrossingEvent) {
			}),
			canvas.OnPointerLeave(func(ui.PointerCrossingEvent) {
			}),
		}
		for _, unsubscribe := range unsubscribes {
			unsubscribe()
		}
		if err := canvas.CapturePointer(); err != nil {
			return err
		}
		if !canvas.HasPointerCapture() {
			return errors.New("canvas did not capture the pointer")
		}
		canvas.ReleasePointer()
		if canvas.HasPointerCapture() {
			return errors.New("canvas retained pointer capture")
		}
		return nil
	})
}
