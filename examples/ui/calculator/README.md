# GameKit calculator

A basic calculator built with native `ui` widgets, in one file. It uses Cocoa
on macOS, Win32 on Windows, and GTK 4 on Linux.

Run it:

```sh
go run ./examples/ui/calculator
```

Linux requires the GTK 4 development package.

Click the buttons, or type digits, `.`, `+`, `-`, `*`, `/`, `%`, and `=`.
Return evaluates, Backspace deletes the last digit, and Escape clears. Like a
pocket calculator, it applies each operator when you press the next one, so
`12 + 3 × 2 =` shows 30. Results show twelve significant digits, so
`0.1 + 0.2` shows 0.3.

## What it shows

- A window in the dark theme.
- A label as the display, right-aligned, with a large font.
- Buttons created in a loop, each with a click handler.
- A column of rows: every row and every button grows, so the keypad fills the
  window as it resizes.
- `WidgetStyle` for the font, the corner radius, and the key colors: grey
  digits, lighter functions, and orange operators, as on macOS.
- Typed characters with `OnText`, and keys such as Return with `OnKey`.
- The calculator logic in a small type: buttons and keyboard both call its
  `press` method with a key label.
- An accessible live region: screen readers announce each new result.
