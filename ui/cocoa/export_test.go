//go:build darwin && cgo

package cocoa

import (
	"image"
	"image/color"
	"math"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// CanBecomeKey reports whether AppKit lets window take keyboard focus.
func CanBecomeKey(window ui.Window) bool {
	native, ok := window.(*component.Window)
	return ok && component.CanBecomeKey(native)
}

// Snapshot renders a widget as the screen would show it, at one pixel per
// point, with a margin of points around it, so that decorations that extend
// past the widget, such as the badge of a button, are in the picture. The
// picture has what the window shows there, so the margin can hold other
// widgets. It returns nil for a widget of another backend or a widget that is
// not in a window.
//
// The content view of the window becomes layer-backed and draws into its
// layers, so the snapshot has what AppKit draws in drawRect and what layers
// hold alone, such as the background color and the corner radius of a badge.
func Snapshot(widget ui.Widget, margin int) *image.NRGBA {
	view, _ := component.NativeViewOf(widget).(*nativeView)
	if view == nil {
		return nil
	}
	defer autoreleasePool()()
	object := asView(view.object)
	content := object.window().contentView()
	if content.isNil() {
		return nil
	}
	content.setWantsLayer(true)
	sendV(content.id, selector("layoutSubtreeIfNeeded"))
	sendVO(content.id, selector("setNeedsDisplay:"), boolArgument(true))
	sendV(content.id, selector("displayIfNeeded"))
	sendV(classNamed("CATransaction"), selector("flush"))

	// The region is in the coordinates of the content view, which is not
	// flipped, like the coordinates of CoreGraphics.
	region := sendRRO(object.id, selector("convertRect:toView:"), object.bounds(), uintptr(content.id))
	region = insetRect(region, -float64(margin), -float64(margin))
	width, height := int(math.Ceil(region.size.width)), int(math.Ceil(region.size.height))
	if width <= 0 || height <= 0 {
		return nil
	}
	space := cgColorSpaceCreateWithName(symbolObject("kCGColorSpaceSRGB"))
	const imageAlphaPremultipliedLast = 1
	context := cgBitmapContextCreate(width, height, 8, width*4, space, imageAlphaPremultipliedLast)
	cgColorSpaceRelease(space)
	if context == 0 {
		return nil
	}
	defer cgContextRelease(context)
	cgContextTranslateCTM(context, -region.origin.x, -region.origin.y)
	sendVO(content.layer().id, selector("renderInContext:"), uintptr(context))

	// The window draws its background behind the content view, so the
	// snapshot lays the premultiplied pixels of the layers over it. The
	// first row of the context is the top of the picture.
	backdrop := windowBackground(object.window())
	pixels := goBytesOf(cgBitmapContextGetData(context), width*height*4)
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
	appearance := id(sendO(window.id, selector("effectiveAppearance")))
	block := newBlock(true, func(_, _, _ uintptr) {
		color := nsColor{nsObject{id(sendO(window.id, selector("backgroundColor")))}}
		rgba = color.sRGBComponents()
	})
	sendVO(appearance, selector("performAsCurrentDrawingAppearance:"), uintptr(block))
	releaseBlock(block)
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
	defer autoreleasePool()()
	var rgba [4]float64
	appearance := id(sendO(win.window.id, selector("effectiveAppearance")))
	block := newBlock(true, func(_, _, _ uintptr) {
		rgba = namedColor(name).sRGBComponents()
	})
	sendVO(appearance, selector("performAsCurrentDrawingAppearance:"), uintptr(block))
	releaseBlock(block)
	channel := func(value float64) uint8 {
		return uint8(math.Round(max(0, min(1, value)) * 255))
	}
	return color.NRGBA{R: channel(rgba[0]), G: channel(rgba[1]), B: channel(rgba[2]), A: channel(rgba[3])}
}
