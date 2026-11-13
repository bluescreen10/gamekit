//go:build linux && cgo

package gtk

import (
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"math"
	"unsafe"
)

// NewScrollView makes a scroll view. Axes 0 scrolls vertically, 1 horizontally,
// and 2 on the two axes.
func (win *nativeWindow) NewScrollView(axes int) component.NativeView {
	widget, body := newGTKScrolledWindow(), createNativeLayout(gtkAccessibleRoleGroup)
	scroll := widget.asScrolledWindow()
	scroll.setHasFrame(true)

	horizontal, vertical := gtkPolicyNever, gtkPolicyNever
	if axes == 1 || axes == 2 {
		horizontal = gtkPolicyAutomatic
	}
	if axes == 0 || axes == 2 {
		vertical = gtkPolicyAutomatic
	}
	scroll.setPolicy(horizontal, vertical)
	scroll.setChild(body)

	view := newView(win, widget, nil, kindScroll)
	view.body = body
	return componentView(view)
}

// ScrollViewportSize returns the size of the frame without its border.
func (view *nativeView) ScrollViewportSize() (width, height int) {
	return max(0, view.width-2), max(0, view.height-2)
}

func configureNativeScroll(adjustment *gtkAdjustment, content, page int) {
	value := adjustment.value()
	adjustment.configure(max(0, min(value, float64(content-page))), 0, float64(max(content, page)), float64(cDouble(page)*0.1), float64(cDouble(page)*0.9), float64(page))
}

// SetScrollContentSize sets the size of the content that the view scrolls.
func (view *nativeView) SetScrollContentSize(width, height int) {
	setNativeLayoutMinimum(view.body, width, height)
	viewportWidth, viewportHeight := view.ScrollViewportSize()
	scroll := view.outer.asScrolledWindow()
	configureNativeScroll(scroll.hadjustment(), width, viewportWidth)
	configureNativeScroll(scroll.vadjustment(), height, viewportHeight)
}

func nativeScroll(view *nativeView) *gtkScrolledWindow {
	if view == nil {
		return nil
	}
	if isInstance(view.outer, gtkScrolledWindowGetType()) {
		return view.outer.asScrolledWindow()
	}
	return view.scroll.asScrolledWindow()
}

// ScrollOffset returns the position of the content in whole pixels.
func (view *nativeView) ScrollOffset() (x, y int) {
	scroll := nativeScroll(view)
	if scroll == nil {
		return 0, 0
	}
	return int(math.Floor(scroll.hadjustment().value())), int(math.Floor(scroll.vadjustment().value()))
}

func adjustNativeScroll(adjustment *gtkAdjustment, value float64) {
	page := cDouble(adjustment.pageSize())
	if cDouble(value) > cDouble(adjustment.upper())-page {
		adjustment.configure(value, adjustment.lower(), float64(cDouble(value)+page), adjustment.stepIncrement(), adjustment.pageIncrement(), float64(page))
	}
	adjustment.setValue(value)
}

func scrollNativeTo(scroll *gtkScrolledWindow, x, y float64, animated bool) {
	horizontal, vertical := scroll.hadjustment(), scroll.vadjustment()
	x, y = max(0, x), max(0, y)
	widget := scroll.asWidget()
	if !animated || !widget.isMapped() {
		adjustNativeScroll(horizontal, x)
		adjustNativeScroll(vertical, y)
		return
	}
	x = min(x, max(0, float64(cDouble(horizontal.upper())-cDouble(horizontal.pageSize()))))
	y = min(y, max(0, float64(cDouble(vertical.upper())-cDouble(vertical.pageSize()))))
	fromX, fromY := horizontal.value(), vertical.value()
	start := int64(gGetMonotonicTime())
	if clock := widget.frameClock(); clock != nil {
		start = clock.frameTime()
	}
	gtkWidgetAddTickCallback(widget, gtkTickCallbackAddress(), newNativeCallback(func(clock *gdkFrameClock) bool {
		t := float64(clock.frameTime()-start) / 200000
		if t >= 1 {
			horizontal.setValue(x)
			vertical.setValue(y)
			return false
		}
		eased := 1 - math.Pow(1-max(0, t), 3)
		horizontal.setValue(fromX + (x-fromX)*eased)
		vertical.setValue(fromY + (y-fromY)*eased)
		return true
	}), gtkDestroyCallback())
}

// SetScrollPosition scrolls the content to a position. A smooth scroll takes
// 200 milliseconds.
func (view *nativeView) SetScrollPosition(x, y int, smooth bool) {
	if scroll := nativeScroll(view); scroll != nil {
		scrollNativeTo(scroll, float64(x), float64(y), smooth)
	}
}

// ConfigureScroll sets the scroll bars and the insets of a scroll view. Axes 0
// scrolls vertically, 1 horizontally, and 2 on the two axes. Policy 0 shows
// the scroll bars over the content when needed, 1 always, and 2 never.
func (view *nativeView) ConfigureScroll(axes, policy, top, right, bottom, left int, isOverscrollDisabled bool) {
	scroll := view.outer.asScrolledWindow()
	shown := gtkPolicyAutomatic
	switch policy {
	case 1:
		shown = gtkPolicyAlways
	case 2:
		shown = gtkPolicyExternal
	}
	horizontal, vertical := gtkPolicyNever, gtkPolicyNever
	if axes == 1 || axes == 2 {
		horizontal = shown
	}
	if axes == 0 || axes == 2 {
		vertical = shown
	}
	scroll.setPolicy(horizontal, vertical)
	scroll.setOverlayScrolling(policy == 0)
	scroll.setKineticScrolling(!isOverscrollDisabled)

	view.body.setMarginTop(top)
	view.body.setMarginEnd(right)
	view.body.setMarginBottom(bottom)
	view.body.setMarginStart(left)
}

func (view *nativeView) SetZoom(zoom float64) {
	setNativeLayoutZoom(view.body, zoom)
}

func (view *nativeView) ZoomFactor() float64 {
	return nativeLayoutZoom(view.body)
}

// ScrollViewport returns the size of the area that shows the content. Before
// GTK allocated the view, it is the frame without the border.
func (view *nativeView) ScrollViewport() (width, height int) {
	viewport := view.outer.asScrolledWindow().child()
	if viewport != nil && viewport.width() > 1 && view.outer.width() == view.width {
		return viewport.width(), viewport.height()
	}
	return view.ScrollViewportSize()
}

// ScrollToView scrolls the least distance that makes a view inside the scroll
// view visible. It reports false when target is not inside the view.
func (view *nativeView) ScrollToView(targetValue component.NativeView, isSmooth bool) bool {
	target, _ := targetValue.(*nativeView)
	if target == nil || view.kind != kindScroll || !target.outer.isAncestor(view.body) {
		return false
	}

	// The position of the target is the sum of the frames up to the body.
	x, y := 0, 0
	for widget := target.outer; widget != nil && widget != view.body; widget = widget.parent() {
		if ancestor := viewState(unsafe.Pointer(widget)); ancestor != nil {
			x += ancestor.x
			y += ancestor.y
		}
	}
	zoom := nativeLayoutZoom(view.body)
	targetX, targetY := float64(x)*zoom, float64(y)*zoom
	targetWidth, targetHeight := float64(target.width)*zoom, float64(target.height)*zoom

	scroll := view.outer.asScrolledWindow()
	offsetX, offsetY := scroll.hadjustment().value(), scroll.vadjustment().value()
	viewportWidth, viewportHeight := view.ScrollViewport()
	if targetX+targetWidth > offsetX+float64(viewportWidth) {
		offsetX = targetX + targetWidth - float64(viewportWidth)
	}
	offsetX = min(offsetX, targetX)
	if targetY+targetHeight > offsetY+float64(viewportHeight) {
		offsetY = targetY + targetHeight - float64(viewportHeight)
	}
	offsetY = min(offsetY, targetY)
	scrollNativeTo(scroll, offsetX, offsetY, isSmooth)
	return true
}
