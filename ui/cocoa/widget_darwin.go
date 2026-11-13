//go:build darwin && cgo

package cocoa

import (
	"math"
	"sync"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"github.com/bluescreen10/gamekit/ui/internal/unsupported"
)

// ---- Lifetime and placement ----

// Destroy removes the view from its parent and releases it.
func (view *nativeView) Destroy() {
	if view == nil {
		return
	}
	forgetFocusedView(view)
	if dragView == view {
		dragView = nil
	}
	object := asView(view.object)
	delete(viewsByObject, object.id)
	detachCanvas(view)
	view.removeCursor()
	view.removeDragSource()
	// A control can outlive the view in an autorelease pool, and does not
	// retain its target and its delegate.
	if object.isKindOfClass(classNamed("NSControl")) {
		nsControl{object}.setTarget(0)
	}
	if object.isKindOfClass(classNamed("NSTextField")) {
		nsTextField{nsControl{object}}.setDelegate(0)
	}
	object.removeFromSuperview()
	object.release()
	for _, owned := range view.owned {
		(nsObject{owned}).release()
	}
	view.owned = nil
}

// ClearAction stops the events of the canvas of the view.
func (view *nativeView) ClearAction() {
	if view != nil {
		view.canvas = nil
	}
}

// AttachToWindow puts a view that has no parent into the content of the
// window.
func (win *nativeWindow) AttachToWindow(viewValue component.NativeView) {
	view, _ := viewValue.(*nativeView)
	if win != nil && view != nil {
		win.addToWindow(asView(view.object))
	}
}

// SetParent moves the view into a container. A container whose content is a
// subview answers gkContentView with it.
func (view *nativeView) SetParent(parentValue component.NativeView) {
	parent, _ := parentValue.(*nativeView)
	if view == nil || parent == nil {
		return
	}
	content := asView(parent.object)
	if content.respondsToSelector(selector("gkContentView")) {
		content = asView(id(sendO(content.id, selector("gkContentView"))))
	}
	content.addSubview(asView(view.object))
}

// BringToFront draws the view above the other views of its parent.
func (view *nativeView) BringToFront() {
	if view == nil {
		return
	}
	object := asView(view.object)
	if parent := object.superview(); !parent.isNil() {
		const nsWindowAbove = 1
		parent.addSubviewRelative(object, nsWindowAbove, nsView{})
	}
}

// SetFrame sets the position and the size of the view in its parent, from
// the top left corner of the parent.
func (view *nativeView) SetFrame(x, y, width, height int) {
	if view == nil {
		return
	}
	object := asView(view.object)
	width, height = max(0, width), max(0, height)
	top := float64(y)
	if parent := object.superview(); !parent.isNil() && !parent.isFlipped() {
		top = parent.bounds().size.height - float64(y) - float64(height)
	}
	object.setFrame(makeRect(float64(x), top, float64(width), float64(height)))
}

func (view *nativeView) SetVisible(visible bool) {
	if view != nil {
		asView(view.object).setHidden(!visible)
	}
}

// SetEnabled enables or disables the controls of the view and of its
// subviews.
func (view *nativeView) SetEnabled(enabled bool) {
	if view != nil {
		setViewEnabled(asView(view.object), enabled)
	}
}

func setViewEnabled(view nsView, enabled bool) {
	if view.isKindOfClass(classNamed("NSControl")) {
		nsControl{view}.setEnabled(enabled)
	}
	for _, child := range view.subviews().objects() {
		setViewEnabled(asView(child), enabled)
	}
}

// PreferredSize returns the size that the view needs for its content.
func (view *nativeView) PreferredSize() (width, height int) {
	object := asView(view.object)
	var size nsSize
	switch boundObject(object.id).(type) {
	case *textArea:
		size = nsSize{width: 200, height: 96}
	case *radioGroup:
		return view.radioGroupPreferredSize()
	case *tabs, *scrollView:
		size = nsSize{width: 320, height: 240}
	default:
		size = object.fittingSize()
	}
	return int(math.Ceil(size.width)), int(math.Ceil(size.height))
}

// FramebufferSize returns the size of the view in device pixels.
func (view *nativeView) FramebufferSize() (width, height int) {
	object := asView(view.object)
	scale := 1.0
	if window := object.window(); !window.isNil() {
		scale = sendD(window.id, selector("backingScaleFactor"))
	}
	size := object.bounds().size
	return int(math.Ceil(size.width * scale)), int(math.Ceil(size.height * scale))
}

// viewSize returns the size of the view in points.
func (view *nativeView) viewSize() (width, height int) {
	size := asView(view.object).bounds().size
	return int(math.Floor(size.width)), int(math.Floor(size.height))
}

// ---- Layout view ----

// layoutViewClass is GKLayoutView, a view with flipped coordinates that the
// component layer places its views in.
var layoutViewClass = sync.OnceValue(func() id {
	return defineClass("GKLayoutView", "NSView", nil,
		method{"isFlipped", "b:", func(id) bool { return true }},
	)
})

// newLayoutView returns a layout view. The caller owns it.
func newLayoutView(frame nsRect) nsView {
	return newView(layoutViewClass(), frame)
}

func (win *nativeWindow) NewLayoutView() component.NativeView {
	return componentView(win.adoptNewView(newLayoutView(nsRect{})))
}

// ---- Labels and text ----

func (win *nativeWindow) NewLabel(text string) component.NativeView {
	defer autoreleasePool()()
	label := labelWithString(text)
	label.retain()
	return componentView(win.adoptNewView(label.nsView))
}

// CurrentText returns the text that the view shows.
func (view *nativeView) CurrentText() string {
	defer autoreleasePool()()
	object := asView(view.object)
	switch state := boundObject(object.id).(type) {
	case *textArea:
		return state.editor.string()
	case *section:
		return state.title
	}
	if object.isKindOfClass(classNamed("NSButton")) {
		return nsButton{nsControl{object}}.title()
	}
	if object.respondsToSelector(selector("stringValue")) {
		return nsControl{object}.stringValue()
	}
	return ""
}

func (view *nativeView) SetText(text string) {
	defer autoreleasePool()()
	object := asView(view.object)
	switch state := boundObject(object.id).(type) {
	case *textArea:
		state.editor.setString(text)
		return
	case *section:
		state.title = text
		state.updateHeader()
		return
	case *link:
		button := nsButton{nsControl{object}}
		button.setTitle(text)
		state.style(button)
		return
	}
	switch {
	case object.isKindOfClass(classNamed("NSButton")):
		nsButton{nsControl{object}}.setTitle(text)
	case object.respondsToSelector(selector("setStringValue:")):
		nsControl{object}.setStringValue(text)
	}
}

// ---- Buttons ----

// The image positions of a button.
const (
	nsNoImage       = 0
	nsImageOnly     = 1
	nsImageBelow    = 4
	nsImageAbove    = 5
	nsImageLeading  = 7
	nsImageTrailing = 8
)

// The bezel styles of a button.
const (
	nsBezelStyleRounded       = 1
	nsBezelStyleRegularSquare = 2
)

// badgeHeight is the height of the badge of a button.
const badgeHeight = 16

// pushButton is the state of GKPushButton, a push button that draws a spinner
// in place of its content while it is busy, keeps a badge on its top trailing
// corner, and uses a bezel that can grow when its frame is taller than one
// line.
type pushButton struct {
	isBusy, isStacked bool
	spinner           nsProgressIndicator
	badge             nsTextField
}

// pushButtonOf returns the state of a push button, or nil while AppKit
// makes the button.
func pushButtonOf(button id) *pushButton {
	state, _ := boundObject(button).(*pushButton)
	return state
}

// managesBezel reports whether the button uses one of the two bezels that it
// changes between: the rounded bezel of one line, and the bezel that can
// grow.
func managesBezel(button nsButton) bool {
	style := button.bezelStyle()
	return button.isBordered() && (style == nsBezelStyleRounded || style == nsBezelStyleRegularSquare)
}

// roundedSize returns the fitting size of a button with the rounded bezel.
func roundedSize(button nsButton) nsSize {
	style := button.bezelStyle()
	if style == nsBezelStyleRounded {
		return superSendS(button.id, classNamed("NSButton"), selector("fittingSize"))
	}
	button.setBezelStyle(nsBezelStyleRounded)
	size := superSendS(button.id, classNamed("NSButton"), selector("fittingSize"))
	button.setBezelStyle(style)
	return size
}

// updateBezel gives the button the bezel that can grow when it shows stacked
// content or is taller than one line.
func (p *pushButton) updateBezel(button nsButton) {
	if !managesBezel(button) {
		return
	}
	style := nsBezelStyleRounded
	if p.isStacked || button.frame().size.height > roundedSize(button).height+1 {
		style = nsBezelStyleRegularSquare
	}
	if button.bezelStyle() != style {
		button.setBezelStyle(style)
	}
}

// placeAccessories centers the spinner, and centers the badge near the top
// trailing corner, so that the badge extends past the edges of the button.
func (p *pushButton) placeAccessories(button nsButton) {
	bounds := button.bounds()
	if !p.spinner.isNil() {
		p.spinner.setFrame(makeRect(math.Round(bounds.size.width/2-8), math.Round(bounds.size.height/2-8), 16, 16))
	}
	if p.badge.isNil() {
		return
	}
	text := sendS(id(sendO(p.badge.id, selector("attributedStringValue"))), selector("size"))
	width := max(badgeHeight, math.Ceil(text.width)+10)
	x := bounds.size.width - width/2 - 4
	if sendO(button.id, selector("userInterfaceLayoutDirection")) == nsUserInterfaceLayoutDirectionRightToLeft {
		x = -width/2 + 4
	}
	top := -badgeHeight/2 + 2.0
	y := top
	if !button.isFlipped() {
		y = bounds.size.height - top - badgeHeight
	}
	p.badge.setFrame(makeRect(math.Round(x), math.Round(y), width, badgeHeight))
}

// setBusy shows the spinner in place of the content of the button, or hides
// it.
func (p *pushButton) setBusy(button nsButton, busy bool) {
	p.isBusy = busy
	switch {
	case busy && p.spinner.isNil():
		const (
			nsProgressIndicatorStyleSpinning = 1
			nsControlSizeSmall               = 1
			nsWindowBelow                    = -1
		)
		spinner := nsProgressIndicator{newView(classNamed("NSProgressIndicator"), makeRect(0, 0, 16, 16))}
		sendVO(spinner.id, selector("setStyle:"), nsProgressIndicatorStyleSpinning)
		sendVO(spinner.id, selector("setControlSize:"), nsControlSizeSmall)
		spinner.setIndeterminate(true)
		button.addSubviewRelative(spinner.nsView, nsWindowBelow, p.badge.nsView)
		spinner.startAnimation()
		p.spinner = spinner
	case !busy && !p.spinner.isNil():
		p.spinner.stopAnimation()
		p.spinner.removeFromSuperview()
		p.spinner.release()
		p.spinner = nsProgressIndicator{}
	}
	p.placeAccessories(button)
	button.setNeedsDisplay()
}

// setBadge shows a badge with a text on the button, or removes it for an
// empty text.
func (p *pushButton) setBadge(button nsButton, text string) {
	if text == "" {
		if !p.badge.isNil() {
			p.badge.removeFromSuperview()
			p.badge = nsTextField{}
		}
		return
	}
	if p.badge.isNil() {
		p.badge = badgeLabel(text, nsColor{})
		button.addSubview(p.badge.nsView)
	}
	p.badge.setStringValue(text)
	p.placeAccessories(button)
}

// pushButtonCellClass is GKPushButtonCell, which leaves out the title and the
// image while its button is busy, so that the spinner does not draw over
// them. The button keeps its size.
var pushButtonCellClass = sync.OnceValue(func() id {
	isBusy := func(view uintptr) bool {
		state := pushButtonOf(id(view))
		return state != nil && state.isBusy
	}
	return defineClass("GKPushButtonCell", "NSButtonCell", nil,
		method{"drawTitle:withFrame:inView:", "r:oro", func(self id, title uintptr, frame nsRect, view uintptr) nsRect {
			if isBusy(view) {
				return frame
			}
			return superSendRORO(self, classNamed("NSButtonCell"), selector("drawTitle:withFrame:inView:"), title,
				frame, view)
		}},
		method{"drawImage:withFrame:inView:", "v:oro", func(self id, image uintptr, frame nsRect, view uintptr) {
			if !isBusy(view) {
				superSendVORO(self, classNamed("NSButtonCell"), selector("drawImage:withFrame:inView:"), image, frame,
					view)
			}
		}},
	)
})

var pushButtonClass = sync.OnceValue(func() id {
	pushButtonCellClass()
	super := classNamed("NSButton")
	return defineClass("GKPushButton", "NSButton", nil,
		method{"+cellClass", "o:", func(id) uintptr {
			return uintptr(pushButtonCellClass())
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			button := nsButton{nsControl{asView(self)}}
			state := pushButtonOf(self)
			if !button.isBordered() {
				size := superSendS(self, super, selector("fittingSize"))
				return nsSize{width: math.Ceil(size.width + 24), height: max(math.Ceil(size.height+10), 28)}
			}
			isStacked := state != nil && state.isStacked
			if managesBezel(button) && !isStacked {
				return roundedSize(button)
			}
			size := superSendS(self, super, selector("fittingSize"))
			if isStacked {
				size.width += 16
				size.height += 12
			}
			return size
		}},
		method{"setFrameSize:", "v:s", func(self id, size nsSize) {
			superSendVS(self, super, selector("setFrameSize:"), size)
			if state := pushButtonOf(self); state != nil {
				button := nsButton{nsControl{asView(self)}}
				state.updateBezel(button)
				state.placeAccessories(button)
			}
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, super, selector("layout"))
			if state := pushButtonOf(self); state != nil {
				state.placeAccessories(nsButton{nsControl{asView(self)}})
			}
		}},
		// A style can remove the bezel and fill the button with a color.
		// AppKit draws no pressed state for it, so the button lightens the
		// fill while the mouse is down.
		method{"mouseDown:", "v:o", func(self id, event uintptr) {
			button := nsButton{nsControl{asView(self)}}
			var fill uintptr
			if !button.isBordered() {
				fill = sendO(button.layer().id, selector("backgroundColor"))
			}
			if fill == 0 {
				superSendVO(self, super, selector("mouseDown:"), event)
				return
			}
			color := nsColor{nsObject{id(sendOO(classNamed("NSColor"), selector("colorWithCGColor:"), fill))}}
			color.retain()
			defer color.release()
			pressed := nsColor{nsObject{id(sendOD(color.id, selector("highlightWithLevel:"), 0.3))}}
			button.layer().setBackgroundColor(pressed)
			// NSButton tracks the mouse until it goes up.
			superSendVO(self, super, selector("mouseDown:"), event)
			button.layer().setBackgroundColor(color)
		}},
	)
})

func (win *nativeWindow) NewButton(text string) component.NativeView {
	defer autoreleasePool()()
	button := nsButton{nsControl{nsView{nsResponder{nsObject{id(sendOOOO(pushButtonClass(),
		selector("buttonWithTitle:target:action:"), uintptr(newString(text).id), 0, 0))}}}}}
	button.retain()
	bindObject(button.id, &pushButton{})
	if button.respondsToSelector(selector("setClipsToBounds:")) {
		sendVO(button.id, selector("setClipsToBounds:"), boolArgument(false))
	}
	target := newControlTarget(button.id, button.nsControl, constantEvent(component.ClickEvent{}))
	return componentView(win.adoptControl(button.nsView, target))
}

func (view *nativeView) ConfigureButton(source ui.IconSource, placement, role int, shortcut ui.Shortcut) {
	defer autoreleasePool()()
	button := nsButton{nsControl{asView(view.object)}}
	icon := iconImage(source, 0)
	defer icon.release()
	button.setImage(icon)
	positions := [...]int{nsImageLeading, nsImageTrailing, nsImageAbove, nsImageBelow, nsImageOnly}
	position := nsNoImage
	if placement > 0 && placement < len(positions) {
		position = positions[placement]
	} else if !icon.isNil() {
		position = nsImageLeading
	}
	sendVO(button.id, selector("setImagePosition:"), uintptr(position))
	key, modifiers := keyEquivalent(shortcut)
	if key == "" {
		modifiers = 0
		switch role {
		case 1:
			key = "\r"
		case 2:
			key = "\x1b"
		}
	}
	button.setKeyEquivalent(key)
	sendVO(button.id, selector("setKeyEquivalentModifierMask:"), uintptr(modifiers))
	button.setHasDestructiveAction(role == 3)
	var tint, bezel nsColor
	if role == 3 {
		tint = namedColor("systemRedColor")
	}
	if role == 1 {
		bezel = namedColor("controlAccentColor")
	}
	sendVO(button.id, selector("setContentTintColor:"), uintptr(tint.id))
	sendVO(button.id, selector("setBezelColor:"), uintptr(bezel.id))
	if state := pushButtonOf(button.id); state != nil {
		state.isStacked = !icon.isNil() && (placement == 2 || placement == 3)
		state.updateBezel(button)
	}
}

func (view *nativeView) SetButtonBusy(isBusy bool) {
	defer autoreleasePool()()
	button := nsButton{nsControl{asView(view.object)}}
	if state := pushButtonOf(button.id); state != nil {
		state.setBusy(button, isBusy)
	}
	description := ""
	if isBusy {
		description = "Busy"
	}
	setAccessibilityValueDescription(button.id, description)
}

func (view *nativeView) SetButtonBadge(text string) {
	defer autoreleasePool()()
	button := nsButton{nsControl{asView(view.object)}}
	if state := pushButtonOf(button.id); state != nil {
		state.setBadge(button, text)
	}
	setAccessibilityValueDescription(button.id, text)
}

// setAccessibilityValueDescription describes the value of an element, or
// removes the description for an empty text.
func setAccessibilityValueDescription(element id, text string) {
	var value uintptr
	if text != "" {
		value = uintptr(newString(text).id)
	}
	sendVO(element, selector("setAccessibilityValueDescription:"), value)
}

// ---- Links ----

// link is the state of GKLinkButton, a borderless button that looks like a
// link.
type link struct {
	url       string
	isVisited bool
}

// style underlines the title of the link in the color of a link that the user
// visited or not.
func (l *link) style(button nsButton) {
	color := namedColor("linkColor")
	if l.isVisited {
		color = namedColor("systemPurpleColor")
	}
	const nsUnderlineStyleSingle = 1
	attributes := newDictionary(
		[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSUnderlineStyleAttributeName").id},
		[]id{color.id, numberWithInteger(nsUnderlineStyleSingle).id})
	sendVO(button.id, selector("setAttributedTitle:"), uintptr(newAttributedString(button.title(), attributes).id))
	button.setBordered(false)
	button.setAlignment(nsTextAlignmentLeft)
}

var linkButtonClass = sync.OnceValue(func() id {
	return defineClass("GKLinkButton", "NSButton", nil)
})

func (win *nativeWindow) NewLink(text, url string) component.NativeView {
	defer autoreleasePool()()
	button := nsButton{nsControl{newView(linkButtonClass(), nsRect{})}}
	state := &link{url: url}
	bindObject(button.id, state)
	button.setTitle(text)
	state.style(button)
	target := newControlTarget(button.id, button.nsControl, constantEvent(component.ClickEvent{}))
	return componentView(win.adoptControl(button.nsView, target))
}

func (view *nativeView) LinkURL() string {
	if state, ok := boundObject(view.object).(*link); ok {
		return state.url
	}
	return ""
}

func (view *nativeView) SetLinkURL(url string) {
	if state, ok := boundObject(view.object).(*link); ok {
		state.url = url
	}
}

func (view *nativeView) ConfigureLink(isVisited bool, source ui.IconSource) {
	state, ok := boundObject(view.object).(*link)
	if !ok {
		return
	}
	defer autoreleasePool()()
	button := nsButton{nsControl{asView(view.object)}}
	state.isVisited = isVisited
	icon := iconImage(source, 13)
	defer icon.release()
	button.setImage(icon)
	position := nsNoImage
	if !icon.isNil() {
		position = nsImageLeading
	}
	sendVO(button.id, selector("setImagePosition:"), uintptr(position))
	state.style(button)
	button.setAccessibilityRole("NSAccessibilityLinkRole")
}

// ---- Text fields ----

// textField is the state of GKTextField, a text field that draws a prefix and
// a suffix outside its editable area, and keeps the selection that the
// program sets while the field does not edit.
type textField struct {
	prefix, suffix   string
	hasSpellCheck    bool
	pendingSelection nsRange
}

// affixCellClass is GKAffixCell, the cell of GKTextField, which draws the
// prefix and the suffix of its field.
var affixCellClass = sync.OnceValue(func() id {
	super := classNamed("NSTextFieldCell")
	// affixes returns the prefix and the suffix of the field of a cell.
	affixes := func(cell id) (prefix, suffix string) {
		if state, ok := boundObject(id(sendO(cell, selector("controlView")))).(*textField); ok {
			return state.prefix, state.suffix
		}
		return "", ""
	}
	attributes := func(cell id) nsDictionary {
		font := nsFont{nsObject{id(sendO(cell, selector("font")))}}
		if font.isNil() {
			font = systemFontOfSize(systemFontSize())
		}
		return newDictionary(
			[]id{constantString("NSFontAttributeName").id, constantString("NSForegroundColorAttributeName").id},
			[]id{font.id, namedColor("secondaryLabelColor").id})
	}
	affixWidth := func(cell id, affix string) float64 {
		if affix == "" {
			return 0
		}
		return math.Ceil(newString(affix).sizeWithAttributes(attributes(cell)).width) + 2
	}
	inset := func(cell id, rect nsRect) nsRect {
		prefix, suffix := affixes(cell)
		left, right := affixWidth(cell, prefix), affixWidth(cell, suffix)
		rect.origin.x += left
		rect.size.width = max(0, rect.size.width-left-right)
		return rect
	}
	return defineClass("GKAffixCell", "NSTextFieldCell", nil,
		method{"drawingRectForBounds:", "r:r", func(self id, rect nsRect) nsRect {
			return inset(self, superSendRR(self, super, selector("drawingRectForBounds:"), rect))
		}},
		method{"editWithFrame:inView:editor:delegate:event:", "v:roooo",
			func(self id, rect nsRect, view, editor, delegate, event uintptr) {
				superSendVROOOO(self, super, selector("editWithFrame:inView:editor:delegate:event:"), inset(self, rect),
					view, editor, delegate, event)
			}},
		method{"selectWithFrame:inView:editor:delegate:start:length:", "v:rooooo",
			func(self id, rect nsRect, view, editor, delegate, start, length uintptr) {
				superSendVROOOOO(self, super, selector("selectWithFrame:inView:editor:delegate:start:length:"),
					inset(self, rect), view, editor, delegate, start, length)
			}},
		method{"drawInteriorWithFrame:inView:", "v:ro", func(self id, frame nsRect, view uintptr) {
			text := superSendRR(self, super, selector("drawingRectForBounds:"), frame)
			prefix, suffix := affixes(self)
			attributes := attributes(self)
			height := newString("X").sizeWithAttributes(attributes).height
			y := text.origin.y + text.size.height/2 - height/2
			if prefix != "" {
				newString(prefix).drawAtPoint(nsPoint{x: text.origin.x, y: y}, attributes)
			}
			if suffix != "" {
				x := text.origin.x + text.size.width - affixWidth(self, suffix) + 2
				newString(suffix).drawAtPoint(nsPoint{x: x, y: y}, attributes)
			}
			superSendVRO(self, super, selector("drawInteriorWithFrame:inView:"), frame, view)
		}},
	)
})

var textFieldClass = sync.OnceValue(func() id {
	affixCellClass()
	return defineClass("GKTextField", "NSTextField", nil,
		method{"+cellClass", "o:", func(id) uintptr {
			return uintptr(affixCellClass())
		}},
	)
})

func (win *nativeWindow) NewTextField() component.NativeView {
	defer autoreleasePool()()
	field := nsTextField{nsControl{newView(textFieldClass(), nsRect{})}}
	bindObject(field.id, &textField{pendingSelection: nsRange{location: nsNotFound}})
	target := newControlTarget(field.id, field.nsControl, constantEvent(component.SubmitEvent{}))
	field.setDelegate(target)
	return componentView(win.adoptControl(field.nsView, target))
}

func (view *nativeView) ConfigureTextField(isReadOnly bool, maximumLength, purpose, alignment int,
	prefix, suffix string, hasSpellCheck bool) {
	state, ok := boundObject(view.object).(*textField)
	if !ok {
		return
	}
	defer autoreleasePool()()
	field := nsTextField{nsControl{asView(view.object)}}
	field.setEditable(!isReadOnly)
	field.setSelectable(true)
	field.setAlignment(textAlignment(alignment))
	state.prefix, state.suffix, state.hasSpellCheck = prefix, suffix, hasSpellCheck
	if field.respondsToSelector(selector("setContentType:")) {
		contentTypes := [...]string{"", "name", "username", "emailAddress", "URL", "telephoneNumber"}
		var contentType uintptr
		if purpose > 0 && purpose < len(contentTypes) {
			contentType = uintptr(newString(contentTypes[purpose]).id)
		}
		sendVO(field.id, selector("setContentType:"), contentType)
	}
	if editor := id(sendO(field.id, selector("currentEditor"))); editor != 0 &&
		(nsObject{editor}).isKindOfClass(classNamed("NSTextView")) {
		sendVO(editor, selector("setContinuousSpellCheckingEnabled:"), boolArgument(hasSpellCheck))
		sendVO(editor, selector("setEditable:"), boolArgument(!isReadOnly))
	}
	field.setNeedsDisplay()
}

// beginEditing gives the field editor of a text field the spell checking and
// the pending selection of the field.
func (t *textField) beginEditing(editor id) {
	sendVO(editor, selector("setContinuousSpellCheckingEnabled:"), boolArgument(t.hasSpellCheck))
	if t.pendingSelection.location != nsNotFound {
		sendVN(editor, selector("setSelectedRange:"), t.pendingSelection)
	}
}

func (view *nativeView) PlaceholderText() string {
	defer autoreleasePool()()
	object := asView(view.object)
	switch {
	case boundObject(object.id) != nil && isTextArea(object.id):
		return boundObject(object.id).(*textArea).placeholder
	case object.isKindOfClass(classNamed("NSTextField")):
		return nsString{nsObject{id(sendO(object.id, selector("placeholderString")))}}.goString()
	}
	return ""
}

func (view *nativeView) SetPlaceholder(text string) {
	defer autoreleasePool()()
	object := asView(view.object)
	if state, ok := boundObject(object.id).(*textArea); ok {
		state.placeholder = text
	} else if object.isKindOfClass(classNamed("NSTextField")) {
		nsTextField{nsControl{object}}.setPlaceholderString(text)
	}
}

// isTextArea reports whether an object is a text area.
func isTextArea(object id) bool {
	_, ok := boundObject(object).(*textArea)
	return ok
}

// TextSelection returns the selection in UTF-16 code units.
func (view *nativeView) TextSelection() (start, length int) {
	object := view.object
	var selection nsRange
	switch state := boundObject(object).(type) {
	case *textArea:
		selection = state.editor.selectedRange()
	case *textField:
		if editor := id(sendO(object, selector("currentEditor"))); editor != 0 {
			selection = sendN(editor, selector("selectedRange"))
		} else if state.pendingSelection.location != nsNotFound {
			selection = state.pendingSelection
		}
	}
	return int(selection.location), int(selection.length)
}

// clampedRange returns the range from start of length within a text of a
// length in UTF-16 code units.
func clampedRange(start, length, total int) nsRange {
	location := min(max(0, start), total)
	return nsRange{location: uint(location), length: uint(min(max(0, length), total-location))}
}

func (view *nativeView) SetTextSelection(start, length int) {
	defer autoreleasePool()()
	object := view.object
	switch state := boundObject(object).(type) {
	case *textArea:
		total := newString(state.editor.string()).length()
		state.editor.setSelectedRange(clampedRange(start, length, total))
	case *textField:
		total := newString(nsControl{asView(object)}.stringValue()).length()
		state.pendingSelection = clampedRange(start, length, total)
		if editor := id(sendO(object, selector("currentEditor"))); editor != 0 {
			sendVN(editor, selector("setSelectedRange:"), state.pendingSelection)
		}
	}
}

// ---- Text areas ----

// nsTextView is NSTextView.
type nsTextView struct {
	nsView
}

func (t nsTextView) string() string {
	return nsString{nsObject{id(sendO(t.id, selector("string")))}}.goString()
}

func (t nsTextView) setString(text string) {
	sendVO(t.id, selector("setString:"), uintptr(newString(text).id))
}

func (t nsTextView) isEditable() bool {
	return sendB(t.id, selector("isEditable"))
}

func (t nsTextView) setEditable(editable bool) {
	sendVO(t.id, selector("setEditable:"), boolArgument(editable))
}

func (t nsTextView) selectedRange() nsRange {
	return sendN(t.id, selector("selectedRange"))
}

func (t nsTextView) setSelectedRange(selection nsRange) {
	sendVN(t.id, selector("setSelectedRange:"), selection)
}

func (t nsTextView) textContainer() id {
	return id(sendO(t.id, selector("textContainer")))
}

// textArea is the state of GKTextArea, a scroll view with a text view that
// edits many lines.
type textArea struct {
	editor        nsTextView
	maximumLength int
	tabMovesFocus bool
	placeholder   string
}

var textAreaClass = sync.OnceValue(func() id {
	return defineClass("GKTextArea", "NSScrollView", []string{"NSTextViewDelegate"},
		method{"dealloc", "v:", func(self id) {
			if state, ok := boundObject(self).(*textArea); ok {
				sendVO(state.editor.id, selector("setDelegate:"), 0)
			}
			unbindObject(self)
			superSendV(self, classNamed("NSScrollView"), selector("dealloc"))
		}},
		method{"textDidChange:", "v:o", func(self id, _ uintptr) {
			sendFromView(self, component.TextChangeEvent{})
		}},
		method{"textView:shouldChangeTextInRange:replacementString:", "b:ono",
			func(self id, textView uintptr, replaced nsRange, text uintptr) bool {
				state := boundObject(self).(*textArea)
				if state.maximumLength <= 0 || text == 0 {
					return true
				}
				current := nsTextView{asView(id(textView))}
				length := newString(current.string()).length() - int(replaced.length) +
					(nsString{nsObject{id(text)}}).length()
				return length <= state.maximumLength
			}},
		method{"textView:doCommandBySelector:", "b:oo", func(self id, textView, command uintptr) bool {
			if !boundObject(self).(*textArea).tabMovesFocus {
				return false
			}
			window := asView(id(textView)).window()
			switch sel(command) {
			case selector("insertTab:"):
				sendVO(window.id, selector("selectNextKeyView:"), 0)
				return true
			case selector("insertBacktab:"):
				sendVO(window.id, selector("selectPreviousKeyView:"), 0)
				return true
			}
			return false
		}},
	)
})

func (win *nativeWindow) NewTextArea(text, placeholder string, readOnly, wrap bool) component.NativeView {
	defer autoreleasePool()()
	const nsBezelBorder = 2
	scroll := newView(textAreaClass(), makeRect(0, 0, 200, 96))
	sendVO(scroll.id, selector("setHasVerticalScroller:"), boolArgument(true))
	sendVO(scroll.id, selector("setHasHorizontalScroller:"), boolArgument(!wrap))
	sendVO(scroll.id, selector("setBorderType:"), nsBezelBorder)
	editor := nsTextView{newView(classNamed("NSTextView"), nsRect{})}
	editor.autorelease()
	bindObject(scroll.id, &textArea{editor: editor, placeholder: placeholder})
	editor.setString(text)
	editor.setEditable(!readOnly)
	sendVO(editor.id, selector("setDelegate:"), uintptr(scroll.id))
	sendVO(editor.id, selector("setVerticallyResizable:"), boolArgument(true))
	sendVO(editor.id, selector("setHorizontallyResizable:"), boolArgument(!wrap))
	sendVO(editor.textContainer(), selector("setWidthTracksTextView:"), boolArgument(wrap))
	sendVO(scroll.id, selector("setDocumentView:"), uintptr(editor.id))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) IsReadOnly() bool {
	state, ok := boundObject(view.object).(*textArea)
	return ok && !state.editor.isEditable()
}

func (view *nativeView) SetReadOnly(readOnly bool) {
	if state, ok := boundObject(view.object).(*textArea); ok {
		state.editor.setEditable(!readOnly)
	}
}

func (view *nativeView) ConfigureTextArea(wrap, maximumLength int, tabMovesFocus, hasSpellCheck bool) {
	state, ok := boundObject(view.object).(*textArea)
	if !ok {
		return
	}
	scroll := view.object
	editor := state.editor
	state.maximumLength, state.tabMovesFocus = maximumLength, tabMovesFocus
	sendVO(editor.id, selector("setContinuousSpellCheckingEnabled:"), boolArgument(hasSpellCheck))
	wraps := wrap != 0
	sendVO(scroll, selector("setHasHorizontalScroller:"), boolArgument(!wraps))
	sendVO(editor.id, selector("setHorizontallyResizable:"), boolArgument(!wraps))
	container := editor.textContainer()
	sendVO(container, selector("setWidthTracksTextView:"), boolArgument(wraps))
	const (
		nsLineBreakByWordWrapping = 0
		nsLineBreakByCharWrapping = 1
	)
	lineBreak := nsLineBreakByWordWrapping
	if wrap == 2 {
		lineBreak = nsLineBreakByCharWrapping
	}
	sendVO(container, selector("setLineBreakMode:"), uintptr(lineBreak))
	unbounded := nsSize{width: math.MaxFloat64, height: math.MaxFloat64}
	if wraps {
		width := sendS(scroll, selector("contentSize")).width
		sendVS(container, selector("setContainerSize:"), nsSize{width: width, height: math.MaxFloat64})
		editor.setFrameSize(nsSize{width: width, height: editor.frame().size.height})
	} else {
		sendVS(container, selector("setContainerSize:"), unbounded)
		sendVS(editor.id, selector("setMaxSize:"), unbounded)
	}
}

// ---- Check boxes ----

// The states of a check box.
const nsControlStateValueMixed = -1

func (win *nativeWindow) NewCheckBox(text string, checked bool) component.NativeView {
	defer autoreleasePool()()
	box := nsButton{nsControl{nsView{nsResponder{nsObject{id(sendOOOO(classNamed("NSButton"),
		selector("checkboxWithTitle:target:action:"), uintptr(newString(text).id), 0, 0))}}}}}
	box.retain()
	box.setState(stateValue(checked))
	target := newControlTarget(box.id, box.nsControl, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(box.nsView, target))
}

// IsChecked reports whether a check box or a toggle button is on.
func (view *nativeView) IsChecked() bool {
	object := asView(view.object)
	return object.isKindOfClass(classNamed("NSButton")) && nsControl{object}.state() == nsControlStateValueOn
}

func (view *nativeView) SetChecked(checked bool) {
	if object := asView(view.object); object.isKindOfClass(classNamed("NSButton")) {
		nsControl{object}.setState(stateValue(checked))
	}
}

func (view *nativeView) ConfigureCheckBox(allowsMixed bool, state int, isLabelBefore bool, text, description string) {
	defer autoreleasePool()()
	box := nsButton{nsControl{asView(view.object)}}
	sendVO(box.id, selector("setAllowsMixedState:"), boolArgument(allowsMixed))
	value := nsControlStateValueOff
	switch {
	case state == 2 && allowsMixed:
		value = nsControlStateValueMixed
	case state == 1:
		value = nsControlStateValueOn
	}
	box.setState(value)
	position := nsImageLeading
	if isLabelBefore {
		position = nsImageTrailing
	}
	sendVO(box.id, selector("setImagePosition:"), uintptr(position))
	var help uintptr
	if description != "" {
		title := newMutableAttributedString()
		title.appendAttributedString(newAttributedString(text, nsDictionary{}))
		title.appendAttributedString(newAttributedString("\n"+description, newDictionary(
			[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSFontAttributeName").id},
			[]id{namedColor("secondaryLabelColor").id, systemFontOfSize(smallSystemFontSize()).id})))
		sendVO(box.id, selector("setAttributedTitle:"), uintptr(title.id))
		help = uintptr(newString(description).id)
	} else {
		box.setTitle(text)
	}
	sendVO(box.id, selector("setAccessibilityHelp:"), help)
}

// CheckBoxState returns 0 for off, 1 for on, and 2 for mixed.
func (view *nativeView) CheckBoxState() int {
	switch (nsControl{asView(view.object)}).state() {
	case nsControlStateValueMixed:
		return 2
	case nsControlStateValueOn:
		return 1
	}
	return 0
}

// ---- Radio groups and selects ----

// radioGroup is the state of GKRadioGroup, a column or a row of radio buttons
// under an optional title.
type radioGroup struct {
	title        nsTextField
	buttons      []nsButton
	isHorizontal bool
	selected     int
}

// setSelected turns on the button of an index and turns off the others.
func (r *radioGroup) setSelected(index int) {
	r.selected = index
	for i, button := range r.buttons {
		button.setState(stateValue(i == index))
	}
}

// addItem adds a radio button with a title.
func (r *radioGroup) addItem(group nsView, title string) nsButton {
	button := nsButton{nsControl{nsView{nsResponder{nsObject{id(sendOOOO(classNamed("NSButton"),
		selector("radioButtonWithTitle:target:action:"), uintptr(newString(title).id), uintptr(group.id),
		uintptr(selector("select:"))))}}}}}
	sendVO(button.id, selector("setTag:"), uintptr(len(r.buttons)))
	r.buttons = append(r.buttons, button)
	group.addSubview(button.nsView)
	group.setNeedsLayout()
	return button
}

// rebuild replaces the buttons of the group.
func (r *radioGroup) rebuild(group nsView, choices []ui.Choice) {
	for _, button := range r.buttons {
		button.removeFromSuperview()
	}
	r.buttons = nil
	for _, choice := range choices {
		r.addItem(group, choice.Text).setEnabled(choice.Enabled)
	}
}

var radioGroupClass = sync.OnceValue(func() id {
	return defineClass("GKRadioGroup", "NSView", nil,
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"layout", "v:", func(self id) {
			superSendV(self, classNamed("NSView"), selector("layout"))
			state := boundObject(self).(*radioGroup)
			width := asView(self).bounds().size.width
			y := 0.0
			if !state.title.isNil() && !state.title.isHidden() {
				state.title.setFrame(makeRect(0, 0, width, 18))
				y = 22
			}
			x := 0.0
			for _, button := range state.buttons {
				if state.isHorizontal {
					buttonWidth := button.fittingSize().width
					button.setFrame(makeRect(x, y, buttonWidth, 22))
					x += buttonWidth + 12
				} else {
					button.setFrame(makeRect(0, y, width, 22))
					y += 24
				}
			}
		}},
		method{"select:", "v:o", func(self id, sender uintptr) {
			boundObject(self).(*radioGroup).setSelected(int(sendO(id(sender), selector("tag"))))
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

func (win *nativeWindow) NewRadioGroup() component.NativeView {
	group := newView(radioGroupClass(), makeRect(0, 0, 160, 24))
	bindObject(group.id, &radioGroup{})
	return componentView(win.adoptNewView(group))
}

func (win *nativeWindow) NewSelect() component.NativeView {
	popup := nsControl{nsView{nsResponder{nsObject{id(sendORO(id(sendO(classNamed("NSPopUpButton"),
		selector("alloc"))), selector("initWithFrame:pullsDown:"), nsRect{}, 0))}}}}
	target := newControlTarget(popup.id, popup, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(popup.nsView, target))
}

// AddSelectionItem adds an item to a radio group or a select.
func (view *nativeView) AddSelectionItem(text string) {
	defer autoreleasePool()()
	object := asView(view.object)
	if state, ok := boundObject(object.id).(*radioGroup); ok {
		state.addItem(object, text)
	} else if object.isKindOfClass(classNamed("NSPopUpButton")) {
		sendVO(object.id, selector("addItemWithTitle:"), uintptr(newString(text).id))
	}
}

// SelectionIndex returns the index of the selected item, or -1.
func (view *nativeView) SelectionIndex() int {
	object := asView(view.object)
	if state, ok := boundObject(object.id).(*radioGroup); ok {
		return state.selected
	}
	if object.isKindOfClass(classNamed("NSPopUpButton")) {
		return int(sendO(object.id, selector("indexOfSelectedItem")))
	}
	return -1
}

func (view *nativeView) SetSelectionIndex(index int) {
	object := asView(view.object)
	if state, ok := boundObject(object.id).(*radioGroup); ok {
		state.setSelected(index)
	} else if object.isKindOfClass(classNamed("NSPopUpButton")) {
		sendVO(object.id, selector("selectItemAtIndex:"), uintptr(index))
	}
}

// SetChoices replaces the items of a radio group or a select, and keeps the
// selected index when it is still an item.
func (view *nativeView) SetChoices(choices []ui.Choice) {
	defer autoreleasePool()()
	object := asView(view.object)
	if state, ok := boundObject(object.id).(*radioGroup); ok {
		selected := state.selected
		state.rebuild(object, choices)
		if selected >= len(choices) {
			selected = -1
		}
		state.setSelected(selected)
		return
	}
	if !object.isKindOfClass(classNamed("NSPopUpButton")) {
		return
	}
	popup := object.id
	selected := int(sendO(popup, selector("indexOfSelectedItem")))
	sendVO(popup, selector("setAutoenablesItems:"), boolArgument(false))
	sendV(popup, selector("removeAllItems"))
	for _, choice := range choices {
		// An empty title, then the title, keeps AppKit from merging items
		// with the same title.
		sendVO(popup, selector("addItemWithTitle:"), uintptr(newString("").id))
		item := id(sendO(popup, selector("lastItem")))
		sendVO(item, selector("setTitle:"), uintptr(newString(choice.Text).id))
		sendVO(item, selector("setEnabled:"), boolArgument(choice.Enabled))
	}
	if selected >= 0 && selected < len(choices) {
		sendVO(popup, selector("selectItemAtIndex:"), uintptr(selected))
	} else {
		sendVO(popup, selector("selectItem:"), 0)
	}
}

func (view *nativeView) ConfigureRadioGroup(isHorizontal bool, label string) {
	state, ok := boundObject(view.object).(*radioGroup)
	if !ok {
		return
	}
	defer autoreleasePool()()
	group := asView(view.object)
	state.isHorizontal = isHorizontal
	if label != "" && state.title.isNil() {
		state.title = labelWithString(label)
		state.title.setFont(boldSystemFontOfSize(systemFontSize()))
		group.addSubview(state.title.nsView)
	}
	if !state.title.isNil() {
		state.title.setStringValue(label)
		state.title.setHidden(label == "")
	}
	var accessibilityLabel uintptr
	if label != "" {
		accessibilityLabel = uintptr(newString(label).id)
	}
	sendVO(group.id, selector("setAccessibilityLabel:"), accessibilityLabel)
	group.setAccessibilityRole("NSAccessibilityRadioGroupRole")
	group.setNeedsLayout()
}

// radioGroupPreferredSize returns the size that the title and the buttons of
// a radio group need.
func (view *nativeView) radioGroupPreferredSize() (width, height int) {
	state := boundObject(view.object).(*radioGroup)
	title := 0.0
	if !state.title.isNil() && !state.title.isHidden() {
		title = 22
	}
	if state.isHorizontal {
		total := 0.0
		for _, button := range state.buttons {
			total += button.fittingSize().width + 12
		}
		return int(math.Ceil(max(120, total))), int(math.Ceil(24 + title))
	}
	widest := 120.0
	for _, button := range state.buttons {
		widest = max(widest, button.fittingSize().width)
	}
	return int(math.Ceil(widest)), int(math.Ceil(max(24, float64(len(state.buttons))*24) + title))
}

func (view *nativeView) ConfigureSelect(placeholder string, popupWidth int) {
	defer autoreleasePool()()
	popup := view.object
	var value uintptr
	if placeholder != "" {
		value = uintptr(newString(placeholder).id)
	}
	sendVO(popup, selector("setAccessibilityPlaceholderValue:"), value)
	sendVD(id(sendO(popup, selector("menu"))), selector("setMinimumWidth:"), float64(max(0, popupWidth)))
}

// SetVisibleRows panics with ErrNotSupported for a positive count. AppKit
// pop-up menus show every item and scroll when they exceed the screen.
func (view *nativeView) SetVisibleRows(rows int) {
	if rows > 0 {
		unsupported.Panic("ui/cocoa: Select.SetVisibleRowCount")
	}
}

// ---- Sliders and progress ----

// setTickMarks gives a slider a tick mark at each step from minimum to
// maximum, or none for a step that is not positive.
func setTickMarks(slider nsControl, minimum, maximum, step float64, snaps bool) {
	marks := 0
	if step > 0 {
		marks = int(math.Floor((maximum-minimum)/step)) + 1
	}
	sendVO(slider.id, selector("setNumberOfTickMarks:"), uintptr(marks))
	sendVO(slider.id, selector("setAllowsTickMarkValuesOnly:"), boolArgument(step > 0 && snaps))
}

func (win *nativeWindow) NewSlider(minimum, maximum, value, step float64) component.NativeView {
	slider := nsControl{newView(classNamed("NSSlider"), nsRect{})}
	sendVD(slider.id, selector("setMinValue:"), minimum)
	sendVD(slider.id, selector("setMaxValue:"), maximum)
	slider.setDoubleValue(value)
	setTickMarks(slider, minimum, maximum, step, true)
	target := newControlTarget(slider.id, slider, constantEvent(component.ChangeEvent{}))
	view := win.adoptControl(slider.nsView, target)
	if view != nil {
		view.sliderMinimum, view.sliderMaximum = minimum, maximum
	}
	return componentView(view)
}

// invertedSliderValue maps a value between the slider of AppKit and an
// inverted slider. The mapping is its own inverse.
func (view *nativeView) invertedSliderValue(value float64) float64 {
	if view.isSliderInverted {
		return view.sliderMinimum + view.sliderMaximum - value
	}
	return value
}

func (view *nativeView) SliderValue() float64 {
	return view.invertedSliderValue(nsControl{asView(view.object)}.doubleValue())
}

func (view *nativeView) SetSliderValue(value float64) {
	nsControl{asView(view.object)}.setDoubleValue(view.invertedSliderValue(value))
}

// SetSliderInverted reverses the direction in which the value increases. The
// value stays the same, so the knob moves to the other side.
func (view *nativeView) SetSliderInverted(isInverted bool) {
	value := view.SliderValue()
	view.isSliderInverted = isInverted
	view.SetSliderValue(value)
}

func (view *nativeView) ConfigureSlider(isVertical bool, minimum, maximum, frequency float64, snapsToTicks bool) {
	view.sliderMinimum, view.sliderMaximum = minimum, maximum
	slider := nsControl{asView(view.object)}
	sendVO(slider.id, selector("setVertical:"), boolArgument(isVertical))
	setTickMarks(slider, minimum, maximum, frequency, snapsToTicks)
}

func (win *nativeWindow) NewProgressBar(value float64) component.NativeView {
	progress := nsProgressIndicator{newView(classNamed("NSProgressIndicator"), nsRect{})}
	progress.setIndeterminate(false)
	progress.setMinValue(0)
	progress.setMaxValue(1)
	progress.setDoubleValue(value)
	return componentView(win.adoptNewView(progress.nsView))
}

func (view *nativeView) ProgressFraction() float64 {
	return sendD(view.object, selector("doubleValue"))
}

func (view *nativeView) SetProgressValue(value float64) {
	nsProgressIndicator{asView(view.object)}.setDoubleValue(max(0, min(value, 1)))
}

func (view *nativeView) ConfigureProgress(isIndeterminate, isVertical bool, text string, condition int) {
	defer autoreleasePool()()
	progress := nsProgressIndicator{asView(view.object)}
	wasIndeterminate := progress.isIndeterminate()
	progress.setIndeterminate(isIndeterminate)
	switch {
	case isIndeterminate && !wasIndeterminate:
		progress.startAnimation()
	case !isIndeterminate && wasIndeterminate:
		progress.stopAnimation()
	}
	rotation := 0.0
	if isVertical {
		rotation = 90
	}
	sendVD(progress.id, selector("setFrameCenterRotation:"), rotation)
	setAccessibilityValueDescription(progress.id, text)
	progress.setToolTip(text)
	progress.setWantsLayer(true)
	sendVO(progress.id, selector("setLayerUsesCoreImageFilters:"), boolArgument(true))
	tints := [...]string{"", "systemGrayColor", "systemOrangeColor", "systemRedColor"}
	if condition <= 0 || condition >= len(tints) {
		sendVO(progress.id, selector("setContentFilters:"), uintptr(newArray().id))
		return
	}
	rgba := namedColor(tints[condition]).sRGBComponents()
	color := sendODDD(classNamed("CIColor"), selector("colorWithRed:green:blue:"), rgba[0], rgba[1], rgba[2])
	filter := id(sendOO(classNamed("CIFilter"), selector("filterWithName:"),
		uintptr(newString("CIColorMonochrome").id)))
	sendV(filter, selector("setDefaults"))
	sendVOO(filter, selector("setValue:forKey:"), color, uintptr(newString("inputColor").id))
	sendVOO(filter, selector("setValue:forKey:"), uintptr(numberWithInteger(1).id),
		uintptr(newString("inputIntensity").id))
	sendVO(progress.id, selector("setContentFilters:"), uintptr(newArray(filter).id))
}

// ---- Activity indicators ----

// activityIndicator is the state of GKActivityIndicator, a spinner that
// remembers whether it runs.
type activityIndicator struct {
	isRunning bool
}

var activityIndicatorClass = sync.OnceValue(func() id {
	return defineClass("GKActivityIndicator", "NSProgressIndicator", nil)
})

// setRunning starts or stops the animation of an activity indicator.
func (a *activityIndicator) setRunning(activity nsProgressIndicator, running bool) {
	a.isRunning = running
	if running {
		activity.startAnimation()
	} else {
		activity.stopAnimation()
	}
}

func (win *nativeWindow) NewActivityIndicator(running bool) component.NativeView {
	const nsProgressIndicatorStyleSpinning = 1
	activity := nsProgressIndicator{newView(activityIndicatorClass(), nsRect{})}
	activity.setIndeterminate(true)
	sendVO(activity.id, selector("setStyle:"), nsProgressIndicatorStyleSpinning)
	state := &activityIndicator{}
	bindObject(activity.id, state)
	if running {
		state.setRunning(activity, true)
	}
	return componentView(win.adoptNewView(activity.nsView))
}

func (view *nativeView) IsActivityRunning() bool {
	state, ok := boundObject(view.object).(*activityIndicator)
	return ok && state.isRunning
}

func (view *nativeView) SetActivityRunning(running bool) {
	if state, ok := boundObject(view.object).(*activityIndicator); ok {
		state.setRunning(nsProgressIndicator{asView(view.object)}, running)
	}
}

func (view *nativeView) ConfigureActivity(size int, label string) {
	defer autoreleasePool()()
	activity := nsControl{asView(view.object)}
	activity.setControlSize(size)
	var value uintptr
	if label != "" {
		value = uintptr(newString(label).id)
	}
	sendVO(activity.id, selector("setAccessibilityLabel:"), value)
	activity.setToolTip(label)
	sendV(activity.id, selector("sizeToFit"))
}

// ---- Separators ----

// separator is the state of GKSeparator, a line with an optional label in its
// middle.
type separator struct {
	isVertical, isInset bool
	thickness           float64
	label               string
}

func separatorAttributes() nsDictionary {
	return newDictionary(
		[]id{constantString("NSFontAttributeName").id, constantString("NSForegroundColorAttributeName").id},
		[]id{systemFontOfSize(smallSystemFontSize()).id, namedColor("secondaryLabelColor").id})
}

// draw draws the line of the separator in bounds, around its label.
func (s *separator) draw(bounds nsRect) {
	thickness := max(1, s.thickness)
	inset := 0.0
	if s.isInset {
		inset = 16
	}
	namedColor("separatorColor").setFill()
	var text nsSize
	if s.label != "" {
		text = newString(s.label).sizeWithAttributes(separatorAttributes())
	}
	midX, midY := bounds.origin.x+bounds.size.width/2, bounds.origin.y+bounds.size.height/2
	if s.isVertical {
		x := midX - thickness/2
		start, end := bounds.origin.y+inset, bounds.origin.y+bounds.size.height-inset
		if text.width <= 0 {
			fillRect(makeRect(x, start, thickness, max(0, end-start)))
			return
		}
		gapStart, gapEnd := midY-text.width/2-4, midY+text.width/2+4
		fillRect(makeRect(x, start, thickness, max(0, gapStart-start)))
		fillRect(makeRect(x, gapEnd, thickness, max(0, end-gapEnd)))
		saveGraphicsState()
		transform := id(sendO(classNamed("NSAffineTransform"), selector("transform")))
		sendVDD(transform, selector("translateXBy:yBy:"), midX+text.height/2, midY-text.width/2)
		sendVD(transform, selector("rotateByDegrees:"), 90)
		sendV(transform, selector("concat"))
		newString(s.label).drawAtPoint(nsPoint{}, separatorAttributes())
		restoreGraphicsState()
		return
	}
	y := midY - thickness/2
	start, end := bounds.origin.x+inset, bounds.origin.x+bounds.size.width-inset
	if text.width <= 0 {
		fillRect(makeRect(start, y, max(0, end-start), thickness))
		return
	}
	gapStart, gapEnd := midX-text.width/2-6, midX+text.width/2+6
	fillRect(makeRect(start, y, max(0, gapStart-start), thickness))
	fillRect(makeRect(gapEnd, y, max(0, end-gapEnd), thickness))
	newString(s.label).drawAtPoint(nsPoint{x: gapStart + 6, y: midY - text.height/2}, separatorAttributes())
}

var separatorClass = sync.OnceValue(func() id {
	return defineClass("GKSeparator", "NSView", nil,
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"fittingSize", "s:", func(self id) nsSize {
			state := boundObject(self).(*separator)
			thickness := max(1, state.thickness)
			if state.label != "" {
				text := newString(state.label).sizeWithAttributes(separatorAttributes())
				if state.isVertical {
					return nsSize{width: text.height + 4, height: text.width + 24}
				}
				return nsSize{width: text.width + 24, height: text.height + 4}
			}
			if state.isVertical {
				return nsSize{width: thickness, height: 1}
			}
			return nsSize{width: 1, height: thickness}
		}},
		method{"accessibilityRole", "o:", func(id) uintptr {
			return uintptr(constantString("NSAccessibilitySplitterRole").id)
		}},
		method{"isAccessibilityElement", "b:", func(self id) bool {
			return boundObject(self).(*separator).label != ""
		}},
		method{"accessibilityLabel", "o:", func(self id) uintptr {
			return uintptr(newString(boundObject(self).(*separator).label).id)
		}},
		method{"drawRect:", "v:r", func(self id, _ nsRect) {
			boundObject(self).(*separator).draw(asView(self).bounds())
		}},
	)
})

// NewSeparator makes a separator. A direction of 1 is a vertical separator.
func (win *nativeWindow) NewSeparator(direction int) component.NativeView {
	line := newView(separatorClass(), nsRect{})
	bindObject(line.id, &separator{isVertical: direction == 1, thickness: 1})
	return componentView(win.adoptNewView(line))
}

func (view *nativeView) ConfigureSeparator(isVertical bool, label string, isInset bool, thickness int) {
	if state, ok := boundObject(view.object).(*separator); ok {
		*state = separator{isVertical: isVertical, isInset: isInset, thickness: float64(max(1, thickness)), label: label}
		asView(view.object).setNeedsDisplay()
	}
}

// ---- Images ----

// imageView is the state of GKImageView, a view that draws an image scaled
// and aligned in its bounds.
type imageView struct {
	image nsImage
	// scaling is 0 to fit the image, 1 to fill the view, and 2 for the size
	// of the image.
	scaling   int
	alignment int
	// interpolation is the NSImageInterpolation of the drawing.
	interpolation int
	// sourceScale is the number of pixels of the image in a point.
	sourceScale float64
}

// The interpolations of a drawn image.
const (
	nsImageInterpolationNone = 1
	nsImageInterpolationHigh = 3
)

// draw draws the image in bounds.
func (v *imageView) draw(bounds nsRect) {
	if v.image.isNil() {
		return
	}
	source := v.image.size()
	destination := bounds
	if v.scaling != 2 && source.width > 0 && source.height > 0 {
		scaleX, scaleY := bounds.size.width/source.width, bounds.size.height/source.height
		scale := min(scaleX, scaleY)
		if v.scaling == 1 {
			scale = max(scaleX, scaleY)
		}
		destination.size = nsSize{width: source.width * scale, height: source.height * scale}
		// The anchors are in the order of ui.Anchor: the center, then
		// clockwise from the top left corner.
		horizontal := [...]float64{0.5, 0, 0.5, 1, 0, 1, 0, 0.5, 1}
		vertical := [...]float64{0.5, 0, 0, 0, 0.5, 0.5, 1, 1, 1}
		anchor := v.alignment
		if anchor < 0 || anchor >= len(horizontal) {
			anchor = 0
		}
		destination.origin.x = (bounds.size.width - destination.size.width) * horizontal[anchor]
		destination.origin.y = (bounds.size.height - destination.size.height) * vertical[anchor]
	}
	saveGraphicsState()
	interpolation := v.interpolation
	if interpolation == 0 {
		interpolation = nsImageInterpolationHigh
	}
	context := id(sendO(classNamed("NSGraphicsContext"), selector("currentContext")))
	sendVO(context, selector("setImageInterpolation:"), uintptr(interpolation))
	sendVR(classNamed("NSBezierPath"), selector("clipRect:"), bounds)
	v.image.drawInRect(destination)
	restoreGraphicsState()
}

var imageViewClass = sync.OnceValue(func() id {
	return defineClass("GKImageView", "NSView", nil,
		method{"dealloc", "v:", func(self id) {
			if state, ok := boundObject(self).(*imageView); ok {
				state.image.release()
			}
			unbindObject(self)
			superSendV(self, classNamed("NSView"), selector("dealloc"))
		}},
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"fittingSize", "s:", func(self id) nsSize {
			state := boundObject(self).(*imageView)
			if state.image.isNil() {
				return nsSize{}
			}
			size := state.image.size()
			return nsSize{width: size.width / state.sourceScale, height: size.height / state.sourceScale}
		}},
		method{"drawRect:", "v:r", func(self id, _ nsRect) {
			boundObject(self).(*imageView).draw(asView(self).bounds())
		}},
	)
})

func (win *nativeWindow) NewImageView(scaling int) component.NativeView {
	image := newView(imageViewClass(), nsRect{})
	bindObject(image.id, &imageView{scaling: scaling, sourceScale: 1})
	return componentView(win.adoptNewView(image))
}

// SetImagePixels shows RGBA pixels with rows of stride bytes. Empty pixels
// remove the image.
func (view *nativeView) SetImagePixels(pixels []byte, width, height, stride int) {
	state, ok := boundObject(view.object).(*imageView)
	if !ok || len(pixels) == 0 || width <= 0 || height <= 0 {
		return
	}
	defer autoreleasePool()()
	if stride != width*4 {
		packed := make([]byte, 0, width*height*4)
		for y := range height {
			packed = append(packed, pixels[y*stride:y*stride+width*4]...)
		}
		pixels = packed
	}
	image := imageFromPixels(pixels, width, height)
	image.retain()
	state.image.release()
	state.image = image
	asView(view.object).setNeedsDisplay()
}

func (view *nativeView) SetImageScaling(scaling int) {
	if state, ok := boundObject(view.object).(*imageView); ok {
		state.scaling = scaling
		asView(view.object).setNeedsDisplay()
	}
}

func (view *nativeView) ConfigureImage(alignment int, usesNearestPixels bool, alternative string, scale float64) {
	state, ok := boundObject(view.object).(*imageView)
	if !ok {
		return
	}
	defer autoreleasePool()()
	image := asView(view.object)
	state.alignment = alignment
	state.interpolation = nsImageInterpolationHigh
	if usesNearestPixels {
		state.interpolation = nsImageInterpolationNone
	}
	state.sourceScale = 1
	if scale > 0 {
		state.sourceScale = scale
	}
	sendVO(image.id, selector("setAccessibilityElement:"), boolArgument(alternative != ""))
	image.setAccessibilityRole("NSAccessibilityImageRole")
	var label uintptr
	if alternative != "" {
		label = uintptr(newString(alternative).id)
	}
	sendVO(image.id, selector("setAccessibilityLabel:"), label)
	image.setNeedsDisplay()
}

// ---- Tabs ----

// tabs is the state of GKTabs, a tab view that reports the tab that the user
// selects.
type tabs struct {
	// isSelecting is true while the program selects a tab, which the view
	// does not report.
	isSelecting bool
}

var tabsClass = sync.OnceValue(func() id {
	return defineClass("GKTabs", "NSTabView", []string{"NSTabViewDelegate"},
		method{"tabView:didSelectTabViewItem:", "v:oo", func(self id, _, _ uintptr) {
			if !boundObject(self).(*tabs).isSelecting {
				sendFromView(self, component.ChangeEvent{})
			}
		}},
	)
})

func (win *nativeWindow) NewTabs() component.NativeView {
	tabView := newView(tabsClass(), makeRect(0, 0, 320, 240))
	bindObject(tabView.id, &tabs{})
	sendVO(tabView.id, selector("setDelegate:"), uintptr(tabView.id))
	return componentView(win.adoptNewView(tabView))
}

// AddTab adds a page with a title. It reports whether AppKit added the page.
func (view *nativeView) AddTab(title string, contentValue component.NativeView) bool {
	content, _ := contentValue.(*nativeView)
	if content == nil {
		return false
	}
	defer autoreleasePool()()
	item := id(sendOO(id(sendO(classNamed("NSTabViewItem"), selector("alloc"))), selector("initWithIdentifier:"), 0))
	(nsObject{item}).autorelease()
	sendVO(item, selector("setLabel:"), uintptr(newString(title).id))
	page := newLayoutView(nsRect{})
	page.autorelease()
	sendVO(item, selector("setView:"), uintptr(page.id))
	sendVO(view.object, selector("addTabViewItem:"), uintptr(item))
	child := asView(content.object)
	child.removeFromSuperview()
	page.addSubview(child)
	return true
}

func (view *nativeView) SelectedTab() int {
	tabView := view.object
	return int(sendOO(tabView, selector("indexOfTabViewItem:"), sendO(tabView, selector("selectedTabViewItem"))))
}

// SelectTab selects the tab of an index without reporting it.
func (view *nativeView) SelectTab(index int) {
	state, ok := boundObject(view.object).(*tabs)
	if !ok || index < 0 || index >= int(sendO(view.object, selector("numberOfTabViewItems"))) {
		return
	}
	state.isSelecting = true
	sendVO(view.object, selector("selectTabViewItemAtIndex:"), uintptr(index))
	state.isSelecting = false
}

// TabContentSize returns the size that the tab view gives to a page.
func (view *nativeView) TabContentSize() (width, height int) {
	item := id(sendO(view.object, selector("selectedTabViewItem")))
	size := asView(id(sendO(item, selector("view")))).bounds().size
	return int(math.Floor(size.width)), int(math.Floor(size.height))
}

func (view *nativeView) ConfigureTabs(placement int) {
	const (
		nsTopTabsBezelBorder    = 0
		nsLeftTabsBezelBorder   = 1
		nsBottomTabsBezelBorder = 2
		nsRightTabsBezelBorder  = 3
	)
	types := [...]int{nsTopTabsBezelBorder, nsBottomTabsBezelBorder, nsLeftTabsBezelBorder, nsRightTabsBezelBorder}
	if placement < 0 || placement >= len(types) {
		placement = 0
	}
	sendVO(view.object, selector("setTabViewType:"), uintptr(types[placement]))
}

// SetTabOverflow panics with ErrNotSupported for a policy other than
// TabOverflowMenu. AppKit tab views put the tabs that do not fit in a menu and
// cannot scroll them.
func (view *nativeView) SetTabOverflow(policy int) {
	if ui.TabOverflowPolicy(policy) != ui.TabOverflowMenu {
		unsupported.Panic("ui/cocoa: Tabs.SetOverflowPolicy")
	}
}

// ---- Sections ----

// section is the state of GKSection, a header button that shows or hides the
// content of the section below it.
type section struct {
	title, subtitle string
	header          nsButton
	badge           nsTextField
	body            nsView
	isExpanded      bool
	isAnimated      bool
}

// sectionHeaderHeight is the height of the header of a section.
const sectionHeaderHeight = 28

// updateHeader shows the title, the subtitle and the state of the section in
// the header.
func (s *section) updateHeader() {
	marker := "▸"
	if s.isExpanded {
		marker = "▾"
	}
	title := marker + "  " + s.title
	if s.subtitle == "" {
		sendVO(s.header.id, selector("setAttributedTitle:"), uintptr(newAttributedString(title, nsDictionary{}).id))
		s.header.setTitle(title)
		return
	}
	value := newMutableAttributedString()
	value.appendAttributedString(newAttributedString(title, nsDictionary{}))
	value.appendAttributedString(newAttributedString("  "+s.subtitle, newDictionary(
		[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSFontAttributeName").id},
		[]id{namedColor("secondaryLabelColor").id, systemFontOfSize(smallSystemFontSize()).id})))
	sendVO(s.header.id, selector("setAttributedTitle:"), uintptr(value.id))
}

// setExpanded shows or hides the content. With animation, the content fades
// in or out. The parent layout changes the size of the section immediately.
func (s *section) setExpanded(view nsView, expanded bool) {
	s.isExpanded = expanded
	s.updateHeader()
	body := s.body
	if !s.isAnimated || view.window().isNil() {
		body.setHidden(!expanded)
		body.setAlphaValue(1)
		return
	}
	if expanded {
		if body.isHidden() {
			body.setAlphaValue(0)
		}
		body.setHidden(false)
	}
	target := 0.0
	if expanded {
		target = 1
	}
	animate(0.2, func() {
		asView(id(sendO(body.id, selector("animator")))).setAlphaValue(target)
	}, func() {
		// A later change can open the section again before the animation
		// ends; its own animation then shows the content.
		if !s.isExpanded {
			body.setHidden(true)
			body.setAlphaValue(1)
		}
	})
}

var sectionClass = sync.OnceValue(func() id {
	return defineClass("GKSection", "NSView", nil,
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"gkContentView", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*section).body.id)
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, classNamed("NSView"), selector("layout"))
			state := boundObject(self).(*section)
			bounds := asView(self).bounds()
			state.header.setFrame(makeRect(0, 0, bounds.size.width, sectionHeaderHeight))
			if !state.badge.isNil() {
				badge := state.badge.fittingSize()
				state.badge.setFrame(makeRect(bounds.size.width-badge.width-12, (sectionHeaderHeight-badge.height)/2,
					badge.width+4, badge.height))
			}
			state.body.setFrame(makeRect(0, sectionHeaderHeight, bounds.size.width,
				max(0, bounds.size.height-sectionHeaderHeight)))
		}},
		method{"toggle:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*section)
			state.setExpanded(asView(self), !state.isExpanded)
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

func (win *nativeWindow) NewSection(title string, expanded bool) component.NativeView {
	defer autoreleasePool()()
	const nsBezelStyleAccessoryBarAction = 12
	view := newView(sectionClass(), makeRect(0, 0, 160, sectionHeaderHeight))
	state := &section{title: title, header: buttonWithTitle("", view.id, selector("toggle:")),
		body: newLayoutView(nsRect{})}
	state.body.autorelease()
	bindObject(view.id, state)
	state.header.setBezelStyle(nsBezelStyleAccessoryBarAction)
	state.header.setAlignment(nsTextAlignmentLeft)
	view.addSubview(state.header.nsView)
	view.addSubview(state.body)
	state.setExpanded(view, expanded)
	return componentView(win.adoptNewView(view))
}

func (view *nativeView) IsSectionExpanded() bool {
	state, ok := boundObject(view.object).(*section)
	return ok && state.isExpanded
}

func (view *nativeView) SetSectionExpanded(expanded bool) {
	if state, ok := boundObject(view.object).(*section); ok {
		defer autoreleasePool()()
		state.setExpanded(asView(view.object), expanded)
	}
}

func (view *nativeView) SetSectionAnimated(isAnimated bool) {
	if state, ok := boundObject(view.object).(*section); ok {
		state.isAnimated = isAnimated
	}
}

// ConfigureSection sets the subtitle, the icon and the badge of the header of
// a section.
func (view *nativeView) ConfigureSection(subtitle string, source ui.IconSource, badge string) {
	state, ok := boundObject(view.object).(*section)
	if !ok {
		return
	}
	defer autoreleasePool()()
	object := asView(view.object)
	state.subtitle = subtitle
	icon := iconImage(source, 13)
	defer icon.release()
	state.header.setImage(icon)
	position := nsNoImage
	if !icon.isNil() {
		position = nsImageLeading
	}
	sendVO(state.header.id, selector("setImagePosition:"), uintptr(position))
	if badge != "" && state.badge.isNil() {
		state.badge = badgeLabel(badge, namedColor("systemGrayColor"))
		object.addSubview(state.badge.nsView)
	}
	if !state.badge.isNil() {
		state.badge.setStringValue(badge)
		state.badge.setHidden(badge == "")
	}
	state.updateHeader()
	object.setNeedsLayout()
}

// ---- Scroll views ----

// scrollView is the state of GKScrollView, a scroll view whose document is a
// layout view that holds its content.
type scrollView struct {
	body nsView
}

var scrollViewClass = sync.OnceValue(func() id {
	return defineClass("GKScrollView", "NSScrollView", nil,
		method{"gkContentView", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*scrollView).body.id)
		}},
	)
})

// NewScrollView makes a scroll view. Axes 0 scrolls vertically, 1
// horizontally, and 2 on the two axes.
func (win *nativeWindow) NewScrollView(axes int) component.NativeView {
	defer autoreleasePool()()
	const nsBezelBorder = 2
	scroll := newView(scrollViewClass(), makeRect(0, 0, 320, 240))
	state := &scrollView{body: newLayoutView(nsRect{})}
	state.body.autorelease()
	bindObject(scroll.id, state)
	sendVO(scroll.id, selector("setHasVerticalScroller:"), boolArgument(axes == 0 || axes == 2))
	sendVO(scroll.id, selector("setHasHorizontalScroller:"), boolArgument(axes == 1 || axes == 2))
	sendVO(scroll.id, selector("setAutohidesScrollers:"), boolArgument(true))
	sendVO(scroll.id, selector("setBorderType:"), nsBezelBorder)
	sendVO(scroll.id, selector("setDrawsBackground:"), boolArgument(true))
	sendVO(scroll.id, selector("setDocumentView:"), uintptr(state.body.id))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) ScrollViewportSize() (width, height int) {
	size := sendS(view.object, selector("contentSize"))
	return int(math.Floor(size.width)), int(math.Floor(size.height))
}

func (view *nativeView) SetScrollContentSize(width, height int) {
	state, ok := boundObject(view.object).(*scrollView)
	if !ok {
		return
	}
	state.body.setFrameSize(nsSize{width: float64(max(0, width)), height: float64(max(0, height))})
	sendVO(view.object, selector("reflectScrolledClipView:"), sendO(view.object, selector("contentView")))
}

// ScrollOffset returns the position of the content of a scroll view.
func (view *nativeView) ScrollOffset() (x, y int) {
	origin := sendR(view.object, selector("documentVisibleRect")).origin
	return int(math.Floor(origin.x)), int(math.Floor(origin.y))
}

// scrollClipTo scrolls the clip view of a scroll view to an origin. An
// animated scroll moves smoothly over a short time.
func scrollClipTo(scroll id, origin nsPoint, isAnimated bool) {
	clip := asView(id(sendO(scroll, selector("contentView"))))
	bounds := clip.bounds()
	bounds.origin = nsPoint{x: max(0, origin.x), y: max(0, origin.y)}
	bounds = sendRR(clip.id, selector("constrainBoundsRect:"), bounds)
	if isAnimated {
		animate(0.2, func() {
			sendVP(id(sendO(clip.id, selector("animator"))), selector("setBoundsOrigin:"), bounds.origin)
		}, nil)
	} else {
		sendVP(clip.id, selector("scrollToPoint:"), bounds.origin)
	}
	sendVO(scroll, selector("reflectScrolledClipView:"), uintptr(clip.id))
}

func (view *nativeView) SetScrollPosition(x, y int, smooth bool) {
	scrollClipTo(view.object, nsPoint{x: float64(x), y: float64(y)}, smooth)
}

func (view *nativeView) ConfigureScroll(axes, policy, top, right, bottom, left int, isOverscrollDisabled bool) {
	const (
		nsScrollElasticityAutomatic = 0
		nsScrollElasticityNone      = 1
	)
	scroll := view.object
	vertical, horizontal := axes == 0 || axes == 2, axes == 1 || axes == 2
	sendVO(scroll, selector("setHasVerticalScroller:"), boolArgument(vertical && policy != 2))
	sendVO(scroll, selector("setHasHorizontalScroller:"), boolArgument(horizontal && policy != 2))
	sendVO(scroll, selector("setAutohidesScrollers:"), boolArgument(policy == 0))
	sendVO(scroll, selector("setAutomaticallyAdjustsContentInsets:"), boolArgument(false))
	sendVE(scroll, selector("setContentInsets:"), nsEdgeInsets{top: float64(top), left: float64(left),
		bottom: float64(bottom), right: float64(right)})
	elasticity := nsScrollElasticityAutomatic
	if isOverscrollDisabled {
		elasticity = nsScrollElasticityNone
	}
	axisElasticity := func(scrolls bool) uintptr {
		if scrolls {
			return uintptr(elasticity)
		}
		return nsScrollElasticityNone
	}
	sendVO(scroll, selector("setVerticalScrollElasticity:"), axisElasticity(vertical))
	sendVO(scroll, selector("setHorizontalScrollElasticity:"), axisElasticity(horizontal))
}

func (view *nativeView) SetZoom(zoom float64) {
	scroll := view.object
	sendVO(scroll, selector("setAllowsMagnification:"), boolArgument(true))
	sendVD(scroll, selector("setMinMagnification:"), min(0.1, zoom))
	sendVD(scroll, selector("setMaxMagnification:"), max(16, zoom))
	sendVD(scroll, selector("setMagnification:"), zoom)
}

func (view *nativeView) ZoomFactor() float64 {
	return sendD(view.object, selector("magnification"))
}

// ScrollViewport returns the size of the area that shows the content.
func (view *nativeView) ScrollViewport() (width, height int) {
	scroll := view.object
	size := asView(id(sendO(scroll, selector("contentView")))).bounds().size
	if size.width <= 1 || size.height <= 1 {
		size = sendS(scroll, selector("contentSize"))
	}
	return int(math.Floor(size.width)), int(math.Floor(size.height))
}

// ScrollToView scrolls the least distance that makes a view inside the scroll
// view visible. It reports false when target is not inside the view.
func (view *nativeView) ScrollToView(targetValue component.NativeView, isSmooth bool) bool {
	target, _ := targetValue.(*nativeView)
	if target == nil {
		return false
	}
	scroll := view.object
	child := asView(target.object)
	if !sendBO(child.id, selector("isDescendantOf:"), sendO(scroll, selector("documentView"))) {
		return false
	}
	clip := asView(id(sendO(scroll, selector("contentView"))))
	visible := clip.bounds()
	rect := sendRRO(child.id, selector("convertRect:toView:"), child.bounds(), uintptr(clip.id))
	rect.origin.x += visible.origin.x
	rect.origin.y += visible.origin.y
	origin := visible.origin
	if rect.origin.x+rect.size.width > visible.origin.x+visible.size.width {
		origin.x = rect.origin.x + rect.size.width - visible.size.width
	}
	if rect.origin.x < origin.x {
		origin.x = rect.origin.x
	}
	if rect.origin.y+rect.size.height > visible.origin.y+visible.size.height {
		origin.y = rect.origin.y + rect.size.height - visible.size.height
	}
	if rect.origin.y < origin.y {
		origin.y = rect.origin.y
	}
	scrollClipTo(scroll, origin, isSmooth)
	return true
}

// ---- Labels ----

// textAlignment returns the NSTextAlignment of an alignment of the component
// layer: natural, center, the end of the line, and justified.
func textAlignment(alignment int) int {
	switch alignment {
	case 1:
		return nsTextAlignmentCenter
	case 2:
		if sharedApplication().userInterfaceLayoutDirection() == nsUserInterfaceLayoutDirectionRightToLeft {
			return nsTextAlignmentLeft
		}
		return nsTextAlignmentRight
	case 3:
		return nsTextAlignmentJustified
	}
	return nsTextAlignmentNatural
}

// textStyleFont returns the font of a text style: body, caption, headline,
// title, and monospaced.
func textStyleFont(style int) nsFont {
	if style == 4 {
		return nsFont{nsObject{id(sendODD(classNamed("NSFont"), selector("monospacedSystemFontOfSize:weight:"),
			systemFontSize(), fontWeight(0)))}}
	}
	styles := [...]string{"NSFontTextStyleBody", "NSFontTextStyleCaption1", "NSFontTextStyleHeadline",
		"NSFontTextStyleTitle2"}
	if style < 0 || style >= len(styles) {
		style = 0
	}
	return nsFont{nsObject{id(sendOOO(classNamed("NSFont"), selector("preferredFontForTextStyle:options:"),
		uintptr(constantString(styles[style]).id), uintptr(newDictionary(nil, nil).id)))}}
}

// lineBreakMode returns the NSLineBreakMode of a wrap and a truncation of the
// component layer. A truncation wins over the wrap.
func lineBreakMode(wrap, truncation int) int {
	const (
		nsLineBreakByWordWrapping     = 0
		nsLineBreakByCharWrapping     = 1
		nsLineBreakByClipping         = 2
		nsLineBreakByTruncatingHead   = 3
		nsLineBreakByTruncatingMiddle = 5
	)
	switch truncation {
	case 1:
		return nsLineBreakByTruncatingHead
	case 2:
		return nsLineBreakByTruncatingMiddle
	case 3:
		return nsLineBreakByTruncatingTail
	}
	switch wrap {
	case 1:
		return nsLineBreakByWordWrapping
	case 2:
		return nsLineBreakByCharWrapping
	}
	return nsLineBreakByClipping
}

func (view *nativeView) ConfigureLabel(alignment, wrap, truncation int, isSelectable bool, style, maximumLines int) {
	label := nsTextField{nsControl{asView(view.object)}}
	if !label.isKindOfClass(classNamed("NSTextField")) {
		return
	}
	defer autoreleasePool()()
	label.setAlignment(textAlignment(alignment))
	label.setSelectable(isSelectable)
	label.setFont(textStyleFont(style))
	cell := id(sendO(label.id, selector("cell")))
	sendVO(cell, selector("setWraps:"), boolArgument(wrap != 0))
	sendVO(cell, selector("setScrollable:"), boolArgument(wrap == 0 && truncation == 0))
	label.setLineBreakMode(lineBreakMode(wrap, truncation))
	sendVO(cell, selector("setTruncatesLastVisibleLine:"), boolArgument(truncation != 0))
	lines := 1
	if wrap != 0 {
		lines = maximumLines
	}
	sendVO(label.id, selector("setMaximumNumberOfLines:"), uintptr(lines))
	sendVO(label.id, selector("setUsesSingleLineMode:"), boolArgument(wrap == 0))
	sendV(label.id, selector("invalidateIntrinsicContentSize"))
}

// LabelPreferredWidth lets a wrapping label report its height for a width.
func (view *nativeView) LabelPreferredWidth(width int) {
	label := nsTextField{nsControl{asView(view.object)}}
	if label.isKindOfClass(classNamed("NSTextField")) {
		label.setPreferredMaxLayoutWidth(float64(max(0, width)))
	}
}

// ---- Badges ----

// centeredTextFieldCellClass is GKCenteredTextFieldCell, which draws its text
// in the vertical center of the cell.
var centeredTextFieldCellClass = sync.OnceValue(func() id {
	return defineClass("GKCenteredTextFieldCell", "NSTextFieldCell", nil,
		method{"drawingRectForBounds:", "r:r", func(self id, rect nsRect) nsRect {
			result := superSendRR(self, classNamed("NSTextFieldCell"), selector("drawingRectForBounds:"), rect)
			const nsStringDrawingUsesLineFragmentOrigin = 1
			text := sendO(self, selector("attributedStringValue"))
			height := math.Ceil(sendRSO(id(text), selector("boundingRectWithSize:options:"),
				nsSize{width: result.size.width, height: math.MaxFloat64}, nsStringDrawingUsesLineFragmentOrigin).size.height)
			if height > 0 && height < result.size.height {
				result.origin.y += math.Floor((result.size.height - height) / 2)
				result.size.height = height
			}
			return result
		}},
	)
})

// badgeFieldClass is GKBadgeField, a text field that centers its text
// vertically.
var badgeFieldClass = sync.OnceValue(func() id {
	centeredTextFieldCellClass()
	return defineClass("GKBadgeField", "NSTextField", nil,
		method{"+cellClass", "o:", func(id) uintptr {
			return uintptr(centeredTextFieldCellClass())
		}},
	)
})

// ---- Batches ----

// BeginBatch starts a group of frame changes. AppKit draws once per display
// cycle, so it needs no group.
func (platform) BeginBatch() {
}

// EndBatch ends a group of frame changes.
func (platform) EndBatch() {
}

// SetReceiver sets the receiver of the events of the view. A nil receiver
// stops the events.
func (view *nativeView) SetReceiver(receiver component.EventReceiver) {
	view.receiver = receiver
}

// HasReceiver reports whether the view reports its events to a receiver.
func (view *nativeView) HasReceiver() bool {
	return view.receiver != nil
}
