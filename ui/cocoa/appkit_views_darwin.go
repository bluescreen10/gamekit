//go:build darwin && cgo

package cocoa

import (
	"runtime"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// The methods and types below extend the AppKit views, controls and windows
// of appkit_darwin.go with what the views of the package draw and lay out.

// ---- Views ----

func (v nsView) frame() nsRect {
	return objc.SendR(v.id, selFrame)
}

func (v nsView) setFrame(frame nsRect) {
	objc.SendVR(v.id, selSetFrame, frame)
}

func (v nsView) addSubview(subview nsView) {
	objc.SendVO(v.id, selAddSubview, uintptr(subview.id))
}

// addSubviewRelative adds a subview above or below another subview, or above
// or below every subview when relativeTo is nil.
func (v nsView) addSubviewRelative(subview nsView, ordering int, relativeTo nsView) {
	objc.SendVOOO(v.id, selAddSubviewPositionedRelativeTo, uintptr(subview.id), uintptr(ordering),
		uintptr(relativeTo.id))
}

// The orderings of addSubviewRelative.
const (
	nsWindowBelow = -1
	nsWindowAbove = 1
)

func (v nsView) removeFromSuperview() {
	objc.SendV(v.id, selRemoveFromSuperview)
}

func (v nsView) superview() nsView {
	return nsView{nsResponder{nsObject{id(objc.SendO(v.id, selSuperview))}}}
}

func (v nsView) subviews() nsArray {
	return nsArray{nsObject{id(objc.SendO(v.id, selSubviews))}}
}

func (v nsView) setHidden(hidden bool) {
	objc.SendVO(v.id, selSetHidden, boolArgument(hidden))
}

func (v nsView) setAlphaValue(alpha float64) {
	objc.SendVD(v.id, selSetAlphaValue, alpha)
}

func (v nsView) isHidden() bool {
	return objc.SendB(v.id, selIsHidden)
}

func (v nsView) isFlipped() bool {
	return objc.SendB(v.id, selIsFlipped)
}

func (v nsView) setNeedsLayout() {
	objc.SendVO(v.id, selSetNeedsLayout, 1)
}

func (v nsView) setNeedsDisplay() {
	objc.SendVO(v.id, selSetNeedsDisplay, 1)
}

func (v nsView) fittingSize() nsSize {
	return objc.SendS(v.id, selFittingSize)
}

func (v nsView) setWantsLayer(wants bool) {
	objc.SendVO(v.id, selSetWantsLayer, boolArgument(wants))
}

func (v nsView) layer() caLayer {
	return caLayer{nsObject{id(objc.SendO(v.id, selLayer))}}
}

// Autoresizing masks.
const (
	nsViewMinXMargin = 1
	nsViewMaxXMargin = 4
	nsViewMinYMargin = 8
	nsViewMaxYMargin = 32
)

func (v nsView) setAutoresizingMask(mask int) {
	objc.SendVO(v.id, selSetAutoresizingMask, uintptr(mask))
}

// convertRectToScreen returns a rectangle of the view in screen coordinates.
func (v nsView) convertRectToScreen(rect nsRect) nsRect {
	inWindow := objc.SendRRO(v.id, selConvertRectToView, rect, 0)
	return objc.SendRR(v.window().id, selConvertRectToScreen, inWindow)
}

func (v nsView) setToolTip(text string) {
	var tip uintptr
	if text != "" {
		tip = uintptr(newString(text).id)
	}
	objc.SendVO(v.id, selSetToolTip, tip)
}

// ---- Accessibility ----

// setAccessibilityRole sets the role of an element to a role constant of
// AppKit, such as NSAccessibilityGroupRole.
func (o nsObject) setAccessibilityRole(role string) {
	objc.SendVO(o.id, selSetAccessibilityRole, uintptr(constantString(role).id))
}

func (o nsObject) setAccessibilityLabel(label string) {
	objc.SendVO(o.id, selSetAccessibilityLabel, uintptr(newString(label).id))
}

func (o nsObject) setAccessibilityValueDescription(text string) {
	objc.SendVO(o.id, selSetAccessibilityValueDescription, uintptr(newString(text).id))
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
	objc.SendVO(c.id, selSetEnabled, boolArgument(enabled))
}

func (c nsControl) isEnabled() bool {
	return objc.SendB(c.id, selIsEnabled)
}

func (c nsControl) setAttributedStringValue(text nsAttributedString) {
	objc.SendVO(c.id, selSetAttributedStringValue, uintptr(text.id))
}

func (c nsControl) setFont(font nsFont) {
	objc.SendVO(c.id, selSetFont, uintptr(font.id))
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
	objc.SendVO(c.id, selSetAlignment, uintptr(alignment))
}

func (c nsControl) doubleValue() float64 {
	return objc.SendD(c.id, selDoubleValue)
}

func (c nsControl) setDoubleValue(value float64) {
	objc.SendVD(c.id, selSetDoubleValue, value)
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
	objc.SendVO(c.id, selSetControlSize, uintptr(nsControlSizes[size]))
}

// The states of a button.
const (
	nsControlStateValueOff = 0
	nsControlStateValueOn  = 1
)

func (c nsControl) state() int {
	return int(objc.SendO(c.id, selState))
}

func (c nsControl) setState(state int) {
	objc.SendVO(c.id, selSetState, uintptr(state))
}

func (c nsControl) setTarget(target id) {
	objc.SendVO(c.id, selSetTarget, uintptr(target))
}

func (c nsControl) setAction(action sel) {
	objc.SendVO(c.id, selSetAction, uintptr(action))
}

// labelWithString returns a label that shows text on one line.
func labelWithString(text string) nsTextField {
	return nsTextField{nsControl{nsView{nsResponder{nsObject{id(objc.SendOO(classNSTextField,
		selLabelWithString, uintptr(newString(text).id)))}}}}}
}

// wrappingLabelWithString returns a label that wraps its text.
func wrappingLabelWithString(text string) nsTextField {
	return nsTextField{nsControl{nsView{nsResponder{nsObject{id(objc.SendOO(classNSTextField,
		selWrappingLabelWithString, uintptr(newString(text).id)))}}}}}
}

// setDelegate sets the delegate of a text field, which the field does not
// retain.
func (t nsTextField) setDelegate(delegate id) {
	objc.SendVO(t.id, selSetDelegate, uintptr(delegate))
}

func (t nsTextField) isEditable() bool {
	return objc.SendB(t.id, selIsEditable)
}

func (t nsTextField) setTextColor(color nsColor) {
	objc.SendVO(t.id, selSetTextColor, uintptr(color.id))
}

// Line break modes.
const (
	nsLineBreakByTruncatingTail = 4
)

func (t nsTextField) setLineBreakMode(mode int) {
	objc.SendVO(t.id, selSetLineBreakMode, uintptr(mode))
}

func (t nsTextField) setPreferredMaxLayoutWidth(width float64) {
	objc.SendVD(t.id, selSetPreferredMaxLayoutWidth, width)
}

func (t nsTextField) setEditable(editable bool) {
	objc.SendVO(t.id, selSetEditable, boolArgument(editable))
}

func (t nsTextField) setSelectable(selectable bool) {
	objc.SendVO(t.id, selSetSelectable, boolArgument(selectable))
}

func (t nsTextField) setBordered(bordered bool) {
	objc.SendVO(t.id, selSetBordered, boolArgument(bordered))
}

func (t nsTextField) setDrawsBackground(draws bool) {
	objc.SendVO(t.id, selSetDrawsBackground, boolArgument(draws))
}

// buttonWithTitle returns a push button with a title, a target and an
// action.
func buttonWithTitle(title string, target id, action sel) nsButton {
	return nsButton{nsControl{nsView{nsResponder{nsObject{id(objc.SendOOOO(classNSButton,
		selButtonWithTitleTargetAction, uintptr(newString(title).id), uintptr(target),
		uintptr(action)))}}}}}
}

// buttonWithImage returns a button with an image, a target and an action.
func buttonWithImage(image nsImage, target id, action sel) nsButton {
	return nsButton{nsControl{nsView{nsResponder{nsObject{id(objc.SendOOOO(classNSButton,
		selButtonWithImageTargetAction, uintptr(image.id), uintptr(target), uintptr(action)))}}}}}
}

func (b nsButton) setIdentifier(identifier string) {
	objc.SendVO(b.id, selSetIdentifier, uintptr(newString(identifier).id))
}

func (b nsButton) identifier() string {
	return nsString{nsObject{id(objc.SendO(b.id, selIdentifier))}}.goString()
}

func (b nsButton) setBordered(bordered bool) {
	objc.SendVO(b.id, selSetBordered, boolArgument(bordered))
}

// Bezel styles.
const (
	nsBezelStyleAccessoryBarAction = 12
)

func (b nsButton) isBordered() bool {
	return objc.SendB(b.id, selIsBordered)
}

func (b nsButton) bezelStyle() int {
	return int(objc.SendO(b.id, selBezelStyle))
}

func (b nsButton) setBezelStyle(style int) {
	objc.SendVO(b.id, selSetBezelStyle, uintptr(style))
}

func (b nsButton) setImage(image nsImage) {
	objc.SendVO(b.id, selSetImage, uintptr(image.id))
}

func (b nsButton) setTitle(title string) {
	objc.SendVO(b.id, selSetTitle, uintptr(newString(title).id))
}

func (b nsButton) title() string {
	return nsString{nsObject{id(objc.SendO(b.id, selTitle))}}.goString()
}

// newImageView returns an autoreleased image view.
func newImageView() nsImageView {
	view := nsImageView{nsControl{newView(classNSImageView, nsRect{})}}
	view.autorelease()
	return view
}

// nsImageView is NSImageView.
type nsImageView struct {
	nsControl
}

func (v nsImageView) setImage(image nsImage) {
	objc.SendVO(v.id, selSetImage, uintptr(image.id))
}

func (v nsImageView) image() nsImage {
	return nsImage{nsObject{id(objc.SendO(v.id, selImage))}}
}

func (v nsImageView) setContentTintColor(color nsColor) {
	objc.SendVO(v.id, selSetContentTintColor, uintptr(color.id))
}

// nsProgressIndicator is NSProgressIndicator.
type nsProgressIndicator struct {
	nsView
}

func (p nsProgressIndicator) setMinValue(value float64) {
	objc.SendVD(p.id, selSetMinValue, value)
}

func (p nsProgressIndicator) setMaxValue(value float64) {
	objc.SendVD(p.id, selSetMaxValue, value)
}

func (p nsProgressIndicator) setDoubleValue(value float64) {
	objc.SendVD(p.id, selSetDoubleValue, value)
}

func (p nsProgressIndicator) isIndeterminate() bool {
	return objc.SendB(p.id, selIsIndeterminate)
}

func (p nsProgressIndicator) setIndeterminate(indeterminate bool) {
	objc.SendVO(p.id, selSetIndeterminate, boolArgument(indeterminate))
}

func (p nsProgressIndicator) startAnimation() {
	objc.SendVO(p.id, selStartAnimation, 0)
}

func (p nsProgressIndicator) stopAnimation() {
	objc.SendVO(p.id, selStopAnimation, 0)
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
	object := id(objc.SendO(classNSPanel, selAlloc))
	object = id(objc.SendOROOO(object, selInitWithContentRectStyleMaskBackingDefer, contentRect,
		uintptr(style), nsBackingStoreBuffered, 1))
	panel := nsWindow{nsResponder{nsObject{object}}}
	objc.SendVO(panel.id, selSetReleasedWhenClosed, 0)
	return panel
}

func (w nsWindow) contentView() nsView {
	return nsView{nsResponder{nsObject{id(objc.SendO(w.id, selContentView))}}}
}

func (w nsWindow) setContentView(view nsView) {
	objc.SendVO(w.id, selSetContentView, uintptr(view.id))
}

func (w nsWindow) setTitle(title string) {
	objc.SendVO(w.id, selSetTitle, uintptr(newString(title).id))
}

func (w nsWindow) setFrame(frame nsRect, display bool) {
	objc.SendVRO(w.id, selSetFrameDisplay, frame, boolArgument(display))
}

func (w nsWindow) orderFront() {
	objc.SendVO(w.id, selOrderFront, 0)
}

func (w nsWindow) beginSheet(sheet nsWindow) {
	objc.SendVOO(w.id, selBeginSheetCompletionHandler, uintptr(sheet.id), 0)
}

func (w nsWindow) endSheetWindow(sheet nsWindow) {
	objc.SendVO(w.id, selEndSheet, uintptr(sheet.id))
}

// ---- Timers ----

// animate runs changes in an animation group of a duration in seconds, so that
// the changes to the animators of views animate. Then it runs completion, which
// can be nil.
func animate(duration float64, changes, completion func()) {
	group := objc.NewBlock(true, func(context, _, _ uintptr) {
		objc.SendVD(id(context), selSetDuration, duration)
		changes()
	})
	defer objc.ReleaseBlock(group)
	class := classNSAnimationContext
	if completion == nil {
		objc.SendVO(class, selRunAnimationGroup, uintptr(group))
		return
	}
	done := objc.NewBlock(true, func(_, _, _ uintptr) {
		completion()
	})
	defer objc.ReleaseBlock(done)
	objc.SendVOO(class, selRunAnimationGroupCompletionHandler, uintptr(group), uintptr(done))
}

// nsTimer is NSTimer.
type nsTimer struct {
	nsObject
}

// scheduleTimer runs function one time after an interval in seconds, on the
// main run loop. The caller owns the timer.
func scheduleTimer(interval float64, function func()) nsTimer {
	block := objc.NewBlock(true, func(_, _, _ uintptr) {
		function()
	})
	timer := nsTimer{nsObject{id(objc.SendODOO(classNSTimer, selScheduledTimerWithTimeIntervalRepeatsBlock,
		interval, 0, uintptr(block)))}}
	objc.ReleaseBlock(block)
	timer.retain()
	return timer
}

func (t nsTimer) invalidate() {
	objc.SendV(t.id, selInvalidate)
}

func (t nsTimer) isValid() bool {
	return objc.SendB(t.id, selIsValid)
}

// ---- Layers, colors and drawing ----

// caLayer is CALayer.
type caLayer struct {
	nsObject
}

func (l caLayer) setCornerRadius(radius float64) {
	objc.SendVD(l.id, selSetCornerRadius, radius)
}

func (l caLayer) setMasksToBounds(masks bool) {
	objc.SendVO(l.id, selSetMasksToBounds, boolArgument(masks))
}

// setBackgroundColor sets the background of the layer to a color.
func (l caLayer) setBackgroundColor(color nsColor) {
	objc.SendVO(l.id, selSetBackgroundColor, objc.SendO(color.id, selCGColor))
}

func (c nsColor) colorWithAlphaComponent(alpha float64) nsColor {
	return nsColor{nsObject{id(objc.SendOD(c.id, selColorWithAlphaComponent, alpha))}}
}

func (c nsColor) setFill() {
	objc.SendV(c.id, selSetFill)
}

func (c nsColor) setStroke() {
	objc.SendV(c.id, selSetStroke)
}

// fillRect fills a rectangle of the current graphics context with the fill
// color.
func fillRect(rect nsRect) {
	objc.SendVR(classNSBezierPath, selFillRect, rect)
}

// nsBezierPath is NSBezierPath.
type nsBezierPath struct {
	nsObject
}

func bezierPathWithRoundedRect(rect nsRect, radius float64) nsBezierPath {
	return nsBezierPath{nsObject{id(objc.SendORDD(classNSBezierPath,
		selBezierPathWithRoundedRectXRadiusYRadius, rect, radius, radius))}}
}

func bezierPathWithOvalInRect(rect nsRect) nsBezierPath {
	return nsBezierPath{nsObject{id(objc.SendOR(classNSBezierPath, selBezierPathWithOvalInRect, rect))}}
}

func (p nsBezierPath) setLineWidth(width float64) {
	objc.SendVD(p.id, selSetLineWidth, width)
}

func (p nsBezierPath) fill() {
	objc.SendV(p.id, selFill)
}

func (p nsBezierPath) stroke() {
	objc.SendV(p.id, selStroke)
}

// boldSystemFontOfSize returns the bold system font in a size.
func boldSystemFontOfSize(size float64) nsFont {
	return nsFont{nsObject{id(objc.SendOD(classNSFont, selBoldSystemFontOfSize, size))}}
}

// systemFontOfSizeWeight returns the system font in a size and a weight.
func systemFontOfSizeWeight(size float64, weight string) nsFont {
	return nsFont{nsObject{id(objc.SendODD(classNSFont, selSystemFontOfSizeWeight, size,
		objc.SymbolFloat(weight)))}}
}

func systemFontSize() float64 {
	return objc.SendD(classNSFont, selSystemFontSize)
}

// insetRect returns a rectangle that is smaller by dx and dy on each side.
func insetRect(rect nsRect, dx, dy float64) nsRect {
	return objc.MakeRect(rect.Origin.X+dx, rect.Origin.Y+dy, rect.Size.Width-2*dx, rect.Size.Height-2*dy)
}
