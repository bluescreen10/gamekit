// Command input shows a keyboard and a gamepad, and highlights each key and
// button while it is down. It polls the state of both devices once in each
// frame.
package main

import (
	"fmt"
	"image/color"
	"runtime"
	"time"

	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/ui"
	_ "github.com/bluescreen10/gamekit/ui/default"
)

// key is one key on the screen. width is its relative width in its row.
type key struct {
	label string
	code  keyboard.Key
	width float32
}

// keyboardRows lists the keys of a US keyboard, row by row.
var keyboardRows = [][]key{
	{
		{"Esc", keyboard.KeyEscape, 1},
		{"F1", keyboard.KeyF1, 1}, {"F2", keyboard.KeyF2, 1}, {"F3", keyboard.KeyF3, 1}, {"F4", keyboard.KeyF4, 1},
		{"F5", keyboard.KeyF5, 1}, {"F6", keyboard.KeyF6, 1}, {"F7", keyboard.KeyF7, 1}, {"F8", keyboard.KeyF8, 1},
		{"F9", keyboard.KeyF9, 1}, {"F10", keyboard.KeyF10, 1}, {"F11", keyboard.KeyF11, 1}, {"F12", keyboard.KeyF12, 1},
	},
	{
		{"`", keyboard.KeyGraveAccent, 1},
		{"1", keyboard.Key1, 1}, {"2", keyboard.Key2, 1}, {"3", keyboard.Key3, 1}, {"4", keyboard.Key4, 1},
		{"5", keyboard.Key5, 1}, {"6", keyboard.Key6, 1}, {"7", keyboard.Key7, 1}, {"8", keyboard.Key8, 1},
		{"9", keyboard.Key9, 1}, {"0", keyboard.Key0, 1}, {"-", keyboard.KeyMinus, 1}, {"=", keyboard.KeyEqual, 1},
		{"Backspace", keyboard.KeyBackspace, 2},
	},
	{
		{"Tab", keyboard.KeyTab, 1.5},
		{"Q", keyboard.KeyQ, 1}, {"W", keyboard.KeyW, 1}, {"E", keyboard.KeyE, 1}, {"R", keyboard.KeyR, 1},
		{"T", keyboard.KeyT, 1}, {"Y", keyboard.KeyY, 1}, {"U", keyboard.KeyU, 1}, {"I", keyboard.KeyI, 1},
		{"O", keyboard.KeyO, 1}, {"P", keyboard.KeyP, 1}, {"[", keyboard.KeyLeftBracket, 1},
		{"]", keyboard.KeyRightBracket, 1}, {"\\", keyboard.KeyBacklash, 1.5},
	},
	{
		{"Caps", keyboard.KeyCapsLock, 1.75},
		{"A", keyboard.KeyA, 1}, {"S", keyboard.KeyS, 1}, {"D", keyboard.KeyD, 1}, {"F", keyboard.KeyF, 1},
		{"G", keyboard.KeyG, 1}, {"H", keyboard.KeyH, 1}, {"J", keyboard.KeyJ, 1}, {"K", keyboard.KeyK, 1},
		{"L", keyboard.KeyL, 1}, {";", keyboard.KeySemicolon, 1}, {"'", keyboard.KeyApostrophe, 1},
		{"Enter", keyboard.KeyEnter, 2.25},
	},
	{
		{"Shift", keyboard.KeyLeftShift, 2.25},
		{"Z", keyboard.KeyZ, 1}, {"X", keyboard.KeyX, 1}, {"C", keyboard.KeyC, 1}, {"V", keyboard.KeyV, 1},
		{"B", keyboard.KeyB, 1}, {"N", keyboard.KeyN, 1}, {"M", keyboard.KeyM, 1}, {",", keyboard.KeyComma, 1},
		{".", keyboard.KeyPeriod, 1}, {"/", keyboard.KeySlash, 1},
		{"Shift", keyboard.KeyRightShift, 2.75},
	},
	{
		{"Ctrl", keyboard.KeyLeftControl, 1.25}, {"Alt", keyboard.KeyLeftAlt, 1.25},
		{"Super", keyboard.KeyLeftSuper, 1.25}, {"Space", keyboard.KeySpace, 5},
		{"Super", keyboard.KeyRightSuper, 1.25}, {"Alt", keyboard.KeyRightAlt, 1.25},
		{"←", keyboard.KeyLeft, 1}, {"↑", keyboard.KeyUp, 1}, {"↓", keyboard.KeyDown, 1}, {"→", keyboard.KeyRight, 1},
	},
}

// gamepadRows lists the buttons of a gamepad, row by row.
var gamepadRows = [][]gamepad.Button{
	{gamepad.ButtonLeftBumper, gamepad.ButtonBack, gamepad.ButtonGuide, gamepad.ButtonStart, gamepad.ButtonRightBumper},
	{gamepad.ButtonDPadUp, gamepad.ButtonDPadLeft, gamepad.ButtonDPadRight, gamepad.ButtonDPadDown},
	{gamepad.ButtonY, gamepad.ButtonX, gamepad.ButtonB, gamepad.ButtonA},
	{gamepad.ButtonLeftThumb, gamepad.ButtonRightThumb},
}

var buttonLabels = [gamepad.ButtonCount]string{
	gamepad.ButtonA:           "A",
	gamepad.ButtonB:           "B",
	gamepad.ButtonX:           "X",
	gamepad.ButtonY:           "Y",
	gamepad.ButtonLeftBumper:  "LB",
	gamepad.ButtonRightBumper: "RB",
	gamepad.ButtonBack:        "Back",
	gamepad.ButtonStart:       "Start",
	gamepad.ButtonGuide:       "Guide",
	gamepad.ButtonLeftThumb:   "L3",
	gamepad.ButtonRightThumb:  "R3",
	gamepad.ButtonDPadUp:      "Up",
	gamepad.ButtonDPadRight:   "Right",
	gamepad.ButtonDPadDown:    "Down",
	gamepad.ButtonDPadLeft:    "Left",
}

var axisLabels = [gamepad.AxisCount]string{
	gamepad.AxisLeftX:        "Left X",
	gamepad.AxisLeftY:        "Left Y",
	gamepad.AxisRightX:       "Right X",
	gamepad.AxisRightY:       "Right Y",
	gamepad.AxisLeftTrigger:  "Left trigger",
	gamepad.AxisRightTrigger: "Right trigger",
}

var (
	releasedStyle = ui.WidgetStyle{
		ForegroundColor: color.White,
		BackgroundColor: color.RGBA{R: 64, G: 64, B: 68, A: 255},
		CornerRadius:    6,
	}
	pressedStyle = ui.WidgetStyle{
		ForegroundColor: color.Black,
		BackgroundColor: color.RGBA{R: 255, G: 159, B: 10, A: 255},
		CornerRadius:    6,
	}
)

// light is a label that shows whether a key or a button is down.
type light struct {
	label     ui.Label
	isPressed bool
}

func newLight(window ui.Window, text string) *light {
	label, err := window.CreateLabel(text)
	check(err)
	label.SetTextAlignment(ui.TextAlignCenter)
	check(label.SetStyle(releasedStyle))
	return &light{label: label}
}

// set changes the style of the label when the state changes.
func (l *light) set(isPressed bool) {
	if l.isPressed == isPressed {
		return
	}
	l.isPressed = isPressed
	if isPressed {
		check(l.label.SetStyle(pressedStyle))
	} else {
		check(l.label.SetStyle(releasedStyle))
	}
}

func main() {
	// AppKit requires the UI on the main thread.
	runtime.LockOSThread()

	app, err := ui.New(nil)
	check(err)
	window, err := app.CreateWindow(ui.WindowOptions{
		Title:     "Input",
		Size:      ui.Size{Width: 900, Height: 640},
		Resizable: true,
		Theme:     ui.ThemeDark,
	})
	check(err)
	defer window.Close()

	sections := []ui.LayoutItem{ui.Item(heading(window, "Keyboard"))}

	// The keyboard: a row of lights for each row of keys.
	keyLights := map[keyboard.Key]*light{}
	for _, keys := range keyboardRows {
		var items []ui.LayoutItem
		for _, k := range keys {
			l := newLight(window, k.label)
			keyLights[k.code] = l
			items = append(items, ui.Item(l.label).Grow(k.width))
		}
		row, err := window.CreateLayout(ui.Row(items...).WithGap(4))
		check(err)
		sections = append(sections, ui.Item(row).Grow(1))
	}

	// The gamepad: its name, a light for each button, and a bar for each
	// axis.
	sections = append(sections, ui.Item(heading(window, "Gamepad")))
	status, err := window.CreateLabel("No gamepad")
	check(err)
	rumble, err := window.CreateButton("Rumble")
	check(err)
	statusRow, err := window.CreateLayout(ui.Row(ui.Item(status).Grow(1), ui.Item(rumble)).WithGap(8))
	check(err)
	sections = append(sections, ui.Item(statusRow))

	var buttonLights [gamepad.ButtonCount]*light
	var buttonColumn []ui.LayoutItem
	for _, buttons := range gamepadRows {
		var items []ui.LayoutItem
		for _, button := range buttons {
			l := newLight(window, buttonLabels[button])
			buttonLights[button] = l
			items = append(items, ui.Item(l.label).Grow(1))
		}
		row, err := window.CreateLayout(ui.Row(items...).WithGap(4))
		check(err)
		buttonColumn = append(buttonColumn, ui.Item(row).Grow(1))
	}
	buttonsLayout, err := window.CreateLayout(ui.Column(buttonColumn...).WithGap(4))
	check(err)

	var axisBars [gamepad.AxisCount]ui.ProgressBar
	var axisColumn []ui.LayoutItem
	for axis, text := range axisLabels {
		label, err := window.CreateLabel(text)
		check(err)
		bar, err := window.CreateProgressBar(0)
		check(err)
		axisBars[axis] = bar
		row, err := window.CreateLayout(ui.Row(ui.Item(label).Grow(1), ui.Item(bar).Grow(3)).WithGap(8))
		check(err)
		axisColumn = append(axisColumn, ui.Item(row).Grow(1))
	}
	axesLayout, err := window.CreateLayout(ui.Column(axisColumn...).WithGap(4))
	check(err)

	gamepadRow, err := window.CreateLayout(ui.Row(ui.Item(buttonsLayout).Grow(1), ui.Item(axesLayout).Grow(1)).WithGap(16))
	check(err)
	sections = append(sections, ui.Item(gamepadRow).Grow(4))

	content, err := window.CreateLayout(ui.Column(sections...).WithPadding(ui.UniformInsets(12)).WithGap(4))
	check(err)
	check(window.SetContent(content))

	// The first gamepad that is connected, or nil.
	var pad gamepad.Gamepad
	rumble.OnClick(func() {
		if pad == nil {
			return
		}
		if err := pad.Rumble(0.6, 0.6, 300*time.Millisecond); err != nil {
			status.SetText(fmt.Sprintf("%s: %v", pad.Name(), err))
		}
	})
	window.OnDeviceChange(func(event ui.DeviceChangeEvent) {
		if event.Kind != ui.DeviceGamepad {
			return
		}
		fmt.Printf("gamepad %d %q connected: %v\n", event.DeviceID, event.Name, event.Connected)
	})

	for !window.ShouldClose() {
		window.PollEvents()

		for code, l := range keyLights {
			l.set(window.KeyState(code) != keyboard.KeyReleased)
		}

		state := gamepad.RestState()
		pads := window.Gamepads()
		switch {
		case len(pads) == 0 && pad != nil:
			pad = nil
			status.SetText("No gamepad")
		case len(pads) > 0 && pad != pads[0]:
			pad = pads[0]
			status.SetText(pad.Name())
		}
		if pad != nil {
			state = pad.State()
		}
		for button, l := range buttonLights {
			l.set(state.Buttons[button] == gamepad.Pressed)
		}
		for axis, bar := range axisBars {
			bar.SetValue(float64(state.Axes[axis]+1) / 2)
		}

		time.Sleep(time.Second / 60)
	}
}

func heading(window ui.Window, text string) ui.Label {
	label, err := window.CreateLabel(text)
	check(err)
	check(label.SetStyle(ui.WidgetStyle{Font: ui.Font{Size: 18, Weight: ui.FontWeightMedium}}))
	return label
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
