//go:build darwin && cgo

package cocoa

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"github.com/bluescreen10/gamekit/ui/internal/unsupported"
)

// ---- Targets ----

// controlTarget is the state of GKControlTarget, which reports the actions
// and the text changes of the controls of a view as the events of the view.
type controlTarget struct {
	owner id
	// event returns the event of an action of a control.
	event func(sender id) any
}

var controlTargetClass = sync.OnceValue(func() id {
	return defineClass("GKControlTarget", "NSObject",
		[]string{"NSTextFieldDelegate", "NSComboBoxDelegate", "NSSearchFieldDelegate"},
		method{"fire:", "v:o", func(self id, sender uintptr) {
			target := boundObject(self).(*controlTarget)
			sendFromView(target.owner, target.event(id(sender)))
		}},
		method{"controlTextDidChange:", "v:o", func(self id, _ uintptr) {
			sendFromView(boundObject(self).(*controlTarget).owner, component.TextChangeEvent{})
		}},
		method{"comboBoxSelectionDidChange:", "v:o", func(self id, notification uintptr) {
			combo := id(sendO(id(notification), selector("object")))
			index := int(sendO(combo, selector("indexOfSelectedItem")))
			if index < 0 || index >= int(sendO(combo, selector("numberOfItems"))) {
				return
			}
			item := nsString{nsObject{id(sendOO(combo, selector("itemObjectValueAtIndex:"), uintptr(index)))}}
			sendFromView(boundObject(self).(*controlTarget).owner, component.TextChangeEvent{Text: item.goString()})
		}},
		// controlTextDidBeginEditing: gives the field editor the spell
		// checking and the pending selection of a GKTextField.
		method{"controlTextDidBeginEditing:", "v:o", func(self id, notification uintptr) {
			field := id(sendO(id(notification), selector("object")))
			state, ok := boundObject(field).(*textField)
			if !ok {
				return
			}
			info := nsDictionary{nsObject{id(sendO(id(notification), selector("userInfo")))}}
			if editor := info.objectForKey(newString("NSFieldEditor").id); editor != 0 {
				state.beginEditing(editor)
			}
		}},
		// choose: puts a suggestion of a search field into the field.
		method{"choose:", "v:o", func(self id, item uintptr) {
			owner := boundObject(self).(*controlTarget).owner
			title := nsString{nsObject{id(sendO(id(item), selector("title")))}}
			sendVO(owner, selector("setStringValue:"), uintptr(title.id))
			sendFromView(owner, component.TextChangeEvent{})
			sendFromView(owner, component.SubmitEvent{})
		}},
	)
})

// newControlTarget returns a target that reports the actions of a control as
// the events of the view of owner. The caller owns the target, which the
// control does not retain.
func newControlTarget(owner id, control nsControl, event func(sender id) any) id {
	target := newObject(controlTargetClass())
	bindObject(target, &controlTarget{owner: owner, event: event})
	control.setTarget(target)
	control.setAction(selector("fire:"))
	return target
}

// constantEvent returns an event function that reports one event.
func constantEvent(event any) func(id) any {
	return func(id) any { return event }
}

// adoptControl adopts a view that Go made for a window, with the targets of
// its controls, which live as long as the view. The view takes the reference
// that the caller owns.
func (win *nativeWindow) adoptControl(view nsView, targets ...id) *nativeView {
	adopted := win.adoptNewView(view)
	if adopted == nil {
		for _, target := range targets {
			(nsObject{target}).release()
		}
		return nil
	}
	adopted.owned = append(adopted.owned, targets...)
	return adopted
}

// ---- Row ----

// rowViewClass is GKRowView, which lays out its subviews in a row in their
// fitting widths. The last subview takes the rest of the width, and an
// editable text field first in the row takes the width that its neighbors
// leave.
var rowViewClass = sync.OnceValue(func() id {
	layoutViewClass()
	return defineClass("GKRowView", "GKLayoutView", nil,
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			bounds := asView(self).bounds()
			subviews := asView(self).subviews().objects()
			x := 0.0
			for i, object := range subviews {
				view := asView(object)
				size := view.fittingSize()
				width := size.width
				if i == len(subviews)-1 {
					width = max(size.width, bounds.size.width-x)
				}
				if i == 0 && len(subviews) > 1 && view.isKindOfClass(classNamed("NSTextField")) &&
					(nsTextField{nsControl{view}}).isEditable() {
					rest := 0.0
					for _, other := range subviews[1:] {
						rest += asView(other).fittingSize().width + 4
					}
					width = max(40, bounds.size.width-rest)
				}
				view.setFrame(makeRect(x, (bounds.size.height-size.height)/2, width, size.height))
				x += width + 4
			}
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			var size nsSize
			for _, object := range asView(self).subviews().objects() {
				fitting := asView(object).fittingSize()
				size.width += fitting.width + 4
				size.height = max(size.height, fitting.height)
			}
			size.width = max(0, size.width-4)
			return size
		}},
	)
})

// ---- Toggle button ----

func (win *nativeWindow) NewToggleButton(text string, source ui.IconSource, checked, toolbar bool) component.NativeView {
	defer autoreleasePool()()
	const (
		nsButtonTypePushOnPushOff   = 1
		nsBezelStyleRounded         = 1
		nsBezelStyleTexturedRounded = 11
		nsNoImage                   = 0
		nsImageLeading              = 7
	)
	button := buttonWithTitle(text, 0, 0)
	button.retain()
	sendVO(button.id, selector("setButtonType:"), nsButtonTypePushOnPushOff)
	if toolbar {
		button.setBezelStyle(nsBezelStyleTexturedRounded)
	} else {
		button.setBezelStyle(nsBezelStyleRounded)
	}
	icon := iconImage(source, 0)
	defer icon.release()
	button.setImage(icon)
	position := nsNoImage
	if !icon.isNil() {
		position = nsImageLeading
	}
	sendVO(button.id, selector("setImagePosition:"), uintptr(position))
	button.setState(stateValue(checked))
	target := newControlTarget(button.id, button.nsControl, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(button.nsView, target))
}

// stateValue returns the state of a button that is on or off.
func stateValue(on bool) int {
	if on {
		return nsControlStateValueOn
	}
	return nsControlStateValueOff
}

// ---- Switch ----

// switchView is the state of GKSwitchView: a label and an NSSwitch, with the
// descriptions of the on and off states.
type switchView struct {
	control         nsControl
	label           nsTextField
	onText, offText string
}

// updateValue describes the state of the switch to assistive technologies.
func (s *switchView) updateValue() {
	description := s.offText
	if s.control.state() == nsControlStateValueOn {
		description = s.onText
	}
	var text uintptr
	if description != "" {
		text = uintptr(newString(description).id)
	}
	sendVO(s.control.id, selector("setAccessibilityValueDescription:"), text)
}

var switchViewClass = sync.OnceValue(func() id {
	layoutViewClass()
	return defineClass("GKSwitchView", "GKLayoutView", nil,
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*switchView).control.id)
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			state := boundObject(self).(*switchView)
			bounds := asView(self).bounds()
			toggle := state.control.fittingSize()
			state.control.setFrame(makeRect(bounds.size.width-toggle.width, (bounds.size.height-toggle.height)/2,
				toggle.width, toggle.height))
			text := state.label.fittingSize()
			state.label.setFrame(makeRect(0, (bounds.size.height-text.height)/2,
				max(0, bounds.size.width-toggle.width-8), text.height))
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			state := boundObject(self).(*switchView)
			toggle := state.control.fittingSize()
			var text nsSize
			if state.label.stringValue() != "" {
				text = state.label.fittingSize()
			}
			gap := 0.0
			if text.width > 0 {
				gap = 8
			}
			return nsSize{width: text.width + gap + toggle.width, height: max(text.height, toggle.height)}
		}},
	)
})

func (win *nativeWindow) NewSwitch(text, onText, offText string, checked bool, size int) component.NativeView {
	defer autoreleasePool()()
	view := newView(switchViewClass(), nsRect{})
	control := nsControl{newView(classNamed("NSSwitch"), nsRect{})}
	control.autorelease()
	control.setControlSize(size)
	control.setState(stateValue(checked))
	control.setAccessibilityLabel(text)
	state := &switchView{control: control, label: labelWithString(text), onText: onText, offText: offText}
	bindObject(view.id, state)
	state.updateValue()
	view.addSubview(state.label.nsView)
	view.addSubview(control.nsView)
	target := newControlTarget(view.id, control, func(id) any {
		state.updateValue()
		return component.ChangeEvent{}
	})
	return componentView(win.adoptControl(view, target))
}

func (view *nativeView) switchView() *switchView {
	state, _ := boundObject(view.object).(*switchView)
	return state
}

func (view *nativeView) IsSwitchOn() bool {
	state := view.switchView()
	return state != nil && state.control.state() == nsControlStateValueOn
}

func (view *nativeView) ConfigureSwitch(text string, checked bool) {
	state := view.switchView()
	if state == nil {
		return
	}
	defer autoreleasePool()()
	state.label.setStringValue(text)
	state.control.setAccessibilityLabel(text)
	state.control.setState(stateValue(checked))
	state.updateValue()
	asView(view.object).setNeedsLayout()
}

// ---- Password field ----

// passwordField is the state of GKPasswordField: a secure field, a plain
// field that shows the password, and the button that switches them.
type passwordField struct {
	secure, plain nsTextField
	reveal        nsButton
	isRevealed    bool
}

// active returns the field that the user sees.
func (p *passwordField) active() nsTextField {
	if p.isRevealed {
		return p.plain
	}
	return p.secure
}

// setRevealed shows the plain field or the secure field, keeping the text.
func (p *passwordField) setRevealed(revealed bool) {
	text := p.active().stringValue()
	p.isRevealed = revealed
	p.secure.setHidden(revealed)
	p.plain.setHidden(!revealed)
	p.active().setStringValue(text)
	if revealed {
		p.reveal.setImage(systemSymbol("eye.slash", "Hide password"))
	} else {
		p.reveal.setImage(systemSymbol("eye", "Show password"))
	}
}

var passwordFieldClass = sync.OnceValue(func() id {
	layoutViewClass()
	return defineClass("GKPasswordField", "GKLayoutView", nil,
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*passwordField).active().id)
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			state := boundObject(self).(*passwordField)
			bounds := asView(self).bounds()
			button := 0.0
			if !state.reveal.isHidden() {
				button = 24
			}
			field := makeRect(0, 0, max(0, bounds.size.width-button), bounds.size.height)
			state.secure.setFrame(field)
			state.plain.setFrame(field)
			state.reveal.setFrame(makeRect(bounds.size.width-22, (bounds.size.height-20)/2, 20, 20))
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			state := boundObject(self).(*passwordField)
			return nsSize{width: 200, height: max(22, state.secure.fittingSize().height)}
		}},
		method{"toggle:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*passwordField)
			state.setRevealed(!state.isRevealed)
			sendFromView(self, component.ExpandEvent{Expanded: state.isRevealed})
		}},
	)
})

func (win *nativeWindow) NewPasswordField(placeholder string, hasRevealButton bool) component.NativeView {
	defer autoreleasePool()()
	view := newView(passwordFieldClass(), nsRect{})
	state := &passwordField{
		secure: nsTextField{nsControl{newView(classNamed("NSSecureTextField"), nsRect{})}},
		plain:  nsTextField{nsControl{newView(classNamed("NSTextField"), nsRect{})}},
		reveal: buttonWithImage(systemSymbol("eye", "Show password"), view.id, selector("toggle:")),
	}
	state.secure.autorelease()
	state.plain.autorelease()
	bindObject(view.id, state)
	state.reveal.setBordered(false)
	state.reveal.setHidden(!hasRevealButton)
	var targets []id
	for _, field := range []nsTextField{state.secure, state.plain} {
		field.setPlaceholderString(placeholder)
		view.addSubview(field.nsView)
		target := newControlTarget(view.id, field.nsControl, constantEvent(component.SubmitEvent{}))
		field.setDelegate(target)
		targets = append(targets, target)
	}
	view.addSubview(state.reveal.nsView)
	state.setRevealed(false)
	return componentView(win.adoptControl(view, targets...))
}

func (view *nativeView) passwordField() *passwordField {
	state, _ := boundObject(view.object).(*passwordField)
	return state
}

func (view *nativeView) PasswordText() string {
	state := view.passwordField()
	if state == nil {
		return ""
	}
	defer autoreleasePool()()
	return state.active().stringValue()
}

func (view *nativeView) SetPassword(text, placeholder string, isRevealed bool) {
	state := view.passwordField()
	if state == nil {
		return
	}
	defer autoreleasePool()()
	state.setRevealed(isRevealed)
	state.active().setStringValue(text)
	state.secure.setPlaceholderString(placeholder)
	state.plain.setPlaceholderString(placeholder)
}

// ---- Search field ----

func (win *nativeWindow) NewSearchField(text, placeholder string) component.NativeView {
	defer autoreleasePool()()
	field := nsTextField{nsControl{newView(classNamed("NSSearchField"), nsRect{})}}
	field.setStringValue(text)
	field.setPlaceholderString(placeholder)
	sendVO(field.id, selector("setSendsSearchStringImmediately:"), boolArgument(false))
	sendVO(field.id, selector("setSendsWholeSearchString:"), boolArgument(true))
	target := newControlTarget(field.id, field.nsControl, constantEvent(component.SubmitEvent{}))
	field.setDelegate(target)
	return componentView(win.adoptControl(field.nsView, target))
}

// SetSuggestions sets the menu of suggestions of a search field. The target
// of the field puts a chosen suggestion into the field.
func (view *nativeView) SetSuggestions(suggestions []string) {
	if view == nil || len(view.owned) == 0 {
		return
	}
	defer autoreleasePool()()
	menu := newMenu("Suggestions")
	(nsObject{menu}).autorelease()
	for _, suggestion := range suggestions {
		item := newMenuItem(newString(suggestion), selector("choose:"), "")
		sendVO(item, selector("setTarget:"), uintptr(view.owned[0]))
		sendVO(menu, selector("addItem:"), uintptr(item))
	}
	var template uintptr
	if len(suggestions) > 0 {
		template = uintptr(menu)
	}
	sendVO(view.object, selector("setSearchMenuTemplate:"), template)
}

// ---- Number field ----

// numberField is the state of GKNumberField: a field and a stepper in a row.
type numberField struct {
	field   nsTextField
	stepper nsControl
}

var numberFieldClass = sync.OnceValue(func() id {
	rowViewClass()
	return defineClass("GKNumberField", "GKRowView", nil,
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*numberField).field.id)
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			state := boundObject(self).(*numberField)
			return nsSize{width: 120, height: max(22, state.stepper.fittingSize().height)}
		}},
		method{"fieldChanged:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*numberField)
			minimum := sendD(state.stepper.id, selector("minValue"))
			maximum := sendD(state.stepper.id, selector("maxValue"))
			value := max(minimum, min(maximum, state.field.doubleValue()))
			state.stepper.setDoubleValue(value)
			state.field.setDoubleValue(value)
			sendFromView(self, component.ChangeEvent{})
		}},
		method{"stepped:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*numberField)
			state.field.setDoubleValue(state.stepper.doubleValue())
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

// newStepper returns a stepper from minimum to maximum by step, or by 1 for
// a step that is not positive.
func newStepper(minimum, maximum, value, step float64, wraps bool) nsControl {
	stepper := nsControl{newView(classNamed("NSStepper"), nsRect{})}
	sendVD(stepper.id, selector("setMinValue:"), minimum)
	sendVD(stepper.id, selector("setMaxValue:"), maximum)
	if step <= 0 {
		step = 1
	}
	sendVD(stepper.id, selector("setIncrement:"), step)
	sendVO(stepper.id, selector("setValueWraps:"), boolArgument(wraps))
	stepper.setDoubleValue(value)
	return stepper
}

func (win *nativeWindow) NewNumberField(minimum, maximum, value, step float64, decimals int) component.NativeView {
	defer autoreleasePool()()
	view := newView(numberFieldClass(), nsRect{})
	formatter := newObject(classNamed("NSNumberFormatter"))
	(nsObject{formatter}).autorelease()
	const nsNumberFormatterDecimalStyle = 1
	sendVO(formatter, selector("setNumberStyle:"), nsNumberFormatterDecimalStyle)
	sendVO(formatter, selector("setMinimum:"), uintptr(numberWithDouble(minimum).id))
	sendVO(formatter, selector("setMaximum:"), uintptr(numberWithDouble(maximum).id))
	sendVO(formatter, selector("setMinimumFractionDigits:"), uintptr(decimals))
	sendVO(formatter, selector("setMaximumFractionDigits:"), uintptr(decimals))
	sendVO(formatter, selector("setUsesGroupingSeparator:"), boolArgument(false))
	state := &numberField{
		field:   nsTextField{nsControl{newView(classNamed("NSTextField"), nsRect{})}},
		stepper: newStepper(minimum, maximum, value, step, false),
	}
	state.field.autorelease()
	state.stepper.autorelease()
	bindObject(view.id, state)
	sendVO(state.field.id, selector("setFormatter:"), uintptr(formatter))
	state.field.setAlignment(nsTextAlignmentRight)
	state.field.setDoubleValue(value)
	state.field.setTarget(view.id)
	state.field.setAction(selector("fieldChanged:"))
	state.stepper.setTarget(view.id)
	state.stepper.setAction(selector("stepped:"))
	view.addSubview(state.field.nsView)
	view.addSubview(state.stepper.nsView)
	return componentView(win.adoptControl(view))
}

func (view *nativeView) NumberFieldValue() float64 {
	state, _ := boundObject(view.object).(*numberField)
	if state == nil {
		return 0
	}
	return state.stepper.doubleValue()
}

func (view *nativeView) SetNumberFieldValue(value float64) {
	state, _ := boundObject(view.object).(*numberField)
	if state == nil {
		return
	}
	state.stepper.setDoubleValue(value)
	state.field.setDoubleValue(value)
}

// ---- Editable combo ----

func (win *nativeWindow) NewComboBox(text string, items []string) component.NativeView {
	defer autoreleasePool()()
	combo := nsTextField{nsControl{newView(classNamed("NSComboBox"), nsRect{})}}
	sendVO(combo.id, selector("setUsesDataSource:"), boolArgument(false))
	sendVO(combo.id, selector("setCompletes:"), boolArgument(true))
	sendVO(combo.id, selector("addItemsWithObjectValues:"), uintptr(newStringArray(items).id))
	combo.setStringValue(text)
	target := newControlTarget(combo.id, combo.nsControl, constantEvent(component.SubmitEvent{}))
	combo.setDelegate(target)
	return componentView(win.adoptControl(combo.nsView, target))
}

// SetComboItems replaces the items of a combo box and keeps its text.
func (view *nativeView) SetComboItems(items []string) {
	defer autoreleasePool()()
	combo := nsControl{asView(view.object)}
	text := combo.stringValue()
	sendV(combo.id, selector("removeAllItems"))
	sendVO(combo.id, selector("addItemsWithObjectValues:"), uintptr(newStringArray(items).id))
	combo.setStringValue(text)
}

// ---- Segmented control ----

func (win *nativeWindow) NewSegmentedControl(items []ui.Segment, mode ui.SelectionMode) component.NativeView {
	defer autoreleasePool()()
	const (
		nsSegmentSwitchTrackingSelectOne = 0
		nsSegmentSwitchTrackingSelectAny = 1
		nsSegmentSwitchTrackingMomentary = 2
	)
	control := nsControl{newView(classNamed("NSSegmentedControl"), nsRect{})}
	sendVO(control.id, selector("setSegmentCount:"), uintptr(len(items)))
	tracking := nsSegmentSwitchTrackingSelectOne
	switch mode {
	case 0:
		tracking = nsSegmentSwitchTrackingMomentary
	case 2:
		tracking = nsSegmentSwitchTrackingSelectAny
	}
	sendVO(control.id, selector("setTrackingMode:"), uintptr(tracking))
	for i, item := range items {
		sendVOO(control.id, selector("setLabel:forSegment:"), uintptr(newString(item.Text).id), uintptr(i))
		icon := iconImage(item.Icon, 0)
		sendVOO(control.id, selector("setImage:forSegment:"), uintptr(icon.id), uintptr(i))
		icon.release()
		sendVOO(control.id, selector("setEnabled:forSegment:"), boolArgument(item.Enabled), uintptr(i))
	}
	target := newControlTarget(control.id, control, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(control.nsView, target))
}

func (view *nativeView) IsSegmentSelected(index int) bool {
	return sendBO(view.object, selector("isSelectedForSegment:"), uintptr(index))
}

// ClickedSegment returns the index of the segment that the user clicked last,
// or -1.
func (view *nativeView) ClickedSegment() int {
	return int(sendO(view.object, selector("selectedSegment")))
}

func (view *nativeView) SetSegmentSelected(index int, isSelected bool) {
	sendVOO(view.object, selector("setSelected:forSegment:"), boolArgument(isSelected), uintptr(index))
}

// ---- Stepper and dial ----

func (win *nativeWindow) NewStepper(minimum, maximum, value, step float64, wraps bool) component.NativeView {
	defer autoreleasePool()()
	stepper := newStepper(minimum, maximum, value, step, wraps)
	target := newControlTarget(stepper.id, stepper, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(stepper.nsView, target))
}

// NewDial makes a circular slider. The component wraps the values that it
// sets; the circular slider of AppKit stops at its ends when the user drags
// it, so wraps is not used here.
func (win *nativeWindow) NewDial(minimum, maximum, value, step float64, wraps bool) component.NativeView {
	defer autoreleasePool()()
	const nsSliderTypeCircular = 1
	dial := nsControl{newView(classNamed("NSSlider"), nsRect{})}
	sendVO(dial.id, selector("setSliderType:"), nsSliderTypeCircular)
	sendVD(dial.id, selector("setMinValue:"), minimum)
	sendVD(dial.id, selector("setMaxValue:"), maximum)
	dial.setDoubleValue(value)
	if step > 0 {
		sendVO(dial.id, selector("setNumberOfTickMarks:"), uintptr(math.Floor((maximum-minimum)/step)+1))
		sendVO(dial.id, selector("setAllowsTickMarkValuesOnly:"), boolArgument(true))
	}
	target := newControlTarget(dial.id, dial, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(dial.nsView, target))
}

func (view *nativeView) ControlValue() float64 {
	return nsControl{asView(view.object)}.doubleValue()
}

func (view *nativeView) SetControlValue(value float64) {
	nsControl{asView(view.object)}.setDoubleValue(value)
}

// ---- Range slider ----

// rangeSlider is the state of GKRangeSlider, a slider with a knob for each
// end of a range.
type rangeSlider struct {
	minimum, maximum, step float64
	lower, upper           float64
	// dragging is the knob that the mouse drags, and focusedKnob the knob
	// that the arrow keys move: 0 for the lower and 1 for the upper.
	dragging, focusedKnob int
}

// rangeSliderInset is the distance from the ends of the track to the edges
// of the slider.
const rangeSliderInset = 9

// position returns the horizontal position of a value in a slider of a
// width.
func (r *rangeSlider) position(value, width float64) float64 {
	fraction := 0.0
	if span := r.maximum - r.minimum; span > 0 {
		fraction = (value - r.minimum) / span
	}
	return rangeSliderInset + fraction*max(0, width-rangeSliderInset*2)
}

// valueAt returns the value at a horizontal position in a slider of a
// width, rounded to the step.
func (r *rangeSlider) valueAt(x, width float64) float64 {
	track := max(1, width-rangeSliderInset*2)
	value := r.minimum + max(0, min(track, x-rangeSliderInset))/track*(r.maximum-r.minimum)
	if r.step > 0 {
		value = r.minimum + math.Round((value-r.minimum)/r.step)*r.step
	}
	return max(r.minimum, min(r.maximum, value))
}

// describe describes the range to assistive technologies.
func (r *rangeSlider) describe(slider id) {
	(nsObject{slider}).setAccessibilityValueDescription(fmt.Sprintf("%g to %g", r.lower, r.upper))
}

// report redraws the slider and reports the range.
func (r *rangeSlider) report(slider id) {
	asView(slider).setNeedsDisplay()
	r.describe(slider)
	sendFromView(slider, component.RangeChangeEvent{Lower: r.lower, Upper: r.upper})
}

var rangeSliderClass = sync.OnceValue(func() id {
	return defineClass("GKRangeSlider", "NSControl", nil,
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"acceptsFirstResponder", "b:", func(id) bool { return true }},
		method{"isAccessibilityElement", "b:", func(id) bool { return true }},
		method{"accessibilityRole", "o:", func(id) uintptr {
			return uintptr(constantString("NSAccessibilitySliderRole").id)
		}},
		method{"fittingSize", "s:", func(id) nsSize { return nsSize{width: 160, height: 22} }},
		method{"drawRect:", "v:r", func(self id, _ nsRect) {
			state := boundObject(self).(*rangeSlider)
			view := asView(self)
			bounds := view.bounds()
			middle := bounds.size.height / 2
			track := makeRect(rangeSliderInset, middle-2, max(0, bounds.size.width-rangeSliderInset*2), 4)
			namedColor("tertiaryLabelColor").colorWithAlphaComponent(0.4).setFill()
			bezierPathWithRoundedRect(track, 2).fill()
			lower := state.position(state.lower, bounds.size.width)
			upper := state.position(state.upper, bounds.size.width)
			if (nsControl{view}).isEnabled() {
				namedColor("controlAccentColor").setFill()
			} else {
				namedColor("disabledControlTextColor").setFill()
			}
			bezierPathWithRoundedRect(makeRect(lower, middle-2, upper-lower, 4), 2).fill()
			isFocused := view.window().firstResponder().id == self
			for knob, x := range []float64{lower, upper} {
				namedColor("whiteColor").setFill()
				path := bezierPathWithOvalInRect(makeRect(x-8, middle-8, 16, 16))
				path.fill()
				if isFocused && state.focusedKnob == knob {
					namedColor("keyboardFocusIndicatorColor").setStroke()
				} else {
					namedColor("separatorColor").setStroke()
				}
				path.setLineWidth(1)
				path.stroke()
			}
		}},
		method{"mouseDown:", "v:o", func(self id, event uintptr) {
			view := asView(self)
			if !(nsControl{view}).isEnabled() {
				return
			}
			state := boundObject(self).(*rangeSlider)
			view.window().makeFirstResponder(view.nsResponder)
			width := view.bounds().size.width
			x := view.convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{}).x
			lower := state.position(state.lower, width)
			upper := state.position(state.upper, width)
			state.dragging = 1
			if math.Abs(x-lower) <= math.Abs(x-upper) {
				state.dragging = 0
			}
			if lower == upper {
				state.dragging = 1
				if x < lower {
					state.dragging = 0
				}
			}
			state.focusedKnob = state.dragging
			sendVO(self, selector("mouseDragged:"), event)
		}},
		method{"mouseDragged:", "v:o", func(self id, event uintptr) {
			state := boundObject(self).(*rangeSlider)
			view := asView(self)
			x := view.convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{}).x
			value := state.valueAt(x, view.bounds().size.width)
			if state.dragging == 0 {
				state.lower = min(value, state.upper)
			} else {
				state.upper = max(value, state.lower)
			}
			state.report(self)
		}},
		method{"keyDown:", "v:o", func(self id, event uintptr) {
			const (
				keyTab   = 48
				keyLeft  = 123
				keyRight = 124
				keyDown  = 125
				keyUp    = 126
			)
			state := boundObject(self).(*rangeSlider)
			step := state.step
			if step <= 0 {
				step = (state.maximum - state.minimum) / 100
			}
			var delta float64
			switch (nsEvent{nsObject{id(event)}}).keyCode() {
			case keyLeft, keyDown:
				delta = -step
			case keyRight, keyUp:
				delta = step
			case keyTab:
				state.focusedKnob = 1 - state.focusedKnob
				asView(self).setNeedsDisplay()
				return
			default:
				superSendVO(self, classNamed("NSControl"), selector("keyDown:"), event)
				return
			}
			if state.focusedKnob == 0 {
				state.lower = max(state.minimum, min(state.upper, state.lower+delta))
			} else {
				state.upper = min(state.maximum, max(state.lower, state.upper+delta))
			}
			state.report(self)
		}},
	)
})

func (win *nativeWindow) NewRangeSlider(minimum, maximum, lower, upper, step float64) component.NativeView {
	defer autoreleasePool()()
	view := newView(rangeSliderClass(), nsRect{})
	state := &rangeSlider{minimum: minimum, maximum: maximum, lower: lower, upper: upper, step: step}
	bindObject(view.id, state)
	state.describe(view.id)
	return componentView(win.adoptControl(view))
}

func (view *nativeView) RangeValues() (lower, upper float64) {
	state, _ := boundObject(view.object).(*rangeSlider)
	if state == nil {
		return 0, 0
	}
	return state.lower, state.upper
}

func (view *nativeView) SetRange(lower, upper float64) {
	state, _ := boundObject(view.object).(*rangeSlider)
	if state == nil {
		return
	}
	defer autoreleasePool()()
	state.lower, state.upper = lower, upper
	state.describe(view.object)
	asView(view.object).setNeedsDisplay()
}

// ---- Dates and times ----

// Dates are seconds since 1970 in UTC. Pickers show and edit them in UTC, so
// that a calendar date never shifts with the local time zone.

// utcTimeZone returns the time zone of UTC.
func utcTimeZone() id {
	return id(sendOO(classNamed("NSTimeZone"), selector("timeZoneForSecondsFromGMT:"), 0))
}

// dateWithTimeIntervalSince1970 returns a date of seconds since 1970.
func dateWithTimeIntervalSince1970(seconds float64) id {
	return id(sendOD(classNamed("NSDate"), selector("dateWithTimeIntervalSince1970:"), seconds))
}

// NewDatePicker makes an NSDatePicker. Style 1 is the graphical calendar. A
// rangeMode of 1 selects a start date and an interval in seconds.
func (win *nativeWindow) NewDatePicker(style, elements int, value, minimum, maximum float64,
	rangeMode int, interval float64, clock int) component.NativeView {
	defer autoreleasePool()()
	const (
		nsDatePickerStyleTextFieldAndStepper = 0
		nsDatePickerStyleClockAndCalendar    = 1
		nsDatePickerModeSingle               = 0
		nsDatePickerModeRange                = 1
	)
	picker := nsControl{newView(classNamed("NSDatePicker"), nsRect{})}
	pickerStyle := nsDatePickerStyleTextFieldAndStepper
	if style == 1 {
		pickerStyle = nsDatePickerStyleClockAndCalendar
	}
	sendVO(picker.id, selector("setDatePickerStyle:"), uintptr(pickerStyle))
	sendVO(picker.id, selector("setDatePickerElements:"), uintptr(elements))
	sendVO(picker.id, selector("setTimeZone:"), uintptr(utcTimeZone()))
	calendar := id(sendO(classNamed("NSCalendar"), selector("alloc")))
	calendar = id(sendOO(calendar, selector("initWithCalendarIdentifier:"),
		uintptr(constantString("NSCalendarIdentifierGregorian").id)))
	(nsObject{calendar}).autorelease()
	sendVO(calendar, selector("setTimeZone:"), uintptr(utcTimeZone()))
	sendVO(picker.id, selector("setCalendar:"), uintptr(calendar))
	if clock == 1 || clock == 2 {
		identifier := nsString{nsObject{id(sendO(id(sendO(classNamed("NSLocale"), selector("currentLocale"))),
			selector("localeIdentifier")))}}.goString()
		if clock == 2 {
			identifier += "@hours=h23"
		} else {
			identifier += "@hours=h12"
		}
		locale := sendOO(classNamed("NSLocale"), selector("localeWithLocaleIdentifier:"),
			uintptr(newString(identifier).id))
		sendVO(picker.id, selector("setLocale:"), locale)
	}
	if minimum != 0 {
		sendVO(picker.id, selector("setMinDate:"), uintptr(dateWithTimeIntervalSince1970(minimum)))
	}
	if maximum != 0 {
		sendVO(picker.id, selector("setMaxDate:"), uintptr(dateWithTimeIntervalSince1970(maximum)))
	}
	mode := nsDatePickerModeSingle
	if rangeMode != 0 {
		mode = nsDatePickerModeRange
	} else {
		interval = 0
	}
	sendVO(picker.id, selector("setDatePickerMode:"), uintptr(mode))
	sendVO(picker.id, selector("setDateValue:"), uintptr(dateWithTimeIntervalSince1970(value)))
	sendVD(picker.id, selector("setTimeInterval:"), interval)
	target := newControlTarget(picker.id, picker, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(picker.nsView, target))
}

// PickedDate returns the date of a date picker and the interval of a range.
func (view *nativeView) PickedDate() (value, interval float64) {
	picker := view.object
	date := id(sendO(picker, selector("dateValue")))
	return sendD(date, selector("timeIntervalSince1970")), sendD(picker, selector("timeInterval"))
}

func (view *nativeView) SetPickedDate(value, interval float64) {
	defer autoreleasePool()()
	const nsDatePickerModeRange = 1
	picker := view.object
	sendVO(picker, selector("setDateValue:"), uintptr(dateWithTimeIntervalSince1970(value)))
	if sendO(picker, selector("datePickerMode")) == nsDatePickerModeRange {
		sendVD(picker, selector("setTimeInterval:"), interval)
	}
}

// NewCalendar makes a graphical NSDatePicker that selects one date or a
// range. AppKit selects no disjoint dates and shows the month of the first
// selected date, so CalendarMultiple and another visible month return errors
// that wrap ErrNotSupported.
func (win *nativeWindow) NewCalendar(selection int, dates []float64, visibleMonth float64) (component.NativeView, error) {
	if ui.CalendarSelection(selection) == ui.CalendarMultiple {
		return nil, fmt.Errorf("ui/cocoa: calendars cannot select disjoint dates: %w", ui.ErrNotSupported)
	}
	start, interval := dateRange(dates)
	if visibleMonth != 0 && visibleMonth != firstOfMonth(start) {
		return nil, unsupported.Error("ui/cocoa: a calendar visible month apart from the selected date")
	}
	rangeMode := 0
	if ui.CalendarSelection(selection) == ui.CalendarRange {
		rangeMode = 1
	}
	return win.NewDatePicker(1, component.DatePickerYearMonthDay, start, 0, 0, rangeMode, interval, 0), nil
}

// dateRange returns the first of sorted dates and the seconds to the last.
func dateRange(dates []float64) (start, interval float64) {
	if len(dates) == 0 {
		return 0, 0
	}
	return dates[0], dates[len(dates)-1] - dates[0]
}

// firstOfMonth returns the first day of the month of a date in seconds since
// 1970.
func firstOfMonth(seconds float64) float64 {
	value := time.Unix(0, int64(seconds*float64(time.Second))).UTC()
	month := time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC)
	return float64(month.UnixNano()) / float64(time.Second)
}

// CalendarDates returns the selected date of a calendar, or the first and
// last dates of its range.
func (view *nativeView) CalendarDates() []float64 {
	value, interval := view.PickedDate()
	if interval <= 0 {
		return []float64{value}
	}
	return []float64{value, value + interval}
}

// SetCalendarDates selects sorted dates: one date, or the range from the
// first to the last.
func (view *nativeView) SetCalendarDates(dates []float64) {
	view.SetPickedDate(dateRange(dates))
}

// VisibleMonth returns the first day of the month that the calendar shows,
// which is the month of the selected date.
func (view *nativeView) VisibleMonth() float64 {
	value, _ := view.PickedDate()
	return firstOfMonth(value)
}

// SetVisibleMonth panics with ErrNotSupported for a month apart from the
// month of the selected date. AppKit shows no other month.
func (view *nativeView) SetVisibleMonth(month float64) {
	if month != view.VisibleMonth() {
		unsupported.Panic("ui/cocoa: Calendar.SetVisibleMonth")
	}
}

// ---- Color well ----

// colorWellClass is GKColorWell, a color well that shows the opacity in the
// color panel when it allows alpha.
var colorWellClass = sync.OnceValue(func() id {
	return defineClass("GKColorWell", "NSColorWell", nil,
		method{"activate:", "v:o", func(self id, exclusive uintptr) {
			allowsAlpha, _ := boundObject(self).(bool)
			panel := id(sendO(classNamed("NSColorPanel"), selector("sharedColorPanel")))
			sendVO(panel, selector("setShowsAlpha:"), boolArgument(allowsAlpha))
			superSendVO(self, classNamed("NSColorWell"), selector("activate:"), exclusive&0xff)
		}},
	)
})

func (win *nativeWindow) NewColorWell(red, green, blue, alpha float64, allowsAlpha bool) component.NativeView {
	defer autoreleasePool()()
	well := newView(colorWellClass(), makeRect(0, 0, 44, 24))
	bindObject(well.id, allowsAlpha)
	sendVO(well.id, selector("setColor:"), uintptr(colorWithSRGB(red, green, blue, alpha).id))
	target := newControlTarget(well.id, nsControl{well}, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(well, target))
}

// ColorWellColor returns the red, green, blue and alpha of the color, from 0
// to 1.
func (view *nativeView) ColorWellColor() [4]float64 {
	defer autoreleasePool()()
	return nsColor{nsObject{id(sendO(view.object, selector("color")))}}.sRGBComponents()
}

func (view *nativeView) SetColorWellColor(red, green, blue, alpha float64) {
	defer autoreleasePool()()
	sendVO(view.object, selector("setColor:"), uintptr(colorWithSRGB(red, green, blue, alpha).id))
}

// ---- Font picker ----

// fontPicker is the state of GKFontPicker: a preview of the font and a button
// that opens the font panel, in a row.
type fontPicker struct {
	preview nsTextField
	font    nsFont
}

// setFont shows a font in the preview.
func (f *fontPicker) setFont(view id, font nsFont) {
	font.retain()
	f.font.release()
	f.font = font
	name := nsString{nsObject{id(sendO(font.id, selector("displayName")))}}
	if name.isNil() {
		name = nsString{nsObject{id(sendO(font.id, selector("familyName")))}}
	}
	text := fmt.Sprintf("%s %g", name.goString(), sendD(font.id, selector("pointSize")))
	f.preview.setStringValue(text)
	descriptor := sendO(font.id, selector("fontDescriptor"))
	preview := nsFont{nsObject{id(sendOOD(classNamed("NSFont"), selector("fontWithDescriptor:size:"), descriptor,
		systemFontSize()))}}
	if preview.isNil() {
		preview = font
	}
	f.preview.setFont(preview)
	(nsObject{view}).setAccessibilityValueDescription(text)
}

var fontPickerClass = sync.OnceValue(func() id {
	rowViewClass()
	return defineClass("GKFontPicker", "GKRowView", nil,
		method{"dealloc", "v:", func(self id) {
			if state, ok := boundObject(self).(*fontPicker); ok {
				state.font.release()
			}
			unbindObject(self)
			superSendV(self, classNamed("NSView"), selector("dealloc"))
		}},
		method{"open:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*fontPicker)
			manager := sharedFontManager()
			sendVO(manager, selector("setTarget:"), uintptr(self))
			sendVO(manager, selector("setAction:"), uintptr(selector("changeFont:")))
			sendVOO(manager, selector("setSelectedFont:isMultiple:"), uintptr(state.font.id), boolArgument(false))
			sendVO(manager, selector("orderFrontFontPanel:"), uintptr(self))
		}},
		method{"changeFont:", "v:o", func(self id, sender uintptr) {
			state := boundObject(self).(*fontPicker)
			font := nsFont{nsObject{id(sendOO(id(sender), selector("convertFont:"), uintptr(state.font.id)))}}
			state.setFont(self, font)
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

func (win *nativeWindow) NewFontPicker(family string, size float64, weight int, isItalic bool) component.NativeView {
	defer autoreleasePool()()
	view := newView(fontPickerClass(), nsRect{})
	state := &fontPicker{preview: labelWithString("")}
	bindObject(view.id, state)
	font := fontFor(family, size, weight, isItalic)
	if font.isNil() {
		font = systemFontOfSize(systemFontSize())
	}
	state.setFont(view.id, font)
	view.addSubview(state.preview.nsView)
	view.addSubview(buttonWithTitle("Choose…", view.id, selector("open:")).nsView)
	return componentView(win.adoptControl(view))
}

func (view *nativeView) SetPickedFont(family string, size float64, weight int, isItalic bool) {
	state, _ := boundObject(view.object).(*fontPicker)
	if state == nil {
		return
	}
	defer autoreleasePool()()
	if font := fontFor(family, size, weight, isItalic); !font.isNil() {
		state.setFont(view.object, font)
	}
}

// PickedFont returns the family, the size, the CSS weight and the style of
// the chosen font. The family of the system font is "System".
func (view *nativeView) PickedFont() (family string, size float64, weight int, isItalic bool) {
	state, _ := boundObject(view.object).(*fontPicker)
	if state == nil {
		return "", 0, 0, false
	}
	defer autoreleasePool()()
	const nsItalicFontMask = 1
	font := state.font.id
	manager := sharedFontManager()
	traits := sendOO(manager, selector("traitsOfFont:"), uintptr(font))
	switch managerWeight := int(sendOO(manager, selector("weightOfFont:"), uintptr(font))); {
	case managerWeight >= 9:
		weight = 700
	case managerWeight >= 6:
		weight = 500
	default:
		weight = 400
	}
	family = nsString{nsObject{id(sendO(font, selector("familyName")))}}.goString()
	if (nsString{nsObject{id(sendO(font, selector("fontName")))}}).hasPrefix(".") {
		family = "System"
	}
	return family, sendD(font, selector("pointSize")), weight, traits&nsItalicFontMask != 0
}

// ---- Key recorder ----

// keyRecorder is the state of GKKeyRecorder, which records the next key that
// the user presses after a click.
type keyRecorder struct {
	display     string
	isRecording bool
}

// The modifiers of a recorded key.
const (
	recordedCommand = 1 << iota
	recordedControl
	recordedOption
	recordedShift
)

// record ends the recording with a key event, and reports whether the
// recorder took the event. Escape cancels the recording, and Delete clears
// the shortcut.
func (k *keyRecorder) record(self id, event nsEvent) bool {
	const (
		keyDelete        = 51
		keyEscape        = 53
		keyForwardDelete = 117
	)
	if !k.isRecording {
		return false
	}
	k.isRecording = false
	asView(self).setNeedsDisplay()
	code := event.keyCode()
	flags := event.modifierFlags()
	if code == keyEscape && flags&(nsEventModifierFlagCommand|nsEventModifierFlagControl|nsEventModifierFlagOption) == 0 {
		return true
	}
	if (code == keyDelete || code == keyForwardDelete) && flags == 0 {
		sendFromView(self, component.KeyRecordEvent{})
		return true
	}
	modifiers := 0
	for _, flag := range []struct{ native, recorded int }{
		{nsEventModifierFlagCommand, recordedCommand},
		{nsEventModifierFlagControl, recordedControl},
		{nsEventModifierFlagOption, recordedOption},
		{nsEventModifierFlagShift, recordedShift},
	} {
		if flags&uint(flag.native) != 0 {
			modifiers |= flag.recorded
		}
	}
	label := strings.ToUpper(event.charactersIgnoringModifiers().goString())
	sendFromView(self, component.KeyRecordEvent{Modifiers: modifiers, Key: int(macKey(code)), Label: label})
	return true
}

// startRecording takes the keyboard focus and records the next key.
func (k *keyRecorder) startRecording(self id) {
	view := asView(self)
	if view.window().makeFirstResponder(view.nsResponder) {
		k.isRecording = true
		view.setNeedsDisplay()
	}
}

var keyRecorderClass = sync.OnceValue(func() id {
	return defineClass("GKKeyRecorder", "NSView", nil,
		method{"isFlipped", "b:", func(id) bool { return true }},
		method{"acceptsFirstResponder", "b:", func(id) bool { return true }},
		method{"isAccessibilityElement", "b:", func(id) bool { return true }},
		method{"accessibilityRole", "o:", func(id) uintptr {
			return uintptr(constantString("NSAccessibilityButtonRole").id)
		}},
		method{"accessibilityLabel", "o:", func(id) uintptr {
			return uintptr(newString("Shortcut").id)
		}},
		method{"accessibilityValue", "o:", func(self id) uintptr {
			return uintptr(newString(boundObject(self).(*keyRecorder).display).id)
		}},
		method{"accessibilityPerformPress", "b:", func(self id) bool {
			boundObject(self).(*keyRecorder).startRecording(self)
			return true
		}},
		method{"fittingSize", "s:", func(id) nsSize { return nsSize{width: 140, height: 24} }},
		method{"drawRect:", "v:r", func(self id, _ nsRect) {
			state := boundObject(self).(*keyRecorder)
			bounds := asView(self).bounds()
			path := bezierPathWithRoundedRect(insetRect(bounds, 0.5, 0.5), 5)
			namedColor("controlBackgroundColor").setFill()
			path.fill()
			if state.isRecording {
				namedColor("keyboardFocusIndicatorColor").setStroke()
			} else {
				namedColor("separatorColor").setStroke()
			}
			path.stroke()
			text, color := "Record Shortcut", "secondaryLabelColor"
			switch {
			case state.isRecording:
				text = "Type shortcut…"
			case state.display != "":
				text, color = state.display, "labelColor"
			}
			attributes := newDictionary(
				[]id{constantString("NSFontAttributeName").id, constantString("NSForegroundColorAttributeName").id},
				[]id{systemFontOfSize(systemFontSize()).id, namedColor(color).id})
			label := newString(text)
			size := label.sizeWithAttributes(attributes)
			label.drawAtPoint(nsPoint{x: bounds.size.width/2 - size.width/2, y: bounds.size.height/2 - size.height/2},
				attributes)
		}},
		method{"mouseDown:", "v:o", func(self id, _ uintptr) {
			boundObject(self).(*keyRecorder).startRecording(self)
		}},
		method{"resignFirstResponder", "b:", func(self id) bool {
			boundObject(self).(*keyRecorder).isRecording = false
			asView(self).setNeedsDisplay()
			return true
		}},
		method{"keyDown:", "v:o", func(self id, event uintptr) {
			if !boundObject(self).(*keyRecorder).record(self, nsEvent{nsObject{id(event)}}) {
				superSendVO(self, classNamed("NSView"), selector("keyDown:"), event)
			}
		}},
		method{"performKeyEquivalent:", "b:o", func(self id, event uintptr) bool {
			return asView(self).window().firstResponder().id == self &&
				boundObject(self).(*keyRecorder).record(self, nsEvent{nsObject{id(event)}})
		}},
	)
})

func (win *nativeWindow) NewKeyRecorder() component.NativeView {
	defer autoreleasePool()()
	view := newView(keyRecorderClass(), nsRect{})
	bindObject(view.id, &keyRecorder{})
	return componentView(win.adoptControl(view))
}

// SetRecordedKey shows the text of a shortcut.
func (view *nativeView) SetRecordedKey(shortcutText string) {
	if state, ok := boundObject(view.object).(*keyRecorder); ok {
		state.display = shortcutText
		asView(view.object).setNeedsDisplay()
	}
}
