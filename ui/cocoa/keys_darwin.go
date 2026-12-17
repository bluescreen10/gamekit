//go:build darwin && cgo

package cocoa

import "github.com/bluescreen10/gamekit/input/keyboard"

// macKeys are the keys of the virtual key codes of a Mac keyboard.
var macKeys = map[int]keyboard.Key{
	0:   keyboard.KeyA,
	1:   keyboard.KeyS,
	2:   keyboard.KeyD,
	3:   keyboard.KeyF,
	4:   keyboard.KeyH,
	5:   keyboard.KeyG,
	6:   keyboard.KeyZ,
	7:   keyboard.KeyX,
	8:   keyboard.KeyC,
	9:   keyboard.KeyV,
	11:  keyboard.KeyB,
	12:  keyboard.KeyQ,
	13:  keyboard.KeyW,
	14:  keyboard.KeyE,
	15:  keyboard.KeyR,
	16:  keyboard.KeyY,
	17:  keyboard.KeyT,
	18:  keyboard.Key1,
	19:  keyboard.Key2,
	20:  keyboard.Key3,
	21:  keyboard.Key4,
	22:  keyboard.Key6,
	23:  keyboard.Key5,
	24:  keyboard.KeyEqual,
	25:  keyboard.Key9,
	26:  keyboard.Key7,
	27:  keyboard.KeyMinus,
	28:  keyboard.Key8,
	29:  keyboard.Key0,
	30:  keyboard.KeyRightBracket,
	31:  keyboard.KeyO,
	32:  keyboard.KeyU,
	33:  keyboard.KeyLeftBracket,
	34:  keyboard.KeyI,
	35:  keyboard.KeyP,
	36:  keyboard.KeyEnter,
	37:  keyboard.KeyL,
	38:  keyboard.KeyJ,
	39:  keyboard.KeyApostrophe,
	40:  keyboard.KeyK,
	41:  keyboard.KeySemicolon,
	42:  keyboard.KeyBacklash,
	43:  keyboard.KeyComma,
	44:  keyboard.KeySlash,
	45:  keyboard.KeyN,
	46:  keyboard.KeyM,
	47:  keyboard.KeyPeriod,
	48:  keyboard.KeyTab,
	49:  keyboard.KeySpace,
	50:  keyboard.KeyGraveAccent,
	51:  keyboard.KeyBackspace,
	53:  keyboard.KeyEscape,
	54:  keyboard.KeyRightSuper,
	55:  keyboard.KeyLeftSuper,
	56:  keyboard.KeyLeftShift,
	57:  keyboard.KeyCapsLock,
	58:  keyboard.KeyLeftAlt,
	59:  keyboard.KeyLeftControl,
	60:  keyboard.KeyRightShift,
	61:  keyboard.KeyRightAlt,
	62:  keyboard.KeyRightControl,
	64:  keyboard.KeyF17,
	65:  keyboard.KeyKPDecimal,
	67:  keyboard.KeyKPMultiply,
	69:  keyboard.KeyKPAdd,
	71:  keyboard.KeyNumLock,
	75:  keyboard.KeyKPDivide,
	76:  keyboard.KeyKPEnter,
	78:  keyboard.KeyKPSubtract,
	79:  keyboard.KeyF18,
	80:  keyboard.KeyF19,
	81:  keyboard.KeyKPEqual,
	82:  keyboard.KeyKP0,
	83:  keyboard.KeyKP1,
	84:  keyboard.KeyKP2,
	85:  keyboard.KeyKP3,
	86:  keyboard.KeyKP4,
	87:  keyboard.KeyKP5,
	88:  keyboard.KeyKP6,
	89:  keyboard.KeyKP7,
	90:  keyboard.KeyF20,
	91:  keyboard.KeyKP8,
	92:  keyboard.KeyKP9,
	96:  keyboard.KeyF5,
	97:  keyboard.KeyF6,
	98:  keyboard.KeyF7,
	99:  keyboard.KeyF3,
	100: keyboard.KeyF8,
	101: keyboard.KeyF9,
	103: keyboard.KeyF11,
	105: keyboard.KeyF13,
	106: keyboard.KeyF16,
	107: keyboard.KeyF14,
	109: keyboard.KeyF10,
	111: keyboard.KeyF12,
	113: keyboard.KeyF15,
	114: keyboard.KeyInsert,
	115: keyboard.KeyHome,
	116: keyboard.KeyPageUp,
	117: keyboard.KeyDelete,
	118: keyboard.KeyF4,
	119: keyboard.KeyEnd,
	120: keyboard.KeyF2,
	121: keyboard.KeyPageDown,
	122: keyboard.KeyF1,
	123: keyboard.KeyLeft,
	124: keyboard.KeyRight,
	125: keyboard.KeyDown,
	126: keyboard.KeyUp,
}

// macKey returns the key of a virtual key code, or KeyUnknown.
func macKey(code int) keyboard.Key {
	if key, ok := macKeys[code]; ok {
		return key
	}
	return keyboard.KeyUnknown
}

// The device-independent flag of the keys of the numeric keypad.
const nsEventModifierFlagNumericPad = 1 << 21

// macModifiers returns the modifiers of the modifier flags of an event.
func macModifiers(flags uint) keyboard.ModifierKey {
	var modifiers keyboard.ModifierKey
	for _, flag := range []struct {
		native   uint
		modifier keyboard.ModifierKey
	}{
		{nsEventModifierFlagShift, keyboard.ModShift},
		{nsEventModifierFlagControl, keyboard.ModControl},
		{nsEventModifierFlagOption, keyboard.ModAlt},
		{nsEventModifierFlagCommand, keyboard.ModSuper},
		{nsEventModifierFlagCapsLock, keyboard.ModCapsLock},
		{nsEventModifierFlagNumericPad, keyboard.ModNumLock},
	} {
		if flags&flag.native != 0 {
			modifiers |= flag.modifier
		}
	}
	return modifiers
}

// macModifierFlag returns the modifier flag of the virtual key code of a
// modifier key, or 0 for another key.
func macModifierFlag(code int) uint {
	switch code {
	case 54, 55:
		return nsEventModifierFlagCommand
	case 56, 60:
		return nsEventModifierFlagShift
	case 57:
		return nsEventModifierFlagCapsLock
	case 58, 61:
		return nsEventModifierFlagOption
	case 59, 62:
		return nsEventModifierFlagControl
	}
	return 0
}
