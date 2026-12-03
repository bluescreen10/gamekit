//go:build darwin && cgo

package cocoa

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// symbolNames maps backend-neutral icon names to SF Symbols where they differ.
// Other names use their dashes as dots, so "arrow-down" becomes "arrow.down".
var symbolNames = map[string]string{
	"game-controller": "gamecontroller",
	"gear":            "gearshape",
	"settings":        "gearshape",
	"search":          "magnifyingglass",
	"close":           "xmark",
	"add":             "plus",
	"remove":          "minus",
	"delete":          "trash",
	"edit":            "pencil",
	"info":            "info.circle",
	"warning":         "exclamationmark.triangle",
	"error":           "xmark.octagon",
	"success":         "checkmark.circle",
	"help":            "questionmark.circle",
	"home":            "house",
	"user":            "person",
	"refresh":         "arrow.clockwise",
	"download":        "arrow.down.circle",
	"upload":          "arrow.up.circle",
	"share":           "square.and.arrow.up",
	"open":            "folder",
	"save":            "square.and.arrow.down",
	"copy":            "doc.on.doc",
	"paste":           "doc.on.clipboard",
	"cut":             "scissors",
	"play":            "play.fill",
	"pause":           "pause.fill",
	"stop":            "stop.fill",
	"menu":            "line.3.horizontal",
	"more":            "ellipsis",
	"visible":         "eye",
	"hidden":          "eye.slash",
	"lock":            "lock",
	"unlock":          "lock.open",
	"notification":    "bell",
	"calendar":        "calendar",
	"clock":           "clock",
	"image":           "photo",
	"document":        "doc",
}

func symbolName(name string) string {
	if mapped, ok := symbolNames[name]; ok {
		return mapped
	}
	return strings.ReplaceAll(name, "-", ".")
}

// iconImage returns a retained NSImage for source, or nil. A system name is a
// symbol, or an image of the application when no symbol has the name.
func iconImage(source ui.IconSource, pointSize float64) nsImage {
	defer objc.AutoreleasePool()()
	var image nsImage
	if source.SystemName != "" {
		name := symbolName(source.SystemName)
		if pointSize > 0 {
			image = symbolImage(name, pointSize)
		} else {
			image = nsImage{nsObject{id(objc.SendOOO(classNSImage,
				selImageWithSystemSymbolNameAccessibilityDescription, uintptr(newString(name).id), 0))}}
		}
		if image.isNil() {
			image = nsImage{nsObject{id(objc.SendOO(classNSImage, selImageNamed,
				uintptr(newString(name).id)))}}
		}
	}
	if image.isNil() && source.Image != nil && !source.Image.Bounds().Empty() {
		pixels, width, height := component.RGBAPixels(source.Image)
		image = imageFromPixels(pixels, width, height)
		if pointSize > 0 {
			scale := pointSize / float64(max(width, height))
			image.setSize(nsSize{Width: float64(width) * scale, Height: float64(height) * scale})
		}
	}
	if !image.isNil() {
		image.retain()
	}
	return image
}

// AppKit modifier flags.
const (
	modifierShift   = 1 << 17
	modifierControl = 1 << 18
	modifierOption  = 1 << 19
	modifierCommand = 1 << 20
)

var functionKeys = map[string]rune{
	"Up": 0xF700, "Down": 0xF701, "Left": 0xF702, "Right": 0xF703,
	"Delete": 0xF728, "Home": 0xF729, "End": 0xF72B, "PageUp": 0xF72C, "PageDown": 0xF72D,
	"Backspace": 0x08, "Return": '\r', "Enter": '\r', "Escape": 0x1B, "Tab": '\t', "Space": ' ',
}

// keyEquivalent converts a shortcut to an AppKit key equivalent and modifier
// mask.
func keyEquivalent(shortcut ui.Shortcut) (string, int) {
	if shortcut.IsZero() {
		return "", 0
	}
	modifiers := 0
	if shortcut.Command {
		modifiers |= modifierCommand
	}
	if shortcut.Control {
		modifiers |= modifierControl
	}
	if shortcut.Alt {
		modifiers |= modifierOption
	}
	if shortcut.Shift {
		modifiers |= modifierShift
	}
	if r, ok := functionKeys[shortcut.Key]; ok {
		return string(r), modifiers
	}
	if len(shortcut.Key) >= 2 && shortcut.Key[0] == 'F' {
		number := 0
		for _, digit := range shortcut.Key[1:] {
			if digit < '0' || digit > '9' {
				number = 0
				break
			}
			number = number*10 + int(digit-'0')
		}
		if number >= 1 && number <= 35 {
			return string(rune(0xF704 + number - 1)), modifiers
		}
	}
	r, _ := utf8.DecodeRuneInString(shortcut.Key)
	return string(unicode.ToLower(r)), modifiers
}

var shortcutSymbols = map[string]string{
	"Up": "↑", "Down": "↓", "Left": "←", "Right": "→", "Delete": "⌦", "Backspace": "⌫",
	"Return": "↩", "Enter": "⌅", "Escape": "⎋", "Tab": "⇥", "Space": "Space",
	"Home": "↖", "End": "↘", "PageUp": "⇞", "PageDown": "⇟",
}

// ShortcutText formats a shortcut with macOS modifier symbols.
func (platform) ShortcutText(shortcut ui.Shortcut) string {
	if shortcut.IsZero() {
		return ""
	}
	var text strings.Builder
	if shortcut.Control {
		text.WriteString("⌃")
	}
	if shortcut.Alt {
		text.WriteString("⌥")
	}
	if shortcut.Shift {
		text.WriteString("⇧")
	}
	if shortcut.Command {
		text.WriteString("⌘")
	}
	if symbol, ok := shortcutSymbols[shortcut.Key]; ok {
		text.WriteString(symbol)
	} else {
		text.WriteString(strings.ToUpper(shortcut.Key))
	}
	return text.String()
}
