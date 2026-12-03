//go:build darwin && cgo

package cocoa

import (
	"math"
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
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
	if object.isKindOfClass(classNSControl) {
		nsControl{object}.setTarget(0)
	}
	if object.isKindOfClass(classNSTextField) {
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
	if content.respondsToSelector(selGkContentView) {
		content = asView(id(objc.SendO(content.id, selGkContentView)))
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
		top = parent.bounds().Size.Height - float64(y) - float64(height)
	}
	object.setFrame(objc.MakeRect(float64(x), top, float64(width), float64(height)))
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
	if view.isKindOfClass(classNSControl) {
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
	switch objc.Bound(object.id).(type) {
	case *textArea:
		size = nsSize{Width: 200, Height: 96}
	case *radioGroup:
		return view.radioGroupPreferredSize()
	case *tabs, *scrollView:
		size = nsSize{Width: 320, Height: 240}
	default:
		size = object.fittingSize()
	}
	return int(math.Ceil(size.Width)), int(math.Ceil(size.Height))
}

// FramebufferSize returns the size of the view in device pixels.
func (view *nativeView) FramebufferSize() (width, height int) {
	object := asView(view.object)
	scale := 1.0
	if window := object.window(); !window.isNil() {
		scale = objc.SendD(window.id, selBackingScaleFactor)
	}
	size := object.bounds().Size
	return int(math.Ceil(size.Width * scale)), int(math.Ceil(size.Height * scale))
}

// ---- Layout view ----

// layoutViewClass is GKLayoutView, a view with flipped coordinates that the
// component layer places its views in.
var layoutViewClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKLayoutView", "NSView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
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
	defer objc.AutoreleasePool()()
	label := labelWithString(text)
	label.retain()
	return componentView(win.adoptNewView(label.nsView))
}

// CurrentText returns the text that the view shows.
func (view *nativeView) CurrentText() string {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	switch state := objc.Bound(object.id).(type) {
	case *textArea:
		return state.editor.string()
	case *section:
		return state.title
	}
	if object.isKindOfClass(classNSButton) {
		return nsButton{nsControl{object}}.title()
	}
	if object.respondsToSelector(selStringValue) {
		return nsControl{object}.stringValue()
	}
	return ""
}

func (view *nativeView) SetText(text string) {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	switch state := objc.Bound(object.id).(type) {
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
	case object.isKindOfClass(classNSButton):
		nsButton{nsControl{object}}.setTitle(text)
	case object.respondsToSelector(selSetStringValue):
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

// pushButton is the state of GKPushButton. This push button draws a spinner in
// place of its content while it is busy. It keeps a badge on its top trailing
// corner. Its bezel can grow when its frame is taller than one line.
type pushButton struct {
	isBusy, isStacked bool
	spinner           nsProgressIndicator
	badge             nsTextField
}

// pushButtonOf returns the state of a push button, or nil while AppKit
// makes the button.
func pushButtonOf(button id) *pushButton {
	state, _ := objc.Bound(button).(*pushButton)
	return state
}

// managesBezel reports whether the button uses one of the two bezels that it
// changes between. These are the rounded bezel of one line and the bezel that
// can grow.
func managesBezel(button nsButton) bool {
	style := button.bezelStyle()
	return button.isBordered() && (style == nsBezelStyleRounded || style == nsBezelStyleRegularSquare)
}

// roundedSize returns the fitting size of a button with the rounded bezel.
func roundedSize(button nsButton) nsSize {
	style := button.bezelStyle()
	if style == nsBezelStyleRounded {
		return objc.SuperSendS(button.id, classNSButton, selFittingSize)
	}
	button.setBezelStyle(nsBezelStyleRounded)
	size := objc.SuperSendS(button.id, classNSButton, selFittingSize)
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
	if p.isStacked || button.frame().Size.Height > roundedSize(button).Height+1 {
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
		p.spinner.setFrame(objc.MakeRect(math.Round(bounds.Size.Width/2-8), math.Round(bounds.Size.Height/2-8), 16, 16))
	}
	if p.badge.isNil() {
		return
	}
	text := objc.SendS(id(objc.SendO(p.badge.id, selAttributedStringValue)), selSize)
	width := max(badgeHeight, math.Ceil(text.Width)+10)
	x := bounds.Size.Width - width/2 - 4
	if objc.SendO(button.id, selUserInterfaceLayoutDirection) == nsUserInterfaceLayoutDirectionRightToLeft {
		x = -width/2 + 4
	}
	top := -badgeHeight/2 + 2.0
	y := top
	if !button.isFlipped() {
		y = bounds.Size.Height - top - badgeHeight
	}
	p.badge.setFrame(objc.MakeRect(math.Round(x), math.Round(y), width, badgeHeight))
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
		spinner := nsProgressIndicator{newView(classNSProgressIndicator, objc.MakeRect(0, 0, 16, 16))}
		objc.SendVO(spinner.id, selSetStyle, nsProgressIndicatorStyleSpinning)
		objc.SendVO(spinner.id, selSetControlSize, nsControlSizeSmall)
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
	return objc.DefineClass("GKPushButtonCell", "NSButtonCell", nil,
		objc.Method{Selector: "drawTitle:withFrame:inView:", Shape: "r:oro", Function: func(self id, title uintptr, frame nsRect, view uintptr) nsRect {
			if isBusy(view) {
				return frame
			}
			return objc.SuperSendRORO(self, classNSButtonCell, selDrawTitleWithFrameInView, title,
				frame, view)
		}},
		objc.Method{Selector: "drawImage:withFrame:inView:", Shape: "v:oro", Function: func(self id, image uintptr, frame nsRect, view uintptr) {
			if !isBusy(view) {
				objc.SuperSendVORO(self, classNSButtonCell, selDrawImageWithFrameInView, image, frame,
					view)
			}
		}},
	)
})

var pushButtonClass = sync.OnceValue(func() id {
	pushButtonCellClass()
	super := classNSButton
	return objc.DefineClass("GKPushButton", "NSButton", nil,
		objc.Method{Selector: "+cellClass", Shape: "o:", Function: func(id) uintptr {
			return uintptr(pushButtonCellClass())
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			button := nsButton{nsControl{asView(self)}}
			state := pushButtonOf(self)
			if !button.isBordered() {
				size := objc.SuperSendS(self, super, selFittingSize)
				return nsSize{Width: math.Ceil(size.Width + 24), Height: max(math.Ceil(size.Height+10), 28)}
			}
			isStacked := state != nil && state.isStacked
			if managesBezel(button) && !isStacked {
				return roundedSize(button)
			}
			size := objc.SuperSendS(self, super, selFittingSize)
			if isStacked {
				size.Width += 16
				size.Height += 12
			}
			return size
		}},
		objc.Method{Selector: "setFrameSize:", Shape: "v:s", Function: func(self id, size nsSize) {
			objc.SuperSendVS(self, super, selSetFrameSize, size)
			if state := pushButtonOf(self); state != nil {
				button := nsButton{nsControl{asView(self)}}
				state.updateBezel(button)
				state.placeAccessories(button)
			}
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, super, selLayout)
			if state := pushButtonOf(self); state != nil {
				state.placeAccessories(nsButton{nsControl{asView(self)}})
			}
		}},
		// A style can remove the bezel and fill the button with a color.
		// AppKit draws no pressed state for it, so the button lightens the
		// fill while the mouse is down.
		objc.Method{Selector: "mouseDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			button := nsButton{nsControl{asView(self)}}
			var fill uintptr
			if !button.isBordered() {
				fill = objc.SendO(button.layer().id, selBackgroundColor)
			}
			if fill == 0 {
				objc.SuperSendVO(self, super, selMouseDown, event)
				return
			}
			color := nsColor{nsObject{id(objc.SendOO(classNSColor, selColorWithCGColor, fill))}}
			color.retain()
			defer color.release()
			pressed := nsColor{nsObject{id(objc.SendOD(color.id, selHighlightWithLevel, 0.3))}}
			button.layer().setBackgroundColor(pressed)
			// NSButton tracks the mouse until it goes up.
			objc.SuperSendVO(self, super, selMouseDown, event)
			button.layer().setBackgroundColor(color)
		}},
	)
})

func (win *nativeWindow) NewButton(text string) component.NativeView {
	defer objc.AutoreleasePool()()
	button := nsButton{nsControl{nsView{nsResponder{nsObject{id(objc.SendOOOO(pushButtonClass(),
		selButtonWithTitleTargetAction, uintptr(newString(text).id), 0, 0))}}}}}
	button.retain()
	objc.Bind(button.id, &pushButton{})
	if button.respondsToSelector(selSetClipsToBounds) {
		objc.SendVO(button.id, selSetClipsToBounds, boolArgument(false))
	}
	target := newControlTarget(button.id, button.nsControl, constantEvent(component.ClickEvent{}))
	return componentView(win.adoptControl(button.nsView, target))
}

func (view *nativeView) ConfigureButton(source ui.IconSource, placement, role int, shortcut ui.Shortcut) {
	defer objc.AutoreleasePool()()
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
	objc.SendVO(button.id, selSetImagePosition, uintptr(position))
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
	objc.SendVO(button.id, selSetKeyEquivalentModifierMask, uintptr(modifiers))
	button.setHasDestructiveAction(role == 3)
	var tint, bezel nsColor
	if role == 3 {
		tint = namedColor("systemRedColor")
	}
	if role == 1 {
		bezel = namedColor("controlAccentColor")
	}
	objc.SendVO(button.id, selSetContentTintColor, uintptr(tint.id))
	objc.SendVO(button.id, selSetBezelColor, uintptr(bezel.id))
	if state := pushButtonOf(button.id); state != nil {
		state.isStacked = !icon.isNil() && (placement == 2 || placement == 3)
		state.updateBezel(button)
	}
}

func (view *nativeView) SetButtonBusy(isBusy bool) {
	defer objc.AutoreleasePool()()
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
	defer objc.AutoreleasePool()()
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
	objc.SendVO(element, selSetAccessibilityValueDescription, value)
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
	objc.SendVO(button.id, selSetAttributedTitle, uintptr(newAttributedString(button.title(), attributes).id))
	button.setBordered(false)
	button.setAlignment(nsTextAlignmentLeft)
}

var linkButtonClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKLinkButton", "NSButton", nil)
})

func (win *nativeWindow) NewLink(text, url string) component.NativeView {
	defer objc.AutoreleasePool()()
	button := nsButton{nsControl{newView(linkButtonClass(), nsRect{})}}
	state := &link{url: url}
	objc.Bind(button.id, state)
	button.setTitle(text)
	state.style(button)
	target := newControlTarget(button.id, button.nsControl, constantEvent(component.ClickEvent{}))
	return componentView(win.adoptControl(button.nsView, target))
}

func (view *nativeView) LinkURL() string {
	if state, ok := objc.Bound(view.object).(*link); ok {
		return state.url
	}
	return ""
}

func (view *nativeView) SetLinkURL(url string) {
	if state, ok := objc.Bound(view.object).(*link); ok {
		state.url = url
	}
}

func (view *nativeView) ConfigureLink(isVisited bool, source ui.IconSource) {
	state, ok := objc.Bound(view.object).(*link)
	if !ok {
		return
	}
	defer objc.AutoreleasePool()()
	button := nsButton{nsControl{asView(view.object)}}
	state.isVisited = isVisited
	icon := iconImage(source, 13)
	defer icon.release()
	button.setImage(icon)
	position := nsNoImage
	if !icon.isNil() {
		position = nsImageLeading
	}
	objc.SendVO(button.id, selSetImagePosition, uintptr(position))
	state.style(button)
	button.setAccessibilityRole("NSAccessibilityLinkRole")
}

// ---- Text fields ----

// textField is the state of GKTextField. This text field draws a prefix and a
// suffix outside its editable area. It keeps the selection that the program
// sets while the field does not edit.
type textField struct {
	prefix, suffix   string
	hasSpellCheck    bool
	pendingSelection nsRange
}

// affixCellClass is GKAffixCell, the cell of GKTextField, which draws the
// prefix and the suffix of its field.
var affixCellClass = sync.OnceValue(func() id {
	super := classNSTextFieldCell
	// affixes returns the prefix and the suffix of the field of a cell.
	affixes := func(cell id) (prefix, suffix string) {
		if state, ok := objc.Bound(id(objc.SendO(cell, selControlView))).(*textField); ok {
			return state.prefix, state.suffix
		}
		return "", ""
	}
	attributes := func(cell id) nsDictionary {
		font := nsFont{nsObject{id(objc.SendO(cell, selFont))}}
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
		return math.Ceil(newString(affix).sizeWithAttributes(attributes(cell)).Width) + 2
	}
	inset := func(cell id, rect nsRect) nsRect {
		prefix, suffix := affixes(cell)
		left, right := affixWidth(cell, prefix), affixWidth(cell, suffix)
		rect.Origin.X += left
		rect.Size.Width = max(0, rect.Size.Width-left-right)
		return rect
	}
	return objc.DefineClass("GKAffixCell", "NSTextFieldCell", nil,
		objc.Method{Selector: "drawingRectForBounds:", Shape: "r:r", Function: func(self id, rect nsRect) nsRect {
			return inset(self, objc.SuperSendRR(self, super, selDrawingRectForBounds, rect))
		}},
		objc.Method{Selector: "editWithFrame:inView:editor:delegate:event:", Shape: "v:roooo", Function: func(self id, rect nsRect, view, editor, delegate, event uintptr) {
			objc.SuperSendVROOOO(self, super, selEditWithFrameInViewEditorDelegateEvent, inset(self, rect),
				view, editor, delegate, event)
		}},
		objc.Method{Selector: "selectWithFrame:inView:editor:delegate:start:length:", Shape: "v:rooooo", Function: func(self id, rect nsRect, view, editor, delegate, start, length uintptr) {
			objc.SuperSendVROOOOO(self, super, selSelectWithFrameInViewEditorDelegateStartLength,
				inset(self, rect), view, editor, delegate, start, length)
		}},
		objc.Method{Selector: "drawInteriorWithFrame:inView:", Shape: "v:ro", Function: func(self id, frame nsRect, view uintptr) {
			text := objc.SuperSendRR(self, super, selDrawingRectForBounds, frame)
			prefix, suffix := affixes(self)
			attributes := attributes(self)
			height := newString("X").sizeWithAttributes(attributes).Height
			y := text.Origin.Y + text.Size.Height/2 - height/2
			if prefix != "" {
				newString(prefix).drawAtPoint(nsPoint{X: text.Origin.X, Y: y}, attributes)
			}
			if suffix != "" {
				x := text.Origin.X + text.Size.Width - affixWidth(self, suffix) + 2
				newString(suffix).drawAtPoint(nsPoint{X: x, Y: y}, attributes)
			}
			objc.SuperSendVRO(self, super, selDrawInteriorWithFrameInView, frame, view)
		}},
	)
})

var textFieldClass = sync.OnceValue(func() id {
	affixCellClass()
	return objc.DefineClass("GKTextField", "NSTextField", nil,
		objc.Method{Selector: "+cellClass", Shape: "o:", Function: func(id) uintptr {
			return uintptr(affixCellClass())
		}},
	)
})

func (win *nativeWindow) NewTextField() component.NativeView {
	defer objc.AutoreleasePool()()
	field := nsTextField{nsControl{newView(textFieldClass(), nsRect{})}}
	objc.Bind(field.id, &textField{pendingSelection: nsRange{Location: nsNotFound}})
	target := newControlTarget(field.id, field.nsControl, constantEvent(component.SubmitEvent{}))
	field.setDelegate(target)
	return componentView(win.adoptControl(field.nsView, target))
}

func (view *nativeView) ConfigureTextField(isReadOnly bool, maximumLength, purpose, alignment int,
	prefix, suffix string, hasSpellCheck bool) {
	state, ok := objc.Bound(view.object).(*textField)
	if !ok {
		return
	}
	defer objc.AutoreleasePool()()
	field := nsTextField{nsControl{asView(view.object)}}
	field.setEditable(!isReadOnly)
	field.setSelectable(true)
	field.setAlignment(textAlignment(alignment))
	state.prefix, state.suffix, state.hasSpellCheck = prefix, suffix, hasSpellCheck
	if field.respondsToSelector(selSetContentType) {
		contentTypes := [...]string{"", "name", "username", "emailAddress", "URL", "telephoneNumber"}
		var contentType uintptr
		if purpose > 0 && purpose < len(contentTypes) {
			contentType = uintptr(newString(contentTypes[purpose]).id)
		}
		objc.SendVO(field.id, selSetContentType, contentType)
	}
	if editor := id(objc.SendO(field.id, selCurrentEditor)); editor != 0 &&
		(nsObject{editor}).isKindOfClass(classNSTextView) {
		objc.SendVO(editor, selSetContinuousSpellCheckingEnabled, boolArgument(hasSpellCheck))
		objc.SendVO(editor, selSetEditable, boolArgument(!isReadOnly))
	}
	field.setNeedsDisplay()
}

// beginEditing gives the field editor of a text field the spell checking and
// the pending selection of the field.
func (t *textField) beginEditing(editor id) {
	objc.SendVO(editor, selSetContinuousSpellCheckingEnabled, boolArgument(t.hasSpellCheck))
	if t.pendingSelection.Location != nsNotFound {
		objc.SendVN(editor, selSetSelectedRange, t.pendingSelection)
	}
}

func (view *nativeView) PlaceholderText() string {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	switch {
	case objc.Bound(object.id) != nil && isTextArea(object.id):
		return objc.Bound(object.id).(*textArea).placeholder
	case object.isKindOfClass(classNSTextField):
		return nsString{nsObject{id(objc.SendO(object.id, selPlaceholderString))}}.goString()
	}
	return ""
}

func (view *nativeView) SetPlaceholder(text string) {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	if state, ok := objc.Bound(object.id).(*textArea); ok {
		state.placeholder = text
	} else if object.isKindOfClass(classNSTextField) {
		nsTextField{nsControl{object}}.setPlaceholderString(text)
	}
}

// isTextArea reports whether an object is a text area.
func isTextArea(object id) bool {
	_, ok := objc.Bound(object).(*textArea)
	return ok
}

// TextSelection returns the selection in UTF-16 code units.
func (view *nativeView) TextSelection() (start, length int) {
	object := view.object
	var selection nsRange
	switch state := objc.Bound(object).(type) {
	case *textArea:
		selection = state.editor.selectedRange()
	case *textField:
		if editor := id(objc.SendO(object, selCurrentEditor)); editor != 0 {
			selection = objc.SendN(editor, selSelectedRange)
		} else if state.pendingSelection.Location != nsNotFound {
			selection = state.pendingSelection
		}
	}
	return int(selection.Location), int(selection.Length)
}

// clampedRange returns the range from start of length within a text of a
// length in UTF-16 code units.
func clampedRange(start, length, total int) nsRange {
	location := min(max(0, start), total)
	return nsRange{Location: uint(location), Length: uint(min(max(0, length), total-location))}
}

func (view *nativeView) SetTextSelection(start, length int) {
	defer objc.AutoreleasePool()()
	object := view.object
	switch state := objc.Bound(object).(type) {
	case *textArea:
		total := newString(state.editor.string()).length()
		state.editor.setSelectedRange(clampedRange(start, length, total))
	case *textField:
		total := newString(nsControl{asView(object)}.stringValue()).length()
		state.pendingSelection = clampedRange(start, length, total)
		if editor := id(objc.SendO(object, selCurrentEditor)); editor != 0 {
			objc.SendVN(editor, selSetSelectedRange, state.pendingSelection)
		}
	}
}

// ---- Text areas ----

// nsTextView is NSTextView.
type nsTextView struct {
	nsView
}

func (t nsTextView) string() string {
	return nsString{nsObject{id(objc.SendO(t.id, selString))}}.goString()
}

func (t nsTextView) setString(text string) {
	objc.SendVO(t.id, selSetString, uintptr(newString(text).id))
}

func (t nsTextView) isEditable() bool {
	return objc.SendB(t.id, selIsEditable)
}

func (t nsTextView) setEditable(editable bool) {
	objc.SendVO(t.id, selSetEditable, boolArgument(editable))
}

func (t nsTextView) selectedRange() nsRange {
	return objc.SendN(t.id, selSelectedRange)
}

func (t nsTextView) setSelectedRange(selection nsRange) {
	objc.SendVN(t.id, selSetSelectedRange, selection)
}

func (t nsTextView) textContainer() id {
	return id(objc.SendO(t.id, selTextContainer))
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
	return objc.DefineClass("GKTextArea", "NSScrollView", []string{"NSTextViewDelegate"},
		objc.Method{Selector: "dealloc", Shape: "v:", Function: func(self id) {
			if state, ok := objc.Bound(self).(*textArea); ok {
				objc.SendVO(state.editor.id, selSetDelegate, 0)
			}
			objc.Unbind(self)
			objc.SuperSendV(self, classNSScrollView, selDealloc)
		}},
		objc.Method{Selector: "textDidChange:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromView(self, component.TextChangeEvent{})
		}},
		objc.Method{Selector: "textView:shouldChangeTextInRange:replacementString:", Shape: "b:ono", Function: func(self id, textView uintptr, replaced nsRange, text uintptr) bool {
			state := objc.Bound(self).(*textArea)
			if state.maximumLength <= 0 || text == 0 {
				return true
			}
			current := nsTextView{asView(id(textView))}
			length := newString(current.string()).length() - int(replaced.Length) +
				(nsString{nsObject{id(text)}}).length()
			return length <= state.maximumLength
		}},
		objc.Method{Selector: "textView:doCommandBySelector:", Shape: "b:oo", Function: func(self id, textView, command uintptr) bool {
			if !objc.Bound(self).(*textArea).tabMovesFocus {
				return false
			}
			window := asView(id(textView)).window()
			switch sel(command) {
			case selInsertTab:
				objc.SendVO(window.id, selSelectNextKeyView, 0)
				return true
			case selInsertBacktab:
				objc.SendVO(window.id, selSelectPreviousKeyView, 0)
				return true
			}
			return false
		}},
	)
})

func (win *nativeWindow) NewTextArea(text, placeholder string, readOnly, wrap bool) component.NativeView {
	defer objc.AutoreleasePool()()
	const nsBezelBorder = 2
	scroll := newView(textAreaClass(), objc.MakeRect(0, 0, 200, 96))
	objc.SendVO(scroll.id, selSetHasVerticalScroller, boolArgument(true))
	objc.SendVO(scroll.id, selSetHasHorizontalScroller, boolArgument(!wrap))
	objc.SendVO(scroll.id, selSetBorderType, nsBezelBorder)
	editor := nsTextView{newView(classNSTextView, nsRect{})}
	editor.autorelease()
	objc.Bind(scroll.id, &textArea{editor: editor, placeholder: placeholder})
	editor.setString(text)
	editor.setEditable(!readOnly)
	objc.SendVO(editor.id, selSetDelegate, uintptr(scroll.id))
	objc.SendVO(editor.id, selSetVerticallyResizable, boolArgument(true))
	objc.SendVO(editor.id, selSetHorizontallyResizable, boolArgument(!wrap))
	objc.SendVO(editor.textContainer(), selSetWidthTracksTextView, boolArgument(wrap))
	objc.SendVO(scroll.id, selSetDocumentView, uintptr(editor.id))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) IsReadOnly() bool {
	state, ok := objc.Bound(view.object).(*textArea)
	return ok && !state.editor.isEditable()
}

func (view *nativeView) SetReadOnly(readOnly bool) {
	if state, ok := objc.Bound(view.object).(*textArea); ok {
		state.editor.setEditable(!readOnly)
	}
}

func (view *nativeView) ConfigureTextArea(wrap, maximumLength int, tabMovesFocus, hasSpellCheck bool) {
	state, ok := objc.Bound(view.object).(*textArea)
	if !ok {
		return
	}
	scroll := view.object
	editor := state.editor
	state.maximumLength, state.tabMovesFocus = maximumLength, tabMovesFocus
	objc.SendVO(editor.id, selSetContinuousSpellCheckingEnabled, boolArgument(hasSpellCheck))
	wraps := wrap != 0
	objc.SendVO(scroll, selSetHasHorizontalScroller, boolArgument(!wraps))
	objc.SendVO(editor.id, selSetHorizontallyResizable, boolArgument(!wraps))
	container := editor.textContainer()
	objc.SendVO(container, selSetWidthTracksTextView, boolArgument(wraps))
	const (
		nsLineBreakByWordWrapping = 0
		nsLineBreakByCharWrapping = 1
	)
	lineBreak := nsLineBreakByWordWrapping
	if wrap == 2 {
		lineBreak = nsLineBreakByCharWrapping
	}
	objc.SendVO(container, selSetLineBreakMode, uintptr(lineBreak))
	unbounded := nsSize{Width: math.MaxFloat64, Height: math.MaxFloat64}
	if wraps {
		width := objc.SendS(scroll, selContentSize).Width
		objc.SendVS(container, selSetContainerSize, nsSize{Width: width, Height: math.MaxFloat64})
		editor.setFrameSize(nsSize{Width: width, Height: editor.frame().Size.Height})
	} else {
		objc.SendVS(container, selSetContainerSize, unbounded)
		objc.SendVS(editor.id, selSetMaxSize, unbounded)
	}
}

// ---- Check boxes ----

// The states of a check box.
const nsControlStateValueMixed = -1

func (win *nativeWindow) NewCheckBox(text string, checked bool) component.NativeView {
	defer objc.AutoreleasePool()()
	box := nsButton{nsControl{nsView{nsResponder{nsObject{id(objc.SendOOOO(classNSButton,
		selCheckboxWithTitleTargetAction, uintptr(newString(text).id), 0, 0))}}}}}
	box.retain()
	box.setState(stateValue(checked))
	target := newControlTarget(box.id, box.nsControl, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(box.nsView, target))
}

// IsChecked reports whether a check box or a toggle button is on.
func (view *nativeView) IsChecked() bool {
	object := asView(view.object)
	return object.isKindOfClass(classNSButton) && nsControl{object}.state() == nsControlStateValueOn
}

func (view *nativeView) SetChecked(checked bool) {
	if object := asView(view.object); object.isKindOfClass(classNSButton) {
		nsControl{object}.setState(stateValue(checked))
	}
}

func (view *nativeView) ConfigureCheckBox(allowsMixed bool, state int, isLabelBefore bool, text, description string) {
	defer objc.AutoreleasePool()()
	box := nsButton{nsControl{asView(view.object)}}
	objc.SendVO(box.id, selSetAllowsMixedState, boolArgument(allowsMixed))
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
	objc.SendVO(box.id, selSetImagePosition, uintptr(position))
	var help uintptr
	if description != "" {
		title := newMutableAttributedString()
		title.appendAttributedString(newAttributedString(text, nsDictionary{}))
		title.appendAttributedString(newAttributedString("\n"+description, newDictionary(
			[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSFontAttributeName").id},
			[]id{namedColor("secondaryLabelColor").id, systemFontOfSize(smallSystemFontSize()).id})))
		objc.SendVO(box.id, selSetAttributedTitle, uintptr(title.id))
		help = uintptr(newString(description).id)
	} else {
		box.setTitle(text)
	}
	objc.SendVO(box.id, selSetAccessibilityHelp, help)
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
	button := nsButton{nsControl{nsView{nsResponder{nsObject{id(objc.SendOOOO(classNSButton,
		selRadioButtonWithTitleTargetAction, uintptr(newString(title).id), uintptr(group.id),
		uintptr(selSelect)))}}}}}
	objc.SendVO(button.id, selSetTag, uintptr(len(r.buttons)))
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
	return objc.DefineClass("GKRadioGroup", "NSView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, classNSView, selLayout)
			state := objc.Bound(self).(*radioGroup)
			width := asView(self).bounds().Size.Width
			y := 0.0
			if !state.title.isNil() && !state.title.isHidden() {
				state.title.setFrame(objc.MakeRect(0, 0, width, 18))
				y = 22
			}
			x := 0.0
			for _, button := range state.buttons {
				if state.isHorizontal {
					buttonWidth := button.fittingSize().Width
					button.setFrame(objc.MakeRect(x, y, buttonWidth, 22))
					x += buttonWidth + 12
				} else {
					button.setFrame(objc.MakeRect(0, y, width, 22))
					y += 24
				}
			}
		}},
		objc.Method{Selector: "select:", Shape: "v:o", Function: func(self id, sender uintptr) {
			objc.Bound(self).(*radioGroup).setSelected(int(objc.SendO(id(sender), selTag)))
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

func (win *nativeWindow) NewRadioGroup() component.NativeView {
	group := newView(radioGroupClass(), objc.MakeRect(0, 0, 160, 24))
	objc.Bind(group.id, &radioGroup{})
	return componentView(win.adoptNewView(group))
}

func (win *nativeWindow) NewSelect() component.NativeView {
	popup := nsControl{nsView{nsResponder{nsObject{id(objc.SendORO(id(objc.SendO(classNSPopUpButton,
		selAlloc)), selInitWithFramePullsDown, nsRect{}, 0))}}}}
	target := newControlTarget(popup.id, popup, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(popup.nsView, target))
}

// AddSelectionItem adds an item to a radio group or a select.
func (view *nativeView) AddSelectionItem(text string) {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	if state, ok := objc.Bound(object.id).(*radioGroup); ok {
		state.addItem(object, text)
	} else if object.isKindOfClass(classNSPopUpButton) {
		objc.SendVO(object.id, selAddItemWithTitle, uintptr(newString(text).id))
	}
}

// SelectionIndex returns the index of the selected item, or -1.
func (view *nativeView) SelectionIndex() int {
	object := asView(view.object)
	if state, ok := objc.Bound(object.id).(*radioGroup); ok {
		return state.selected
	}
	if object.isKindOfClass(classNSPopUpButton) {
		return int(objc.SendO(object.id, selIndexOfSelectedItem))
	}
	return -1
}

func (view *nativeView) SetSelectionIndex(index int) {
	object := asView(view.object)
	if state, ok := objc.Bound(object.id).(*radioGroup); ok {
		state.setSelected(index)
	} else if object.isKindOfClass(classNSPopUpButton) {
		objc.SendVO(object.id, selSelectItemAtIndex, uintptr(index))
	}
}

// SetChoices replaces the items of a radio group or a select, and keeps the
// selected index when it is still an item.
func (view *nativeView) SetChoices(choices []ui.Choice) {
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	if state, ok := objc.Bound(object.id).(*radioGroup); ok {
		selected := state.selected
		state.rebuild(object, choices)
		if selected >= len(choices) {
			selected = -1
		}
		state.setSelected(selected)
		return
	}
	if !object.isKindOfClass(classNSPopUpButton) {
		return
	}
	popup := object.id
	selected := int(objc.SendO(popup, selIndexOfSelectedItem))
	objc.SendVO(popup, selSetAutoenablesItems, boolArgument(false))
	objc.SendV(popup, selRemoveAllItems)
	for _, choice := range choices {
		// An empty title, then the title, keeps AppKit from merging items
		// with the same title.
		objc.SendVO(popup, selAddItemWithTitle, uintptr(newString("").id))
		item := id(objc.SendO(popup, selLastItem))
		objc.SendVO(item, selSetTitle, uintptr(newString(choice.Text).id))
		objc.SendVO(item, selSetEnabled, boolArgument(choice.Enabled))
	}
	if selected >= 0 && selected < len(choices) {
		objc.SendVO(popup, selSelectItemAtIndex, uintptr(selected))
	} else {
		objc.SendVO(popup, selSelectItem, 0)
	}
}

func (view *nativeView) ConfigureRadioGroup(isHorizontal bool, label string) {
	state, ok := objc.Bound(view.object).(*radioGroup)
	if !ok {
		return
	}
	defer objc.AutoreleasePool()()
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
	objc.SendVO(group.id, selSetAccessibilityLabel, accessibilityLabel)
	group.setAccessibilityRole("NSAccessibilityRadioGroupRole")
	group.setNeedsLayout()
}

// radioGroupPreferredSize returns the size that the title and the buttons of
// a radio group need.
func (view *nativeView) radioGroupPreferredSize() (width, height int) {
	state := objc.Bound(view.object).(*radioGroup)
	title := 0.0
	if !state.title.isNil() && !state.title.isHidden() {
		title = 22
	}
	if state.isHorizontal {
		total := 0.0
		for _, button := range state.buttons {
			total += button.fittingSize().Width + 12
		}
		return int(math.Ceil(max(120, total))), int(math.Ceil(24 + title))
	}
	widest := 120.0
	for _, button := range state.buttons {
		widest = max(widest, button.fittingSize().Width)
	}
	return int(math.Ceil(widest)), int(math.Ceil(max(24, float64(len(state.buttons))*24) + title))
}

func (view *nativeView) ConfigureSelect(placeholder string, popupWidth int) {
	defer objc.AutoreleasePool()()
	popup := view.object
	var value uintptr
	if placeholder != "" {
		value = uintptr(newString(placeholder).id)
	}
	objc.SendVO(popup, selSetAccessibilityPlaceholderValue, value)
	objc.SendVD(id(objc.SendO(popup, selMenu)), selSetMinimumWidth, float64(max(0, popupWidth)))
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
	objc.SendVO(slider.id, selSetNumberOfTickMarks, uintptr(marks))
	objc.SendVO(slider.id, selSetAllowsTickMarkValuesOnly, boolArgument(step > 0 && snaps))
}

func (win *nativeWindow) NewSlider(minimum, maximum, value, step float64) component.NativeView {
	slider := nsControl{newView(classNSSlider, nsRect{})}
	objc.SendVD(slider.id, selSetMinValue, minimum)
	objc.SendVD(slider.id, selSetMaxValue, maximum)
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
	objc.SendVO(slider.id, selSetVertical, boolArgument(isVertical))
	setTickMarks(slider, minimum, maximum, frequency, snapsToTicks)
}

func (win *nativeWindow) NewProgressBar(value float64) component.NativeView {
	progress := nsProgressIndicator{newView(classNSProgressIndicator, nsRect{})}
	progress.setIndeterminate(false)
	progress.setMinValue(0)
	progress.setMaxValue(1)
	progress.setDoubleValue(value)
	return componentView(win.adoptNewView(progress.nsView))
}

func (view *nativeView) ProgressFraction() float64 {
	return objc.SendD(view.object, selDoubleValue)
}

func (view *nativeView) SetProgressValue(value float64) {
	nsProgressIndicator{asView(view.object)}.setDoubleValue(max(0, min(value, 1)))
}

func (view *nativeView) ConfigureProgress(isIndeterminate, isVertical bool, text string, condition int) {
	defer objc.AutoreleasePool()()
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
	objc.SendVD(progress.id, selSetFrameCenterRotation, rotation)
	setAccessibilityValueDescription(progress.id, text)
	progress.setToolTip(text)
	progress.setWantsLayer(true)
	objc.SendVO(progress.id, selSetLayerUsesCoreImageFilters, boolArgument(true))
	tints := [...]string{"", "systemGrayColor", "systemOrangeColor", "systemRedColor"}
	if condition <= 0 || condition >= len(tints) {
		objc.SendVO(progress.id, selSetContentFilters, uintptr(newArray().id))
		return
	}
	rgba := namedColor(tints[condition]).sRGBComponents()
	color := objc.SendODDD(classCIColor, selColorWithRedGreenBlue, rgba[0], rgba[1], rgba[2])
	filter := id(objc.SendOO(classCIFilter, selFilterWithName,
		uintptr(newString("CIColorMonochrome").id)))
	objc.SendV(filter, selSetDefaults)
	objc.SendVOO(filter, selSetValueForKey, color, uintptr(newString("inputColor").id))
	objc.SendVOO(filter, selSetValueForKey, uintptr(numberWithInteger(1).id),
		uintptr(newString("inputIntensity").id))
	objc.SendVO(progress.id, selSetContentFilters, uintptr(newArray(filter).id))
}

// ---- Activity indicators ----

// activityIndicator is the state of GKActivityIndicator, a spinner that
// remembers whether it runs.
type activityIndicator struct {
	isRunning bool
}

var activityIndicatorClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKActivityIndicator", "NSProgressIndicator", nil)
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
	objc.SendVO(activity.id, selSetStyle, nsProgressIndicatorStyleSpinning)
	state := &activityIndicator{}
	objc.Bind(activity.id, state)
	if running {
		state.setRunning(activity, true)
	}
	return componentView(win.adoptNewView(activity.nsView))
}

func (view *nativeView) IsActivityRunning() bool {
	state, ok := objc.Bound(view.object).(*activityIndicator)
	return ok && state.isRunning
}

func (view *nativeView) SetActivityRunning(running bool) {
	if state, ok := objc.Bound(view.object).(*activityIndicator); ok {
		state.setRunning(nsProgressIndicator{asView(view.object)}, running)
	}
}

func (view *nativeView) ConfigureActivity(size int, label string) {
	defer objc.AutoreleasePool()()
	activity := nsControl{asView(view.object)}
	activity.setControlSize(size)
	var value uintptr
	if label != "" {
		value = uintptr(newString(label).id)
	}
	objc.SendVO(activity.id, selSetAccessibilityLabel, value)
	activity.setToolTip(label)
	objc.SendV(activity.id, selSizeToFit)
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
	midX, midY := bounds.Origin.X+bounds.Size.Width/2, bounds.Origin.Y+bounds.Size.Height/2
	if s.isVertical {
		x := midX - thickness/2
		start, end := bounds.Origin.Y+inset, bounds.Origin.Y+bounds.Size.Height-inset
		if text.Width <= 0 {
			fillRect(objc.MakeRect(x, start, thickness, max(0, end-start)))
			return
		}
		gapStart, gapEnd := midY-text.Width/2-4, midY+text.Width/2+4
		fillRect(objc.MakeRect(x, start, thickness, max(0, gapStart-start)))
		fillRect(objc.MakeRect(x, gapEnd, thickness, max(0, end-gapEnd)))
		saveGraphicsState()
		transform := id(objc.SendO(classNSAffineTransform, selTransform))
		objc.SendVDD(transform, selTranslateXByYBy, midX+text.Height/2, midY-text.Width/2)
		objc.SendVD(transform, selRotateByDegrees, 90)
		objc.SendV(transform, selConcat)
		newString(s.label).drawAtPoint(nsPoint{}, separatorAttributes())
		restoreGraphicsState()
		return
	}
	y := midY - thickness/2
	start, end := bounds.Origin.X+inset, bounds.Origin.X+bounds.Size.Width-inset
	if text.Width <= 0 {
		fillRect(objc.MakeRect(start, y, max(0, end-start), thickness))
		return
	}
	gapStart, gapEnd := midX-text.Width/2-6, midX+text.Width/2+6
	fillRect(objc.MakeRect(start, y, max(0, gapStart-start), thickness))
	fillRect(objc.MakeRect(gapEnd, y, max(0, end-gapEnd), thickness))
	newString(s.label).drawAtPoint(nsPoint{X: gapStart + 6, Y: midY - text.Height/2}, separatorAttributes())
}

var separatorClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKSeparator", "NSView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			state := objc.Bound(self).(*separator)
			thickness := max(1, state.thickness)
			if state.label != "" {
				text := newString(state.label).sizeWithAttributes(separatorAttributes())
				if state.isVertical {
					return nsSize{Width: text.Height + 4, Height: text.Width + 24}
				}
				return nsSize{Width: text.Width + 24, Height: text.Height + 4}
			}
			if state.isVertical {
				return nsSize{Width: thickness, Height: 1}
			}
			return nsSize{Width: 1, Height: thickness}
		}},
		objc.Method{Selector: "accessibilityRole", Shape: "o:", Function: func(id) uintptr {
			return uintptr(constantString("NSAccessibilitySplitterRole").id)
		}},
		objc.Method{Selector: "isAccessibilityElement", Shape: "b:", Function: func(self id) bool {
			return objc.Bound(self).(*separator).label != ""
		}},
		objc.Method{Selector: "accessibilityLabel", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(newString(objc.Bound(self).(*separator).label).id)
		}},
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, _ nsRect) {
			objc.Bound(self).(*separator).draw(asView(self).bounds())
		}},
	)
})

// NewSeparator makes a separator. A direction of 1 is a vertical separator.
func (win *nativeWindow) NewSeparator(direction int) component.NativeView {
	line := newView(separatorClass(), nsRect{})
	objc.Bind(line.id, &separator{isVertical: direction == 1, thickness: 1})
	return componentView(win.adoptNewView(line))
}

func (view *nativeView) ConfigureSeparator(isVertical bool, label string, isInset bool, thickness int) {
	if state, ok := objc.Bound(view.object).(*separator); ok {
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
	if v.scaling != 2 && source.Width > 0 && source.Height > 0 {
		scaleX, scaleY := bounds.Size.Width/source.Width, bounds.Size.Height/source.Height
		scale := min(scaleX, scaleY)
		if v.scaling == 1 {
			scale = max(scaleX, scaleY)
		}
		destination.Size = nsSize{Width: source.Width * scale, Height: source.Height * scale}
		// The anchors are in the order of ui.Anchor: the center, then
		// clockwise from the top left corner.
		horizontal := [...]float64{0.5, 0, 0.5, 1, 0, 1, 0, 0.5, 1}
		vertical := [...]float64{0.5, 0, 0, 0, 0.5, 0.5, 1, 1, 1}
		anchor := v.alignment
		if anchor < 0 || anchor >= len(horizontal) {
			anchor = 0
		}
		destination.Origin.X = (bounds.Size.Width - destination.Size.Width) * horizontal[anchor]
		destination.Origin.Y = (bounds.Size.Height - destination.Size.Height) * vertical[anchor]
	}
	saveGraphicsState()
	interpolation := v.interpolation
	if interpolation == 0 {
		interpolation = nsImageInterpolationHigh
	}
	context := id(objc.SendO(classNSGraphicsContext, selCurrentContext))
	objc.SendVO(context, selSetImageInterpolation, uintptr(interpolation))
	objc.SendVR(classNSBezierPath, selClipRect, bounds)
	v.image.drawInRect(destination)
	restoreGraphicsState()
}

var imageViewClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKImageView", "NSView", nil,
		objc.Method{Selector: "dealloc", Shape: "v:", Function: func(self id) {
			if state, ok := objc.Bound(self).(*imageView); ok {
				state.image.release()
			}
			objc.Unbind(self)
			objc.SuperSendV(self, classNSView, selDealloc)
		}},
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			state := objc.Bound(self).(*imageView)
			if state.image.isNil() {
				return nsSize{}
			}
			size := state.image.size()
			return nsSize{Width: size.Width / state.sourceScale, Height: size.Height / state.sourceScale}
		}},
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, _ nsRect) {
			objc.Bound(self).(*imageView).draw(asView(self).bounds())
		}},
	)
})

func (win *nativeWindow) NewImageView(scaling int) component.NativeView {
	image := newView(imageViewClass(), nsRect{})
	objc.Bind(image.id, &imageView{scaling: scaling, sourceScale: 1})
	return componentView(win.adoptNewView(image))
}

// SetImagePixels shows RGBA pixels with rows of stride bytes. Empty pixels
// remove the image.
func (view *nativeView) SetImagePixels(pixels []byte, width, height, stride int) {
	state, ok := objc.Bound(view.object).(*imageView)
	if !ok || len(pixels) == 0 || width <= 0 || height <= 0 {
		return
	}
	defer objc.AutoreleasePool()()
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
	if state, ok := objc.Bound(view.object).(*imageView); ok {
		state.scaling = scaling
		asView(view.object).setNeedsDisplay()
	}
}

func (view *nativeView) ConfigureImage(alignment int, usesNearestPixels bool, alternative string, scale float64) {
	state, ok := objc.Bound(view.object).(*imageView)
	if !ok {
		return
	}
	defer objc.AutoreleasePool()()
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
	objc.SendVO(image.id, selSetAccessibilityElement, boolArgument(alternative != ""))
	image.setAccessibilityRole("NSAccessibilityImageRole")
	var label uintptr
	if alternative != "" {
		label = uintptr(newString(alternative).id)
	}
	objc.SendVO(image.id, selSetAccessibilityLabel, label)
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
	return objc.DefineClass("GKTabs", "NSTabView", []string{"NSTabViewDelegate"},
		objc.Method{Selector: "tabView:didSelectTabViewItem:", Shape: "v:oo", Function: func(self id, _, _ uintptr) {
			if !objc.Bound(self).(*tabs).isSelecting {
				sendFromView(self, component.ChangeEvent{})
			}
		}},
	)
})

func (win *nativeWindow) NewTabs() component.NativeView {
	tabView := newView(tabsClass(), objc.MakeRect(0, 0, 320, 240))
	objc.Bind(tabView.id, &tabs{})
	objc.SendVO(tabView.id, selSetDelegate, uintptr(tabView.id))
	return componentView(win.adoptNewView(tabView))
}

// AddTab adds a page with a title. It reports whether AppKit added the page.
func (view *nativeView) AddTab(title string, contentValue component.NativeView) bool {
	content, _ := contentValue.(*nativeView)
	if content == nil {
		return false
	}
	defer objc.AutoreleasePool()()
	item := id(objc.SendOO(id(objc.SendO(classNSTabViewItem, selAlloc)), selInitWithIdentifier, 0))
	(nsObject{item}).autorelease()
	objc.SendVO(item, selSetLabel, uintptr(newString(title).id))
	page := newLayoutView(nsRect{})
	page.autorelease()
	objc.SendVO(item, selSetView, uintptr(page.id))
	objc.SendVO(view.object, selAddTabViewItem, uintptr(item))
	child := asView(content.object)
	child.removeFromSuperview()
	page.addSubview(child)
	return true
}

func (view *nativeView) SelectedTab() int {
	tabView := view.object
	return int(objc.SendOO(tabView, selIndexOfTabViewItem, objc.SendO(tabView, selSelectedTabViewItem)))
}

// SelectTab selects the tab of an index without reporting it.
func (view *nativeView) SelectTab(index int) {
	state, ok := objc.Bound(view.object).(*tabs)
	if !ok || index < 0 || index >= int(objc.SendO(view.object, selNumberOfTabViewItems)) {
		return
	}
	state.isSelecting = true
	objc.SendVO(view.object, selSelectTabViewItemAtIndex, uintptr(index))
	state.isSelecting = false
}

// TabContentSize returns the size that the tab view gives to a page.
func (view *nativeView) TabContentSize() (width, height int) {
	item := id(objc.SendO(view.object, selSelectedTabViewItem))
	size := asView(id(objc.SendO(item, selView))).bounds().Size
	return int(math.Floor(size.Width)), int(math.Floor(size.Height))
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
	objc.SendVO(view.object, selSetTabViewType, uintptr(types[placement]))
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
		objc.SendVO(s.header.id, selSetAttributedTitle, uintptr(newAttributedString(title, nsDictionary{}).id))
		s.header.setTitle(title)
		return
	}
	value := newMutableAttributedString()
	value.appendAttributedString(newAttributedString(title, nsDictionary{}))
	value.appendAttributedString(newAttributedString("  "+s.subtitle, newDictionary(
		[]id{constantString("NSForegroundColorAttributeName").id, constantString("NSFontAttributeName").id},
		[]id{namedColor("secondaryLabelColor").id, systemFontOfSize(smallSystemFontSize()).id})))
	objc.SendVO(s.header.id, selSetAttributedTitle, uintptr(value.id))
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
		asView(id(objc.SendO(body.id, selAnimator))).setAlphaValue(target)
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
	return objc.DefineClass("GKSection", "NSView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "gkContentView", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*section).body.id)
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, classNSView, selLayout)
			state := objc.Bound(self).(*section)
			bounds := asView(self).bounds()
			state.header.setFrame(objc.MakeRect(0, 0, bounds.Size.Width, sectionHeaderHeight))
			if !state.badge.isNil() {
				badge := state.badge.fittingSize()
				state.badge.setFrame(objc.MakeRect(bounds.Size.Width-badge.Width-12, (sectionHeaderHeight-badge.Height)/2,
					badge.Width+4, badge.Height))
			}
			state.body.setFrame(objc.MakeRect(0, sectionHeaderHeight, bounds.Size.Width,
				max(0, bounds.Size.Height-sectionHeaderHeight)))
		}},
		objc.Method{Selector: "toggle:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*section)
			state.setExpanded(asView(self), !state.isExpanded)
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

func (win *nativeWindow) NewSection(title string, expanded bool) component.NativeView {
	defer objc.AutoreleasePool()()
	const nsBezelStyleAccessoryBarAction = 12
	view := newView(sectionClass(), objc.MakeRect(0, 0, 160, sectionHeaderHeight))
	state := &section{title: title, header: buttonWithTitle("", view.id, selToggle),
		body: newLayoutView(nsRect{})}
	state.body.autorelease()
	objc.Bind(view.id, state)
	state.header.setBezelStyle(nsBezelStyleAccessoryBarAction)
	state.header.setAlignment(nsTextAlignmentLeft)
	view.addSubview(state.header.nsView)
	view.addSubview(state.body)
	state.setExpanded(view, expanded)
	return componentView(win.adoptNewView(view))
}

func (view *nativeView) IsSectionExpanded() bool {
	state, ok := objc.Bound(view.object).(*section)
	return ok && state.isExpanded
}

func (view *nativeView) SetSectionExpanded(expanded bool) {
	if state, ok := objc.Bound(view.object).(*section); ok {
		defer objc.AutoreleasePool()()
		state.setExpanded(asView(view.object), expanded)
	}
}

func (view *nativeView) SetSectionAnimated(isAnimated bool) {
	if state, ok := objc.Bound(view.object).(*section); ok {
		state.isAnimated = isAnimated
	}
}

// ConfigureSection sets the subtitle, the icon and the badge of the header of
// a section.
func (view *nativeView) ConfigureSection(subtitle string, source ui.IconSource, badge string) {
	state, ok := objc.Bound(view.object).(*section)
	if !ok {
		return
	}
	defer objc.AutoreleasePool()()
	object := asView(view.object)
	state.subtitle = subtitle
	icon := iconImage(source, 13)
	defer icon.release()
	state.header.setImage(icon)
	position := nsNoImage
	if !icon.isNil() {
		position = nsImageLeading
	}
	objc.SendVO(state.header.id, selSetImagePosition, uintptr(position))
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
	return objc.DefineClass("GKScrollView", "NSScrollView", nil,
		objc.Method{Selector: "gkContentView", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*scrollView).body.id)
		}},
	)
})

// NewScrollView makes a scroll view. Axes 0 scrolls vertically, 1
// horizontally, and 2 on the two axes.
func (win *nativeWindow) NewScrollView(axes int) component.NativeView {
	defer objc.AutoreleasePool()()
	const nsBezelBorder = 2
	scroll := newView(scrollViewClass(), objc.MakeRect(0, 0, 320, 240))
	state := &scrollView{body: newLayoutView(nsRect{})}
	state.body.autorelease()
	objc.Bind(scroll.id, state)
	objc.SendVO(scroll.id, selSetHasVerticalScroller, boolArgument(axes == 0 || axes == 2))
	objc.SendVO(scroll.id, selSetHasHorizontalScroller, boolArgument(axes == 1 || axes == 2))
	objc.SendVO(scroll.id, selSetAutohidesScrollers, boolArgument(true))
	objc.SendVO(scroll.id, selSetBorderType, nsBezelBorder)
	objc.SendVO(scroll.id, selSetDrawsBackground, boolArgument(true))
	objc.SendVO(scroll.id, selSetDocumentView, uintptr(state.body.id))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) ScrollViewportSize() (width, height int) {
	size := objc.SendS(view.object, selContentSize)
	return int(math.Floor(size.Width)), int(math.Floor(size.Height))
}

func (view *nativeView) SetScrollContentSize(width, height int) {
	state, ok := objc.Bound(view.object).(*scrollView)
	if !ok {
		return
	}
	state.body.setFrameSize(nsSize{Width: float64(max(0, width)), Height: float64(max(0, height))})
	objc.SendVO(view.object, selReflectScrolledClipView, objc.SendO(view.object, selContentView))
}

// ScrollOffset returns the position of the content of a scroll view.
func (view *nativeView) ScrollOffset() (x, y int) {
	origin := objc.SendR(view.object, selDocumentVisibleRect).Origin
	return int(math.Floor(origin.X)), int(math.Floor(origin.Y))
}

// scrollClipTo scrolls the clip view of a scroll view to an origin. An
// animated scroll moves smoothly over a short time.
func scrollClipTo(scroll id, origin nsPoint, isAnimated bool) {
	clip := asView(id(objc.SendO(scroll, selContentView)))
	bounds := clip.bounds()
	bounds.Origin = nsPoint{X: max(0, origin.X), Y: max(0, origin.Y)}
	bounds = objc.SendRR(clip.id, selConstrainBoundsRect, bounds)
	if isAnimated {
		animate(0.2, func() {
			objc.SendVP(id(objc.SendO(clip.id, selAnimator)), selSetBoundsOrigin, bounds.Origin)
		}, nil)
	} else {
		objc.SendVP(clip.id, selScrollToPoint, bounds.Origin)
	}
	objc.SendVO(scroll, selReflectScrolledClipView, uintptr(clip.id))
}

func (view *nativeView) SetScrollPosition(x, y int, smooth bool) {
	scrollClipTo(view.object, nsPoint{X: float64(x), Y: float64(y)}, smooth)
}

func (view *nativeView) ConfigureScroll(axes, policy, top, right, bottom, left int, isOverscrollDisabled bool) {
	const (
		nsScrollElasticityAutomatic = 0
		nsScrollElasticityNone      = 1
	)
	scroll := view.object
	vertical, horizontal := axes == 0 || axes == 2, axes == 1 || axes == 2
	objc.SendVO(scroll, selSetHasVerticalScroller, boolArgument(vertical && policy != 2))
	objc.SendVO(scroll, selSetHasHorizontalScroller, boolArgument(horizontal && policy != 2))
	objc.SendVO(scroll, selSetAutohidesScrollers, boolArgument(policy == 0))
	objc.SendVO(scroll, selSetAutomaticallyAdjustsContentInsets, boolArgument(false))
	objc.SendVE(scroll, selSetContentInsets, nsEdgeInsets{Top: float64(top), Left: float64(left),
		Bottom: float64(bottom), Right: float64(right)})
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
	objc.SendVO(scroll, selSetVerticalScrollElasticity, axisElasticity(vertical))
	objc.SendVO(scroll, selSetHorizontalScrollElasticity, axisElasticity(horizontal))
}

func (view *nativeView) SetZoom(zoom float64) {
	scroll := view.object
	objc.SendVO(scroll, selSetAllowsMagnification, boolArgument(true))
	objc.SendVD(scroll, selSetMinMagnification, min(0.1, zoom))
	objc.SendVD(scroll, selSetMaxMagnification, max(16, zoom))
	objc.SendVD(scroll, selSetMagnification, zoom)
}

func (view *nativeView) ZoomFactor() float64 {
	return objc.SendD(view.object, selMagnification)
}

// ScrollViewport returns the size of the area that shows the content.
func (view *nativeView) ScrollViewport() (width, height int) {
	scroll := view.object
	size := asView(id(objc.SendO(scroll, selContentView))).bounds().Size
	if size.Width <= 1 || size.Height <= 1 {
		size = objc.SendS(scroll, selContentSize)
	}
	return int(math.Floor(size.Width)), int(math.Floor(size.Height))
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
	if !objc.SendBO(child.id, selIsDescendantOf, objc.SendO(scroll, selDocumentView)) {
		return false
	}
	clip := asView(id(objc.SendO(scroll, selContentView)))
	visible := clip.bounds()
	rect := objc.SendRRO(child.id, selConvertRectToView, child.bounds(), uintptr(clip.id))
	rect.Origin.X += visible.Origin.X
	rect.Origin.Y += visible.Origin.Y
	origin := visible.Origin
	if rect.Origin.X+rect.Size.Width > visible.Origin.X+visible.Size.Width {
		origin.X = rect.Origin.X + rect.Size.Width - visible.Size.Width
	}
	if rect.Origin.X < origin.X {
		origin.X = rect.Origin.X
	}
	if rect.Origin.Y+rect.Size.Height > visible.Origin.Y+visible.Size.Height {
		origin.Y = rect.Origin.Y + rect.Size.Height - visible.Size.Height
	}
	if rect.Origin.Y < origin.Y {
		origin.Y = rect.Origin.Y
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
		return nsFont{nsObject{id(objc.SendODD(classNSFont, selMonospacedSystemFontOfSizeWeight,
			systemFontSize(), fontWeight(0)))}}
	}
	styles := [...]string{"NSFontTextStyleBody", "NSFontTextStyleCaption1", "NSFontTextStyleHeadline",
		"NSFontTextStyleTitle2"}
	if style < 0 || style >= len(styles) {
		style = 0
	}
	return nsFont{nsObject{id(objc.SendOOO(classNSFont, selPreferredFontForTextStyleOptions,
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
	if !label.isKindOfClass(classNSTextField) {
		return
	}
	defer objc.AutoreleasePool()()
	label.setAlignment(textAlignment(alignment))
	label.setSelectable(isSelectable)
	label.setFont(textStyleFont(style))
	cell := id(objc.SendO(label.id, selCell))
	objc.SendVO(cell, selSetWraps, boolArgument(wrap != 0))
	objc.SendVO(cell, selSetScrollable, boolArgument(wrap == 0 && truncation == 0))
	label.setLineBreakMode(lineBreakMode(wrap, truncation))
	objc.SendVO(cell, selSetTruncatesLastVisibleLine, boolArgument(truncation != 0))
	lines := 1
	if wrap != 0 {
		lines = maximumLines
	}
	objc.SendVO(label.id, selSetMaximumNumberOfLines, uintptr(lines))
	objc.SendVO(label.id, selSetUsesSingleLineMode, boolArgument(wrap == 0))
	objc.SendV(label.id, selInvalidateIntrinsicContentSize)
}

// LabelPreferredWidth lets a wrapping label report its height for a width.
func (view *nativeView) LabelPreferredWidth(width int) {
	label := nsTextField{nsControl{asView(view.object)}}
	if label.isKindOfClass(classNSTextField) {
		label.setPreferredMaxLayoutWidth(float64(max(0, width)))
	}
}

// ---- Badges ----

// centeredTextFieldCellClass is GKCenteredTextFieldCell, which draws its text
// in the vertical center of the cell.
var centeredTextFieldCellClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKCenteredTextFieldCell", "NSTextFieldCell", nil,
		objc.Method{Selector: "drawingRectForBounds:", Shape: "r:r", Function: func(self id, rect nsRect) nsRect {
			result := objc.SuperSendRR(self, classNSTextFieldCell, selDrawingRectForBounds, rect)
			const nsStringDrawingUsesLineFragmentOrigin = 1
			text := objc.SendO(self, selAttributedStringValue)
			height := math.Ceil(objc.SendRSO(id(text), selBoundingRectWithSizeOptions,
				nsSize{Width: result.Size.Width, Height: math.MaxFloat64}, nsStringDrawingUsesLineFragmentOrigin).Size.Height)
			if height > 0 && height < result.Size.Height {
				result.Origin.Y += math.Floor((result.Size.Height - height) / 2)
				result.Size.Height = height
			}
			return result
		}},
	)
})

// badgeFieldClass is GKBadgeField, a text field that centers its text
// vertically.
var badgeFieldClass = sync.OnceValue(func() id {
	centeredTextFieldCellClass()
	return objc.DefineClass("GKBadgeField", "NSTextField", nil,
		objc.Method{Selector: "+cellClass", Shape: "o:", Function: func(id) uintptr {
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
