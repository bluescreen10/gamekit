//go:build darwin && cgo

package cocoa

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"github.com/bluescreen10/gamekit/ui/internal/unsupported"
)

// ---- Targets ----

// controlTarget is the state of GKControlTarget. It reports the actions and the
// text changes of the controls of a view as the events of that view.
type controlTarget struct {
	owner id
	// event returns the event of an action of a control.
	event func(sender id) any
}

var controlTargetClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKControlTarget", "NSObject",
		[]string{"NSTextFieldDelegate", "NSComboBoxDelegate", "NSSearchFieldDelegate"},
		objc.Method{Selector: "fire:", Shape: "v:o", Function: func(self id, sender uintptr) {
			target := objc.Bound(self).(*controlTarget)
			sendFromView(target.owner, target.event(id(sender)))
		}},
		objc.Method{Selector: "controlTextDidChange:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromView(objc.Bound(self).(*controlTarget).owner, component.TextChangeEvent{})
		}},
		objc.Method{Selector: "comboBoxSelectionDidChange:", Shape: "v:o", Function: func(self id, notification uintptr) {
			combo := id(objc.SendO(id(notification), selObject))
			index := int(objc.SendO(combo, selIndexOfSelectedItem))
			if index < 0 || index >= int(objc.SendO(combo, selNumberOfItems)) {
				return
			}
			item := nsString{nsObject{id(objc.SendOO(combo, selItemObjectValueAtIndex, uintptr(index)))}}
			sendFromView(objc.Bound(self).(*controlTarget).owner, component.TextChangeEvent{Text: item.goString()})
		}},
		// controlTextDidBeginEditing: gives the field editor the spell
		// checking and the pending selection of a GKTextField.
		objc.Method{Selector: "controlTextDidBeginEditing:", Shape: "v:o", Function: func(self id, notification uintptr) {
			field := id(objc.SendO(id(notification), selObject))
			state, ok := objc.Bound(field).(*textField)
			if !ok {
				return
			}
			info := nsDictionary{nsObject{id(objc.SendO(id(notification), selUserInfo))}}
			if editor := info.objectForKey(newString("NSFieldEditor").id); editor != 0 {
				state.beginEditing(editor)
			}
		}},
		// choose: puts a suggestion of a search field into the field.
		objc.Method{Selector: "choose:", Shape: "v:o", Function: func(self id, item uintptr) {
			owner := objc.Bound(self).(*controlTarget).owner
			title := nsString{nsObject{id(objc.SendO(id(item), selTitle))}}
			objc.SendVO(owner, selSetStringValue, uintptr(title.id))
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
	objc.Bind(target, &controlTarget{owner: owner, event: event})
	control.setTarget(target)
	control.setAction(selFire)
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
	return objc.DefineClass("GKRowView", "GKLayoutView", nil,
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			bounds := asView(self).bounds()
			subviews := asView(self).subviews().objects()
			x := 0.0
			for i, object := range subviews {
				view := asView(object)
				size := view.fittingSize()
				width := size.Width
				if i == len(subviews)-1 {
					width = max(size.Width, bounds.Size.Width-x)
				}
				if i == 0 && len(subviews) > 1 && view.isKindOfClass(classNSTextField) &&
					(nsTextField{nsControl{view}}).isEditable() {
					rest := 0.0
					for _, other := range subviews[1:] {
						rest += asView(other).fittingSize().Width + 4
					}
					width = max(40, bounds.Size.Width-rest)
				}
				view.setFrame(objc.MakeRect(x, (bounds.Size.Height-size.Height)/2, width, size.Height))
				x += width + 4
			}
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			var size nsSize
			for _, object := range asView(self).subviews().objects() {
				fitting := asView(object).fittingSize()
				size.Width += fitting.Width + 4
				size.Height = max(size.Height, fitting.Height)
			}
			size.Width = max(0, size.Width-4)
			return size
		}},
	)
})

// ---- Toggle button ----

func (win *nativeWindow) NewToggleButton(text string, source ui.IconSource, checked, toolbar bool) component.NativeView {
	defer objc.AutoreleasePool()()
	const (
		nsButtonTypePushOnPushOff   = 1
		nsBezelStyleRounded         = 1
		nsBezelStyleTexturedRounded = 11
		nsNoImage                   = 0
		nsImageLeading              = 7
	)
	button := buttonWithTitle(text, 0, 0)
	button.retain()
	objc.SendVO(button.id, selSetButtonType, nsButtonTypePushOnPushOff)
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
	objc.SendVO(button.id, selSetImagePosition, uintptr(position))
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
	objc.SendVO(s.control.id, selSetAccessibilityValueDescription, text)
}

var switchViewClass = sync.OnceValue(func() id {
	layoutViewClass()
	return objc.DefineClass("GKSwitchView", "GKLayoutView", nil,
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*switchView).control.id)
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			state := objc.Bound(self).(*switchView)
			bounds := asView(self).bounds()
			toggle := state.control.fittingSize()
			state.control.setFrame(objc.MakeRect(bounds.Size.Width-toggle.Width, (bounds.Size.Height-toggle.Height)/2,
				toggle.Width, toggle.Height))
			text := state.label.fittingSize()
			state.label.setFrame(objc.MakeRect(0, (bounds.Size.Height-text.Height)/2,
				max(0, bounds.Size.Width-toggle.Width-8), text.Height))
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			state := objc.Bound(self).(*switchView)
			toggle := state.control.fittingSize()
			var text nsSize
			if state.label.stringValue() != "" {
				text = state.label.fittingSize()
			}
			gap := 0.0
			if text.Width > 0 {
				gap = 8
			}
			return nsSize{Width: text.Width + gap + toggle.Width, Height: max(text.Height, toggle.Height)}
		}},
	)
})

func (win *nativeWindow) NewSwitch(text, onText, offText string, checked bool, size int) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(switchViewClass(), nsRect{})
	control := nsControl{newView(classNSSwitch, nsRect{})}
	control.autorelease()
	control.setControlSize(size)
	control.setState(stateValue(checked))
	control.setAccessibilityLabel(text)
	state := &switchView{control: control, label: labelWithString(text), onText: onText, offText: offText}
	objc.Bind(view.id, state)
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
	state, _ := objc.Bound(view.object).(*switchView)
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
	defer objc.AutoreleasePool()()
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
	return objc.DefineClass("GKPasswordField", "GKLayoutView", nil,
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*passwordField).active().id)
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			state := objc.Bound(self).(*passwordField)
			bounds := asView(self).bounds()
			button := 0.0
			if !state.reveal.isHidden() {
				button = 24
			}
			field := objc.MakeRect(0, 0, max(0, bounds.Size.Width-button), bounds.Size.Height)
			state.secure.setFrame(field)
			state.plain.setFrame(field)
			state.reveal.setFrame(objc.MakeRect(bounds.Size.Width-22, (bounds.Size.Height-20)/2, 20, 20))
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			state := objc.Bound(self).(*passwordField)
			return nsSize{Width: 200, Height: max(22, state.secure.fittingSize().Height)}
		}},
		objc.Method{Selector: "toggle:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*passwordField)
			state.setRevealed(!state.isRevealed)
			sendFromView(self, component.ExpandEvent{Expanded: state.isRevealed})
		}},
	)
})

func (win *nativeWindow) NewPasswordField(placeholder string, hasRevealButton bool) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(passwordFieldClass(), nsRect{})
	state := &passwordField{
		secure: nsTextField{nsControl{newView(classNSSecureTextField, nsRect{})}},
		plain:  nsTextField{nsControl{newView(classNSTextField, nsRect{})}},
		reveal: buttonWithImage(systemSymbol("eye", "Show password"), view.id, selToggle),
	}
	state.secure.autorelease()
	state.plain.autorelease()
	objc.Bind(view.id, state)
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
	state, _ := objc.Bound(view.object).(*passwordField)
	return state
}

func (view *nativeView) PasswordText() string {
	state := view.passwordField()
	if state == nil {
		return ""
	}
	defer objc.AutoreleasePool()()
	return state.active().stringValue()
}

func (view *nativeView) SetPassword(text, placeholder string, isRevealed bool) {
	state := view.passwordField()
	if state == nil {
		return
	}
	defer objc.AutoreleasePool()()
	state.setRevealed(isRevealed)
	state.active().setStringValue(text)
	state.secure.setPlaceholderString(placeholder)
	state.plain.setPlaceholderString(placeholder)
}

// ---- Search field ----

func (win *nativeWindow) NewSearchField(text, placeholder string) component.NativeView {
	defer objc.AutoreleasePool()()
	field := nsTextField{nsControl{newView(classNSSearchField, nsRect{})}}
	field.setStringValue(text)
	field.setPlaceholderString(placeholder)
	objc.SendVO(field.id, selSetSendsSearchStringImmediately, boolArgument(false))
	objc.SendVO(field.id, selSetSendsWholeSearchString, boolArgument(true))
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
	defer objc.AutoreleasePool()()
	menu := newMenu("Suggestions")
	(nsObject{menu}).autorelease()
	for _, suggestion := range suggestions {
		item := newMenuItem(newString(suggestion), selChoose, "")
		objc.SendVO(item, selSetTarget, uintptr(view.owned[0]))
		objc.SendVO(menu, selAddItem, uintptr(item))
	}
	var template uintptr
	if len(suggestions) > 0 {
		template = uintptr(menu)
	}
	objc.SendVO(view.object, selSetSearchMenuTemplate, template)
}

// ---- Number field ----

// numberField is the state of GKNumberField: a field and a stepper in a row.
type numberField struct {
	field   nsTextField
	stepper nsControl
}

var numberFieldClass = sync.OnceValue(func() id {
	rowViewClass()
	return objc.DefineClass("GKNumberField", "GKRowView", nil,
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*numberField).field.id)
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			state := objc.Bound(self).(*numberField)
			return nsSize{Width: 120, Height: max(22, state.stepper.fittingSize().Height)}
		}},
		objc.Method{Selector: "fieldChanged:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*numberField)
			minimum := objc.SendD(state.stepper.id, selMinValue)
			maximum := objc.SendD(state.stepper.id, selMaxValue)
			value := max(minimum, min(maximum, state.field.doubleValue()))
			state.stepper.setDoubleValue(value)
			state.field.setDoubleValue(value)
			sendFromView(self, component.ChangeEvent{})
		}},
		objc.Method{Selector: "stepped:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*numberField)
			state.field.setDoubleValue(state.stepper.doubleValue())
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

// newStepper returns a stepper from minimum to maximum by step, or by 1 for
// a step that is not positive.
func newStepper(minimum, maximum, value, step float64, wraps bool) nsControl {
	stepper := nsControl{newView(classNSStepper, nsRect{})}
	objc.SendVD(stepper.id, selSetMinValue, minimum)
	objc.SendVD(stepper.id, selSetMaxValue, maximum)
	if step <= 0 {
		step = 1
	}
	objc.SendVD(stepper.id, selSetIncrement, step)
	objc.SendVO(stepper.id, selSetValueWraps, boolArgument(wraps))
	stepper.setDoubleValue(value)
	return stepper
}

func (win *nativeWindow) NewNumberField(minimum, maximum, value, step float64, decimals int) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(numberFieldClass(), nsRect{})
	formatter := newObject(classNSNumberFormatter)
	(nsObject{formatter}).autorelease()
	const nsNumberFormatterDecimalStyle = 1
	objc.SendVO(formatter, selSetNumberStyle, nsNumberFormatterDecimalStyle)
	objc.SendVO(formatter, selSetMinimum, uintptr(numberWithDouble(minimum).id))
	objc.SendVO(formatter, selSetMaximum, uintptr(numberWithDouble(maximum).id))
	objc.SendVO(formatter, selSetMinimumFractionDigits, uintptr(decimals))
	objc.SendVO(formatter, selSetMaximumFractionDigits, uintptr(decimals))
	objc.SendVO(formatter, selSetUsesGroupingSeparator, boolArgument(false))
	state := &numberField{
		field:   nsTextField{nsControl{newView(classNSTextField, nsRect{})}},
		stepper: newStepper(minimum, maximum, value, step, false),
	}
	state.field.autorelease()
	state.stepper.autorelease()
	objc.Bind(view.id, state)
	objc.SendVO(state.field.id, selSetFormatter, uintptr(formatter))
	state.field.setAlignment(nsTextAlignmentRight)
	state.field.setDoubleValue(value)
	state.field.setTarget(view.id)
	state.field.setAction(selFieldChanged)
	state.stepper.setTarget(view.id)
	state.stepper.setAction(selStepped)
	view.addSubview(state.field.nsView)
	view.addSubview(state.stepper.nsView)
	return componentView(win.adoptControl(view))
}

func (view *nativeView) NumberFieldValue() float64 {
	state, _ := objc.Bound(view.object).(*numberField)
	if state == nil {
		return 0
	}
	return state.stepper.doubleValue()
}

func (view *nativeView) SetNumberFieldValue(value float64) {
	state, _ := objc.Bound(view.object).(*numberField)
	if state == nil {
		return
	}
	state.stepper.setDoubleValue(value)
	state.field.setDoubleValue(value)
}

// ---- Editable combo ----

func (win *nativeWindow) NewComboBox(text string, items []string) component.NativeView {
	defer objc.AutoreleasePool()()
	combo := nsTextField{nsControl{newView(classNSComboBox, nsRect{})}}
	objc.SendVO(combo.id, selSetUsesDataSource, boolArgument(false))
	objc.SendVO(combo.id, selSetCompletes, boolArgument(true))
	objc.SendVO(combo.id, selAddItemsWithObjectValues, uintptr(newStringArray(items).id))
	combo.setStringValue(text)
	target := newControlTarget(combo.id, combo.nsControl, constantEvent(component.SubmitEvent{}))
	combo.setDelegate(target)
	return componentView(win.adoptControl(combo.nsView, target))
}

// SetComboItems replaces the items of a combo box and keeps its text.
func (view *nativeView) SetComboItems(items []string) {
	defer objc.AutoreleasePool()()
	combo := nsControl{asView(view.object)}
	text := combo.stringValue()
	objc.SendV(combo.id, selRemoveAllItems)
	objc.SendVO(combo.id, selAddItemsWithObjectValues, uintptr(newStringArray(items).id))
	combo.setStringValue(text)
}

// ---- Segmented control ----

func (win *nativeWindow) NewSegmentedControl(items []ui.Segment, mode ui.SelectionMode) component.NativeView {
	defer objc.AutoreleasePool()()
	const (
		nsSegmentSwitchTrackingSelectOne = 0
		nsSegmentSwitchTrackingSelectAny = 1
		nsSegmentSwitchTrackingMomentary = 2
	)
	control := nsControl{newView(classNSSegmentedControl, nsRect{})}
	objc.SendVO(control.id, selSetSegmentCount, uintptr(len(items)))
	tracking := nsSegmentSwitchTrackingSelectOne
	switch mode {
	case 0:
		tracking = nsSegmentSwitchTrackingMomentary
	case 2:
		tracking = nsSegmentSwitchTrackingSelectAny
	}
	objc.SendVO(control.id, selSetTrackingMode, uintptr(tracking))
	for i, item := range items {
		objc.SendVOO(control.id, selSetLabelForSegment, uintptr(newString(item.Text).id), uintptr(i))
		icon := iconImage(item.Icon, 0)
		objc.SendVOO(control.id, selSetImageForSegment, uintptr(icon.id), uintptr(i))
		icon.release()
		objc.SendVOO(control.id, selSetEnabledForSegment, boolArgument(item.Enabled), uintptr(i))
	}
	target := newControlTarget(control.id, control, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(control.nsView, target))
}

func (view *nativeView) IsSegmentSelected(index int) bool {
	return objc.SendBO(view.object, selIsSelectedForSegment, uintptr(index))
}

// ClickedSegment returns the index of the segment that the user clicked last,
// or -1.
func (view *nativeView) ClickedSegment() int {
	return int(objc.SendO(view.object, selSelectedSegment))
}

func (view *nativeView) SetSegmentSelected(index int, isSelected bool) {
	objc.SendVOO(view.object, selSetSelectedForSegment, boolArgument(isSelected), uintptr(index))
}

// ---- Stepper and dial ----

func (win *nativeWindow) NewStepper(minimum, maximum, value, step float64, wraps bool) component.NativeView {
	defer objc.AutoreleasePool()()
	stepper := newStepper(minimum, maximum, value, step, wraps)
	target := newControlTarget(stepper.id, stepper, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(stepper.nsView, target))
}

// NewDial makes a circular slider. The component wraps the values that it sets.
// The circular slider of AppKit stops at its ends when the user drags it, so
// NewDial does not use wraps.
func (win *nativeWindow) NewDial(minimum, maximum, value, step float64, wraps bool) component.NativeView {
	defer objc.AutoreleasePool()()
	const nsSliderTypeCircular = 1
	dial := nsControl{newView(classNSSlider, nsRect{})}
	objc.SendVO(dial.id, selSetSliderType, nsSliderTypeCircular)
	objc.SendVD(dial.id, selSetMinValue, minimum)
	objc.SendVD(dial.id, selSetMaxValue, maximum)
	dial.setDoubleValue(value)
	if step > 0 {
		objc.SendVO(dial.id, selSetNumberOfTickMarks, uintptr(math.Floor((maximum-minimum)/step)+1))
		objc.SendVO(dial.id, selSetAllowsTickMarkValuesOnly, boolArgument(true))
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
	// dragging is the knob that the mouse drags. focusedKnob is the knob that
	// the arrow keys move. 0 is the lower knob and 1 is the upper knob.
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
	return objc.DefineClass("GKRangeSlider", "NSControl", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "acceptsFirstResponder", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "isAccessibilityElement", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "accessibilityRole", Shape: "o:", Function: func(id) uintptr {
			return uintptr(constantString("NSAccessibilitySliderRole").id)
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(id) nsSize { return nsSize{Width: 160, Height: 22} }},
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, _ nsRect) {
			state := objc.Bound(self).(*rangeSlider)
			view := asView(self)
			bounds := view.bounds()
			middle := bounds.Size.Height / 2
			track := objc.MakeRect(rangeSliderInset, middle-2, max(0, bounds.Size.Width-rangeSliderInset*2), 4)
			namedColor("tertiaryLabelColor").colorWithAlphaComponent(0.4).setFill()
			bezierPathWithRoundedRect(track, 2).fill()
			lower := state.position(state.lower, bounds.Size.Width)
			upper := state.position(state.upper, bounds.Size.Width)
			if (nsControl{view}).isEnabled() {
				namedColor("controlAccentColor").setFill()
			} else {
				namedColor("disabledControlTextColor").setFill()
			}
			bezierPathWithRoundedRect(objc.MakeRect(lower, middle-2, upper-lower, 4), 2).fill()
			isFocused := view.window().firstResponder().id == self
			for knob, x := range []float64{lower, upper} {
				namedColor("whiteColor").setFill()
				path := bezierPathWithOvalInRect(objc.MakeRect(x-8, middle-8, 16, 16))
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
		objc.Method{Selector: "mouseDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			view := asView(self)
			if !(nsControl{view}).isEnabled() {
				return
			}
			state := objc.Bound(self).(*rangeSlider)
			view.window().makeFirstResponder(view.nsResponder)
			width := view.bounds().Size.Width
			x := view.convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{}).X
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
			objc.SendVO(self, selMouseDragged, event)
		}},
		objc.Method{Selector: "mouseDragged:", Shape: "v:o", Function: func(self id, event uintptr) {
			state := objc.Bound(self).(*rangeSlider)
			view := asView(self)
			x := view.convertPointFromView(nsEvent{nsObject{id(event)}}.locationInWindow(), nsView{}).X
			value := state.valueAt(x, view.bounds().Size.Width)
			if state.dragging == 0 {
				state.lower = min(value, state.upper)
			} else {
				state.upper = max(value, state.lower)
			}
			state.report(self)
		}},
		objc.Method{Selector: "keyDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			const (
				keyTab   = 48
				keyLeft  = 123
				keyRight = 124
				keyDown  = 125
				keyUp    = 126
			)
			state := objc.Bound(self).(*rangeSlider)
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
				objc.SuperSendVO(self, classNSControl, selKeyDown, event)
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
	defer objc.AutoreleasePool()()
	view := newView(rangeSliderClass(), nsRect{})
	state := &rangeSlider{minimum: minimum, maximum: maximum, lower: lower, upper: upper, step: step}
	objc.Bind(view.id, state)
	state.describe(view.id)
	return componentView(win.adoptControl(view))
}

func (view *nativeView) RangeValues() (lower, upper float64) {
	state, _ := objc.Bound(view.object).(*rangeSlider)
	if state == nil {
		return 0, 0
	}
	return state.lower, state.upper
}

func (view *nativeView) SetRange(lower, upper float64) {
	state, _ := objc.Bound(view.object).(*rangeSlider)
	if state == nil {
		return
	}
	defer objc.AutoreleasePool()()
	state.lower, state.upper = lower, upper
	state.describe(view.object)
	asView(view.object).setNeedsDisplay()
}

// ---- Dates and times ----

// Dates are seconds since 1970 in UTC. Pickers show and edit them in UTC, so
// that a calendar date never shifts with the local time zone.

// utcTimeZone returns the time zone of UTC.
func utcTimeZone() id {
	return id(objc.SendOO(classNSTimeZone, selTimeZoneForSecondsFromGMT, 0))
}

// dateWithTimeIntervalSince1970 returns a date of seconds since 1970.
func dateWithTimeIntervalSince1970(seconds float64) id {
	return id(objc.SendOD(classNSDate, selDateWithTimeIntervalSince1970, seconds))
}

// NewDatePicker makes an NSDatePicker. Style 1 is the graphical calendar. A
// rangeMode of 1 selects a start date and an interval in seconds.
func (win *nativeWindow) NewDatePicker(style, elements int, value, minimum, maximum float64,
	rangeMode int, interval float64, clock int) component.NativeView {
	defer objc.AutoreleasePool()()
	const (
		nsDatePickerStyleTextFieldAndStepper = 0
		nsDatePickerStyleClockAndCalendar    = 1
		nsDatePickerModeSingle               = 0
		nsDatePickerModeRange                = 1
	)
	picker := nsControl{newView(classNSDatePicker, nsRect{})}
	pickerStyle := nsDatePickerStyleTextFieldAndStepper
	if style == 1 {
		pickerStyle = nsDatePickerStyleClockAndCalendar
	}
	objc.SendVO(picker.id, selSetDatePickerStyle, uintptr(pickerStyle))
	objc.SendVO(picker.id, selSetDatePickerElements, uintptr(elements))
	objc.SendVO(picker.id, selSetTimeZone, uintptr(utcTimeZone()))
	calendar := id(objc.SendO(classNSCalendar, selAlloc))
	calendar = id(objc.SendOO(calendar, selInitWithCalendarIdentifier,
		uintptr(constantString("NSCalendarIdentifierGregorian").id)))
	(nsObject{calendar}).autorelease()
	objc.SendVO(calendar, selSetTimeZone, uintptr(utcTimeZone()))
	objc.SendVO(picker.id, selSetCalendar, uintptr(calendar))
	if clock == 1 || clock == 2 {
		identifier := nsString{nsObject{id(objc.SendO(id(objc.SendO(classNSLocale, selCurrentLocale)),
			selLocaleIdentifier))}}.goString()
		if clock == 2 {
			identifier += "@hours=h23"
		} else {
			identifier += "@hours=h12"
		}
		locale := objc.SendOO(classNSLocale, selLocaleWithLocaleIdentifier,
			uintptr(newString(identifier).id))
		objc.SendVO(picker.id, selSetLocale, locale)
	}
	if minimum != 0 {
		objc.SendVO(picker.id, selSetMinDate, uintptr(dateWithTimeIntervalSince1970(minimum)))
	}
	if maximum != 0 {
		objc.SendVO(picker.id, selSetMaxDate, uintptr(dateWithTimeIntervalSince1970(maximum)))
	}
	mode := nsDatePickerModeSingle
	if rangeMode != 0 {
		mode = nsDatePickerModeRange
	} else {
		interval = 0
	}
	objc.SendVO(picker.id, selSetDatePickerMode, uintptr(mode))
	objc.SendVO(picker.id, selSetDateValue, uintptr(dateWithTimeIntervalSince1970(value)))
	objc.SendVD(picker.id, selSetTimeInterval, interval)
	target := newControlTarget(picker.id, picker, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(picker.nsView, target))
}

// PickedDate returns the date of a date picker and the interval of a range.
func (view *nativeView) PickedDate() (value, interval float64) {
	picker := view.object
	date := id(objc.SendO(picker, selDateValue))
	return objc.SendD(date, selTimeIntervalSince1970), objc.SendD(picker, selTimeInterval)
}

func (view *nativeView) SetPickedDate(value, interval float64) {
	defer objc.AutoreleasePool()()
	const nsDatePickerModeRange = 1
	picker := view.object
	objc.SendVO(picker, selSetDateValue, uintptr(dateWithTimeIntervalSince1970(value)))
	if objc.SendO(picker, selDatePickerMode) == nsDatePickerModeRange {
		objc.SendVD(picker, selSetTimeInterval, interval)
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
	return objc.DefineClass("GKColorWell", "NSColorWell", nil,
		objc.Method{Selector: "activate:", Shape: "v:o", Function: func(self id, exclusive uintptr) {
			allowsAlpha, _ := objc.Bound(self).(bool)
			panel := id(objc.SendO(classNSColorPanel, selSharedColorPanel))
			objc.SendVO(panel, selSetShowsAlpha, boolArgument(allowsAlpha))
			objc.SuperSendVO(self, classNSColorWell, selActivate, exclusive&0xff)
		}},
	)
})

func (win *nativeWindow) NewColorWell(red, green, blue, alpha float64, allowsAlpha bool) component.NativeView {
	defer objc.AutoreleasePool()()
	well := newView(colorWellClass(), objc.MakeRect(0, 0, 44, 24))
	objc.Bind(well.id, allowsAlpha)
	objc.SendVO(well.id, selSetColor, uintptr(colorWithSRGB(red, green, blue, alpha).id))
	target := newControlTarget(well.id, nsControl{well}, constantEvent(component.ChangeEvent{}))
	return componentView(win.adoptControl(well, target))
}

// ColorWellColor returns the red, green, blue and alpha of the color, from 0
// to 1.
func (view *nativeView) ColorWellColor() [4]float64 {
	defer objc.AutoreleasePool()()
	return nsColor{nsObject{id(objc.SendO(view.object, selColor))}}.sRGBComponents()
}

func (view *nativeView) SetColorWellColor(red, green, blue, alpha float64) {
	defer objc.AutoreleasePool()()
	objc.SendVO(view.object, selSetColor, uintptr(colorWithSRGB(red, green, blue, alpha).id))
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
	name := nsString{nsObject{id(objc.SendO(font.id, selDisplayName))}}
	if name.isNil() {
		name = nsString{nsObject{id(objc.SendO(font.id, selFamilyName))}}
	}
	text := fmt.Sprintf("%s %g", name.goString(), objc.SendD(font.id, selPointSize))
	f.preview.setStringValue(text)
	descriptor := objc.SendO(font.id, selFontDescriptor)
	preview := nsFont{nsObject{id(objc.SendOOD(classNSFont, selFontWithDescriptorSize, descriptor,
		systemFontSize()))}}
	if preview.isNil() {
		preview = font
	}
	f.preview.setFont(preview)
	(nsObject{view}).setAccessibilityValueDescription(text)
}

var fontPickerClass = sync.OnceValue(func() id {
	rowViewClass()
	return objc.DefineClass("GKFontPicker", "GKRowView", nil,
		objc.Method{Selector: "dealloc", Shape: "v:", Function: func(self id) {
			if state, ok := objc.Bound(self).(*fontPicker); ok {
				state.font.release()
			}
			objc.Unbind(self)
			objc.SuperSendV(self, classNSView, selDealloc)
		}},
		objc.Method{Selector: "open:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*fontPicker)
			manager := sharedFontManager()
			objc.SendVO(manager, selSetTarget, uintptr(self))
			objc.SendVO(manager, selSetAction, uintptr(selChangeFont))
			objc.SendVOO(manager, selSetSelectedFontIsMultiple, uintptr(state.font.id), boolArgument(false))
			objc.SendVO(manager, selOrderFrontFontPanel, uintptr(self))
		}},
		objc.Method{Selector: "changeFont:", Shape: "v:o", Function: func(self id, sender uintptr) {
			state := objc.Bound(self).(*fontPicker)
			font := nsFont{nsObject{id(objc.SendOO(id(sender), selConvertFont, uintptr(state.font.id)))}}
			state.setFont(self, font)
			sendFromView(self, component.ChangeEvent{})
		}},
	)
})

func (win *nativeWindow) NewFontPicker(family string, size float64, weight int, isItalic bool) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(fontPickerClass(), nsRect{})
	state := &fontPicker{preview: labelWithString("")}
	objc.Bind(view.id, state)
	font := fontFor(family, size, weight, isItalic)
	if font.isNil() {
		font = systemFontOfSize(systemFontSize())
	}
	state.setFont(view.id, font)
	view.addSubview(state.preview.nsView)
	view.addSubview(buttonWithTitle("Choose…", view.id, selOpen).nsView)
	return componentView(win.adoptControl(view))
}

func (view *nativeView) SetPickedFont(family string, size float64, weight int, isItalic bool) {
	state, _ := objc.Bound(view.object).(*fontPicker)
	if state == nil {
		return
	}
	defer objc.AutoreleasePool()()
	if font := fontFor(family, size, weight, isItalic); !font.isNil() {
		state.setFont(view.object, font)
	}
}

// PickedFont returns the family, the size, the CSS weight and the style of
// the chosen font. The family of the system font is "System".
func (view *nativeView) PickedFont() (family string, size float64, weight int, isItalic bool) {
	state, _ := objc.Bound(view.object).(*fontPicker)
	if state == nil {
		return "", 0, 0, false
	}
	defer objc.AutoreleasePool()()
	const nsItalicFontMask = 1
	font := state.font.id
	manager := sharedFontManager()
	traits := objc.SendOO(manager, selTraitsOfFont, uintptr(font))
	switch managerWeight := int(objc.SendOO(manager, selWeightOfFont, uintptr(font))); {
	case managerWeight >= 9:
		weight = 700
	case managerWeight >= 6:
		weight = 500
	default:
		weight = 400
	}
	family = nsString{nsObject{id(objc.SendO(font, selFamilyName))}}.goString()
	if (nsString{nsObject{id(objc.SendO(font, selFontName))}}).hasPrefix(".") {
		family = "System"
	}
	return family, objc.SendD(font, selPointSize), weight, traits&nsItalicFontMask != 0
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
	return objc.DefineClass("GKKeyRecorder", "NSView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "acceptsFirstResponder", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "isAccessibilityElement", Shape: "b:", Function: func(id) bool { return true }},
		objc.Method{Selector: "accessibilityRole", Shape: "o:", Function: func(id) uintptr {
			return uintptr(constantString("NSAccessibilityButtonRole").id)
		}},
		objc.Method{Selector: "accessibilityLabel", Shape: "o:", Function: func(id) uintptr {
			return uintptr(newString("Shortcut").id)
		}},
		objc.Method{Selector: "accessibilityValue", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(newString(objc.Bound(self).(*keyRecorder).display).id)
		}},
		objc.Method{Selector: "accessibilityPerformPress", Shape: "b:", Function: func(self id) bool {
			objc.Bound(self).(*keyRecorder).startRecording(self)
			return true
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(id) nsSize { return nsSize{Width: 140, Height: 24} }},
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, _ nsRect) {
			state := objc.Bound(self).(*keyRecorder)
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
			label.drawAtPoint(nsPoint{X: bounds.Size.Width/2 - size.Width/2, Y: bounds.Size.Height/2 - size.Height/2},
				attributes)
		}},
		objc.Method{Selector: "mouseDown:", Shape: "v:o", Function: func(self id, _ uintptr) {
			objc.Bound(self).(*keyRecorder).startRecording(self)
		}},
		objc.Method{Selector: "resignFirstResponder", Shape: "b:", Function: func(self id) bool {
			objc.Bound(self).(*keyRecorder).isRecording = false
			asView(self).setNeedsDisplay()
			return true
		}},
		objc.Method{Selector: "keyDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			if !objc.Bound(self).(*keyRecorder).record(self, nsEvent{nsObject{id(event)}}) {
				objc.SuperSendVO(self, classNSView, selKeyDown, event)
			}
		}},
		objc.Method{Selector: "performKeyEquivalent:", Shape: "b:o", Function: func(self id, event uintptr) bool {
			return asView(self).window().firstResponder().id == self &&
				objc.Bound(self).(*keyRecorder).record(self, nsEvent{nsObject{id(event)}})
		}},
	)
})

func (win *nativeWindow) NewKeyRecorder() component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(keyRecorderClass(), nsRect{})
	objc.Bind(view.id, &keyRecorder{})
	return componentView(win.adoptControl(view))
}

// SetRecordedKey shows the text of a shortcut.
func (view *nativeView) SetRecordedKey(shortcutText string) {
	if state, ok := objc.Bound(view.object).(*keyRecorder); ok {
		state.display = shortcutText
		asView(view.object).setNeedsDisplay()
	}
}
