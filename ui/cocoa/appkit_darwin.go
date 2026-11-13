//go:build darwin && cgo

package cocoa

import "math"

// The types below are the core AppKit classes: the application, events,
// responders, views, windows, controls, fonts, colors, attributed strings and
// drawing. Each one embeds its superclass.

// ---- Application and events ----

// nsApplication is NSApplication.
type nsApplication struct {
	nsResponder
}

func sharedApplication() nsApplication {
	return nsApplication{nsResponder{nsObject{id(sendO(classNamed("NSApplication"), selector("sharedApplication")))}}}
}

// The layout directions of the user interface.
const nsUserInterfaceLayoutDirectionRightToLeft = 1

func (a nsApplication) userInterfaceLayoutDirection() int {
	return int(sendO(a.id, selector("userInterfaceLayoutDirection")))
}

// nextEvent returns the next event within a timeout in seconds, or nil.
func (a nsApplication) nextEvent(timeout float64) nsEvent {
	const nsEventMaskAny = math.MaxUint64
	date := id(sendOD(classNamed("NSDate"), selector("dateWithTimeIntervalSinceNow:"), timeout))
	mode := constantString("NSDefaultRunLoopMode")
	return nsEvent{nsObject{id(sendOOOOO(a.id, selector("nextEventMatchingMask:untilDate:inMode:dequeue:"),
		nsEventMaskAny, uintptr(date), uintptr(mode.id), 1))}}
}

func (a nsApplication) sendEvent(event nsEvent) {
	sendVO(a.id, selector("sendEvent:"), uintptr(event.id))
}

// processNextEvent sends the next event that comes within a timeout in
// seconds, if one comes.
func (a nsApplication) processNextEvent(timeout float64) {
	if event := a.nextEvent(timeout); !event.isNil() {
		a.sendEvent(event)
	}
}

// beginModalSession starts a modal session for a window. It returns the
// session, which runModalSession steps.
func (a nsApplication) beginModalSession(window nsWindow) uintptr {
	return sendOO(a.id, selector("beginModalSessionForWindow:"), uintptr(window.id))
}

// runModalSession processes the pending events of a modal session and returns
// its response, or nsModalResponseContinue while it runs.
func (a nsApplication) runModalSession(session uintptr) int {
	return int(sendOO(a.id, selector("runModalSession:"), session))
}

func (a nsApplication) endModalSession(session uintptr) {
	sendVO(a.id, selector("endModalSession:"), session)
}

func (a nsApplication) orderFrontStandardAboutPanelWithOptions(options nsDictionary) {
	sendVO(a.id, selector("orderFrontStandardAboutPanelWithOptions:"), uintptr(options.id))
}

// Modal responses.
const (
	nsModalResponseContinue  = -1002
	nsModalResponseAbort     = -1001
	nsModalResponseOK        = 1
	nsAlertFirstButtonReturn = 1000
)

// nsEvent is NSEvent.
type nsEvent struct {
	nsObject
}

// keyCode returns the virtual key code of a key event.
func (e nsEvent) keyCode() int {
	return int(sendO(e.id, selector("keyCode")) & 0xffff)
}

// The device-independent modifier flags of an event.
const (
	nsEventModifierFlagCapsLock = 1 << 16
	nsEventModifierFlagShift    = 1 << 17
	nsEventModifierFlagControl  = 1 << 18
	nsEventModifierFlagOption   = 1 << 19
	nsEventModifierFlagCommand  = 1 << 20

	nsEventModifierFlagDeviceIndependentFlagsMask = 0xffff0000
)

// modifierFlags returns the device-independent modifier flags of an event.
func (e nsEvent) modifierFlags() uint {
	return uint(sendO(e.id, selector("modifierFlags"))) & nsEventModifierFlagDeviceIndependentFlagsMask
}

// charactersIgnoringModifiers returns the characters of a key event without
// the modifiers but Shift.
func (e nsEvent) charactersIgnoringModifiers() nsString {
	return nsString{nsObject{id(sendO(e.id, selector("charactersIgnoringModifiers")))}}
}

// The types of events.
const (
	nsEventTypeLeftMouseDown     = 1
	nsEventTypeLeftMouseUp       = 2
	nsEventTypeRightMouseDown    = 3
	nsEventTypeRightMouseUp      = 4
	nsEventTypeMouseMoved        = 5
	nsEventTypeLeftMouseDragged  = 6
	nsEventTypeRightMouseDragged = 7
	nsEventTypeKeyDown           = 10
	nsEventTypeKeyUp             = 11
	nsEventTypeFlagsChanged      = 12
	nsEventTypeRotate            = 18
	nsEventTypeScrollWheel       = 22
	nsEventTypeTabletPoint       = 23
	nsEventTypeTabletProximity   = 24
	nsEventTypeOtherMouseDown    = 25
	nsEventTypeOtherMouseUp      = 26
	nsEventTypeOtherMouseDragged = 27
	nsEventTypeMagnify           = 30
	nsEventTypeSwipe             = 31
	nsEventTypeSmartMagnify      = 32
)

func (e nsEvent) eventType() int {
	return int(sendO(e.id, selector("type")))
}

func (e nsEvent) window() nsWindow {
	return nsWindow{nsResponder{nsObject{id(sendO(e.id, selector("window")))}}}
}

// rawModifierFlags returns the modifier flags of an event, with the flag of
// the numeric keypad.
func (e nsEvent) rawModifierFlags() uint {
	return uint(sendO(e.id, selector("modifierFlags")))
}

func (e nsEvent) characters() nsString {
	return nsString{nsObject{id(sendO(e.id, selector("characters")))}}
}

func (e nsEvent) isARepeat() bool {
	return sendB(e.id, selector("isARepeat"))
}

func (e nsEvent) buttonNumber() int {
	return int(sendO(e.id, selector("buttonNumber")))
}

// scrollingDelta returns the scrolling of a scroll event, in pixels for a
// trackpad and in lines for a wheel.
func (e nsEvent) scrollingDelta() (x, y float64) {
	return sendD(e.id, selector("scrollingDeltaX")), sendD(e.id, selector("scrollingDeltaY"))
}

func (e nsEvent) hasPreciseScrollingDeltas() bool {
	return sendB(e.id, selector("hasPreciseScrollingDeltas"))
}

// delta returns the motion of a mouse event.
func (e nsEvent) delta() (x, y float64) {
	return sendD(e.id, selector("deltaX")), sendD(e.id, selector("deltaY"))
}

// The phases of a gesture.
const (
	nsEventPhaseBegan     = 1
	nsEventPhaseEnded     = 8
	nsEventPhaseCancelled = 16
)

func (e nsEvent) phase() int {
	return int(sendO(e.id, selector("phase")))
}

func (e nsEvent) magnification() float64 {
	return sendD(e.id, selector("magnification"))
}

// rotation returns the rotation of a gesture or of a pen in degrees.
func (e nsEvent) rotation() float64 {
	return float64(sendF(e.id, selector("rotation")))
}

func (e nsEvent) pressure() float64 {
	return float64(sendF(e.id, selector("pressure")))
}

// tilt returns the tilt of a pen from -1 to 1 on each axis.
func (e nsEvent) tilt() nsPoint {
	return sendP(e.id, selector("tilt"))
}

func (e nsEvent) deviceID() int {
	return int(sendO(e.id, selector("deviceID")))
}

// locationInWindow returns the position of a mouse event in the base
// coordinates of its window.
func (e nsEvent) locationInWindow() nsPoint {
	return sendP(e.id, selector("locationInWindow"))
}

// ---- Responders, views and windows ----

// nsResponder is NSResponder.
type nsResponder struct {
	nsObject
}

// nsView is NSView.
type nsView struct {
	nsResponder
}

// asView returns an NSView object as a view.
func asView(object id) nsView {
	return nsView{nsResponder{nsObject{object}}}
}

// newView makes a view of a class with a frame. The caller owns it.
func newView(class id, frame nsRect) nsView {
	object := id(sendO(class, selector("alloc")))
	return nsView{nsResponder{nsObject{id(sendOR(object, selector("initWithFrame:"), frame))}}}
}

func (v nsView) bounds() nsRect {
	return sendR(v.id, selector("bounds"))
}

func (v nsView) setFrameSize(size nsSize) {
	sendVS(v.id, selector("setFrameSize:"), size)
}

func (v nsView) window() nsWindow {
	return nsWindow{nsResponder{nsObject{id(sendO(v.id, selector("window")))}}}
}

// convertPointFromView converts a point from the coordinates of another view,
// or of the window for a nil view, to the coordinates of the view.
func (v nsView) convertPointFromView(point nsPoint, view nsView) nsPoint {
	return sendPPO(v.id, selector("convertPoint:fromView:"), point, uintptr(view.id))
}

// nsWindow is NSWindow.
type nsWindow struct {
	nsResponder
}

func (w nsWindow) isVisible() bool {
	return sendB(w.id, selector("isVisible"))
}

func (w nsWindow) attachedSheet() nsWindow {
	return nsWindow{nsResponder{nsObject{id(sendO(w.id, selector("attachedSheet")))}}}
}

func (w nsWindow) endSheet(sheet nsWindow, returnCode int) {
	sendVOO(w.id, selector("endSheet:returnCode:"), uintptr(sheet.id), uintptr(returnCode))
}

func (w nsWindow) orderOut() {
	sendVO(w.id, selector("orderOut:"), 0)
}

// makeFirstResponder gives the keyboard focus to a responder, and reports
// whether the responder took it.
func (w nsWindow) makeFirstResponder(responder nsResponder) bool {
	return sendBO(w.id, selector("makeFirstResponder:"), uintptr(responder.id))
}

func (w nsWindow) firstResponder() nsResponder {
	return nsResponder{nsObject{id(sendO(w.id, selector("firstResponder")))}}
}

func (w nsWindow) center() {
	sendV(w.id, selector("center"))
}

func (w nsWindow) setInitialFirstResponder(view nsView) {
	sendVO(w.id, selector("setInitialFirstResponder:"), uintptr(view.id))
}

// ---- Controls ----

// nsControl is NSControl.
type nsControl struct {
	nsView
}

func (c nsControl) stringValue() string {
	return nsString{nsObject{id(sendO(c.id, selector("stringValue")))}}.goString()
}

func (c nsControl) setStringValue(text string) {
	sendVO(c.id, selector("setStringValue:"), uintptr(newString(text).id))
}

// nsButton is NSButton.
type nsButton struct {
	nsControl
}

func (b nsButton) setKeyEquivalent(key string) {
	sendVO(b.id, selector("setKeyEquivalent:"), uintptr(newString(key).id))
}

func (b nsButton) setHasDestructiveAction(destructive bool) {
	sendVO(b.id, selector("setHasDestructiveAction:"), boolArgument(destructive))
}

// nsTextField is NSTextField.
type nsTextField struct {
	nsControl
}

func (t nsTextField) setPlaceholderString(text string) {
	sendVO(t.id, selector("setPlaceholderString:"), uintptr(newString(text).id))
}

// ---- Fonts and colors ----

// nsFont is NSFont.
type nsFont struct {
	nsObject
}

func systemFontOfSize(size float64) nsFont {
	return nsFont{nsObject{id(sendOD(classNamed("NSFont"), selector("systemFontOfSize:"), size))}}
}

func smallSystemFontSize() float64 {
	return sendD(classNamed("NSFont"), selector("smallSystemFontSize"))
}

// fontFor returns the font of a family, a size in points, a CSS weight and a
// style, or nil when the family is not installed. "System" and an empty
// family are the system font, and "Monospace" is the monospaced system font.
// A size of 0 is the system font size.
func fontFor(family string, size float64, weight int, italic bool) nsFont {
	class := classNamed("NSFont")
	if size <= 0 {
		size = sendD(class, selector("systemFontSize"))
	}
	var font nsFont
	switch family {
	case "", "System":
		font = nsFont{nsObject{id(sendODD(class, selector("systemFontOfSize:weight:"), size, fontWeight(weight)))}}
	case "Monospace":
		font = nsFont{nsObject{id(sendODD(class, selector("monospacedSystemFontOfSize:weight:"), size,
			fontWeight(weight)))}}
	default:
		font = nsFont{nsObject{id(sendOOD(class, selector("fontWithName:size:"), uintptr(newString(family).id),
			size))}}
		if font.isNil() {
			managerWeight := 5
			if weight > 0 {
				managerWeight = weight/100 + 1
			}
			font = nsFont{nsObject{id(sendOOOOD(sharedFontManager(), selector("fontWithFamily:traits:weight:size:"),
				uintptr(newString(family).id), 0, uintptr(managerWeight), size))}}
		}
	}
	if !font.isNil() && italic {
		const nsItalicFontMask = 1
		font = nsFont{nsObject{id(sendOOO(sharedFontManager(), selector("convertFont:toHaveTrait:"),
			uintptr(font.id), nsItalicFontMask))}}
	}
	return font
}

func sharedFontManager() id {
	return id(sendO(classNamed("NSFontManager"), selector("sharedFontManager")))
}

// fontWeight returns the NSFontWeight of a CSS weight. Zero is regular.
func fontWeight(weight int) float64 {
	name := "NSFontWeightRegular"
	switch {
	case weight <= 0:
	case weight < 150:
		name = "NSFontWeightUltraLight"
	case weight < 250:
		name = "NSFontWeightThin"
	case weight < 350:
		name = "NSFontWeightLight"
	case weight < 450:
	case weight < 550:
		name = "NSFontWeightMedium"
	case weight < 650:
		name = "NSFontWeightSemibold"
	case weight < 750:
		name = "NSFontWeightBold"
	case weight < 850:
		name = "NSFontWeightHeavy"
	default:
		name = "NSFontWeightBlack"
	}
	return symbolFloat(name)
}

// nsColor is NSColor.
type nsColor struct {
	nsObject
}

// namedColor returns a color of a class method of NSColor, such as
// labelColor or systemBlueColor.
func namedColor(name string) nsColor {
	return nsColor{nsObject{id(sendO(classNamed("NSColor"), selector(name)))}}
}

// colorWithSRGB returns a color of sRGB components from 0 to 1.
func colorWithSRGB(red, green, blue, alpha float64) nsColor {
	return nsColor{nsObject{id(sendODDDD(classNamed("NSColor"), selector("colorWithSRGBRed:green:blue:alpha:"), red,
		green, blue, alpha))}}
}

// sRGBComponents returns the red, green, blue and alpha of a color in the
// sRGB color space, from 0 to 1.
func (c nsColor) sRGBComponents() [4]float64 {
	space := sendO(classNamed("NSColorSpace"), selector("sRGBColorSpace"))
	color := id(sendOO(c.id, selector("colorUsingColorSpace:"), space))
	if color == 0 {
		return [4]float64{}
	}
	return [4]float64{sendD(color, selector("redComponent")), sendD(color, selector("greenComponent")),
		sendD(color, selector("blueComponent")), sendD(color, selector("alphaComponent"))}
}

// semanticColor returns the color of a ui semantic color, or nil for the
// default color.
func semanticColor(color int) nsColor {
	names := [...]string{"", "labelColor", "secondaryLabelColor", "tertiaryLabelColor", "windowBackgroundColor",
		"controlAccentColor", "systemGreenColor", "systemOrangeColor", "systemRedColor", "linkColor"}
	if color <= 0 || color >= len(names) {
		return nsColor{}
	}
	return namedColor(names[color])
}

// ---- Attributed strings and dictionaries ----

// nsMutableDictionary is NSMutableDictionary.
type nsMutableDictionary struct {
	nsDictionary
}

func newMutableDictionary() nsMutableDictionary {
	return nsMutableDictionary{nsDictionary{nsObject{id(sendO(classNamed("NSMutableDictionary"),
		selector("dictionary")))}}}
}

func (d nsMutableDictionary) setObject(object, key id) {
	sendVOO(d.id, selector("setObject:forKey:"), uintptr(object), uintptr(key))
}

func (d nsMutableDictionary) count() int {
	return int(sendO(d.id, selector("count")))
}

// nsAttributedString is NSAttributedString.
type nsAttributedString struct {
	nsObject
}

// newAttributedString returns an autoreleased attributed string.
func newAttributedString(text string, attributes nsDictionary) nsAttributedString {
	object := id(sendO(classNamed("NSAttributedString"), selector("alloc")))
	object = id(sendOOO(object, selector("initWithString:attributes:"), uintptr(newString(text).id),
		uintptr(attributes.id)))
	sendO(object, selector("autorelease"))
	return nsAttributedString{nsObject{object}}
}

func (s nsAttributedString) length() int {
	return int(sendO(s.id, selector("length")))
}

// nsMutableAttributedString is NSMutableAttributedString.
type nsMutableAttributedString struct {
	nsAttributedString
}

// newMutableAttributedString returns an autoreleased empty attributed string.
func newMutableAttributedString() nsMutableAttributedString {
	object := newObject(classNamed("NSMutableAttributedString"))
	sendO(object, selector("autorelease"))
	return nsMutableAttributedString{nsAttributedString{nsObject{object}}}
}

func (s nsMutableAttributedString) appendAttributedString(other nsAttributedString) {
	sendVO(s.id, selector("appendAttributedString:"), uintptr(other.id))
}

// ---- Drawing ----

// saveGraphicsState and restoreGraphicsState save and restore the state of
// the current graphics context.
func saveGraphicsState() {
	sendV(classNamed("NSGraphicsContext"), selector("saveGraphicsState"))
}

func restoreGraphicsState() {
	sendV(classNamed("NSGraphicsContext"), selector("restoreGraphicsState"))
}

// translateCurrentContext moves the origin of the current graphics context.
func translateCurrentContext(x, y float64) {
	transform := id(sendO(classNamed("NSAffineTransform"), selector("transform")))
	sendVDD(transform, selector("translateXBy:yBy:"), x, y)
	sendV(transform, selector("concat"))
}

// drawImage draws an image in a rectangle of the current graphics context.
func (i nsImage) drawInRect(rect nsRect) {
	const nsCompositingOperationSourceOver = 2
	sendVRRODOO(i.id, selector("drawInRect:fromRect:operation:fraction:respectFlipped:hints:"), rect, nsRect{},
		nsCompositingOperationSourceOver, 1, 1, 0)
}

// sizeWithAttributes returns the size of a string drawn with attributes.
func (s nsString) sizeWithAttributes(attributes nsDictionary) nsSize {
	return sendSO(s.id, selector("sizeWithAttributes:"), uintptr(attributes.id))
}

// drawAtPoint draws a string at a point of the current graphics context.
func (s nsString) drawAtPoint(point nsPoint, attributes nsDictionary) {
	sendVPO(s.id, selector("drawAtPoint:withAttributes:"), point, uintptr(attributes.id))
}
