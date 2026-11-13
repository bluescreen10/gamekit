//go:build darwin && cgo

package cocoa

import "runtime"

// The methods and types below extend the AppKit views, controls and windows
// of appkit_darwin.go with what the views of the package draw and lay out.

// ---- Views ----

func (v nsView) frame() nsRect {
	return sendR(v.id, selector("frame"))
}

func (v nsView) setFrame(frame nsRect) {
	sendVR(v.id, selector("setFrame:"), frame)
}

func (v nsView) addSubview(subview nsView) {
	sendVO(v.id, selector("addSubview:"), uintptr(subview.id))
}

// addSubviewRelative adds a subview above or below another subview, or above
// or below every subview when relativeTo is nil.
func (v nsView) addSubviewRelative(subview nsView, ordering int, relativeTo nsView) {
	sendVOOO(v.id, selector("addSubview:positioned:relativeTo:"), uintptr(subview.id), uintptr(ordering),
		uintptr(relativeTo.id))
}

// The orderings of addSubviewRelative.
const (
	nsWindowBelow = -1
	nsWindowAbove = 1
)

func (v nsView) removeFromSuperview() {
	sendV(v.id, selector("removeFromSuperview"))
}

func (v nsView) superview() nsView {
	return nsView{nsResponder{nsObject{id(sendO(v.id, selector("superview")))}}}
}

func (v nsView) subviews() nsArray {
	return nsArray{nsObject{id(sendO(v.id, selector("subviews")))}}
}

func (v nsView) setHidden(hidden bool) {
	sendVO(v.id, selector("setHidden:"), boolArgument(hidden))
}

func (v nsView) setAlphaValue(alpha float64) {
	sendVD(v.id, selector("setAlphaValue:"), alpha)
}

func (v nsView) isHidden() bool {
	return sendB(v.id, selector("isHidden"))
}

func (v nsView) isFlipped() bool {
	return sendB(v.id, selector("isFlipped"))
}

func (v nsView) setNeedsLayout() {
	sendVO(v.id, selector("setNeedsLayout:"), 1)
}

func (v nsView) setNeedsDisplay() {
	sendVO(v.id, selector("setNeedsDisplay:"), 1)
}

func (v nsView) fittingSize() nsSize {
	return sendS(v.id, selector("fittingSize"))
}

func (v nsView) setWantsLayer(wants bool) {
	sendVO(v.id, selector("setWantsLayer:"), boolArgument(wants))
}

func (v nsView) layer() caLayer {
	return caLayer{nsObject{id(sendO(v.id, selector("layer")))}}
}

// Autoresizing masks.
const (
	nsViewMinXMargin = 1
	nsViewMaxXMargin = 4
	nsViewMinYMargin = 8
	nsViewMaxYMargin = 32
)

func (v nsView) setAutoresizingMask(mask int) {
	sendVO(v.id, selector("setAutoresizingMask:"), uintptr(mask))
}

// convertRectToScreen returns a rectangle of the view in screen coordinates.
func (v nsView) convertRectToScreen(rect nsRect) nsRect {
	inWindow := sendRRO(v.id, selector("convertRect:toView:"), rect, 0)
	return sendRR(v.window().id, selector("convertRectToScreen:"), inWindow)
}

func (v nsView) setToolTip(text string) {
	var tip uintptr
	if text != "" {
		tip = uintptr(newString(text).id)
	}
	sendVO(v.id, selector("setToolTip:"), tip)
}

// ---- Accessibility ----

// setAccessibilityRole sets the role of an element to a role constant of
// AppKit, such as NSAccessibilityGroupRole.
func (o nsObject) setAccessibilityRole(role string) {
	sendVO(o.id, selector("setAccessibilityRole:"), uintptr(constantString(role).id))
}

func (o nsObject) setAccessibilityLabel(label string) {
	sendVO(o.id, selector("setAccessibilityLabel:"), uintptr(newString(label).id))
}

func (o nsObject) setAccessibilityValueDescription(text string) {
	sendVO(o.id, selector("setAccessibilityValueDescription:"), uintptr(newString(text).id))
}

// The priorities of an announcement.
const (
	nsAccessibilityPriorityMedium = 50
	nsAccessibilityPriorityHigh   = 90
)

// announce asks assistive technologies to read a text of an element, or of
// the application for nil.
func announce(element id, text string, priority int) {
	if element == 0 {
		element = sharedApplication().id
	}
	info := newDictionary(
		[]id{constantString("NSAccessibilityAnnouncementKey").id, constantString("NSAccessibilityPriorityKey").id},
		[]id{newString(text).id, numberWithInteger(priority).id})
	accessibilityPostNotificationWithUserInfo(element, constantString("NSAccessibilityAnnouncementRequestedNotification"),
		info)
}

// ---- Controls ----

func (c nsControl) setEnabled(enabled bool) {
	sendVO(c.id, selector("setEnabled:"), boolArgument(enabled))
}

func (c nsControl) isEnabled() bool {
	return sendB(c.id, selector("isEnabled"))
}

func (c nsControl) setAttributedStringValue(text nsAttributedString) {
	sendVO(c.id, selector("setAttributedStringValue:"), uintptr(text.id))
}

func (c nsControl) setFont(font nsFont) {
	sendVO(c.id, selector("setFont:"), uintptr(font.id))
}

// Text alignments. AppKit numbers center and right as UIKit does on arm64,
// and the other way around on amd64.
const (
	nsTextAlignmentLeft      = 0
	nsTextAlignmentJustified = 3
	nsTextAlignmentNatural   = 4
)

var nsTextAlignmentCenter, nsTextAlignmentRight = func() (int, int) {
	if runtime.GOARCH == "amd64" {
		return 2, 1
	}
	return 1, 2
}()

func (c nsControl) setAlignment(alignment int) {
	sendVO(c.id, selector("setAlignment:"), uintptr(alignment))
}

func (c nsControl) doubleValue() float64 {
	return sendD(c.id, selector("doubleValue"))
}

func (c nsControl) setDoubleValue(value float64) {
	sendVD(c.id, selector("setDoubleValue:"), value)
}

// The sizes of a control.
var nsControlSizes = [...]int{
	0, // NSControlSizeRegular
	2, // NSControlSizeMini
	1, // NSControlSizeSmall
	3, // NSControlSizeLarge
}

// setControlSize sets the size of a control, in the order of
// component.ControlSize: regular, mini, small and large.
func (c nsControl) setControlSize(size int) {
	if size < 0 || size >= len(nsControlSizes) {
		size = 0
	}
	sendVO(c.id, selector("setControlSize:"), uintptr(nsControlSizes[size]))
}

// The states of a button.
const (
	nsControlStateValueOff = 0
	nsControlStateValueOn  = 1
)

func (c nsControl) state() int {
	return int(sendO(c.id, selector("state")))
}

func (c nsControl) setState(state int) {
	sendVO(c.id, selector("setState:"), uintptr(state))
}

func (c nsControl) setTarget(target id) {
	sendVO(c.id, selector("setTarget:"), uintptr(target))
}

func (c nsControl) setAction(action sel) {
	sendVO(c.id, selector("setAction:"), uintptr(action))
}

// labelWithString returns a label that shows text on one line.
func labelWithString(text string) nsTextField {
	return nsTextField{nsControl{nsView{nsResponder{nsObject{id(sendOO(classNamed("NSTextField"),
		selector("labelWithString:"), uintptr(newString(text).id)))}}}}}
}

// wrappingLabelWithString returns a label that wraps its text.
func wrappingLabelWithString(text string) nsTextField {
	return nsTextField{nsControl{nsView{nsResponder{nsObject{id(sendOO(classNamed("NSTextField"),
		selector("wrappingLabelWithString:"), uintptr(newString(text).id)))}}}}}
}

// setDelegate sets the delegate of a text field, which the field does not
// retain.
func (t nsTextField) setDelegate(delegate id) {
	sendVO(t.id, selector("setDelegate:"), uintptr(delegate))
}

func (t nsTextField) isEditable() bool {
	return sendB(t.id, selector("isEditable"))
}

func (t nsTextField) setTextColor(color nsColor) {
	sendVO(t.id, selector("setTextColor:"), uintptr(color.id))
}

// Line break modes.
const (
	nsLineBreakByTruncatingTail = 4
)

func (t nsTextField) setLineBreakMode(mode int) {
	sendVO(t.id, selector("setLineBreakMode:"), uintptr(mode))
}

func (t nsTextField) setPreferredMaxLayoutWidth(width float64) {
	sendVD(t.id, selector("setPreferredMaxLayoutWidth:"), width)
}

func (t nsTextField) setEditable(editable bool) {
	sendVO(t.id, selector("setEditable:"), boolArgument(editable))
}

func (t nsTextField) setSelectable(selectable bool) {
	sendVO(t.id, selector("setSelectable:"), boolArgument(selectable))
}

func (t nsTextField) setBordered(bordered bool) {
	sendVO(t.id, selector("setBordered:"), boolArgument(bordered))
}

func (t nsTextField) setDrawsBackground(draws bool) {
	sendVO(t.id, selector("setDrawsBackground:"), boolArgument(draws))
}

// buttonWithTitle returns a push button with a title, a target and an
// action.
func buttonWithTitle(title string, target id, action sel) nsButton {
	return nsButton{nsControl{nsView{nsResponder{nsObject{id(sendOOOO(classNamed("NSButton"),
		selector("buttonWithTitle:target:action:"), uintptr(newString(title).id), uintptr(target),
		uintptr(action)))}}}}}
}

// buttonWithImage returns a button with an image, a target and an action.
func buttonWithImage(image nsImage, target id, action sel) nsButton {
	return nsButton{nsControl{nsView{nsResponder{nsObject{id(sendOOOO(classNamed("NSButton"),
		selector("buttonWithImage:target:action:"), uintptr(image.id), uintptr(target), uintptr(action)))}}}}}
}

func (b nsButton) setIdentifier(identifier string) {
	sendVO(b.id, selector("setIdentifier:"), uintptr(newString(identifier).id))
}

func (b nsButton) identifier() string {
	return nsString{nsObject{id(sendO(b.id, selector("identifier")))}}.goString()
}

func (b nsButton) setBordered(bordered bool) {
	sendVO(b.id, selector("setBordered:"), boolArgument(bordered))
}

// Bezel styles.
const (
	nsBezelStyleAccessoryBarAction = 12
)

func (b nsButton) isBordered() bool {
	return sendB(b.id, selector("isBordered"))
}

func (b nsButton) bezelStyle() int {
	return int(sendO(b.id, selector("bezelStyle")))
}

func (b nsButton) setBezelStyle(style int) {
	sendVO(b.id, selector("setBezelStyle:"), uintptr(style))
}

func (b nsButton) setImage(image nsImage) {
	sendVO(b.id, selector("setImage:"), uintptr(image.id))
}

func (b nsButton) setTitle(title string) {
	sendVO(b.id, selector("setTitle:"), uintptr(newString(title).id))
}

func (b nsButton) title() string {
	return nsString{nsObject{id(sendO(b.id, selector("title")))}}.goString()
}

// newImageView returns an autoreleased image view.
func newImageView() nsImageView {
	view := nsImageView{nsControl{newView(classNamed("NSImageView"), nsRect{})}}
	view.autorelease()
	return view
}

// nsImageView is NSImageView.
type nsImageView struct {
	nsControl
}

func (v nsImageView) setImage(image nsImage) {
	sendVO(v.id, selector("setImage:"), uintptr(image.id))
}

func (v nsImageView) image() nsImage {
	return nsImage{nsObject{id(sendO(v.id, selector("image")))}}
}

func (v nsImageView) setContentTintColor(color nsColor) {
	sendVO(v.id, selector("setContentTintColor:"), uintptr(color.id))
}

// nsProgressIndicator is NSProgressIndicator.
type nsProgressIndicator struct {
	nsView
}

func (p nsProgressIndicator) setMinValue(value float64) {
	sendVD(p.id, selector("setMinValue:"), value)
}

func (p nsProgressIndicator) setMaxValue(value float64) {
	sendVD(p.id, selector("setMaxValue:"), value)
}

func (p nsProgressIndicator) setDoubleValue(value float64) {
	sendVD(p.id, selector("setDoubleValue:"), value)
}

func (p nsProgressIndicator) isIndeterminate() bool {
	return sendB(p.id, selector("isIndeterminate"))
}

func (p nsProgressIndicator) setIndeterminate(indeterminate bool) {
	sendVO(p.id, selector("setIndeterminate:"), boolArgument(indeterminate))
}

func (p nsProgressIndicator) startAnimation() {
	sendVO(p.id, selector("startAnimation:"), 0)
}

func (p nsProgressIndicator) stopAnimation() {
	sendVO(p.id, selector("stopAnimation:"), 0)
}

// ---- Windows and panels ----

// Window style masks and backing.
const (
	nsWindowStyleMaskNonactivatingPanel = 1 << 7
	nsBackingStoreBuffered              = 2
	nsStatusWindowLevel                 = 25
)

// newPanel makes a panel with a content size and a style. The caller owns it.
func newPanel(contentRect nsRect, style int) nsWindow {
	object := id(sendO(classNamed("NSPanel"), selector("alloc")))
	object = id(sendOROOO(object, selector("initWithContentRect:styleMask:backing:defer:"), contentRect,
		uintptr(style), nsBackingStoreBuffered, 1))
	panel := nsWindow{nsResponder{nsObject{object}}}
	sendVO(panel.id, selector("setReleasedWhenClosed:"), 0)
	return panel
}

func (w nsWindow) contentView() nsView {
	return nsView{nsResponder{nsObject{id(sendO(w.id, selector("contentView")))}}}
}

func (w nsWindow) setContentView(view nsView) {
	sendVO(w.id, selector("setContentView:"), uintptr(view.id))
}

func (w nsWindow) setTitle(title string) {
	sendVO(w.id, selector("setTitle:"), uintptr(newString(title).id))
}

func (w nsWindow) setFrame(frame nsRect, display bool) {
	sendVRO(w.id, selector("setFrame:display:"), frame, boolArgument(display))
}

func (w nsWindow) orderFront() {
	sendVO(w.id, selector("orderFront:"), 0)
}

func (w nsWindow) beginSheet(sheet nsWindow) {
	sendVOO(w.id, selector("beginSheet:completionHandler:"), uintptr(sheet.id), 0)
}

func (w nsWindow) endSheetWindow(sheet nsWindow) {
	sendVO(w.id, selector("endSheet:"), uintptr(sheet.id))
}

// ---- Timers ----

// animate runs changes in an animation group of a duration in seconds, so
// that the changes to the animators of views animate, and then runs
// completion, which can be nil.
func animate(duration float64, changes, completion func()) {
	group := newBlock(true, func(context, _, _ uintptr) {
		sendVD(id(context), selector("setDuration:"), duration)
		changes()
	})
	defer releaseBlock(group)
	class := classNamed("NSAnimationContext")
	if completion == nil {
		sendVO(class, selector("runAnimationGroup:"), uintptr(group))
		return
	}
	done := newBlock(true, func(_, _, _ uintptr) {
		completion()
	})
	defer releaseBlock(done)
	sendVOO(class, selector("runAnimationGroup:completionHandler:"), uintptr(group), uintptr(done))
}

// nsTimer is NSTimer.
type nsTimer struct {
	nsObject
}

// scheduleTimer runs function one time after an interval in seconds, on the
// main run loop. The caller owns the timer.
func scheduleTimer(interval float64, function func()) nsTimer {
	block := newBlock(true, func(_, _, _ uintptr) {
		function()
	})
	timer := nsTimer{nsObject{id(sendODOO(classNamed("NSTimer"), selector("scheduledTimerWithTimeInterval:repeats:block:"),
		interval, 0, uintptr(block)))}}
	releaseBlock(block)
	timer.retain()
	return timer
}

func (t nsTimer) invalidate() {
	sendV(t.id, selector("invalidate"))
}

func (t nsTimer) isValid() bool {
	return sendB(t.id, selector("isValid"))
}

// ---- Layers, colors and drawing ----

// caLayer is CALayer.
type caLayer struct {
	nsObject
}

func (l caLayer) setCornerRadius(radius float64) {
	sendVD(l.id, selector("setCornerRadius:"), radius)
}

func (l caLayer) setMasksToBounds(masks bool) {
	sendVO(l.id, selector("setMasksToBounds:"), boolArgument(masks))
}

// setBackgroundColor sets the background of the layer to a color.
func (l caLayer) setBackgroundColor(color nsColor) {
	sendVO(l.id, selector("setBackgroundColor:"), sendO(color.id, selector("CGColor")))
}

func (c nsColor) colorWithAlphaComponent(alpha float64) nsColor {
	return nsColor{nsObject{id(sendOD(c.id, selector("colorWithAlphaComponent:"), alpha))}}
}

func (c nsColor) setFill() {
	sendV(c.id, selector("setFill"))
}

func (c nsColor) setStroke() {
	sendV(c.id, selector("setStroke"))
}

// fillRect fills a rectangle of the current graphics context with the fill
// color.
func fillRect(rect nsRect) {
	sendVR(classNamed("NSBezierPath"), selector("fillRect:"), rect)
}

// nsBezierPath is NSBezierPath.
type nsBezierPath struct {
	nsObject
}

func bezierPathWithRoundedRect(rect nsRect, radius float64) nsBezierPath {
	return nsBezierPath{nsObject{id(sendORDD(classNamed("NSBezierPath"),
		selector("bezierPathWithRoundedRect:xRadius:yRadius:"), rect, radius, radius))}}
}

func bezierPathWithOvalInRect(rect nsRect) nsBezierPath {
	return nsBezierPath{nsObject{id(sendOR(classNamed("NSBezierPath"), selector("bezierPathWithOvalInRect:"), rect))}}
}

func (p nsBezierPath) setLineWidth(width float64) {
	sendVD(p.id, selector("setLineWidth:"), width)
}

func (p nsBezierPath) fill() {
	sendV(p.id, selector("fill"))
}

func (p nsBezierPath) stroke() {
	sendV(p.id, selector("stroke"))
}

// boldSystemFontOfSize returns the bold system font in a size.
func boldSystemFontOfSize(size float64) nsFont {
	return nsFont{nsObject{id(sendOD(classNamed("NSFont"), selector("boldSystemFontOfSize:"), size))}}
}

// systemFontOfSizeWeight returns the system font in a size and a weight.
func systemFontOfSizeWeight(size float64, weight string) nsFont {
	return nsFont{nsObject{id(sendODD(classNamed("NSFont"), selector("systemFontOfSize:weight:"), size,
		symbolFloat(weight)))}}
}

func systemFontSize() float64 {
	return sendD(classNamed("NSFont"), selector("systemFontSize"))
}

// insetRect returns a rectangle that is smaller by dx and dy on each side.
func insetRect(rect nsRect, dx, dy float64) nsRect {
	return makeRect(rect.origin.x+dx, rect.origin.y+dy, rect.size.width-2*dx, rect.size.height-2*dy)
}
