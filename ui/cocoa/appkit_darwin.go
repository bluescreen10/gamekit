//go:build darwin && cgo

package cocoa

import (
	"math"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// The types below are the core AppKit classes: the application, events,
// responders, views, windows, controls, fonts, colors, attributed strings and
// drawing. Each one embeds its superclass.

// ---- Application and events ----

// nsApplication is NSApplication.
type nsApplication struct {
	nsResponder
}

func sharedApplication() nsApplication {
	return nsApplication{nsResponder{nsObject{id(objc.SendO(classNSApplication, selSharedApplication))}}}
}

// The layout directions of the user interface.
const nsUserInterfaceLayoutDirectionRightToLeft = 1

func (a nsApplication) userInterfaceLayoutDirection() int {
	return int(objc.SendO(a.id, selUserInterfaceLayoutDirection))
}

// nextEvent returns the next event within a timeout in seconds, or nil.
func (a nsApplication) nextEvent(timeout float64) nsEvent {
	const nsEventMaskAny = math.MaxUint64
	date := id(objc.SendOD(classNSDate, selDateWithTimeIntervalSinceNow, timeout))
	mode := constantString("NSDefaultRunLoopMode")
	return nsEvent{nsObject{id(objc.SendOOOOO(a.id, selNextEventMatchingMaskUntilDateInModeDequeue,
		nsEventMaskAny, uintptr(date), uintptr(mode.id), 1))}}
}

func (a nsApplication) sendEvent(event nsEvent) {
	objc.SendVO(a.id, selSendEvent, uintptr(event.id))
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
	return objc.SendOO(a.id, selBeginModalSessionForWindow, uintptr(window.id))
}

// runModalSession processes the pending events of a modal session and returns
// its response, or nsModalResponseContinue while it runs.
func (a nsApplication) runModalSession(session uintptr) int {
	return int(objc.SendOO(a.id, selRunModalSession, session))
}

func (a nsApplication) endModalSession(session uintptr) {
	objc.SendVO(a.id, selEndModalSession, session)
}

func (a nsApplication) orderFrontStandardAboutPanelWithOptions(options nsDictionary) {
	objc.SendVO(a.id, selOrderFrontStandardAboutPanelWithOptions, uintptr(options.id))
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
	return int(objc.SendO(e.id, selKeyCode) & 0xffff)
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
	return uint(objc.SendO(e.id, selModifierFlags)) & nsEventModifierFlagDeviceIndependentFlagsMask
}

// charactersIgnoringModifiers returns the characters of a key event without
// the modifiers but Shift.
func (e nsEvent) charactersIgnoringModifiers() nsString {
	return nsString{nsObject{id(objc.SendO(e.id, selCharactersIgnoringModifiers))}}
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
	return int(objc.SendO(e.id, selType))
}

func (e nsEvent) window() nsWindow {
	return nsWindow{nsResponder{nsObject{id(objc.SendO(e.id, selWindow))}}}
}

// rawModifierFlags returns the modifier flags of an event, with the flag of
// the numeric keypad.
func (e nsEvent) rawModifierFlags() uint {
	return uint(objc.SendO(e.id, selModifierFlags))
}

func (e nsEvent) characters() nsString {
	return nsString{nsObject{id(objc.SendO(e.id, selCharacters))}}
}

func (e nsEvent) isARepeat() bool {
	return objc.SendB(e.id, selIsARepeat)
}

func (e nsEvent) buttonNumber() int {
	return int(objc.SendO(e.id, selButtonNumber))
}

// scrollingDelta returns the scrolling of a scroll event, in pixels for a
// trackpad and in lines for a wheel.
func (e nsEvent) scrollingDelta() (x, y float64) {
	return objc.SendD(e.id, selScrollingDeltaX), objc.SendD(e.id, selScrollingDeltaY)
}

func (e nsEvent) hasPreciseScrollingDeltas() bool {
	return objc.SendB(e.id, selHasPreciseScrollingDeltas)
}

// delta returns the motion of a mouse event.
func (e nsEvent) delta() (x, y float64) {
	return objc.SendD(e.id, selDeltaX), objc.SendD(e.id, selDeltaY)
}

// The phases of a gesture.
const (
	nsEventPhaseBegan     = 1
	nsEventPhaseEnded     = 8
	nsEventPhaseCancelled = 16
)

func (e nsEvent) phase() int {
	return int(objc.SendO(e.id, selPhase))
}

func (e nsEvent) magnification() float64 {
	return objc.SendD(e.id, selMagnification)
}

// rotation returns the rotation of a gesture or of a pen in degrees.
func (e nsEvent) rotation() float64 {
	return float64(objc.SendF(e.id, selRotation))
}

func (e nsEvent) pressure() float64 {
	return float64(objc.SendF(e.id, selPressure))
}

// tilt returns the tilt of a pen from -1 to 1 on each axis.
func (e nsEvent) tilt() nsPoint {
	return objc.SendP(e.id, selTilt)
}

func (e nsEvent) deviceID() int {
	return int(objc.SendO(e.id, selDeviceID))
}

// locationInWindow returns the position of a mouse event in the base
// coordinates of its window.
func (e nsEvent) locationInWindow() nsPoint {
	return objc.SendP(e.id, selLocationInWindow)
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
	object := id(objc.SendO(class, selAlloc))
	return nsView{nsResponder{nsObject{id(objc.SendOR(object, selInitWithFrame, frame))}}}
}

func (v nsView) bounds() nsRect {
	return objc.SendR(v.id, selBounds)
}

func (v nsView) setFrameSize(size nsSize) {
	objc.SendVS(v.id, selSetFrameSize, size)
}

func (v nsView) window() nsWindow {
	return nsWindow{nsResponder{nsObject{id(objc.SendO(v.id, selWindow))}}}
}

// convertPointFromView converts a point from the coordinates of another view,
// or of the window for a nil view, to the coordinates of the view.
func (v nsView) convertPointFromView(point nsPoint, view nsView) nsPoint {
	return objc.SendPPO(v.id, selConvertPointFromView, point, uintptr(view.id))
}

// nsWindow is NSWindow.
type nsWindow struct {
	nsResponder
}

func (w nsWindow) isVisible() bool {
	return objc.SendB(w.id, selIsVisible)
}

func (w nsWindow) attachedSheet() nsWindow {
	return nsWindow{nsResponder{nsObject{id(objc.SendO(w.id, selAttachedSheet))}}}
}

func (w nsWindow) endSheet(sheet nsWindow, returnCode int) {
	objc.SendVOO(w.id, selEndSheetReturnCode, uintptr(sheet.id), uintptr(returnCode))
}

func (w nsWindow) orderOut() {
	objc.SendVO(w.id, selOrderOut, 0)
}

// makeFirstResponder gives the keyboard focus to a responder, and reports
// whether the responder took it.
func (w nsWindow) makeFirstResponder(responder nsResponder) bool {
	return objc.SendBO(w.id, selMakeFirstResponder, uintptr(responder.id))
}

func (w nsWindow) firstResponder() nsResponder {
	return nsResponder{nsObject{id(objc.SendO(w.id, selFirstResponder))}}
}

func (w nsWindow) center() {
	objc.SendV(w.id, selCenter)
}

func (w nsWindow) setInitialFirstResponder(view nsView) {
	objc.SendVO(w.id, selSetInitialFirstResponder, uintptr(view.id))
}

// ---- Controls ----

// nsControl is NSControl.
type nsControl struct {
	nsView
}

func (c nsControl) stringValue() string {
	return nsString{nsObject{id(objc.SendO(c.id, selStringValue))}}.goString()
}

func (c nsControl) setStringValue(text string) {
	objc.SendVO(c.id, selSetStringValue, uintptr(newString(text).id))
}

// nsButton is NSButton.
type nsButton struct {
	nsControl
}

func (b nsButton) setKeyEquivalent(key string) {
	objc.SendVO(b.id, selSetKeyEquivalent, uintptr(newString(key).id))
}

func (b nsButton) setHasDestructiveAction(destructive bool) {
	objc.SendVO(b.id, selSetHasDestructiveAction, boolArgument(destructive))
}

// nsTextField is NSTextField.
type nsTextField struct {
	nsControl
}

func (t nsTextField) setPlaceholderString(text string) {
	objc.SendVO(t.id, selSetPlaceholderString, uintptr(newString(text).id))
}

// ---- Fonts and colors ----

// nsFont is NSFont.
type nsFont struct {
	nsObject
}

func systemFontOfSize(size float64) nsFont {
	return nsFont{nsObject{id(objc.SendOD(classNSFont, selSystemFontOfSize, size))}}
}

func smallSystemFontSize() float64 {
	return objc.SendD(classNSFont, selSmallSystemFontSize)
}

// fontFor returns the font of a family, a size in points, a CSS weight and a
// style, or nil when the family is not installed. "System" and an empty
// family are the system font, and "Monospace" is the monospaced system font.
// A size of 0 is the system font size.
func fontFor(family string, size float64, weight int, italic bool) nsFont {
	class := classNSFont
	if size <= 0 {
		size = objc.SendD(class, selSystemFontSize)
	}
	var font nsFont
	switch family {
	case "", "System":
		font = nsFont{nsObject{id(objc.SendODD(class, selSystemFontOfSizeWeight, size, fontWeight(weight)))}}
	case "Monospace":
		font = nsFont{nsObject{id(objc.SendODD(class, selMonospacedSystemFontOfSizeWeight, size,
			fontWeight(weight)))}}
	default:
		font = nsFont{nsObject{id(objc.SendOOD(class, selFontWithNameSize, uintptr(newString(family).id),
			size))}}
		if font.isNil() {
			managerWeight := 5
			if weight > 0 {
				managerWeight = weight/100 + 1
			}
			font = nsFont{nsObject{id(objc.SendOOOOD(sharedFontManager(), selFontWithFamilyTraitsWeightSize,
				uintptr(newString(family).id), 0, uintptr(managerWeight), size))}}
		}
	}
	if !font.isNil() && italic {
		const nsItalicFontMask = 1
		font = nsFont{nsObject{id(objc.SendOOO(sharedFontManager(), selConvertFontToHaveTrait,
			uintptr(font.id), nsItalicFontMask))}}
	}
	return font
}

func sharedFontManager() id {
	return id(objc.SendO(classNSFontManager, selSharedFontManager))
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
	return objc.SymbolFloat(name)
}

// nsColor is NSColor.
type nsColor struct {
	nsObject
}

// namedColor returns a color of a class method of NSColor, such as
// labelColor or systemBlueColor.
func namedColor(name string) nsColor {
	return nsColor{nsObject{id(objc.SendO(classNSColor, objc.Selector(name)))}}
}

// colorWithSRGB returns a color of sRGB components from 0 to 1.
func colorWithSRGB(red, green, blue, alpha float64) nsColor {
	return nsColor{nsObject{id(objc.SendODDDD(classNSColor, selColorWithSRGBRedGreenBlueAlpha, red,
		green, blue, alpha))}}
}

// sRGBComponents returns the red, green, blue and alpha of a color in the
// sRGB color space, from 0 to 1.
func (c nsColor) sRGBComponents() [4]float64 {
	space := objc.SendO(classNSColorSpace, selSRGBColorSpace)
	color := id(objc.SendOO(c.id, selColorUsingColorSpace, space))
	if color == 0 {
		return [4]float64{}
	}
	return [4]float64{objc.SendD(color, selRedComponent), objc.SendD(color, selGreenComponent),
		objc.SendD(color, selBlueComponent), objc.SendD(color, selAlphaComponent)}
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
	return nsMutableDictionary{nsDictionary{nsObject{id(objc.SendO(classNSMutableDictionary,
		selDictionary))}}}
}

func (d nsMutableDictionary) setObject(object, key id) {
	objc.SendVOO(d.id, selSetObjectForKey, uintptr(object), uintptr(key))
}

// nsAttributedString is NSAttributedString.
type nsAttributedString struct {
	nsObject
}

// newAttributedString returns an autoreleased attributed string.
func newAttributedString(text string, attributes nsDictionary) nsAttributedString {
	object := id(objc.SendO(classNSAttributedString, selAlloc))
	object = id(objc.SendOOO(object, selInitWithStringAttributes, uintptr(newString(text).id),
		uintptr(attributes.id)))
	objc.SendO(object, selAutorelease)
	return nsAttributedString{nsObject{object}}
}

func (s nsAttributedString) length() int {
	return int(objc.SendO(s.id, selLength))
}

// nsMutableAttributedString is NSMutableAttributedString.
type nsMutableAttributedString struct {
	nsAttributedString
}

// newMutableAttributedString returns an autoreleased empty attributed string.
func newMutableAttributedString() nsMutableAttributedString {
	object := newObject(classNSMutableAttributedString)
	objc.SendO(object, selAutorelease)
	return nsMutableAttributedString{nsAttributedString{nsObject{object}}}
}

func (s nsMutableAttributedString) appendAttributedString(other nsAttributedString) {
	objc.SendVO(s.id, selAppendAttributedString, uintptr(other.id))
}

// ---- Drawing ----

// saveGraphicsState and restoreGraphicsState save and restore the state of
// the current graphics context.
func saveGraphicsState() {
	objc.SendV(classNSGraphicsContext, selSaveGraphicsState)
}

func restoreGraphicsState() {
	objc.SendV(classNSGraphicsContext, selRestoreGraphicsState)
}

// translateCurrentContext moves the origin of the current graphics context.
func translateCurrentContext(x, y float64) {
	transform := id(objc.SendO(classNSAffineTransform, selTransform))
	objc.SendVDD(transform, selTranslateXByYBy, x, y)
	objc.SendV(transform, selConcat)
}

// drawImage draws an image in a rectangle of the current graphics context.
func (i nsImage) drawInRect(rect nsRect) {
	const nsCompositingOperationSourceOver = 2
	objc.SendVRRODOO(i.id, selDrawInRectFromRectOperationFractionRespectFlippedHints, rect, nsRect{},
		nsCompositingOperationSourceOver, 1, 1, 0)
}

// sizeWithAttributes returns the size of a string drawn with attributes.
func (s nsString) sizeWithAttributes(attributes nsDictionary) nsSize {
	return objc.SendSO(s.id, selSizeWithAttributes, uintptr(attributes.id))
}

// drawAtPoint draws a string at a point of the current graphics context.
func (s nsString) drawAtPoint(point nsPoint, attributes nsDictionary) {
	objc.SendVPO(s.id, selDrawAtPointWithAttributes, point, uintptr(attributes.id))
}
