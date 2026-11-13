//go:build linux && cgo

package gtk

import (
	"fmt"
	"math"
	"unicode/utf8"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
)

// textAlignments are the horizontal positions of the ui.TextAlignment values,
// from 0 at the start to 1 at the end.
var textAlignments = [...]float32{0, 0.5, 1, 0}

// textAlignment returns the horizontal position of an alignment value, and the
// value itself when it is valid.
func textAlignment(alignment int) (position float32, index int) {
	if alignment < 0 || alignment >= len(textAlignments) {
		alignment = 0
	}
	return textAlignments[alignment], alignment
}

// ---- Labels ----

// labelStyleClasses are the CSS classes of the ui.LabelStyle values.
var labelStyleClasses = [...]string{"body", "caption", "heading", "title-2", "monospace"}

// ConfigureLabel sets how a label shows its text. Wrap 0 keeps one line, 1
// wraps at words, and 2 wraps at characters.
func (view *nativeView) ConfigureLabel(alignment, wrap, truncation int, isSelectable bool, style, maximumLines int) {
	label := view.outer.asLabel()
	position, index := textAlignment(alignment)
	label.setXalign(position)
	label.setJustify(gtkJustification(index))
	label.setSelectable(isSelectable)

	wrapMode := pangoWrapWordChar
	if wrap == 2 {
		wrapMode = pangoWrapChar
	}
	label.setWrap(wrap != 0)
	label.setWrapMode(wrapMode)

	ellipsize := pangoEllipsizeNone
	if truncation >= 1 && truncation <= 3 {
		ellipsize = pangoEllipsizeMode(truncation)
	}
	label.setEllipsize(ellipsize)

	lines := -1
	if wrap != 0 && maximumLines > 0 {
		lines = maximumLines
	}
	label.setLines(lines)
	label.setSingleLineMode(wrap == 0)

	for i, class := range labelStyleClasses {
		view.outer.removeCSSClass(class)
		if style == i {
			view.outer.addCSSClass(class)
		}
	}
}

// LabelPreferredWidth sets the width that a label that wraps prefers.
func (view *nativeView) LabelPreferredWidth(width int) {
	view.preferredWidth = max(0, width)
	view.outer.asLabel().setMaxWidthChars(-1)
}

// ---- Buttons ----

// nativeButton holds the widgets that replace the label of a button when the
// button has an icon, a busy state or a badge.
type nativeButton struct {
	box, icon, label, spinner, badge *gtkWidget
	shortcuts                        *gtkEventController
}

// placeBadge puts the badge of a button over the end corner of the button.
func (view *nativeView) placeBadge(overlay, badge *gtkWidget, allocation *gdkRectangle) {
	width := measureWidget(badge, gtkOrientationHorizontal, -1)
	height := measureWidget(badge, gtkOrientationVertical, width)
	bounds := nativeRect(0, 0, float64(overlay.width()), float64(overlay.height()))
	view.control.computeBounds(overlay, &bounds)

	x := int(bounds.origin.x+bounds.size.width) - width/2 - 4
	if overlay.direction() == gtkTextDirRTL {
		x = int(bounds.origin.x) - width/2 + 4
	}
	*allocation = gdkRectangle{
		x:      cInt(x),
		y:      cInt(int(bounds.origin.y) - height/2 + 2),
		width:  cInt(width),
		height: cInt(height),
	}
}

// buttonContent returns the content widgets of a button. It makes them the
// first time: a row of an icon and a label, with a spinner and a badge over
// it.
func (view *nativeView) buttonContent() *nativeButton {
	if view.button != nil {
		return view.button
	}
	text := view.control.asButton().label()
	parts := &nativeButton{
		box:     newGTKBox(gtkOrientationHorizontal, 6),
		icon:    newGTKImage(),
		label:   newGTKLabel(text),
		spinner: newGTKSpinner(),
		badge:   newGTKLabel(""),
	}
	view.button = parts
	view.text, view.hasText = text, true

	overlay := newGTKOverlay()
	parts.box.setHalign(gtkAlignCenter)
	parts.box.asBox().append(parts.icon)
	parts.box.asBox().append(parts.label)
	overlay.asOverlay().setChild(parts.box)

	parts.spinner.setHalign(gtkAlignCenter)
	parts.spinner.setValign(gtkAlignCenter)
	overlay.asOverlay().addOverlay(parts.spinner)

	parts.badge.addCSSClass("gk-badge")
	parts.badge.setHalign(gtkAlignEnd)
	parts.badge.setValign(gtkAlignStart)
	parts.badge.setCanTarget(false)
	overlay.asOverlay().addOverlay(parts.badge)
	for _, widget := range []*gtkWidget{parts.icon, parts.spinner, parts.badge} {
		widget.setVisible(false)
	}
	connectNativeArgument(overlay, "get-child-position", gtkOverlayPositionCallback(),
		func(child *gtkWidget, allocation *gdkRectangle) bool {
			if child != parts.badge {
				return false
			}
			view.placeBadge(overlay, child, allocation)
			return true
		})

	// The badge draws outside the button.
	overlay.setOverflow(gtkOverflowVisible)
	view.control.setOverflow(gtkOverflowVisible)
	setNativeCSS("label.gk-badge", "background-color: @error_color; color: white; border-radius: 8px; "+
		"padding: 0 5px; font-size: smaller; font-weight: bold; min-width: 6px; min-height: 16px;")
	view.control.asButton().setChild(overlay)
	setAccessibleText(view.control, gtkAccessiblePropertyLabel, text)
	return parts
}

// setButtonText sets the text of a button that has content widgets.
func (view *nativeView) setButtonText(text string) {
	view.text, view.hasText = text, true
	if view.button != nil {
		view.button.label.asLabel().setText(text)
		if view.accessibleName == "" {
			setAccessibleText(view.control, gtkAccessiblePropertyLabel, text)
		}
	}
}

// installActivationShortcut makes a key combination activate a widget. It
// returns the controller that holds the shortcut, or nil for an accelerator
// that GTK cannot parse.
func installActivationShortcut(widget *gtkWidget, accelerator string) *gtkEventController {
	if accelerator == "" {
		return nil
	}
	trigger := gtkShortcutTriggerParseString(stringPointer(accelerator))
	if trigger == nil {
		return nil
	}
	controller := newGTKShortcutController()
	controller.asShortcutController().setScope(gtkShortcutScopeManaged)
	action := gtkActivateActionGet()
	objectRef(action)
	controller.asShortcutController().addShortcut(newGTKShortcut(trigger, action))
	widget.addController(controller)
	return controller
}

// ConfigureButton sets the icon, the role and the shortcut of a button.
// Placements 1 and 3 put the icon after the label, 2 and 3 stack them, and 4
// shows only the icon. Role 1 is the default button, 2 the cancel button, and
// 3 a destructive button. The accelerator already has its modifiers.
func (view *nativeView) ConfigureButton(source ui.IconSource, placement, role int, shortcut ui.Shortcut) {
	icon := nativeIcon(source, 0)
	defer releaseIcon(icon)
	accelerator, _ := keyEquivalent(shortcut)
	parts := view.buttonContent()
	parts.icon.asImage().setFromPaintable(icon)
	parts.icon.setVisible(icon != nil)
	parts.label.setVisible(icon == nil || placement != 4)

	orientation := gtkOrientationHorizontal
	if placement == 2 || placement == 3 {
		orientation = gtkOrientationVertical
	}
	parts.box.asOrientable().setOrientation(orientation)
	var after *gtkWidget
	if placement == 1 || placement == 3 {
		after = parts.label
	}
	parts.box.asBox().reorderChildAfter(parts.icon, after)

	for _, class := range []string{"suggested-action", "destructive-action"} {
		view.control.removeCSSClass(class)
	}
	switch role {
	case 1:
		view.control.addCSSClass("suggested-action")
	case 3:
		view.control.addCSSClass("destructive-action")
	}

	if accelerator == "" {
		switch role {
		case 1:
			accelerator = "Return"
		case 2:
			accelerator = "Escape"
		}
	}
	if parts.shortcuts != nil {
		view.control.removeController(parts.shortcuts)
	}
	parts.shortcuts = installActivationShortcut(view.control, accelerator)
}

// SetButtonBusy shows a spinner in place of the content of a button.
func (view *nativeView) SetButtonBusy(isBusy bool) {
	parts := view.buttonContent()
	parts.spinner.setVisible(isBusy)
	parts.spinner.asSpinner().setSpinning(isBusy)
	opacity := 1.0
	if isBusy {
		opacity = 0
	}
	parts.box.setOpacity(opacity)
	setAccessibleBoolState(view.control, gtkAccessibleStateBusy, isBusy)
}

func (view *nativeView) SetButtonBadge(text string) {
	parts := view.buttonContent()
	parts.badge.asLabel().setText(text)
	parts.badge.setVisible(text != "")
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyDescription, text)
}

// ConfigureLink sets whether a link shows as visited, and its icon.
func (view *nativeView) ConfigureLink(isVisited bool, source ui.IconSource) {
	icon := nativeIcon(source, 13)
	defer releaseIcon(icon)
	view.control.asLinkButton().setVisited(isVisited)
	parts := view.buttonContent()
	parts.box.setHalign(gtkAlignStart)
	parts.icon.asImage().setFromPaintable(icon)
	parts.icon.setVisible(icon != nil)
}

// ---- Text fields and text areas ----

// inputPurposes are the GTK purposes of the ui.TextPurpose values.
var inputPurposes = [...]gtkInputPurpose{
	gtkInputPurposeFreeForm, gtkInputPurposeName, gtkInputPurposeFreeForm,
	gtkInputPurposeEmail, gtkInputPurposeURL, gtkInputPurposePhone,
}

func spellingHints(isEnabled bool) gtkInputHints {
	if isEnabled {
		return gtkInputHintSpellcheck
	}
	return gtkInputHintNoSpellcheck
}

func (view *nativeView) ConfigureTextField(isReadOnly bool, maximumLength, purpose, alignment int,
	prefix, suffix string, hasSpellCheck bool) {
	editable := view.control.asEditable()
	editable.setEditable(!isReadOnly)
	if isInstance(view.control, gtkEntryGetType()) {
		if purpose < 0 || purpose >= len(inputPurposes) {
			purpose = 0
		}
		entry := view.control.asEntry()
		entry.setMaxLength(max(0, maximumLength))
		entry.setInputPurpose(inputPurposes[purpose])
		entry.setInputHints(spellingHints(hasSpellCheck))
	}
	position, _ := textAlignment(alignment)
	editable.setAlignment(position)

	if view.prefix != nil {
		view.prefix.asLabel().setText(prefix)
		view.prefix.setVisible(prefix != "")
	}
	if view.suffix != nil {
		view.suffix.asLabel().setText(suffix)
		view.suffix.setVisible(suffix != "")
	}
}

// The ui package counts text positions in UTF-16 code units, and GTK counts
// them in characters.

// utf16Offset returns the number of UTF-16 code units in the first characters
// of a text.
func utf16Offset(text string, characters int) int {
	units := 0
	for _, r := range text {
		if characters <= 0 {
			break
		}
		units++
		if r > 0xffff {
			units++
		}
		characters--
	}
	return units
}

// characterOffset returns the number of characters in the first UTF-16 code
// units of a text.
func characterOffset(text string, units int) int {
	characters := 0
	for _, r := range text {
		if units <= 0 {
			break
		}
		units--
		if r > 0xffff {
			units--
		}
		characters++
	}
	return characters
}

// selectedCharacters returns the text of a text control and the two ends of
// its selection in characters. Without a selection, the two ends are the
// position of the cursor.
func (view *nativeView) selectedCharacters() (text string, start, end int) {
	if isInstance(view.control, gtkTextViewGetType()) {
		buffer := view.control.asTextView().buffer()
		var first, last, begin, finish gtkTextIter
		buffer.isSelectionBounds(&first, &last)
		buffer.bounds(&begin, &finish)
		return buffer.text(&begin, &finish, false), int(gtkTextIterGetOffset(&first)), int(gtkTextIterGetOffset(&last))
	}

	editable := view.control.asEditable()
	var first, last cInt
	editable.isSelectionBounds(&first, &last)
	if first == last {
		first = cInt(editable.position())
		last = first
	}
	return editable.text(), int(first), int(last)
}

// TextSelection returns the selection in UTF-16 code units.
func (view *nativeView) TextSelection() (start, length int) {
	text, first, last := view.selectedCharacters()
	from, to := utf16Offset(text, min(first, last)), utf16Offset(text, max(first, last))
	return from, to - from
}

// SetTextSelection selects a range in UTF-16 code units.
func (view *nativeView) SetTextSelection(start, length int) {
	text, _, _ := view.selectedCharacters()
	start = max(0, start)
	from, to := characterOffset(text, start), characterOffset(text, start+max(0, length))

	if isInstance(view.control, gtkTextViewGetType()) {
		buffer := view.control.asTextView().buffer()
		var first, last gtkTextIter
		buffer.iterAtOffset(&first, from)
		buffer.iterAtOffset(&last, to)
		buffer.selectRange(&last, &first)
	} else {
		view.control.asEditable().selectRegion(from, to)
	}
}

// ConfigureTextArea sets how a text area wraps and what it accepts. Wrap 0
// keeps long lines, 1 wraps at words, and 2 wraps at characters. A maximum
// length of 0 is no limit.
func (view *nativeView) ConfigureTextArea(wrap, maximumLength int, tabMovesFocus, hasSpellCheck bool) {
	editor := view.control.asTextView()
	wrapMode := gtkWrapWordChar
	switch wrap {
	case 0:
		wrapMode = gtkWrapNone
	case 2:
		wrapMode = gtkWrapChar
	}
	editor.setWrapMode(wrapMode)
	if view.scroll != nil {
		horizontal := gtkPolicyAutomatic
		if wrap != 0 {
			horizontal = gtkPolicyNever
		}
		view.scroll.asScrolledWindow().setPolicy(horizontal, gtkPolicyAutomatic)
	}

	// GtkTextView has no maximum length, so a handler stops an insertion
	// that makes the text too long.
	if !view.textLimitConnected {
		view.textLimitConnected = true
		buffer := editor.buffer()
		connectNativeArgument(buffer, "insert-text", gtkTextInsertCallback(), func(text string) {
			if view.maximumLength > 0 && buffer.charCount()+utf8.RuneCountInString(text) > view.maximumLength {
				gSignalStopEmissionByName(unsafe.Pointer(buffer), stringPointer("insert-text"))
			}
		})
	}
	view.maximumLength = max(0, maximumLength)
	editor.setAcceptsTab(!tabMovesFocus)
	editor.setInputHints(spellingHints(hasSpellCheck))
}

// ---- Check boxes ----

// setCheckText sets the text of a check box, in its title label when the check
// box has a description.
func (view *nativeView) setCheckText(text string) {
	view.text, view.hasText = text, true
	if view.checkTitle != nil {
		view.checkTitle.asLabel().setText(text)
	} else {
		view.control.asCheckButton().setLabel(text)
	}
}

// ConfigureCheckBox sets the state, the text and the description of a check
// box. State 1 is checked, and state 2 is mixed. It sends no event.
func (view *nativeView) ConfigureCheckBox(allowsMixed bool, state int, isLabelBefore bool, text, description string) {
	button := view.control.asCheckButton()
	view.withoutEvents(func() {
		button.setActive(state == 1)
		button.setInconsistent(state == 2 && allowsMixed)
	})

	// The right-to-left direction puts the label before the box.
	direction := gtkTextDirNone
	if isLabelBefore {
		direction = gtkTextDirRTL
	}
	view.control.setDirection(direction)

	if description == "" {
		if view.checkTitle != nil {
			button.setChild(nil)
			view.checkTitle, view.checkDetail = nil, nil
		}
		view.setCheckText(text)
		view.control.asAccessible().resetProperty(gtkAccessiblePropertyDescription)
		return
	}

	// A description goes under the title, in a child that replaces the
	// label of the check button.
	if view.checkTitle == nil {
		box := newGTKBox(gtkOrientationVertical, 0)
		view.checkTitle, view.checkDetail = newGTKLabel(""), newGTKLabel("")
		for _, label := range []*gtkWidget{view.checkTitle, view.checkDetail} {
			label.asLabel().setXalign(0)
			box.asBox().append(label)
		}
		view.checkDetail.addCSSClass("dim-label")
		view.checkDetail.addCSSClass("caption")
		button.setChild(box)
	}
	view.checkDetail.asLabel().setText(description)
	view.setCheckText(text)
	setAccessibleText(view.control, gtkAccessiblePropertyLabel, text)
	setAccessibleText(view.control, gtkAccessiblePropertyDescription, description)
}

// CheckBoxState returns 0 for off, 1 for on, and 2 for mixed.
func (view *nativeView) CheckBoxState() int {
	button := view.control.asCheckButton()
	switch {
	case button.isInconsistent():
		return 2
	case button.isActive():
		return 1
	}
	return 0
}

// ---- Radio groups and selects ----

// SetChoices replaces the items of a radio group or a select. The selection
// stays when its index still exists. It sends no event.
func (view *nativeView) SetChoices(choices []ui.Choice) {
	titles := make([]string, len(choices))
	view.enabled = make([]bool, len(choices))
	for i, choice := range choices {
		titles[i], view.enabled[i] = choice.Text, choice.Enabled
	}

	view.suppress++
	defer func() {
		view.suppress--
	}()

	if view.kind == kindRadioGroup {
		for _, button := range view.buttons {
			view.control.asBox().remove(button)
		}
		view.buttons = nil
		for i, title := range titles {
			view.addRadio(title, view.enabled[i])
		}
		index := view.selected
		if index >= len(titles) {
			index = -1
		}
		view.selectRadio(index)
		return
	}

	dropdown := view.control.asDropDown()
	selected := dropdown.selected()
	if int(selected) >= len(titles) {
		selected = gtkInvalidListPosition
	}
	strings, free := nativeStringVector(titles)
	model := newGTKStringList(strings)
	free()
	dropdown.setModel(model.asListModel())
	dropdown.setSelected(selected)
	objectUnref(model)
}

func (view *nativeView) ConfigureRadioGroup(isHorizontal bool, label string) {
	orientation, spacing := gtkOrientationVertical, 2
	if isHorizontal {
		orientation, spacing = gtkOrientationHorizontal, 12
	}
	view.control.asOrientable().setOrientation(orientation)
	view.control.asBox().setSpacing(spacing)

	view.label.asLabel().setText(label)
	view.label.addCSSClass("heading")
	view.label.setVisible(label != "")
	setOptionalAccessibleText(view.outer, gtkAccessiblePropertyLabel, label)
}

// selectRowHeight is the height that a row of the list of a select has in the
// default theme.
const selectRowHeight = 34

// sizeSelectPopup applies the popup width and the visible rows of a select to
// the popover that GTK made for it.
func (view *nativeView) sizeSelectPopup() {
	popover := nativeDescendant(view.control, gtkPopoverGetType())
	if popover == nil {
		return
	}
	width := view.popupWidth
	if width <= 0 {
		width = -1
	}
	popover.setSizeRequest(width, -1)

	if scroll := nativeDescendant(popover, gtkScrolledWindowGetType()); scroll != nil {
		height := 400
		if view.visibleRows > 0 {
			height = view.visibleRows * selectRowHeight
		}
		scroll.asScrolledWindow().setMaxContentHeight(height)
		scroll.asScrolledWindow().setPropagateNaturalHeight(true)
	}
}

// ConfigureSelect sets the placeholder and the width of the popup of a select.
// GtkDropDown shows no placeholder, so the placeholder is the tooltip.
func (view *nativeView) ConfigureSelect(placeholder string, popupWidth int) {
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyPlaceholder, placeholder)
	if placeholder != "" {
		view.control.setTooltipText(placeholder)
	}
	view.popupWidth = max(0, popupWidth)
	view.sizeSelectPopup()
}

func (view *nativeView) SetVisibleRows(rows int) {
	view.visibleRows = max(0, rows)
	view.sizeSelectPopup()
}

// ---- Sliders, progress bars and activity indicators ----

// ConfigureSlider sets the direction and the tick marks of a slider. With
// snap, the slider moves in steps of the tick frequency.
func (view *nativeView) ConfigureSlider(isVertical bool, minimum, maximum, frequency float64, snapsToTicks bool) {
	view.vertical = isVertical
	orientation, width, height, markPosition := gtkOrientationHorizontal, 96, -1, gtkPosBottom
	if isVertical {
		orientation, width, height, markPosition = gtkOrientationVertical, -1, 96, gtkPosRight
	}
	view.control.asOrientable().setOrientation(orientation)
	view.control.setSizeRequest(width, height)
	// A vertical GtkScale has its minimum at the top.
	view.control.asRange().setInverted(view.vertical != view.inverted)

	scale := view.control.asScale()
	scale.clearMarks()
	if frequency > 0 && maximum > minimum {
		count := min(1000, int(math.Floor((maximum-minimum)/frequency))+1)
		for i := range count {
			gtkScaleAddMark(scale, cDouble(minimum+float64(i)*frequency), markPosition, nil)
		}
	}

	// value is the step that the change-value handler rounds to.
	view.value = 0
	if frequency > 0 && snapsToTicks {
		view.value = frequency
	}
}

func (view *nativeView) SetSliderInverted(isInverted bool) {
	view.inverted = isInverted
	view.control.asRange().setInverted(view.vertical != view.inverted)
}

// The CSS classes and colors of the ui.ProgressCondition values after the
// first one, which has the color of the theme.
var (
	progressClasses = [...]string{"", "gk-paused", "gk-warning", "gk-error"}
	progressColors  = [...]string{"", "alpha(@theme_fg_color, 0.4)", "@warning_color", "@error_color"}
)

// startProgressPulse moves the block of an indeterminate progress bar ten
// times each second, until the bar is determinate again.
func (view *nativeView) startProgressPulse() {
	progress := view.control.asProgressBar()
	progress.setPulseStep(0.1)
	var lastPulse int64
	view.progressTick = gtkWidgetAddTickCallback(view.control, gtkTickCallbackAddress(),
		newNativeCallback(func(clock *gdkFrameClock) bool {
			if !view.running {
				view.progressTick = 0
				return false
			}
			if now := clock.frameTime(); now-lastPulse > 100000 {
				lastPulse = now
				progress.pulse()
			}
			return true
		}), gtkDestroyCallback())
}

func (view *nativeView) ConfigureProgress(isIndeterminate, isVertical bool, text string, condition int) {
	progress := view.control.asProgressBar()
	view.running = isIndeterminate
	if view.running && view.progressTick == 0 {
		view.startProgressPulse()
	} else if !view.running {
		progress.setFraction(view.value)
	}

	orientation, valign, halign := gtkOrientationHorizontal, gtkAlignCenter, gtkAlignFill
	if isVertical {
		orientation, valign, halign = gtkOrientationVertical, gtkAlignFill, gtkAlignCenter
	}
	view.control.asOrientable().setOrientation(orientation)
	// A vertical GtkProgressBar fills from the top.
	progress.setInverted(isVertical)
	view.control.setValign(valign)
	view.control.setHalign(halign)

	progress.setText(text)
	progress.setShowText(text != "")
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyValueText, text)

	for i := 1; i < len(progressClasses); i++ {
		view.control.removeCSSClass(progressClasses[i])
		if condition == i {
			view.control.addCSSClass(progressClasses[i])
		}
		setNativeCSS("progressbar."+progressClasses[i]+" > trough > progress",
			"background-color: "+progressColors[i]+";")
	}
}

// activitySizes are the sizes in pixels of the ui.ControlSize values.
var activitySizes = [...]int{24, 12, 16, 48}

func (view *nativeView) ConfigureActivity(size int, label string) {
	if size < 0 || size >= len(activitySizes) {
		size = 0
	}
	view.control.setSizeRequest(activitySizes[size], activitySizes[size])
	view.control.setTooltipText(label)
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyLabel, label)
}

// ---- Separators and images ----

// ConfigureSeparator sets the direction, the label and the thickness of a
// separator. An inset separator has a margin of 16 pixels at its two ends.
func (view *nativeView) ConfigureSeparator(isVertical bool, label string, isInset bool, thickness int) {
	view.vertical = isVertical
	orientation, valign, halign := gtkOrientationHorizontal, gtkAlignCenter, gtkAlignFill
	if isVertical {
		orientation, valign, halign = gtkOrientationVertical, gtkAlignFill, gtkAlignCenter
	}
	view.outer.asOrientable().setOrientation(orientation)
	for _, line := range []*gtkWidget{view.control, view.end} {
		line.asOrientable().setOrientation(orientation)
		line.setHexpand(!isVertical)
		line.setVexpand(isVertical)
		line.setValign(valign)
		line.setHalign(halign)
	}

	// The second line shows only after a label.
	view.label.asLabel().setText(label)
	view.label.setVisible(label != "")
	view.end.setVisible(label != "")
	if label != "" {
		setAccessibleText(view.outer, gtkAccessiblePropertyLabel, label)
	}

	margin := 0
	if isInset {
		margin = 16
	}
	acrossMargin, alongMargin, dimension := 0, margin, "min-height"
	if isVertical {
		acrossMargin, alongMargin, dimension = margin, 0, "min-width"
	}
	view.outer.setMarginTop(acrossMargin)
	view.outer.setMarginBottom(acrossMargin)
	view.outer.setMarginStart(alongMargin)
	view.outer.setMarginEnd(alongMargin)
	setNativeCSS("."+nativeWidgetCSSClass(view)+" > separator", fmt.Sprintf("%s: %dpx;", dimension, max(1, thickness)))
}

// ConfigureImage sets how an image draws. An image without an alternative
// text is hidden from assistive technologies. A scale of 2 means that the
// pixels are for a display of twice the density.
func (view *nativeView) ConfigureImage(alignment int, usesNearestPixels bool, alternative string, scale float64) {
	view.alignment, view.nearest = alignment, usesNearestPixels
	view.sourceScale = scale
	if scale <= 0 {
		view.sourceScale = 1
	}
	setOptionalAccessibleText(view.outer, gtkAccessiblePropertyLabel, alternative)
	setAccessibleBoolState(view.outer, gtkAccessibleStateHidden, alternative == "")
	view.outer.queueResize()
	view.outer.queueDraw()
}

// ---- Tabs ----

// tabPositions are the GTK positions of the ui.TabPlacement values.
var tabPositions = [...]gtkPositionType{gtkPosTop, gtkPosBottom, gtkPosLeft, gtkPosRight}

func (view *nativeView) ConfigureTabs(placement int) {
	if placement < 0 || placement >= len(tabPositions) {
		placement = 0
	}
	view.outer.asNotebook().setTabPos(tabPositions[placement])
}

// SetTabOverflow sets what the tabs do when they do not fit. The tabs always
// scroll. Policy 0 also gives a menu of the tabs.
func (view *nativeView) SetTabOverflow(policy int) {
	notebook := view.outer.asNotebook()
	notebook.setScrollable(true)
	if policy == 0 {
		notebook.popupEnable()
	} else {
		notebook.popupDisable()
	}
}
