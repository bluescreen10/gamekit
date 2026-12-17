// Command calculator is a basic calculator built with native ui widgets.
package main

import (
	"image/color"
	"math"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/bluescreen10/gamekit/input/keyboard"
	"github.com/bluescreen10/gamekit/ui"
	_ "github.com/bluescreen10/gamekit/ui/default"
)

// keypad lists the button labels row by row. A label is also the name of the
// key that calculator.press receives.
var keypad = [][]string{
	{"AC", "±", "%", "÷"},
	{"7", "8", "9", "×"},
	{"4", "5", "6", "−"},
	{"1", "2", "3", "+"},
	{"0", ".", "⌫", "="},
}

// Button colors, like the macOS calculator. All buttons use white text.
var (
	digitColor    = color.RGBA{R: 80, G: 80, B: 82, A: 255}
	functionColor = color.RGBA{R: 112, G: 112, B: 115, A: 255}
	operatorColor = color.RGBA{R: 255, G: 159, B: 10, A: 255}
)

// typedKeys maps the characters that the user can type, other than digits, to
// keys.
var typedKeys = map[rune]string{
	'.': ".", ',': ".",
	'+': "+", '-': "−", '*': "×", 'x': "×", '/': "÷",
	'%': "%", '=': "=",
}

// pressedKeys maps the keyboard keys that have no character to keys.
var pressedKeys = map[keyboard.Key]string{
	keyboard.KeyEnter:     "=",
	keyboard.KeyKPEnter:   "=",
	keyboard.KeyBackspace: "⌫",
	keyboard.KeyEscape:    "AC",
}

// maxDigits limits the number of digits that the user can enter.
const maxDigits = 15

func main() {
	// AppKit requires the UI on the main thread.
	runtime.LockOSThread()

	app, err := ui.New(nil)
	check(err)
	window, err := app.CreateWindow(ui.WindowOptions{
		Title:       "Calculator",
		Size:        ui.Size{Width: 320, Height: 500},
		MinimumSize: ui.Size{Width: 260, Height: 400},
		Resizable:   true,
		Theme:       ui.ThemeDark,
	})
	check(err)
	defer window.Close()

	// The display. Assistive technologies read each new result.
	display, err := window.CreateLabel("0")
	check(err)
	display.SetTextAlignment(ui.TextAlignEnd)
	display.SetTruncation(ui.TruncateHead)
	check(display.SetStyle(ui.WidgetStyle{Font: ui.Font{Size: 56, Weight: 300}}))
	check(display.SetAccessibility(ui.Accessibility{Name: "Result", Live: ui.LivePolite}))

	calc := calculator{display: "0"}
	press := func(key string) {
		calc.press(key)
		display.SetText(calc.display)
	}

	// The keypad: a row of buttons per line of keypad. The rows and buttons
	// grow to fill the window.
	rows := []ui.LayoutItem{ui.Item(display)}
	for _, labels := range keypad {
		var buttons []ui.LayoutItem
		for _, label := range labels {
			button, err := window.CreateButton(label)
			check(err)
			check(button.SetStyle(ui.WidgetStyle{
				Font:            ui.Font{Size: 28, Weight: ui.FontWeightMedium},
				ForegroundColor: color.White,
				BackgroundColor: buttonColor(label),
				CornerRadius:    16,
			}))
			button.OnClick(func() {
				press(label)
			})
			buttons = append(buttons, ui.Item(button).Grow(1))
		}
		row, err := window.CreateLayout(ui.Row(buttons...).WithGap(6))
		check(err)
		rows = append(rows, ui.Item(row).Grow(1))
	}
	content, err := window.CreateLayout(ui.Column(rows...).WithPadding(ui.UniformInsets(10)).WithGap(6))
	check(err)
	check(window.SetContent(content))

	// Typing works too.
	window.OnText(func(char rune) {
		if char >= '0' && char <= '9' {
			press(string(char))
		} else if key, ok := typedKeys[char]; ok {
			press(key)
		}
	})
	window.OnKey(func(event ui.KeyEvent) {
		if key, ok := pressedKeys[event.Key]; ok && event.Action != keyboard.KeyReleased {
			press(key)
		}
	})

	for !window.ShouldClose() {
		window.PollEvents()
		time.Sleep(time.Second / 60)
	}
}

func buttonColor(label string) color.RGBA {
	switch label {
	case "÷", "×", "−", "+", "=":
		return operatorColor
	case "AC", "±", "%", "⌫":
		return functionColor
	}
	return digitColor
}

// calculator works like a pocket calculator: each operator applies the
// pending one first, so 12 + 3 × 2 = shows 30.
type calculator struct {
	// display is the number that the user enters, a result, or "Error".
	display string
	// total is the left operand of the pending operator.
	total   float64
	pending string
	// startsNumber is set after an operator or a result: the next digit
	// replaces the display.
	startsNumber bool
}

// press handles a key: one of the keypad labels.
func (c *calculator) press(key string) {
	if c.display == "Error" {
		// After an error, only a new number or AC does anything.
		startsOver := key == "AC" || key == "." || (key >= "0" && key <= "9")
		if !startsOver {
			return
		}
		*c = calculator{display: "0"}
	}
	switch key {
	case "AC":
		*c = calculator{display: "0"}
	case ".":
		c.enterDecimalPoint()
	case "⌫":
		c.backspace()
	case "±":
		c.negate()
	case "%":
		c.show(c.value() / 100)
	case "+", "−", "×", "÷":
		c.setOperator(key)
	case "=":
		c.equals()
	default:
		c.enterDigit(key)
	}
}

func (c *calculator) enterDigit(digit string) {
	if c.startsNumber || c.display == "0" {
		c.display, c.startsNumber = digit, false
		return
	}
	digits := strings.NewReplacer("-", "", ".", "").Replace(c.display)
	if len(digits) < maxDigits {
		c.display += digit
	}
}

func (c *calculator) enterDecimalPoint() {
	if c.startsNumber {
		c.display, c.startsNumber = "0.", false
		return
	}
	if !strings.Contains(c.display, ".") {
		c.display += "."
	}
}

// backspace removes the last character of the number that the user enters.
// It does not change a result.
func (c *calculator) backspace() {
	if c.startsNumber {
		return
	}
	c.display = c.display[:len(c.display)-1]
	if c.display == "" || c.display == "-" {
		c.display = "0"
	}
}

func (c *calculator) negate() {
	if c.display == "0" {
		return
	}
	if strings.HasPrefix(c.display, "-") {
		c.display = c.display[1:]
	} else {
		c.display = "-" + c.display
	}
}

// setOperator applies the pending operator and makes op the next one. A
// second operator in a row replaces the first.
func (c *calculator) setOperator(op string) {
	if c.pending == "" {
		c.total = c.value()
	} else if !c.startsNumber {
		c.total = calculate(c.total, c.pending, c.value())
		c.show(c.total)
	}
	c.pending, c.startsNumber = op, true
}

func (c *calculator) equals() {
	if c.pending == "" {
		return
	}
	c.total = calculate(c.total, c.pending, c.value())
	c.show(c.total)
	c.pending = ""
}

// show displays a result with twelve significant digits, which hides the
// binary rounding error in sums such as 0.1 + 0.2. Infinity, from a division
// by zero, and NaN show "Error".
func (c *calculator) show(value float64) {
	switch {
	case math.IsInf(value, 0) || math.IsNaN(value):
		c.display = "Error"
	case value == 0:
		c.display = "0" // Not "-0".
	default:
		c.display = strconv.FormatFloat(value, 'g', 12, 64)
	}
	c.startsNumber = true
}

func (c *calculator) value() float64 {
	value, _ := strconv.ParseFloat(c.display, 64)
	return value
}

func calculate(left float64, operator string, right float64) float64 {
	switch operator {
	case "+":
		return left + right
	case "−":
		return left - right
	case "×":
		return left * right
	default:
		return left / right
	}
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
