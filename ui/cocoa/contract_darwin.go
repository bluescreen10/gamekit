//go:build darwin && cgo

package cocoa

import (
	"fmt"
	stdimage "image"
	"math"
	"strings"
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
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
	if (nsObject{view}).respondsToSelector(selGkAccessibleElement) {
		if element := id(objc.SendO(view, selGkAccessibleElement)); element != 0 {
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
	defer objc.AutoreleasePool()()
	object := view.object
	element := accessibleElement(object)
	objc.SendVO(element, selSetAccessibilityIdentifier, optionalString(identifier))
	if element != object {
		objc.SendVO(object, selSetAccessibilityIdentifier, optionalString(identifier))
	}
	objc.SendVO(element, selSetAccessibilityLabel, optionalString(name))
	objc.SendVO(element, selSetAccessibilityHelp, optionalString(description))
	objc.SendVO(element, selSetAccessibilityValueDescription, optionalString(value))
	objc.SendVO(element, selSetAccessibilityRequired, boolArgument(isRequired))
	var title uintptr
	if len(labeledBy) > 0 {
		if label, ok := labeledBy[0].(*nativeView); ok && label != nil {
			title = uintptr(accessibleElement(label.object))
		}
	}
	objc.SendVO(element, selSetAccessibilityTitleUIElement, title)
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
	objc.SendVO(element, selSetAccessibilityLinkedUIElements, elements)
	switch {
	case isHidden:
		objc.SendVO(element, selSetAccessibilityElement, boolArgument(false))
	case (nsObject{element}).isKindOfClass(classNSControl) || element != object:
		objc.SendVO(element, selSetAccessibilityElement, boolArgument(true))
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
	case object.isKindOfClass(classNSString):
		return nsString{object}.goString()
	case object.isKindOfClass(classNSNumber):
		return nsString{nsObject{id(objc.SendO(value, selStringValue))}}.goString()
	case object.isKindOfClass(classNSAttributedString):
		return nsString{nsObject{id(objc.SendO(value, selString))}}.goString()
	}
	return ""
}

// accessibilityAttribute returns the text of an attribute of an element, or
// an empty text when the element has no such attribute.
func accessibilityAttribute(element id, name string) string {
	if !(nsObject{element}).respondsToSelector(objc.Selector(name)) {
		return ""
	}
	return accessibilityString(id(objc.SendO(element, objc.Selector(name))))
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
	if (nsObject{element}).respondsToSelector(selAccessibilityValue) {
		value = accessibilityString(id(objc.SendOCatching(element, selAccessibilityValue)))
	}
	var frame nsRect
	if (nsObject{element}).respondsToSelector(selAccessibilityFrame) {
		frame = objc.SendR(element, selAccessibilityFrame)
	}
	x := frame.Origin.X - content.Origin.X
	y := content.Origin.Y + content.Size.Height - (frame.Origin.Y + frame.Size.Height)
	fmt.Fprintf(out, "%d\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%.0f\x1f%.0f\x1f%.0f\x1f%.0f\x1e", depth,
		clean.Replace(accessibilityAttribute(element, "accessibilityRole")),
		clean.Replace(accessibilityAttribute(element, "accessibilitySubrole")),
		clean.Replace(accessibilityAttribute(element, "accessibilityIdentifier")),
		clean.Replace(label), clean.Replace(value), x, y, frame.Size.Width, frame.Size.Height)
	if !(nsObject{element}).respondsToSelector(selAccessibilityChildren) {
		return
	}
	children := nsArray{nsObject{id(objc.SendO(element, selAccessibilityChildren))}}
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
	defer objc.AutoreleasePool()()
	content := objc.SendRR(window, selContentRectForFrameRect, objc.SendR(window, selFrame))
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
	if object.isKindOfClass(classNSTextView) && objc.SendB(responder, selIsFieldEditor) {
		if delegate := id(objc.SendO(responder, selDelegate)); (nsObject{delegate}).isKindOfClass(classNSView) {
			return delegate
		}
	}
	if object.isKindOfClass(classNSView) {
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
	if element := accessibleElement(object.id); (nsObject{element}).isKindOfClass(classNSView) {
		target = asView(element)
	}
	field := nsTextField{nsControl{target}}
	if !objc.SendB(target.id, selAcceptsFirstResponder) &&
		!(target.isKindOfClass(classNSTextField) &&
			(field.isEditable() || objc.SendB(target.id, selIsSelectable))) {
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
	return focused != 0 && (focused == object.id || objc.SendBO(focused, selIsDescendantOf, uintptr(object.id)))
}

// focusedViews holds the view that had the keyboard focus in each window, by
// NSWindow, when the window tracked the focus last.
var focusedViews = map[id]*nativeView{}

// trackFocus reports the change of the focused view of a window since the last
// call. It sends a BlurEvent to the view that lost the focus, and a FocusEvent
// to the view that has it. The content view of the window is no view of the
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
	windows := nsArray{nsObject{id(objc.SendO(sharedApplication().id, selWindows))}}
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
	defer objc.AutoreleasePool()()
	asView(view.object).setToolTip(text)
}

// cursorTrackerClass is GKCursorTracker, the owner of a tracking area that
// sets a cursor while the pointer is over a view.
var cursorTrackerClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKCursorTracker", "NSObject", nil,
		objc.Method{Selector: "cursorUpdate:", Shape: "v:o", Function: func(self id, _ uintptr) {
			objc.SendV(objc.Bound(self).(id), selSet)
		}},
	)
})

// hourglass returns the hourglass symbol in a color.
func hourglass(color nsColor) nsImage {
	symbol := systemSymbol("hourglass", "Wait")
	if symbol.isNil() {
		return symbol
	}
	class := classNSImageSymbolConfiguration
	size := objc.SendODD(class, selConfigurationWithPointSizeWeight, 14, objc.SymbolFloat("NSFontWeightBold"))
	palette := objc.SendOO(class, selConfigurationWithPaletteColors, uintptr(newArray(color.id).id))
	configuration := objc.SendOO(id(size), selConfigurationByApplyingConfiguration, palette)
	return nsImage{nsObject{id(objc.SendOO(symbol.id, selImageWithSymbolConfiguration, configuration))}}
}

// waitCursor is an hourglass cursor. AppKit has no public wait cursor,
// because the system shows its own when an application stops responding.
// The black symbol has a white outline, so that it shows on dark and light
// content.
var waitCursor = sync.OnceValue(func() id {
	defer objc.AutoreleasePool()()
	white, black := hourglass(namedColor("whiteColor")), hourglass(namedColor("blackColor"))
	if black.isNil() {
		return id(objc.SendO(classNSCursor, selArrowCursor))
	}
	symbol := black.size()
	size := nsSize{Width: math.Ceil(symbol.Width) + 4, Height: math.Ceil(symbol.Height) + 4}
	image := drawImage(size, func() {
		for dx := -1.0; dx <= 1; dx++ {
			for dy := -1.0; dy <= 1; dy++ {
				white.drawInRect(nsRect{Origin: nsPoint{X: 2 + dx*1.5, Y: 2 + dy*1.5}, Size: symbol})
			}
		}
		black.drawInRect(nsRect{Origin: nsPoint{X: 2, Y: 2}, Size: symbol})
	})
	cursor := id(objc.SendO(classNSCursor, selAlloc))
	return id(objc.SendOOP(cursor, selInitWithImageHotSpot, uintptr(image.id),
		nsPoint{X: size.Width / 2, Y: size.Height / 2}))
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
	return id(objc.SendO(classNSCursor, objc.Selector(name)))
}

// SetCursor shows a cursor while the pointer is over the view. Cursor 0
// gives the view the cursor of its parent.
func (view *nativeView) SetCursor(cursor int) {
	defer objc.AutoreleasePool()()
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
	objc.Bind(tracker, cursorFor(cursor))
	area := id(objc.SendO(classNSTrackingArea, selAlloc))
	area = id(objc.SendOROOO(area, selInitWithRectOptionsOwnerUserInfo, nsRect{},
		nsTrackingCursorUpdate|nsTrackingActiveInKeyWindow|nsTrackingInVisibleRect, uintptr(tracker), 0))
	objc.SendVO(object, selAddTrackingArea, uintptr(area))
	view.cursorTracker, view.cursorArea = tracker, area
}

// removeCursor removes the cursor of the view. The tracking area does not
// retain its owner, so the view keeps the tracker.
func (view *nativeView) removeCursor() {
	if view.cursorArea == 0 {
		return
	}
	objc.SendVO(view.object, selRemoveTrackingArea, uintptr(view.cursorArea))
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
	objc.SendVO(view.object, selSetMenu, object)
}

// ---- Styles ----

// pressFilled sends a mouse down to a button whose layer is filled with a
// color. AppKit draws no pressed state for such a button, so the fill lightens
// while the mouse is down. NSButton tracks the mouse until it goes up.
func pressFilled(button nsButton, super id, event uintptr) {
	var fill uintptr
	if layer := button.layer(); !layer.isNil() {
		fill = objc.SendO(layer.id, selBackgroundColor)
	}
	if fill == 0 {
		objc.SuperSendVO(button.id, super, selMouseDown, event)
		return
	}
	color := nsColor{nsObject{id(objc.SendOO(classNSColor, selColorWithCGColor, fill))}}
	color.retain()
	defer color.release()
	button.layer().setBackgroundColor(nsColor{nsObject{id(objc.SendOD(color.id, selHighlightWithLevel, 0.3))}})
	objc.SuperSendVO(button.id, super, selMouseDown, event)
	button.layer().setBackgroundColor(color)
}

// filledButtonClass is GKFilledButton, the class of an NSButton that a style
// fills with a background color.
var filledButtonClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKFilledButton", "NSButton", nil,
		objc.Method{Selector: "mouseDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			pressFilled(nsButton{nsControl{asView(self)}}, classNSButton, event)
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
	if objc.ClassOf(button.id) == classNSButton {
		// The subclass adds no instance variables, so the change is safe.
		objc.SetClassOf(button.id, filledButtonClass())
	}
	button.setBordered(false)
	button.setWantsLayer(true)
	// The layer rounds its background without a mask, so that a badge can
	// extend past the corner.
	button.layer().setCornerRadius(cornerRadius)
	button.layer().setMasksToBounds(false)
	paragraph := newObject(classNSMutableParagraphStyle)
	(nsObject{paragraph}).autorelease()
	objc.SendVO(paragraph, selSetAlignment, uintptr(nsTextAlignmentCenter))
	if foreground.isNil() {
		foreground = namedColor("labelColor")
	}
	attributes := newDictionary(
		[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSFontAttributeName").id,
			constantString("NSParagraphStyleAttributeName").id},
		[]id{foreground.id, font.id, paragraph})
	objc.SendVO(button.id, selSetAttributedTitle, uintptr(newAttributedString(button.title(), attributes).id))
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
	defer objc.AutoreleasePool()()
	font := fontFor(family, size, weight, isItalic)
	if font.isNil() {
		return false
	}
	object := asView(view.object)
	element := asView(accessibleElement(object.id))
	if element.respondsToSelector(selSetFont) {
		objc.SendVO(element.id, selSetFont, uintptr(font.id))
	}
	foregroundColor := styleColor(foregroundRGBA, foreground)
	isButton := element.isKindOfClass(classNSButton)
	isTextField := element.isKindOfClass(classNSTextField)
	switch {
	case isTextField:
		color := foregroundColor
		if color.isNil() {
			color = namedColor("labelColor")
		}
		objc.SendVO(element.id, selSetTextColor, uintptr(color.id))
	case element.isKindOfClass(classNSTextView):
		color := foregroundColor
		if color.isNil() {
			color = namedColor("textColor")
		}
		objc.SendVO(element.id, selSetTextColor, uintptr(color.id))
	case isButton:
		objc.SendVO(element.id, selSetContentTintColor, uintptr(foregroundColor.id))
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
			objc.SendVO(element.id, selSetBackgroundColor, uintptr(backgroundColor.id))
			objc.SendVO(element.id, selSetDrawsBackground, boolArgument(true))
		} else if !(nsTextField{nsControl{element}}).isEditable() {
			objc.SendVO(element.id, selSetDrawsBackground, boolArgument(false))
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
	return objc.DefineClass("GKDragSource", "NSObject", []string{"NSDraggingSource"},
		objc.Method{Selector: "draggingSession:sourceOperationMaskForDraggingContext:", Shape: "o:oo", Function: func(self id, _, _ uintptr) uintptr {
			return uintptr(objc.Bound(self).(uint))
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
	objc.Bind(object, dragOperations(source.Operations))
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
	window := nsWindow{nsResponder{nsObject{id(objc.SendO(event.id, selWindow))}}}
	if window.isNil() {
		return false
	}
	switch objc.SendO(event.id, selType) {
	case nsEventTypeLeftMouseDown:
		content := window.contentView()
		point := content.convertPointFromView(event.locationInWindow(), nsView{})
		dragView = draggingView(id(objc.SendOP(content.id, selHitTest, point)))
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
	if math.Hypot(point.X-dragStart.X, point.Y-dragStart.Y) < 4 {
		return true
	}
	dragView = nil
	defer objc.AutoreleasePool()()
	return beginDrag(view, event)
}

// beginDrag starts a dragging session with the content of the drag source of
// a view, and reports whether there is content to drag.
func beginDrag(view *nativeView, event nsEvent) bool {
	content := view.drag.content
	object := asView(view.object)
	item := newObject(classNSPasteboardItem)
	(nsObject{item}).autorelease()
	hasItem := false
	setData := func(data nsData, pasteboardType nsString) {
		objc.SendBOO(item, selSetDataForType, uintptr(data.id), uintptr(pasteboardType.id))
		hasItem = true
	}
	if content.Text != "" {
		objc.SendBOO(item, selSetStringForType, uintptr(newString(content.Text).id),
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
		tiff := objc.SendO(image.id, selTIFFRepresentation)
		const nsBitmapImageFileTypePNG = 4
		bitmap := id(objc.SendOO(classNSBitmapImageRep, selImageRepWithData, tiff))
		png := nsData{nsObject{id(objc.SendOOO(bitmap, selRepresentationUsingTypeProperties,
			nsBitmapImageFileTypePNG, uintptr(newDictionary(nil, nil).id)))}}
		if !png.isNil() {
			setData(png, nsPasteboardTypePNG)
		}
		setData(nsData{nsObject{id(tiff)}}, nsPasteboardTypeTIFF)
	}
	bounds := object.bounds()
	snapshot := objc.SendOR(object.id, selBitmapImageRepForCachingDisplayInRect, bounds)
	objc.SendVRO(object.id, selCacheDisplayInRectToBitmapImageRep, bounds, snapshot)
	dragImage := nsImage{nsObject{id(objc.SendOS(id(objc.SendO(classNSImage, selAlloc)),
		selInitWithSize, bounds.Size))}}
	dragImage.autorelease()
	dragImage.addRepresentation(nsBitmapImageRep{nsObject{id(snapshot)}})
	var items []id
	addItem := func(writer id) {
		dragging := id(objc.SendOO(id(objc.SendO(classNSDraggingItem, selAlloc)),
			selInitWithPasteboardWriter, uintptr(writer)))
		(nsObject{dragging}).autorelease()
		objc.SendVRO(dragging, selSetDraggingFrameContents, bounds, uintptr(dragImage.id))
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
	objc.SendOOOO(object.id, selBeginDraggingSessionWithItemsEventSource, uintptr(newArray(items...).id),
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
	allowed := uint(objc.SendO(id(info), selDraggingSourceOperationMask)) & view.drop.operations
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
	defer objc.AutoreleasePool()()
	object := asView(self)
	pasteboard := nsPasteboard{nsObject{id(objc.SendO(id(info), selDraggingPasteboard))}}
	point := object.convertPointFromView(objc.SendP(id(info), selDraggingLocation), nsView{})
	if !object.isFlipped() {
		point.Y = object.bounds().Size.Height - point.Y
	}
	event := ui.DropEvent{
		Operation: dragOperation(operation),
		Position:  ui.Point{X: int(point.X), Y: int(point.Y)},
	}
	if text := pasteboard.stringForType(nsPasteboardTypeString); !text.isNil() {
		event.Text = text.goString()
	}
	options := newDictionary([]id{constantString("NSPasteboardURLReadingFileURLsOnlyKey").id},
		[]id{numberWithBool(true).id})
	for _, url := range pasteboard.readObjectsForClasses(newArray(classNSURL), options).objects() {
		event.Files = append(event.Files, nsURL{nsObject{url}}.path())
	}
	images := pasteboard.readObjectsForClasses(newArray(classNSImage), nsDictionary{})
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
		data := nsData{nsObject{id(objc.SendOO(pasteboard.id, selDataForType, uintptr(pasteboardType.id)))}}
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
// destination. A drop target changes the class of its view to this subclass, as
// Key-Value Observing does. AppKit asks the view itself, and most views are
// standard controls.
func dropClass(base id) id {
	if class, ok := dropClasses[base]; ok {
		return class
	}
	name := nsString{nsObject{id(objc.SendO(base, selDescription))}}.goString()
	entered := func(self id, info uintptr) uintptr {
		return uintptr(dropOperation(self, info))
	}
	class := objc.DefineClass("GKDrop_"+name, name, nil,
		objc.Method{Selector: "draggingEntered:", Shape: "o:o", Function: entered},
		objc.Method{Selector: "draggingUpdated:", Shape: "o:o", Function: entered},
		objc.Method{Selector: "prepareForDragOperation:", Shape: "b:o", Function: func(self id, info uintptr) bool {
			return dropOperation(self, info) != 0
		}},
		objc.Method{Selector: "performDragOperation:", Shape: "b:o", Function: performDrop},
	)
	dropClasses[base] = class
	dropClasses[class] = class
	return class
}

// SetDropTarget lets the user drop data of the formats of target on the view.
// No operations stop the drops.
func (view *nativeView) SetDropTarget(target ui.DropTarget) {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	if target.Operations == 0 {
		objc.SendV(object.id, selUnregisterDraggedTypes)
		view.drop = nil
		return
	}
	if class := objc.ClassOf(object.id); dropClasses[class] != class {
		objc.SetClassOf(object.id, dropClass(class))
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
	objc.SendVO(object.id, selRegisterForDraggedTypes, uintptr(newStringArray(types).id))
}
