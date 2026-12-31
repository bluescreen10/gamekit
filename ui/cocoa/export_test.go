//go:build darwin && cgo

package cocoa

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// CanBecomeKey reports whether AppKit lets window take keyboard focus.
func CanBecomeKey(window ui.Window) bool {
	native, ok := window.(*component.Window)
	return ok && component.CanBecomeKey(native)
}

// KeyDown is a key press that a test sends to the content view of a window.
type KeyDown struct {
	Characters string
	IsRepeat   bool
	// IsCommandHeld is true if the user holds the Command key.
	IsCommandHeld bool
	// MarkedText is the text that an input method composes during the press.
	MarkedText string
}

// keyDownEventClass is GKTestKeyDownEvent, which has the methods of NSEvent that
// the content view uses. Its bound value is a KeyDown.
var keyDownEventClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKTestKeyDownEvent", "NSObject", nil,
		objc.Method{Selector: "isARepeat", Shape: "b:", Function: func(self id) bool {
			return objc.Bound(self).(KeyDown).IsRepeat
		}},
		objc.Method{Selector: "characters", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(newString(objc.Bound(self).(KeyDown).Characters).id)
		}},
		objc.Method{Selector: "modifierFlags", Shape: "o:", Function: func(self id) uintptr {
			if objc.Bound(self).(KeyDown).IsCommandHeld {
				return nsEventModifierFlagCommand
			}
			return 0
		}},
	)
})

// interpretedKeyDowns counts the key presses that a GKTestContentView sent to the
// input system.
var interpretedKeyDowns int

// testContentViewClass is GKTestContentView, a content view that counts the key
// presses for the input system and does not send them.
var testContentViewClass = sync.OnceValue(func() id {
	contentViewClass()
	return objc.DefineClass("GKTestContentView", "GKContentView", nil,
		objc.Method{Selector: "interpretKeyEvents:", Shape: "v:o", Function: func(id, uintptr) {
			interpretedKeyDowns++
		}},
	)
})

// SendKeyDown sends a key press to a content view of a window. It reports whether
// the view gave the press to the input system, which can open the accent menu.
func SendKeyDown(window ui.Window, keyDown KeyDown) (isInterpreted bool) {
	win := component.NativeWindowOf(window.(*component.Window)).(*nativeWindow)
	defer objc.AutoreleasePool()()
	view := newObject(testContentViewClass())
	defer (nsObject{view}).release()
	objc.SendVO(win.window.contentView().id, selAddSubview, uintptr(view))
	defer objc.SendV(view, selRemoveFromSuperview)

	event := newObject(keyDownEventClass())
	defer (nsObject{event}).release()
	objc.Bind(event, keyDown)
	defer objc.Unbind(event)

	win.markedText = keyDown.MarkedText
	defer func() {
		win.markedText = ""
	}()
	before := interpretedKeyDowns
	objc.SendVO(view, objc.Selector("keyDown:"), uintptr(event))
	return interpretedKeyDowns > before
}

// Snapshot renders a widget as the screen shows it, at one pixel per point. A
// margin of points surrounds the widget, so that decorations past the widget,
// such as the badge of a button, are in the picture. The margin shows what the
// window shows there, which can include other widgets. Snapshot returns nil for
// a widget of another backend or a widget that is not in a window.
//
// The content view of the window becomes layer-backed and draws into its
// layers. So the snapshot has what AppKit draws in drawRect. It also has what
// layers hold alone, such as the background color and the corner radius of a
// badge.
func Snapshot(widget ui.Widget, margin int) *image.NRGBA {
	view, _ := component.NativeViewOf(widget).(*nativeView)
	if view == nil {
		return nil
	}
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	content := object.window().contentView()
	if content.isNil() {
		return nil
	}
	content.setWantsLayer(true)
	objc.SendV(content.id, selLayoutSubtreeIfNeeded)
	objc.SendVO(content.id, selSetNeedsDisplay, boolArgument(true))
	objc.SendV(content.id, selDisplayIfNeeded)
	objc.SendV(classCATransaction, selFlush)

	// The region is in the coordinates of the content view, which is not
	// flipped, like the coordinates of CoreGraphics.
	region := objc.SendRRO(object.id, selConvertRectToView, object.bounds(), uintptr(content.id))
	region = insetRect(region, -float64(margin), -float64(margin))
	width, height := int(math.Ceil(region.Size.Width)), int(math.Ceil(region.Size.Height))
	if width <= 0 || height <= 0 {
		return nil
	}
	space := cgColorSpaceCreateWithName(objc.SymbolObject("kCGColorSpaceSRGB"))
	const imageAlphaPremultipliedLast = 1
	context := cgBitmapContextCreate(width, height, 8, width*4, space, imageAlphaPremultipliedLast)
	cgColorSpaceRelease(space)
	if context == 0 {
		return nil
	}
	defer cgContextRelease(context)
	cgContextTranslateCTM(context, -region.Origin.X, -region.Origin.Y)
	objc.SendVO(content.layer().id, selRenderInContext, uintptr(context))

	// The window draws its background behind the content view, so the
	// snapshot lays the premultiplied pixels of the layers over it. The
	// first row of the context is the top of the picture.
	backdrop := windowBackground(object.window())
	pixels := objc.GoBytes(cgBitmapContextGetData(context), width*height*4)
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := 0; i+3 < len(pixels); i += 4 {
		cover := 255 - int(pixels[i+3])
		for c := range 3 {
			picture.Pix[i+c] = byte(min(255, int(pixels[i+c])+int(backdrop[c])*cover/255))
		}
		picture.Pix[i+3] = 255
	}
	return picture
}

// windowBackground returns the background color of a window in its
// appearance, in sRGB from 0 to 255.
func windowBackground(window nsWindow) [3]uint8 {
	var rgba [4]float64
	appearance := id(objc.SendO(window.id, selEffectiveAppearance))
	block := objc.NewBlock(true, func(_, _, _ uintptr) {
		color := nsColor{nsObject{id(objc.SendO(window.id, selBackgroundColor))}}
		rgba = color.sRGBComponents()
	})
	objc.SendVO(appearance, selPerformAsCurrentDrawingAppearance, uintptr(block))
	objc.ReleaseBlock(block)
	var result [3]uint8
	for c := range 3 {
		result[c] = uint8(math.Round(max(0, min(1, rgba[c])) * 255))
	}
	return result
}

// ResolvedColor returns a color of a class method of NSColor, such as
// systemRedColor, in the appearance of a window, in sRGB.
func ResolvedColor(window ui.Window, name string) color.NRGBA {
	native, _ := window.(*component.Window)
	if native == nil {
		return color.NRGBA{}
	}
	win, _ := component.NativeWindowOf(native).(*nativeWindow)
	if win == nil {
		return color.NRGBA{}
	}
	defer objc.AutoreleasePool()()
	var rgba [4]float64
	appearance := id(objc.SendO(win.window.id, selEffectiveAppearance))
	block := objc.NewBlock(true, func(_, _, _ uintptr) {
		rgba = namedColor(name).sRGBComponents()
	})
	objc.SendVO(appearance, selPerformAsCurrentDrawingAppearance, uintptr(block))
	objc.ReleaseBlock(block)
	channel := func(value float64) uint8 {
		return uint8(math.Round(max(0, min(1, value)) * 255))
	}
	return color.NRGBA{R: channel(rgba[0]), G: channel(rgba[1]), B: channel(rgba[2]), A: channel(rgba[3])}
}
