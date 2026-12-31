//go:build darwin && cgo

package cocoa_test

import (
	"testing"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/cocoa"
)

// keyDownResult is the effect of a key press on a window.
type keyDownResult struct {
	isInterpreted bool
	text          string
}

// keyDownTests are key presses with their expected effects. The input system
// opens the accent menu for a repeated letter, so a repeat does not go there.
// The exceptions are a composition and a shortcut.
var keyDownTests = []struct {
	name    string
	keyDown cocoa.KeyDown
	want    keyDownResult
}{
	{"first press", cocoa.KeyDown{Characters: "e"}, keyDownResult{isInterpreted: true}},
	{"repeat", cocoa.KeyDown{Characters: "e", IsRepeat: true}, keyDownResult{text: "e"}},
	{"repeated arrow", cocoa.KeyDown{Characters: "\uf700", IsRepeat: true}, keyDownResult{}},
	{"repeat in composition", cocoa.KeyDown{Characters: "e", IsRepeat: true, MarkedText: "k"}, keyDownResult{isInterpreted: true}},
	{"repeated shortcut", cocoa.KeyDown{Characters: "e", IsRepeat: true, IsCommandHeld: true}, keyDownResult{isInterpreted: true}},
}

// keyDownResults holds the results of keyDownTests by name. TestMain fills it on
// the main thread.
var keyDownResults = map[string]keyDownResult{}

func sendKeyDowns(window ui.Window) {
	var text string
	unsubscribe := window.OnText(func(r rune) {
		text += string(r)
	})
	defer unsubscribe()
	for _, test := range keyDownTests {
		text = ""
		isInterpreted := cocoa.SendKeyDown(window, test.keyDown)
		keyDownResults[test.name] = keyDownResult{isInterpreted: isInterpreted, text: text}
	}
}

func TestContentViewKeyDown(t *testing.T) {
	if cocoaWidgets.err != nil {
		t.Fatal(cocoaWidgets.err)
	}
	for _, test := range keyDownTests {
		t.Run(test.name, func(t *testing.T) {
			if got := keyDownResults[test.name]; got != test.want {
				t.Errorf("keyDown = %+v, want %+v", got, test.want)
			}
		})
	}
}
