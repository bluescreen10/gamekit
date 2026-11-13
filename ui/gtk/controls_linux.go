//go:build linux && cgo

package gtk

import (
	"math"
	"unicode"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// controlState is what a control keeps besides its view: the widgets inside
// it and the values that GTK does not hold.
type controlState struct {
	view *nativeView

	label, popover, list, button *gtkWidget
	// buttons are the segments of a segmented control.
	buttons []*gtkWidget

	// onText and offText are what assistive technologies read for a switch.
	onText, offText string
	// shortcutText is the shortcut that a key recorder shows.
	shortcutText string

	mode           ui.SelectionMode
	clickedSegment int
	isRecording    bool
	// isSystemFont is true while a font picker shows the font of the system.
	isSystemFont bool
}

// newControl makes the view of a control and its state. A nil control means
// that widget takes the input.
func newControl(win *nativeWindow, widget, control *gtkWidget, kind int) *controlState {
	state := &controlState{clickedSegment: -1}
	state.view = newView(win, widget, control, kind)
	state.view.state = state
	return state
}

// withoutEvents runs change while the view sends no events, for a change that
// the backend makes itself.
func (view *nativeView) withoutEvents(change func()) {
	view.suppress++
	defer func() {
		view.suppress--
	}()
	change()
}

// disposeNative removes the popover that the control parented to its widget.
// GTK does not free a widget that still has such a child.
func (state *controlState) disposeNative() {
	if state.popover != nil && state.popover.parent() == state.view.outer {
		state.popover.unparent()
		state.popover = nil
	}
}

// ---- Toggle buttons ----

func (win *nativeWindow) NewToggleButton(text string, source ui.IconSource, checked, toolbar bool) component.NativeView {
	widget := newGTKToggleButtonWithLabel(text)
	if toolbar {
		widget.addCSSClass("flat")
	}
	widget.asToggleButton().setActive(checked)

	state := newControl(win, widget, nil, kindToggle)
	if !source.IsZero() {
		state.view.ConfigureButton(source, 0, 0, ui.Shortcut{})
	}
	connectNativeSignal(widget, "toggled", func() {
		state.view.send(component.ChangeEvent{})
	})
	return componentView(state.view)
}

// ---- Switches ----

// updateSwitchValueText sets the text that assistive technologies read for the
// state of a switch.
func (state *controlState) updateSwitchValueText() {
	toggle := state.view.control
	text := state.offText
	if toggle.asSwitch().isActive() {
		text = state.onText
	}
	if text != "" {
		setAccessibleText(toggle, gtkAccessiblePropertyValueText, text)
	} else {
		toggle.asAccessible().resetProperty(gtkAccessiblePropertyValueText)
	}
}

// NewSwitch makes a switch with a label before it. Sizes 1 and 2 are the small
// sizes.
func (win *nativeWindow) NewSwitch(text, onText, offText string, checked bool, size int) component.NativeView {
	box := newGTKBox(gtkOrientationHorizontal, 8)
	label := newGTKLabel(text)
	label.asLabel().setXalign(0)
	label.setHexpand(true)
	label.setVisible(text != "")

	toggle := newGTKSwitch()
	toggle.setValign(gtkAlignCenter)
	toggle.asSwitch().setActive(checked)
	if size == 1 || size == 2 {
		toggle.addCSSClass("gk-small-switch")
		setNativeCSS("switch.gk-small-switch", "transform: scale(0.8);")
	}
	box.asBox().append(label)
	box.asBox().append(toggle)

	state := newControl(win, box, toggle, kindSwitch)
	state.label, state.onText, state.offText = label, onText, offText
	state.view.label = label
	setAccessibleText(toggle, gtkAccessiblePropertyLabel, text)
	setAccessibleRelation(toggle, gtkAccessibleRelationLabelledBy, []*gtkWidget{label})
	state.updateSwitchValueText()

	connectNativeNotify(toggle, "notify::active", func() {
		state.updateSwitchValueText()
		state.view.send(component.ChangeEvent{})
	})
	return componentView(state.view)
}

func (view *nativeView) IsSwitchOn() bool {
	return view.control.asSwitch().isActive()
}

// ConfigureSwitch sets the label and the state of a switch. It sends no event.
func (view *nativeView) ConfigureSwitch(text string, checked bool) {
	state := view.state.(*controlState)
	state.label.asLabel().setText(text)
	state.label.setVisible(text != "")
	setAccessibleText(view.control, gtkAccessiblePropertyLabel, text)

	view.withoutEvents(func() {
		view.control.asSwitch().setActive(checked)
	})
	state.updateSwitchValueText()
}

// ---- Password fields ----

// connectTextSignals reports the changes and the commit of an entry.
func (state *controlState) connectTextSignals() {
	connectNativeSignal(state.view.control, "changed", func() {
		state.view.send(component.TextChangeEvent{})
	})
	connectNativeSignal(state.view.control, "activate", func() {
		state.view.send(component.SubmitEvent{})
	})
}

func (win *nativeWindow) NewPasswordField(placeholder string, hasRevealButton bool) component.NativeView {
	widget := newGTKPasswordEntry()
	widget.asPasswordEntry().setShowPeekIcon(hasRevealButton)
	setNativeProperty(unsafe.Pointer(widget), "placeholder-text", placeholder)
	setNativeProperty(unsafe.Pointer(widget), "activates-default", true)

	state := newControl(win, widget, nil, kindPassword)
	state.connectTextSignals()

	// The GtkText inside the entry holds whether the password shows.
	if text := nativeDescendant(widget, gtkTextGetType()); text != nil {
		connectNativeNotify(text, "notify::visibility", func() {
			state.view.send(component.ExpandEvent{Expanded: text.asText().isVisibility()})
		})
	}
	return componentView(state.view)
}

func (view *nativeView) PasswordText() string {
	return view.control.asEditable().text()
}

// SetPassword sets the text, the placeholder, and whether the password shows.
// It sends no event.
func (view *nativeView) SetPassword(text, placeholder string, isRevealed bool) {
	view.withoutEvents(func() {
		if view.control.asEditable().text() != text {
			view.control.asEditable().setText(text)
		}
		setNativeProperty(unsafe.Pointer(view.control), "placeholder-text", placeholder)
		if field := nativeDescendant(view.control, gtkTextGetType()); field != nil {
			field.asText().setVisibility(isRevealed)
		}
	})
}

// ---- Number fields ----

func (win *nativeWindow) NewNumberField(minimum, maximum, value, step float64, decimals int) component.NativeView {
	if step <= 0 {
		step = 1
	}
	widget := newGTKSpinButtonWithRange(minimum, maximum, step)
	spin := widget.asSpinButton()
	spin.setDigits(uint(max(0, decimals)))
	spin.setNumeric(true)
	spin.setValue(value)

	state := newControl(win, widget, nil, kindNumber)
	connectNativeSignal(widget, "value-changed", func() {
		state.view.send(component.ChangeEvent{})
	})
	return componentView(state.view)
}

func (view *nativeView) NumberFieldValue() float64 {
	return view.control.asSpinButton().value()
}

// SetNumberFieldValue sets the value. It sends no event.
func (view *nativeView) SetNumberFieldValue(value float64) {
	view.withoutEvents(func() {
		view.control.asSpinButton().setValue(value)
	})
}

// ---- Search fields and combo boxes ----

// fillSuggestions replaces the rows of the suggestion list.
func (state *controlState) fillSuggestions(suggestions []string) {
	state.list.asListBox().removeAll()
	for _, suggestion := range suggestions {
		label := newGTKLabel(suggestion)
		label.asLabel().setXalign(0)
		state.list.asListBox().append(label)
	}
	if state.button != nil {
		state.button.setSensitive(len(suggestions) > 0)
	}
}

// connectSuggestionSignals puts the suggestion that the user chooses into the
// entry. A search field also commits it.
func (state *controlState) connectSuggestionSignals(isSearch bool) {
	connectNativeArgument(state.list, "row-activated", gtkObjectSignalCallback(), func(row unsafe.Pointer) {
		text := (*gtkListBoxRow)(row).child().asLabel().text()
		state.view.withoutEvents(func() {
			state.view.control.asEditable().setText(text)
		})
		if isSearch {
			state.popover.asPopover().popdown()
		} else {
			state.button.asMenuButton().popdown()
		}

		state.view.send(component.TextChangeEvent{Text: text})
		if isSearch {
			state.view.send(component.SubmitEvent{})
		}
	})
}

func (win *nativeWindow) NewSearchField(text, placeholder string) component.NativeView {
	widget := newGTKSearchEntry()
	widget.asEditable().setText(text)
	widget.asSearchEntry().setPlaceholderText(placeholder)

	state := newControl(win, widget, nil, kindSearch)
	state.popover, state.list = newGTKPopover(), newGTKListBox()
	state.popover.asPopover().setHasArrow(false)
	state.popover.setParent(widget)
	state.popover.asPopover().setChild(state.list)
	state.connectSuggestionSignals(true)

	connectNativeSignal(widget, "search-changed", func() {
		// The suggestions open while the user types in the field.
		if state.view.suppress == 0 && state.list.firstChild() != nil {
			if field := nativeDescendant(widget, gtkTextGetType()); field != nil && field.hasFocus() {
				state.popover.asPopover().popup()
			}
		}
		state.view.send(component.TextChangeEvent{})
	})
	connectNativeSignal(widget, "activate", func() {
		state.view.send(component.SubmitEvent{})
	})
	return componentView(state.view)
}

func (view *nativeView) SetSuggestions(suggestions []string) {
	view.state.(*controlState).fillSuggestions(suggestions)
}

func (win *nativeWindow) NewComboBox(text string, items []string) component.NativeView {
	box := boxWithRole(gtkOrientationHorizontal, 0, gtkAccessibleRoleComboBox)
	box.addCSSClass("linked")
	entry, button := newGTKEntry(), newGTKMenuButton()
	entry.setHexpand(true)
	entry.asEditable().setText(text)

	state := newControl(win, box, entry, kindCombo)
	state.button, state.popover, state.list = button, newGTKPopover(), newGTKListBox()
	scroll := newGTKScrolledWindow()
	scroll.asScrolledWindow().setPolicy(gtkPolicyNever, gtkPolicyAutomatic)
	scroll.asScrolledWindow().setPropagateNaturalHeight(true)
	scroll.asScrolledWindow().setMaxContentHeight(300)
	scroll.asScrolledWindow().setChild(state.list)
	state.popover.asPopover().setChild(scroll)
	button.asMenuButton().setPopover(state.popover)
	box.asBox().append(entry)
	box.asBox().append(button)

	state.fillSuggestions(items)
	state.connectSuggestionSignals(false)
	state.connectTextSignals()

	// The text commits when the entry loses the focus.
	focus := gtkEventControllerFocusNew()
	connectNativeSignal(focus, "leave", func() {
		state.view.send(component.SubmitEvent{})
	})
	entry.addController(focus)
	return componentView(state.view)
}

func (view *nativeView) SetComboItems(items []string) {
	view.state.(*controlState).fillSuggestions(items)
}

// ---- Segmented controls ----

// newSegment makes the button of a segment. A momentary segment is a button,
// and a segment that stays selected is a toggle button.
func (state *controlState) newSegment(item ui.Segment) *gtkWidget {
	var button *gtkWidget
	if state.mode == 0 {
		button = newGTKButton()
	} else {
		button = newGTKToggleButton()
	}

	icon := nativeIcon(item.Icon, 0)
	if icon == nil {
		button.asButton().setLabel(item.Text)
	} else {
		row := newGTKBox(gtkOrientationHorizontal, 4)
		image := newGTKImageFromPaintable(icon)
		image.asImage().setPixelSize(16)
		row.asBox().append(image)
		if item.Text != "" {
			row.asBox().append(newGTKLabel(item.Text))
		}
		button.asButton().setChild(row)
		objectUnref(icon)
	}

	if state.mode == 1 && len(state.buttons) > 0 {
		button.asToggleButton().setGroup(state.buttons[0].asToggleButton())
	}
	button.setSensitive(item.Enabled)
	button.setHexpand(true)
	return button
}

func (win *nativeWindow) NewSegmentedControl(items []ui.Segment, mode ui.SelectionMode) component.NativeView {
	box := boxWithRole(gtkOrientationHorizontal, 0, gtkAccessibleRoleRadioGroup)
	box.addCSSClass("linked")
	state := newControl(win, box, nil, kindSegmented)
	state.mode = mode

	for i, item := range items {
		button := state.newSegment(item)
		state.buttons = append(state.buttons, button)
		box.asBox().append(button)

		connectNativeSignal(button, "clicked", func() {
			state.clickedSegment = i
			if mode == 0 {
				state.view.send(component.ChangeEvent{})
			}
		})
		if mode != 0 {
			// A group of toggle buttons reports the button that goes off
			// and the button that goes on. Only the second one counts.
			connectNativeSignal(button, "toggled", func() {
				if mode != 1 || button.asToggleButton().isActive() {
					state.view.send(component.ChangeEvent{})
				}
			})
		}
	}
	return componentView(state.view)
}

func (view *nativeView) IsSegmentSelected(index int) bool {
	state := view.state.(*controlState)
	if state.mode == 0 || index < 0 || index >= len(state.buttons) {
		return false
	}
	return state.buttons[index].asToggleButton().isActive()
}

// ClickedSegment returns the index of the segment that the user clicked last,
// or -1.
func (view *nativeView) ClickedSegment() int {
	return view.state.(*controlState).clickedSegment
}

// SetSegmentSelected selects or deselects a segment. It sends no event.
func (view *nativeView) SetSegmentSelected(index int, isSelected bool) {
	state := view.state.(*controlState)
	if state.mode == 0 || index < 0 || index >= len(state.buttons) {
		return
	}
	view.withoutEvents(func() {
		state.buttons[index].asToggleButton().setActive(isSelected)
	})
}

// ---- Color wells ----

func colorRGBA(red, green, blue, alpha float64) gdkRGBA {
	return gdkRGBA{red: cFloat(red), green: cFloat(green), blue: cFloat(blue), alpha: cFloat(alpha)}
}

func (win *nativeWindow) NewColorWell(red, green, blue, alpha float64, allowsAlpha bool) component.NativeView {
	dialog := newGTKColorDialog()
	dialog.setWithAlpha(allowsAlpha)
	widget := dialog.buttonNew()
	color := colorRGBA(red, green, blue, alpha)
	widget.asColorDialogButton().setRgba(&color)

	state := newControl(win, widget, nil, kindColor)
	connectNativeNotify(widget, "notify::rgba", func() {
		state.view.send(component.ChangeEvent{})
	})
	return componentView(state.view)
}

// ColorWellColor returns the red, green, blue and alpha of the color, from 0
// to 1.
func (view *nativeView) ColorWellColor() [4]float64 {
	color := view.control.asColorDialogButton().rgba()
	return [4]float64{float64(color.red), float64(color.green), float64(color.blue), float64(color.alpha)}
}

// SetColorWellColor sets the color. It sends no event.
func (view *nativeView) SetColorWellColor(red, green, blue, alpha float64) {
	color := colorRGBA(red, green, blue, alpha)
	view.withoutEvents(func() {
		view.control.asColorDialogButton().setRgba(&color)
	})
}

// ---- Font pickers ----

// nativeSystemFamily returns the font family of the system.
func nativeSystemFamily() string {
	name := "Sans 11"
	if settings := gtkSettingsGetDefault(); settings != nil {
		if value := getNativeStringProperty(unsafe.Pointer(settings), "gtk-font-name"); value != "" {
			name = value
		}
	}
	description := pangoFontDescriptionFromString(stringPointer(name))
	defer description.free()
	if family := description.family(); family != "" {
		return family
	}
	return "Sans"
}

// nativeFontDescription returns a font description that the caller must free.
// An empty family or "System" is the font of the system. A size or a weight of
// 0 is the default.
func nativeFontDescription(family string, size float64, weight int, isItalic bool) *pangoFontDescription {
	if family == "" || family == "System" {
		family = nativeSystemFamily()
	}
	if size <= 0 {
		size = 11
	}
	if weight <= 0 {
		weight = pangoWeightNormal
	}
	style := pangoStyle(pangoStyleNormal)
	if isItalic {
		style = pangoStyleItalic
	}

	description := newPangoFontDescription()
	description.setFamily(family)
	description.setSize(int(size * pangoScale))
	description.setWeight(pangoWeight(weight))
	description.setStyle(style)
	return description
}

func (win *nativeWindow) NewFontPicker(family string, size float64, weight int, isItalic bool) component.NativeView {
	widget := newGTKFontDialog().buttonNew()
	widget.asFontDialogButton().setLevel(gtkFontLevelFont)
	state := newControl(win, widget, nil, kindFont)
	state.view.SetPickedFont(family, size, weight, isItalic)

	connectNativeNotify(widget, "notify::font-desc", func() {
		// A font that the user picks is not the font of the system.
		if state.view.suppress == 0 {
			state.isSystemFont = false
		}
		state.view.send(component.ChangeEvent{})
	})
	return componentView(state.view)
}

// SetPickedFont shows a font. It does nothing for a family that is not
// installed, and sends no event.
func (view *nativeView) SetPickedFont(family string, size float64, weight int, isItalic bool) {
	if !nativeFontFamilyInstalled(family) {
		return
	}
	description := nativeFontDescription(family, size, weight, isItalic)
	view.withoutEvents(func() {
		view.control.asFontDialogButton().setFontDesc(description)
	})
	description.free()
	view.state.(*controlState).isSystemFont = family == "" || family == "System"
}

func (view *nativeView) PickedFont() (family string, size float64, weight int, isItalic bool) {
	description := view.control.asFontDialogButton().fontDesc()
	family = description.family()
	if view.state.(*controlState).isSystemFont {
		family = "System"
	}
	return family, float64(description.size()) / pangoScale, int(description.weight()),
		description.style() != pangoStyleNormal
}

// ---- Key recorders ----

// updateRecorder shows the shortcut of a key recorder, or what the user must
// do.
func (state *controlState) updateRecorder() {
	text := state.shortcutText
	if state.isRecording {
		text = "Type shortcut…"
	} else if text == "" {
		text = "Record Shortcut"
	}
	button := state.view.control
	button.asButton().setLabel(text)
	setAccessibleText(button, gtkAccessiblePropertyLabel, "Shortcut")
	setAccessibleText(button, gtkAccessiblePropertyValueText, state.shortcutText)
}

// isModifierKey reports whether a key value is a modifier key by itself.
func isModifierKey(keyval uint32) bool {
	switch keyval {
	case gdkKeyShiftL, gdkKeyShiftR, gdkKeyControlL, gdkKeyControlR, gdkKeyAltL, gdkKeyAltR,
		gdkKeySuperL, gdkKeySuperR, gdkKeyMetaL, gdkKeyMetaR:
		return true
	}
	return false
}

// recordKey ends a recording with the key that the user pressed. Escape
// cancels the recording, and Backspace or Delete clears the shortcut.
func (state *controlState) recordKey(keyval, keycode uint32, modifiers gdkModifierType) {
	modifiers &= gdkControlMask | gdkAltMask | gdkShiftMask | gdkSuperMask
	state.isRecording = false
	if keyval == gdkKeyEscape && modifiers&(gdkControlMask|gdkAltMask) == 0 {
		state.updateRecorder()
		return
	}
	if (keyval == gdkKeyBackSpace || keyval == gdkKeyDelete) && modifiers == 0 {
		state.updateRecorder()
		state.view.send(component.KeyRecordEvent{})
		return
	}

	// The bits are Command, Control, Alt and Shift of ui.Shortcut. The
	// Control key of a PC keyboard is the Command key.
	bits := 0
	if modifiers&gdkControlMask != 0 {
		bits |= 1
	}
	if modifiers&gdkSuperMask != 0 {
		bits |= 2
	}
	if modifiers&gdkAltMask != 0 {
		bits |= 4
	}
	if modifiers&gdkShiftMask != 0 {
		bits |= 8
	}
	label := ""
	if character := rune(gdkKeyvalToUnicode(gdkKeyvalToLower(cUint(keyval)))); character >= 0x20 {
		label = string(unicode.ToUpper(character))
	}
	state.view.send(component.KeyRecordEvent{Modifiers: bits, Key: physicalKeyCode(keycode), Label: label})
	state.updateRecorder()
}

func (win *nativeWindow) NewKeyRecorder() component.NativeView {
	widget := newGTKButton()
	state := newControl(win, widget, nil, kindKeyRecorder)
	state.updateRecorder()

	connectNativeSignal(widget, "clicked", func() {
		state.isRecording = true
		widget.grabFocus()
		state.updateRecorder()
	})

	// The capture phase gets the keys before the button does.
	keys := gtkEventControllerKeyNew()
	keys.setPropagationPhase(gtkPhaseCapture)
	connectNativeArgument(keys, "key-pressed", gtkKeySignalCallback(),
		func(keyval, keycode uint32, modifiers gdkModifierType) bool {
			if !state.isRecording {
				return false
			}
			if !isModifierKey(keyval) {
				state.recordKey(keyval, keycode, modifiers)
			}
			return true
		})
	widget.addController(keys)

	focus := gtkEventControllerFocusNew()
	connectNativeSignal(focus, "leave", func() {
		state.isRecording = false
		state.updateRecorder()
	})
	widget.addController(focus)
	return componentView(state.view)
}

// SetRecordedKey shows the text of a shortcut.
func (view *nativeView) SetRecordedKey(shortcutText string) {
	state := view.state.(*controlState)
	state.shortcutText = shortcutText
	state.updateRecorder()
}

// ---- Steppers, dials and range sliders ----

// valueState is the state of a control that the backend draws or builds
// itself, because GTK has no stepper, dial or range slider.
type valueState struct {
	view *nativeView

	minimum, maximum, step float64
	// value is the value, or the lower value of a range slider.
	value float64
	// upper is the upper value of a range slider.
	upper   float64
	wraps   bool
	isRange bool

	// draggedKnob and focusedKnob are 0 for the lower knob of a range slider
	// and 1 for the upper knob.
	draggedKnob, focusedKnob int
	dragOriginX, dragOriginY float64
}

func newValueState(minimum, maximum, value, step float64) *valueState {
	return &valueState{
		minimum: minimum,
		maximum: maximum,
		value:   max(minimum, min(maximum, value)),
		step:    step,
	}
}

// snap rounds a value to a step and keeps it in the range.
func (state *valueState) snap(value float64) float64 {
	if state.step > 0 {
		value = state.minimum + math.Round((value-state.minimum)/state.step)*state.step
	}
	return max(state.minimum, min(state.maximum, value))
}

func (state *valueState) updateAccessibleValue() {
	widget := state.view.outer
	setAccessibleNumber(widget, gtkAccessiblePropertyValueMin, state.minimum)
	setAccessibleNumber(widget, gtkAccessiblePropertyValueMax, state.maximum)
	setAccessibleNumber(widget, gtkAccessiblePropertyValueNow, state.value)
}

// reportChange draws the control again and reports the value that the user
// set.
func (state *valueState) reportChange() {
	state.updateAccessibleValue()
	state.view.outer.queueDraw()
	if state.isRange {
		state.view.send(component.RangeChangeEvent{Lower: state.value, Upper: state.upper})
	} else {
		state.view.send(component.ChangeEvent{})
	}
}

// stepBy moves the value one step up or down. At an end of the range the
// value stops, or goes to the other end when the control wraps.
func (state *valueState) stepBy(direction float64) {
	step := state.step
	if step <= 0 {
		step = 1
	}
	value := state.value + direction*step
	if value > state.maximum {
		value = state.maximum
		if state.wraps {
			value = state.minimum
		}
	} else if value < state.minimum {
		value = state.minimum
		if state.wraps {
			value = state.maximum
		}
	}
	if value != state.value {
		state.value = value
		state.reportChange()
	}
}

func (win *nativeWindow) NewStepper(minimum, maximum, value, step float64, wraps bool) component.NativeView {
	box := boxWithRole(gtkOrientationHorizontal, 0, gtkAccessibleRoleSpinButton)
	box.addCSSClass("linked")
	down, up := newGTKButtonFromIconName("list-remove-symbolic"), newGTKButtonFromIconName("list-add-symbolic")
	setAccessibleText(down, gtkAccessiblePropertyLabel, "Decrease")
	setAccessibleText(up, gtkAccessiblePropertyLabel, "Increase")
	box.asBox().append(down)
	box.asBox().append(up)

	state := newValueState(minimum, maximum, value, step)
	state.wraps = wraps
	state.view = newView(win, box, nil, kindStepper)
	state.view.state = state
	state.updateAccessibleValue()

	connectNativeSignal(up, "clicked", func() {
		state.stepBy(1)
	})
	connectNativeSignal(down, "clicked", func() {
		state.stepBy(-1)
	})
	return componentView(state.view)
}

// A dial that wraps is a full circle that starts at the top. A dial that does
// not wrap leaves a gap of 60 degrees at the bottom.
func (state *valueState) dialSweep() float64 {
	if state.wraps {
		return 2 * math.Pi
	}
	return 300 * math.Pi / 180
}

func (state *valueState) dialStart() float64 {
	if state.wraps {
		return -math.Pi / 2
	}
	return 120 * math.Pi / 180
}

// fraction returns where a value is in the range, from 0 to 1.
func (state *valueState) fraction(value float64) float64 {
	if state.maximum <= state.minimum {
		return 0
	}
	return (value - state.minimum) / (state.maximum - state.minimum)
}

// setDialPoint sets the value of a dial from a point that the user drags to.
func (state *valueState) setDialPoint(x, y float64) {
	widget := state.view.outer
	width, height := float64(widget.width()), float64(widget.height())
	angle := math.Atan2(y-height/2, x-width/2)
	sweep := state.dialSweep()

	// A point in the gap goes to the nearer end.
	offset := math.Mod(angle-state.dialStart()+4*math.Pi, 2*math.Pi)
	if offset > sweep {
		if offset-sweep < (2*math.Pi-sweep)/2 {
			offset = sweep
		} else {
			offset = 0
		}
	}

	value := state.snap(state.minimum + offset/sweep*(state.maximum-state.minimum))
	if state.wraps && value >= state.maximum {
		value = state.minimum
	}
	if value != state.value {
		state.value = value
		state.reportChange()
	}
}

func setCairoColor(context *cairoContext, color gdkRGBA, alpha float64) {
	cairoSetSourceRgba(context, cDouble(color.red), cDouble(color.green), cDouble(color.blue), cDouble(alpha))
}

// drawDial draws a ring, an arc from the start to the value, and a pointer.
func (state *valueState) drawDial(context *cairoContext, width, height int) {
	widget := state.view.outer
	var color gdkRGBA
	widget.color(&color)
	radius := float64(min(width, height))/2 - 3
	centerX, centerY := float64(width)/2, float64(height)/2
	start := state.dialStart()
	angle := start + state.fraction(state.value)*state.dialSweep()

	cairoSetLineWidth(context, 2)
	setCairoColor(context, color, 0.25)
	cairoArc(context, cDouble(centerX), cDouble(centerY), cDouble(radius), 0, 2*math.Pi)
	cairoStroke(context)

	alpha := 1.0
	if !widget.isSensitive() {
		alpha = 0.4
	}
	setCairoColor(context, color, alpha)
	cairoArc(context, cDouble(centerX), cDouble(centerY), cDouble(radius), cDouble(start), cDouble(angle))
	cairoStroke(context)

	cairoMoveTo(context, cDouble(centerX), cDouble(centerY))
	cairoLineTo(context, cDouble(centerX+math.Cos(angle)*radius*0.8), cDouble(centerY+math.Sin(angle)*radius*0.8))
	cairoSetLineWidth(context, 3)
	cairoStroke(context)
}

// rangeKnobRadius is the radius of a knob of a range slider. The track starts
// and ends one radius and one pixel inside the widget.
const rangeKnobRadius = 8

// rangePosition returns the x position of a value on the track.
func (state *valueState) rangePosition(width int, value float64) float64 {
	return rangeKnobRadius + 1 + state.fraction(value)*float64(max(1, width-2*(rangeKnobRadius+1)))
}

// moveRangeKnob moves the knob that the user drags to an x position. A knob
// does not pass the other knob.
func (state *valueState) moveRangeKnob(x float64) {
	width := state.view.outer.width()
	fraction := (x - (rangeKnobRadius + 1)) / float64(max(1, width-2*(rangeKnobRadius+1)))
	value := state.snap(state.minimum + fraction*(state.maximum-state.minimum))
	if state.draggedKnob == 0 {
		state.value = min(value, state.upper)
	} else {
		state.upper = max(value, state.value)
	}
	state.reportChange()
}

// drawRange draws the track, the selected part of it, and the two knobs.
func (state *valueState) drawRange(context *cairoContext, width, height int) {
	widget := state.view.outer
	var color gdkRGBA
	widget.color(&color)
	middle := float64(height) / 2
	lower, upper := state.rangePosition(width, state.value), state.rangePosition(width, state.upper)

	cairoSetLineWidth(context, 4)
	setCairoColor(context, color, 0.2)
	cairoMoveTo(context, rangeKnobRadius+1, cDouble(middle))
	cairoLineTo(context, cDouble(width-rangeKnobRadius-1), cDouble(middle))
	cairoStroke(context)

	setCairoColor(context, color, 0.8)
	cairoMoveTo(context, cDouble(lower), cDouble(middle))
	cairoLineTo(context, cDouble(upper), cDouble(middle))
	cairoStroke(context)

	for knob, x := range []float64{lower, upper} {
		cairoArc(context, cDouble(x), cDouble(middle), rangeKnobRadius, 0, 2*math.Pi)
		cairoSetSourceRgba(context, 1, 1, 1, 1)
		cairoFillPreserve(context)

		// The knob with the keyboard focus has a strong outline.
		alpha, lineWidth := 0.3, 1.0
		if widget.hasFocus() && state.focusedKnob == knob {
			alpha, lineWidth = 0.9, 2
		}
		setCairoColor(context, color, alpha)
		cairoSetLineWidth(context, cDouble(lineWidth))
		cairoStroke(context)
	}
}

// pressKey changes the value for an arrow key. In a range slider, Tab moves
// from the lower knob to the upper knob. It reports whether it used the key.
func (state *valueState) pressKey(keyval uint32) bool {
	step := state.step
	if step <= 0 {
		step = (state.maximum - state.minimum) / 100
	}
	delta := 0.0
	switch keyval {
	case gdkKeyLeft, gdkKeyDown:
		delta = -step
	case gdkKeyRight, gdkKeyUp:
		delta = step
	case gdkKeyTab:
		if state.isRange && state.focusedKnob == 0 {
			state.focusedKnob = 1
			state.view.outer.queueDraw()
			return true
		}
		return false
	default:
		return false
	}

	switch {
	case !state.isRange:
		state.value = max(state.minimum, min(state.maximum, state.value+delta))
	case state.focusedKnob == 0:
		state.value = max(state.minimum, min(state.upper, state.value+delta))
	default:
		state.upper = min(state.maximum, max(state.value, state.upper+delta))
	}
	state.reportChange()
	return true
}

// beginDrag starts a drag at a point. A range slider drags the knob that is
// nearer to the point.
func (state *valueState) beginDrag(x, y float64) {
	widget := state.view.outer
	state.dragOriginX, state.dragOriginY = x, y
	widget.grabFocus()
	if !state.isRange {
		state.setDialPoint(x, y)
		return
	}

	width := widget.width()
	lower, upper := state.rangePosition(width, state.value), state.rangePosition(width, state.upper)
	state.draggedKnob = 0
	if math.Abs(x-upper) < math.Abs(x-lower) || lower == upper && x >= lower {
		state.draggedKnob = 1
	}
	state.focusedKnob = state.draggedKnob
	state.moveRangeKnob(x)
}

// newDrawnValueControl makes a dial or a range slider: a drawing area with
// keyboard and drag input.
func newDrawnValueControl(win *nativeWindow, state *valueState) *nativeView {
	widget := widgetWithRole(gtkDrawingAreaGetType(), gtkAccessibleRoleSlider)
	width, height, kind, draw := 32, 32, kindDial, state.drawDial
	if state.isRange {
		width, height, kind, draw = 160, 22, kindRange, state.drawRange
	}
	widget.asDrawingArea().setContentWidth(width)
	widget.asDrawingArea().setContentHeight(height)
	state.view = newView(win, widget, nil, kind)
	state.view.state = state
	widget.asDrawingArea().setDrawFunc(gtkDrawCallback(), newNativeCallback(draw), gtkDestroyCallback())
	widget.setFocusable(true)

	keys := gtkEventControllerKeyNew()
	connectNativeArgument(keys, "key-pressed", gtkKeySignalCallback(),
		func(keyval, keycode uint32, modifiers gdkModifierType) bool {
			return state.pressKey(keyval)
		})
	widget.addController(keys)

	// GTK reports a drag as an offset from the point where it began.
	drag := gtkGestureDragNew()
	connectNativeArgument(drag, "drag-begin", gtkXYSignalCallback(), state.beginDrag)
	connectNativeArgument(drag, "drag-update", gtkXYSignalCallback(), func(offsetX, offsetY float64) {
		if state.isRange {
			state.moveRangeKnob(state.dragOriginX + offsetX)
		} else {
			state.setDialPoint(state.dragOriginX+offsetX, state.dragOriginY+offsetY)
		}
	})
	widget.addController(drag.asEventController())
	return state.view
}

func (win *nativeWindow) NewDial(minimum, maximum, value, step float64, wraps bool) component.NativeView {
	state := newValueState(minimum, maximum, value, step)
	state.wraps = wraps
	view := newDrawnValueControl(win, state)
	state.updateAccessibleValue()
	return componentView(view)
}

func (view *nativeView) ControlValue() float64 {
	return view.state.(*valueState).value
}

// SetControlValue sets the value of a stepper or a dial. It sends no event.
func (view *nativeView) SetControlValue(value float64) {
	state := view.state.(*valueState)
	state.value = value
	state.updateAccessibleValue()
	view.outer.queueDraw()
}

func (win *nativeWindow) NewRangeSlider(minimum, maximum, lower, upper, step float64) component.NativeView {
	state := newValueState(minimum, maximum, lower, step)
	state.isRange = true
	state.upper = max(state.value, min(maximum, upper))
	view := newDrawnValueControl(win, state)
	state.updateAccessibleValue()
	return componentView(view)
}

func (view *nativeView) RangeValues() (lower, upper float64) {
	state := view.state.(*valueState)
	return state.value, state.upper
}

// SetRange sets the two values of a range slider. It sends no event.
func (view *nativeView) SetRange(lower, upper float64) {
	state := view.state.(*valueState)
	state.value, state.upper = lower, upper
	state.updateAccessibleValue()
	view.outer.queueDraw()
}
