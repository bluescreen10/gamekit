//go:build darwin && cgo

package cocoa

import (
	"fmt"
	stdimage "image"
	"math"
	"strings"
	"sync"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"github.com/bluescreen10/gamekit/ui/internal/unsupported"
)

// This file has the contract that every view keeps: accessibility, the
// keyboard focus, tooltips, cursors, styles, context menus, and drag and
// drop.

// optionalString returns a string, or nil for an empty text, for the
// properties of AppKit that take nil for none.
func optionalString(text string) uintptr {
	if text == "" {
		return 0
	}
	return uintptr(newString(text).id)
}

// ---- Accessibility ----

// accessibleElement returns the object that represents a view to assistive
// technologies. A composite view answers gkAccessibleElement with its main
// control.
func accessibleElement(view id) id {
	if (nsObject{view}).respondsToSelector(selector("gkAccessibleElement")) {
		if element := id(sendO(view, selector("gkAccessibleElement"))); element != 0 {
			return element
		}
	}
	return view
}

// SetAccessibility sets what assistive technologies read for the view.
// NSAccessibility has no invalid state for views, so an invalid view returns
// an unsupported error. AppKit takes one label, so the first view of
// labeledBy labels the view.
func (view *nativeView) SetAccessibility(identifier, name, description, value string,
	isRequired, isHidden, isInvalid bool, labeledBy, describedBy []component.NativeView) error {
	if isInvalid {
		return unsupported.Error("ui/cocoa: Accessibility.IsInvalid")
	}
	defer autoreleasePool()()
	object := view.object
	element := accessibleElement(object)
	sendVO(element, selector("setAccessibilityIdentifier:"), optionalString(identifier))
	if element != object {
		sendVO(object, selector("setAccessibilityIdentifier:"), optionalString(identifier))
	}
	sendVO(element, selector("setAccessibilityLabel:"), optionalString(name))
	sendVO(element, selector("setAccessibilityHelp:"), optionalString(description))
	sendVO(element, selector("setAccessibilityValueDescription:"), optionalString(value))
	sendVO(element, selector("setAccessibilityRequired:"), boolArgument(isRequired))
	var title uintptr
	if len(labeledBy) > 0 {
		if label, ok := labeledBy[0].(*nativeView); ok && label != nil {
			title = uintptr(accessibleElement(label.object))
		}
	}
	sendVO(element, selector("setAccessibilityTitleUIElement:"), title)
	var linked []id
	for _, other := range describedBy {
		if native, ok := other.(*nativeView); ok && native != nil {
			linked = append(linked, accessibleElement(native.object))
		}
	}
	var elements uintptr
	if len(linked) > 0 {
		elements = uintptr(newArray(linked...).id)
	}
	sendVO(element, selector("setAccessibilityLinkedUIElements:"), elements)
	switch {
	case isHidden:
		sendVO(element, selector("setAccessibilityElement:"), boolArgument(false))
	case (nsObject{element}).isKindOfClass(classNamed("NSControl")) || element != object:
		sendVO(element, selector("setAccessibilityElement:"), boolArgument(true))
	}
	return nil
}

// accessibilityString returns the text of a value of an accessibility
// attribute: a string, a number, or an attributed string.
func accessibilityString(value id) string {
	object := nsObject{value}
	switch {
	case value == 0:
		return ""
	case object.isKindOfClass(classNamed("NSString")):
		return nsString{object}.goString()
	case object.isKindOfClass(classNamed("NSNumber")):
		return nsString{nsObject{id(sendO(value, selector("stringValue")))}}.goString()
	case object.isKindOfClass(classNamed("NSAttributedString")):
		return nsString{nsObject{id(sendO(value, selector("string")))}}.goString()
	}
	return ""
}

// accessibilityAttribute returns the text of an attribute of an element, or
// an empty text when the element has no such attribute.
func accessibilityAttribute(element id, name string) string {
	if !(nsObject{element}).respondsToSelector(selector(name)) {
		return ""
	}
	return accessibilityString(id(sendO(element, selector(name))))
}

// appendAccessibilityNode writes the record of an element and of its
// descendants to out. count limits the size of the tree.
func appendAccessibilityNode(out *strings.Builder, element id, content nsRect, depth int, count *int) {
	if element == 0 || depth > 64 || *count > 20000 {
		return
	}
	*count++
	clean := strings.NewReplacer("\x1e", " ", "\x1f", " ")
	label := accessibilityAttribute(element, "accessibilityLabel")
	if label == "" {
		label = accessibilityAttribute(element, "accessibilityTitle")
	}
	// Some elements raise an exception for their value.
	var value string
	if (nsObject{element}).respondsToSelector(selector("accessibilityValue")) {
		value = accessibilityString(id(sendOCatching(element, selector("accessibilityValue"))))
	}
	var frame nsRect
	if (nsObject{element}).respondsToSelector(selector("accessibilityFrame")) {
		frame = sendR(element, selector("accessibilityFrame"))
	}
	x := frame.origin.x - content.origin.x
	y := content.origin.y + content.size.height - (frame.origin.y + frame.size.height)
	fmt.Fprintf(out, "%d\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%.0f\x1f%.0f\x1f%.0f\x1f%.0f\x1e", depth,
		clean.Replace(accessibilityAttribute(element, "accessibilityRole")),
		clean.Replace(accessibilityAttribute(element, "accessibilitySubrole")),
		clean.Replace(accessibilityAttribute(element, "accessibilityIdentifier")),
		clean.Replace(label), clean.Replace(value), x, y, frame.size.width, frame.size.height)
	if !(nsObject{element}).respondsToSelector(selector("accessibilityChildren")) {
		return
	}
	children := nsArray{nsObject{id(sendO(element, selector("accessibilityChildren")))}}
	for _, child := range children.objects() {
		appendAccessibilityNode(out, child, content, depth+1, count)
	}
}

// AccessibilityTree returns the accessibility tree of the window as records
// in depth-first order. U+001E ends a record, and U+001F separates its fields.
func (win *nativeWindow) AccessibilityTree() string {
	window := win.window.id
	if window == 0 {
		return ""
	}
	defer autoreleasePool()()
	content := sendRR(window, selector("contentRectForFrameRect:"), sendR(window, selector("frame")))
	var out strings.Builder
	count := 0
	appendAccessibilityNode(&out, window, content, 0, &count)
	return out.String()
}

// ---- Focus ----

// responderView returns the view of a responder. The field editor that edits
// a text field stands for the field.
func responderView(responder id) id {
	object := nsObject{responder}
	if object.isKindOfClass(classNamed("NSTextView")) && sendB(responder, selector("isFieldEditor")) {
		if delegate := id(sendO(responder, selector("delegate"))); (nsObject{delegate}).isKindOfClass(classNamed("NSView")) {
			return delegate
		}
	}
	if object.isKindOfClass(classNamed("NSView")) {
		return responder
	}
	return 0
}

// Focus gives the keyboard focus to the view. It reports false when the view
// cannot take the focus.
func (view *nativeView) Focus() bool {
	object := asView(view.object)
	window := object.window()
	if window.isNil() {
		return false
	}
	target := object
	if element := accessibleElement(object.id); (nsObject{element}).isKindOfClass(classNamed("NSView")) {
		target = asView(element)
	}
	field := nsTextField{nsControl{target}}
	if !sendB(target.id, selector("acceptsFirstResponder")) &&
		!(target.isKindOfClass(classNamed("NSTextField")) &&
			(field.isEditable() || sendB(target.id, selector("isSelectable")))) {
		return false
	}
	return window.makeFirstResponder(target.nsResponder)
}

func (view *nativeView) IsFocused() bool {
	object := asView(view.object)
	window := object.window()
	if window.isNil() {
		return false
	}
	focused := responderView(window.firstResponder().id)
	return focused != 0 && (focused == object.id || sendBO(focused, selector("isDescendantOf:"), uintptr(object.id)))
}

// focusedViews holds the view that had the keyboard focus in each window, by
// NSWindow, when the window tracked the focus last.
var focusedViews = map[id]*nativeView{}

// trackFocus reports the change of the focused view of a window since the
// last call: a BlurEvent to the view that lost the focus, and a FocusEvent to
// the view that has it. The content view of the window is no view of the
// package.
func trackFocus(window nsWindow) {
	var current *nativeView
	focused := responderView(window.firstResponder().id)
	if focused != 0 && focused != window.contentView().id {
		current = owningView(focused)
	}
	previous := focusedViews[window.id]
	if current == previous {
		return
	}
	if current == nil {
		delete(focusedViews, window.id)
	} else {
		focusedViews[window.id] = current
	}
	if previous != nil {
		previous.send(component.BlurEvent{})
	}
	if current != nil {
		current.send(component.FocusEvent{})
	}
}

// trackAllFocus tracks the focus of every window of the application.
func trackAllFocus() {
	windows := nsArray{nsObject{id(sendO(sharedApplication().id, selector("windows")))}}
	for _, window := range windows.objects() {
		trackFocus(nsWindow{nsResponder{nsObject{window}}})
	}
}

// TrackFocus reports the changes of the focused view since the last call.
func (win *nativeWindow) TrackFocus() {
	trackFocus(nsWindow{nsResponder{nsObject{win.window.id}}})
}

// ForgetFocus does nothing. The window names the focused view by its native
// view, so the view itself makes the window forget it when it is destroyed;
// see nativeView.Destroy.
func (win *nativeWindow) ForgetFocus(receiver component.EventReceiver) {
}

// forgetFocusedView forgets a view that goes away, so that the window
// reports no blur to it.
func forgetFocusedView(view *nativeView) {
	for window, focused := range focusedViews {
		if focused == view {
			delete(focusedViews, window)
		}
	}
}

// ---- Tooltips, cursors and menus ----

func (view *nativeView) SetTooltip(text string) {
	defer autoreleasePool()()
	asView(view.object).setToolTip(text)
}

// cursorTrackerClass is GKCursorTracker, the owner of a tracking area that
// sets a cursor while the pointer is over a view.
var cursorTrackerClass = sync.OnceValue(func() id {
	return defineClass("GKCursorTracker", "NSObject", nil,
		method{"cursorUpdate:", "v:o", func(self id, _ uintptr) {
			sendV(boundObject(self).(id), selector("set"))
		}},
	)
})

// hourglass returns the hourglass symbol in a color.
func hourglass(color nsColor) nsImage {
	symbol := systemSymbol("hourglass", "Wait")
	if symbol.isNil() {
		return symbol
	}
	class := classNamed("NSImageSymbolConfiguration")
	size := sendODD(class, selector("configurationWithPointSize:weight:"), 14, symbolFloat("NSFontWeightBold"))
	palette := sendOO(class, selector("configurationWithPaletteColors:"), uintptr(newArray(color.id).id))
	configuration := sendOO(id(size), selector("configurationByApplyingConfiguration:"), palette)
	return nsImage{nsObject{id(sendOO(symbol.id, selector("imageWithSymbolConfiguration:"), configuration))}}
}

// waitCursor is an hourglass cursor. AppKit has no public wait cursor,
// because the system shows its own when an application stops responding.
// The black symbol has a white outline, so that it shows on dark and light
// content.
var waitCursor = sync.OnceValue(func() id {
	defer autoreleasePool()()
	white, black := hourglass(namedColor("whiteColor")), hourglass(namedColor("blackColor"))
	if black.isNil() {
		return id(sendO(classNamed("NSCursor"), selector("arrowCursor")))
	}
	symbol := black.size()
	size := nsSize{width: math.Ceil(symbol.width) + 4, height: math.Ceil(symbol.height) + 4}
	image := drawImage(size, func() {
		for dx := -1.0; dx <= 1; dx++ {
			for dy := -1.0; dy <= 1; dy++ {
				white.drawInRect(nsRect{origin: nsPoint{x: 2 + dx*1.5, y: 2 + dy*1.5}, size: symbol})
			}
		}
		black.drawInRect(nsRect{origin: nsPoint{x: 2, y: 2}, size: symbol})
	})
	cursor := id(sendO(classNamed("NSCursor"), selector("alloc")))
	return id(sendOOP(cursor, selector("initWithImage:hotSpot:"), uintptr(image.id),
		nsPoint{x: size.width / 2, y: size.height / 2}))
})

// cursorFor returns the NSCursor of a cursor of the component layer.
func cursorFor(cursor int) id {
	names := map[int]string{
		1: "pointingHandCursor", 2: "IBeamCursor", 3: "crosshairCursor", 4: "openHandCursor",
		5: "resizeLeftRightCursor", 6: "resizeUpDownCursor", 7: "operationNotAllowedCursor", 9: "openHandCursor",
		10: "closedHandCursor",
	}
	if cursor == 8 {
		return waitCursor()
	}
	name, ok := names[cursor]
	if !ok {
		name = "arrowCursor"
	}
	return id(sendO(classNamed("NSCursor"), selector(name)))
}

// SetCursor shows a cursor while the pointer is over the view. Cursor 0
// gives the view the cursor of its parent.
func (view *nativeView) SetCursor(cursor int) {
	defer autoreleasePool()()
	object := view.object
	view.removeCursor()
	if cursor == 0 {
		return
	}
	const (
		nsTrackingCursorUpdate      = 0x04
		nsTrackingActiveInKeyWindow = 0x20
		nsTrackingInVisibleRect     = 0x200
	)
	tracker := newObject(cursorTrackerClass())
	bindObject(tracker, cursorFor(cursor))
	area := id(sendO(classNamed("NSTrackingArea"), selector("alloc")))
	area = id(sendOROOO(area, selector("initWithRect:options:owner:userInfo:"), nsRect{},
		nsTrackingCursorUpdate|nsTrackingActiveInKeyWindow|nsTrackingInVisibleRect, uintptr(tracker), 0))
	sendVO(object, selector("addTrackingArea:"), uintptr(area))
	view.cursorTracker, view.cursorArea = tracker, area
}

// removeCursor removes the cursor of the view. The tracking area does not
// retain its owner, so the view keeps the tracker.
func (view *nativeView) removeCursor() {
	if view.cursorArea == 0 {
		return
	}
	sendVO(view.object, selector("removeTrackingArea:"), uintptr(view.cursorArea))
	(nsObject{view.cursorArea}).release()
	(nsObject{view.cursorTracker}).release()
	view.cursorTracker, view.cursorArea = 0, 0
}

// SetMenu makes a menu the context menu of the view. A nil menu removes it.
func (view *nativeView) SetMenu(menuValue component.NativeMenu) {
	menu, _ := menuValue.(*nativeMenu)
	var object uintptr
	if menu != nil {
		object = uintptr(menu.menu)
	}
	sendVO(view.object, selector("setMenu:"), object)
}

// ---- Styles ----

// pressFilled sends a mouse down to a button whose layer is filled with a
// color. AppKit draws no pressed state for such a button, so the fill
// lightens while the mouse is down; NSButton tracks the mouse until it goes
// up.
func pressFilled(button nsButton, super id, event uintptr) {
	var fill uintptr
	if layer := button.layer(); !layer.isNil() {
		fill = sendO(layer.id, selector("backgroundColor"))
	}
	if fill == 0 {
		superSendVO(button.id, super, selector("mouseDown:"), event)
		return
	}
	color := nsColor{nsObject{id(sendOO(classNamed("NSColor"), selector("colorWithCGColor:"), fill))}}
	color.retain()
	defer color.release()
	button.layer().setBackgroundColor(nsColor{nsObject{id(sendOD(color.id, selector("highlightWithLevel:"), 0.3))}})
	superSendVO(button.id, super, selector("mouseDown:"), event)
	button.layer().setBackgroundColor(color)
}

// filledButtonClass is GKFilledButton, the class of an NSButton that a style
// fills with a background color.
var filledButtonClass = sync.OnceValue(func() id {
	return defineClass("GKFilledButton", "NSButton", nil,
		method{"mouseDown:", "v:o", func(self id, event uintptr) {
			pressFilled(nsButton{nsControl{asView(self)}}, classNamed("NSButton"), event)
		}},
	)
})

// fillButton makes a button a flat button filled with a background color, or
// gives back its bezel for a nil background. The title takes the foreground
// color through an attributed title.
func fillButton(button nsButton, background, foreground nsColor, font nsFont, cornerRadius float64) {
	if background.isNil() {
		button.setBordered(true)
		button.setTitle(button.title())
		return
	}
	if classOf(button.id) == classNamed("NSButton") {
		// The subclass adds no instance variables, so the change is safe.
		setClassOf(button.id, filledButtonClass())
	}
	button.setBordered(false)
	button.setWantsLayer(true)
	// The layer rounds its background without a mask, so that a badge can
	// extend past the corner.
	button.layer().setCornerRadius(cornerRadius)
	button.layer().setMasksToBounds(false)
	paragraph := newObject(classNamed("NSMutableParagraphStyle"))
	(nsObject{paragraph}).autorelease()
	sendVO(paragraph, selector("setAlignment:"), uintptr(nsTextAlignmentCenter))
	if foreground.isNil() {
		foreground = namedColor("labelColor")
	}
	attributes := newDictionary(
		[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSFontAttributeName").id,
			constantString("NSParagraphStyleAttributeName").id},
		[]id{foreground.id, font.id, paragraph})
	sendVO(button.id, selector("setAttributedTitle:"), uintptr(newAttributedString(button.title(), attributes).id))
}

// styleColor returns the color of RGBA components, or else of a semantic
// color, or nil.
func styleColor(rgba *[4]float64, semantic int) nsColor {
	if rgba != nil {
		return colorWithSRGB(rgba[0], rgba[1], rgba[2], rgba[3])
	}
	return semanticColor(semantic)
}

// SetStyle gives the view a font, colors and a corner radius. It reports false
// when the font family is not installed.
func (view *nativeView) SetStyle(family string, size float64, weight int, isItalic bool,
	foreground, background int, foregroundRGBA, backgroundRGBA *[4]float64, cornerRadius float64) bool {
	defer autoreleasePool()()
	font := fontFor(family, size, weight, isItalic)
	if font.isNil() {
		return false
	}
	object := asView(view.object)
	element := asView(accessibleElement(object.id))
	if element.respondsToSelector(selector("setFont:")) {
		sendVO(element.id, selector("setFont:"), uintptr(font.id))
	}
	foregroundColor := styleColor(foregroundRGBA, foreground)
	isButton := element.isKindOfClass(classNamed("NSButton"))
	isTextField := element.isKindOfClass(classNamed("NSTextField"))
	switch {
	case isTextField:
		color := foregroundColor
		if color.isNil() {
			color = namedColor("labelColor")
		}
		sendVO(element.id, selector("setTextColor:"), uintptr(color.id))
	case element.isKindOfClass(classNamed("NSTextView")):
		color := foregroundColor
		if color.isNil() {
			color = namedColor("textColor")
		}
		sendVO(element.id, selector("setTextColor:"), uintptr(color.id))
	case isButton:
		sendVO(element.id, selector("setContentTintColor:"), uintptr(foregroundColor.id))
	}
	backgroundColor := styleColor(backgroundRGBA, background)
	switch {
	case isButton:
		fillButton(nsButton{nsControl{element}}, backgroundColor, foregroundColor, font, cornerRadius)
		if !backgroundColor.isNil() {
			object.layer().setBackgroundColor(backgroundColor)
		}
	case isTextField:
		if !backgroundColor.isNil() {
			sendVO(element.id, selector("setBackgroundColor:"), uintptr(backgroundColor.id))
			sendVO(element.id, selector("setDrawsBackground:"), boolArgument(true))
		} else if !(nsTextField{nsControl{element}}).isEditable() {
			sendVO(element.id, selector("setDrawsBackground:"), boolArgument(false))
		}
	default:
		object.setWantsLayer(true)
		object.layer().setBackgroundColor(backgroundColor)
		object.layer().setCornerRadius(cornerRadius)
		object.layer().setMasksToBounds(cornerRadius > 0)
	}
	object.setNeedsDisplay()
	return true
}

// ---- Drag and drop ----

// The drag operations of AppKit.
const (
	nsDragOperationCopy = 1
	nsDragOperationLink = 2
	nsDragOperationMove = 16
)

// dragOperations returns the NSDragOperation mask of the operations of the
// ui package.
func dragOperations(operations ui.DragOperation) uint {
	var mask uint
	if operations&ui.DragCopy != 0 {
		mask |= nsDragOperationCopy
	}
	if operations&ui.DragMove != 0 {
		mask |= nsDragOperationMove
	}
	if operations&ui.DragLink != 0 {
		mask |= nsDragOperationLink
	}
	return mask
}

// dragOperation returns the operation of the ui package of an
// NSDragOperation, preferring a copy, then a move, then a link.
func dragOperation(mask uint) ui.DragOperation {
	switch {
	case mask&nsDragOperationCopy != 0:
		return ui.DragCopy
	case mask&nsDragOperationMove != 0:
		return ui.DragMove
	case mask&nsDragOperationLink != 0:
		return ui.DragLink
	}
	return 0
}

// dragSource is what the user drags from a view: the content, and the
// GKDragSource that tells AppKit the operations.
type dragSource struct {
	content ui.DragSource
	object  id
}

// dragSourceClass is GKDragSource, the source of a dragging session, whose
// state is its NSDragOperation mask.
var dragSourceClass = sync.OnceValue(func() id {
	return defineClass("GKDragSource", "NSObject", []string{"NSDraggingSource"},
		method{"draggingSession:sourceOperationMaskForDraggingContext:", "o:oo", func(self id, _, _ uintptr) uintptr {
			return uintptr(boundObject(self).(uint))
		}},
	)
})

// SetDragSource lets the user drag the content of source from the view. No
// operations stop the drag.
func (view *nativeView) SetDragSource(source ui.DragSource) {
	view.removeDragSource()
	if source.Operations == 0 {
		return
	}
	object := newObject(dragSourceClass())
	bindObject(object, dragOperations(source.Operations))
	view.drag = &dragSource{content: source, object: object}
}

func (view *nativeView) removeDragSource() {
	if view.drag != nil {
		(nsObject{view.drag.object}).release()
		view.drag = nil
	}
}

// The state of a drag that may start: the view under the mouse down, and
// where the mouse went down.
var (
	dragView  *nativeView
	dragStart nsPoint
)

// draggingView returns the view of an NSView or of its nearest ancestor that
// has a drag source, or nil.
func draggingView(object id) *nativeView {
	for current := asView(object); !current.isNil(); current = current.superview() {
		if view := viewsByObject[current.id]; view != nil && view.drag != nil {
			return view
		}
	}
	return nil
}

// handleDragEvent starts a drag from a view with a drag source when the
// mouse moves with its button down. It reports whether it took the event,
// which the application then does not send.
func handleDragEvent(event nsEvent) bool {
	const (
		nsEventTypeLeftMouseDown    = 1
		nsEventTypeLeftMouseUp      = 2
		nsEventTypeLeftMouseDragged = 6
	)
	window := nsWindow{nsResponder{nsObject{id(sendO(event.id, selector("window")))}}}
	if window.isNil() {
		return false
	}
	switch sendO(event.id, selector("type")) {
	case nsEventTypeLeftMouseDown:
		content := window.contentView()
		point := content.convertPointFromView(event.locationInWindow(), nsView{})
		dragView = draggingView(id(sendOP(content.id, selector("hitTest:"), point)))
		dragStart = event.locationInWindow()
		return false
	case nsEventTypeLeftMouseUp:
		dragView = nil
		return false
	case nsEventTypeLeftMouseDragged:
	default:
		return false
	}
	view := dragView
	if view == nil || view.drag == nil || asView(view.object).window().id != window.id {
		return false
	}
	point := event.locationInWindow()
	if math.Hypot(point.x-dragStart.x, point.y-dragStart.y) < 4 {
		return true
	}
	dragView = nil
	defer autoreleasePool()()
	return beginDrag(view, event)
}

// beginDrag starts a dragging session with the content of the drag source of
// a view, and reports whether there is content to drag.
func beginDrag(view *nativeView, event nsEvent) bool {
	content := view.drag.content
	object := asView(view.object)
	item := newObject(classNamed("NSPasteboardItem"))
	(nsObject{item}).autorelease()
	hasItem := false
	setData := func(data nsData, pasteboardType nsString) {
		sendBOO(item, selector("setData:forType:"), uintptr(data.id), uintptr(pasteboardType.id))
		hasItem = true
	}
	if content.Text != "" {
		sendBOO(item, selector("setString:forType:"), uintptr(newString(content.Text).id),
			uintptr(nsPasteboardTypeString.id))
		hasItem = true
	}
	for mime, data := range content.Custom {
		setData(newData(data), pasteboardTypeForMIME(mime))
	}
	if content.Image != nil && !content.Image.Bounds().Empty() {
		pixels, width, height := component.RGBAPixels(content.Image)
		image := imageFromPixels(pixels, width, height)
		// Destinations ask for PNG or TIFF, so the item has both.
		tiff := sendO(image.id, selector("TIFFRepresentation"))
		const nsBitmapImageFileTypePNG = 4
		bitmap := id(sendOO(classNamed("NSBitmapImageRep"), selector("imageRepWithData:"), tiff))
		png := nsData{nsObject{id(sendOOO(bitmap, selector("representationUsingType:properties:"),
			nsBitmapImageFileTypePNG, uintptr(newDictionary(nil, nil).id)))}}
		if !png.isNil() {
			setData(png, nsPasteboardTypePNG)
		}
		setData(nsData{nsObject{id(tiff)}}, nsPasteboardTypeTIFF)
	}
	bounds := object.bounds()
	snapshot := sendOR(object.id, selector("bitmapImageRepForCachingDisplayInRect:"), bounds)
	sendVRO(object.id, selector("cacheDisplayInRect:toBitmapImageRep:"), bounds, snapshot)
	dragImage := nsImage{nsObject{id(sendOS(id(sendO(classNamed("NSImage"), selector("alloc"))),
		selector("initWithSize:"), bounds.size))}}
	dragImage.autorelease()
	dragImage.addRepresentation(nsBitmapImageRep{nsObject{id(snapshot)}})
	var items []id
	addItem := func(writer id) {
		dragging := id(sendOO(id(sendO(classNamed("NSDraggingItem"), selector("alloc"))),
			selector("initWithPasteboardWriter:"), uintptr(writer)))
		(nsObject{dragging}).autorelease()
		sendVRO(dragging, selector("setDraggingFrame:contents:"), bounds, uintptr(dragImage.id))
		items = append(items, dragging)
	}
	if hasItem {
		addItem(item)
	}
	for _, file := range content.Files {
		addItem(fileURLWithPath(file).id)
	}
	if len(items) == 0 {
		return false
	}
	sendOOOO(object.id, selector("beginDraggingSessionWithItems:event:source:"), uintptr(newArray(items...).id),
		uintptr(event.id), uintptr(view.drag.object))
	return true
}

// dropTarget is what a view accepts in a drop: the NSDragOperation mask, and
// the pasteboard types.
type dropTarget struct {
	operations uint
	types      []string
}

// dropOperation returns the operation of a drop on a view, or 0 when the view
// takes no drop of the operations of the source.
func dropOperation(self id, info uintptr) uint {
	view := viewsByObject[self]
	if view == nil || view.drop == nil {
		return 0
	}
	allowed := uint(sendO(id(info), selector("draggingSourceOperationMask"))) & view.drop.operations
	for _, operation := range []uint{nsDragOperationCopy, nsDragOperationMove, nsDragOperationLink} {
		if allowed&operation != 0 {
			return operation
		}
	}
	return 0
}

// performDrop reports the content of a drop on a view as a DropEvent.
func performDrop(self id, info uintptr) bool {
	operation := dropOperation(self, info)
	view := owningView(self)
	if operation == 0 || view == nil {
		return false
	}
	defer autoreleasePool()()
	object := asView(self)
	pasteboard := nsPasteboard{nsObject{id(sendO(id(info), selector("draggingPasteboard")))}}
	point := object.convertPointFromView(sendP(id(info), selector("draggingLocation")), nsView{})
	if !object.isFlipped() {
		point.y = object.bounds().size.height - point.y
	}
	event := ui.DropEvent{
		Operation: dragOperation(operation),
		Position:  ui.Point{X: int(point.x), Y: int(point.y)},
	}
	if text := pasteboard.stringForType(nsPasteboardTypeString); !text.isNil() {
		event.Text = text.goString()
	}
	options := newDictionary([]id{constantString("NSPasteboardURLReadingFileURLsOnlyKey").id},
		[]id{numberWithBool(true).id})
	for _, url := range pasteboard.readObjectsForClasses(newArray(classNamed("NSURL")), options).objects() {
		event.Files = append(event.Files, nsURL{nsObject{url}}.path())
	}
	images := pasteboard.readObjectsForClasses(newArray(classNamed("NSImage")), nsDictionary{})
	if images.count() > 0 && len(event.Files) == 0 {
		if pixels, width, height := (nsImage{nsObject{images.firstObject()}}).pixels(); pixels != nil {
			picture := stdimage.NewNRGBA(stdimage.Rect(0, 0, width, height))
			copy(picture.Pix, pixels)
			event.Image = picture
		}
	}
	for _, name := range viewsByObject[self].drop.types {
		pasteboardType := newString(name)
		if pasteboardType.isEqualToString(nsPasteboardTypeString) ||
			pasteboardType.isEqualToString(nsPasteboardTypeFileURL) {
			continue
		}
		data := nsData{nsObject{id(sendOO(pasteboard.id, selector("dataForType:"), uintptr(pasteboardType.id)))}}
		if data.isNil() {
			continue
		}
		mime := mimeForPasteboardType(pasteboardType)
		if mime == "" {
			mime = name
		}
		if event.Custom == nil {
			event.Custom = map[string][]byte{}
		}
		event.Custom[mime] = data.goBytes()
	}
	view.send(event)
	return true
}

// dropClasses are the classes that dropClass made, by their superclass.
var dropClasses = map[id]id{}

// dropClass returns a subclass of a class with the methods of a dragging
// destination. Drop targets change the class of their view to it, as
// Key-Value Observing does, because AppKit asks the view itself, and most
// views are standard controls.
func dropClass(base id) id {
	if class, ok := dropClasses[base]; ok {
		return class
	}
	name := nsString{nsObject{id(sendO(base, selector("description")))}}.goString()
	entered := func(self id, info uintptr) uintptr {
		return uintptr(dropOperation(self, info))
	}
	class := defineClass("GKDrop_"+name, name, nil,
		method{"draggingEntered:", "o:o", entered},
		method{"draggingUpdated:", "o:o", entered},
		method{"prepareForDragOperation:", "b:o", func(self id, info uintptr) bool {
			return dropOperation(self, info) != 0
		}},
		method{"performDragOperation:", "b:o", performDrop},
	)
	dropClasses[base] = class
	dropClasses[class] = class
	return class
}

// SetDropTarget lets the user drop data of the formats of target on the view.
// No operations stop the drops.
func (view *nativeView) SetDropTarget(target ui.DropTarget) {
	defer autoreleasePool()()
	object := asView(view.object)
	if target.Operations == 0 {
		sendV(object.id, selector("unregisterDraggedTypes"))
		view.drop = nil
		return
	}
	if class := classOf(object.id); dropClasses[class] != class {
		setClassOf(object.id, dropClass(class))
	}
	var types []string
	add := func(pasteboardType nsString) {
		name := pasteboardType.goString()
		for _, existing := range types {
			if existing == name {
				return
			}
		}
		types = append(types, name)
	}
	for _, mime := range target.Formats {
		add(pasteboardTypeForMIME(mime))
		// Many applications put images on the pasteboard only as TIFF.
		// The drop reads any image type and converts it.
		if strings.HasPrefix(mime, "image/") {
			add(nsPasteboardTypeTIFF)
		}
	}
	if len(types) == 0 {
		types = []string{nsPasteboardTypeString.goString(), nsPasteboardTypeFileURL.goString()}
	}
	view.drop = &dropTarget{operations: dragOperations(target.Operations), types: types}
	sendVO(object.id, selector("registerForDraggedTypes:"), uintptr(newStringArray(types).id))
}
