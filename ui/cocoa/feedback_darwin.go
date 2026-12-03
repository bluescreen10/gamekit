//go:build darwin && cgo

package cocoa

import (
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// The views below give feedback: info bars, badges, inline validation, empty
// states, tooltips, toasts and progress dialogs. Severity is 0 for
// information, 1 for success, 2 for a warning and 3 for an error.

// severityColor returns the color of a severity.
func severityColor(severity int) nsColor {
	switch severity {
	case 1:
		return namedColor("systemGreenColor")
	case 2:
		return namedColor("systemOrangeColor")
	case 3:
		return namedColor("systemRedColor")
	}
	return namedColor("systemBlueColor")
}

// severityImage returns the symbol of a severity in a point size.
func severityImage(severity int, pointSize float64) nsImage {
	name := "info.circle.fill"
	switch severity {
	case 1:
		name = "checkmark.circle.fill"
	case 2:
		name = "exclamationmark.triangle.fill"
	case 3:
		name = "xmark.octagon.fill"
	}
	return symbolImage(name, pointSize)
}

// actionButtons returns a push button for each action, with the identifier of
// the action, a target and an action selector.
func actionButtons(actions []ui.Action, target id, action sel) []nsButton {
	buttons := make([]nsButton, len(actions))
	for i, each := range actions {
		buttons[i] = buttonWithTitle(each.Text, target, action)
		buttons[i].setIdentifier(each.ID)
		buttons[i].setEnabled(each.Enabled)
	}
	return buttons
}

// addToWindow puts a view into the content of a window, where the component
// layer places it.
func (win *nativeWindow) addToWindow(view nsView) {
	window := nsWindow{nsResponder{nsObject{win.window.id}}}
	window.contentView().addSubview(view)
}

// adoptNewView adopts a view that Go made for a window.
func (win *nativeWindow) adoptNewView(view nsView) *nativeView {
	win.addToWindow(view)
	return adoptView(win, view.id)
}

// sendAction is the method of a view class that reports the action of a
// button, which names the action with its identifier.
func sendAction(self id, sender uintptr) {
	identifier := nsButton{nsControl{nsView{nsResponder{nsObject{id(sender)}}}}}.identifier()
	sendFromView(self, component.ActionEvent{ID: identifier})
}

// ---- Info bar ----

// infoBar is the state of GKInfoBar: a band in the color of its severity with
// an icon, a message, its actions and a close button.
type infoBar struct {
	icon     nsImageView
	message  nsTextField
	close    nsButton
	buttons  []nsButton
	severity int
}

var infoBarClass = sync.OnceValue(func() id {
	layoutViewClass()
	return objc.DefineClass("GKInfoBar", "GKLayoutView", nil,
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, _ nsRect) {
			bar := objc.Bound(self).(*infoBar)
			bounds := insetRect(nsView{nsResponder{nsObject{self}}}.bounds(), 0.5, 0.5)
			path := bezierPathWithRoundedRect(bounds, 6)
			color := severityColor(bar.severity)
			color.colorWithAlphaComponent(0.12).setFill()
			path.fill()
			color.colorWithAlphaComponent(0.45).setStroke()
			path.stroke()
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			bar := objc.Bound(self).(*infoBar)
			bounds := nsView{nsResponder{nsObject{self}}}.bounds()
			height := bounds.Size.Height
			bar.icon.setFrame(objc.MakeRect(10, (height-18)/2, 18, 18))
			right := bounds.Size.Width - 8
			if !bar.close.isHidden() {
				bar.close.setFrame(objc.MakeRect(right-18, (height-18)/2, 18, 18))
				right -= 26
			}
			for i := len(bar.buttons) - 1; i >= 0; i-- {
				size := bar.buttons[i].fittingSize()
				bar.buttons[i].setFrame(objc.MakeRect(right-size.Width, (height-size.Height)/2, size.Width, size.Height))
				right -= size.Width + 6
			}
			bar.message.setPreferredMaxLayoutWidth(max(0, right-36))
			text := bar.message.fittingSize()
			bar.message.setFrame(objc.MakeRect(36, (height-text.Height)/2, max(0, right-36), text.Height))
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			bar := objc.Bound(self).(*infoBar)
			message := bar.message.fittingSize()
			width := 36 + message.Width + 8
			for _, button := range bar.buttons {
				width += button.fittingSize().Width + 6
			}
			if !bar.close.isHidden() {
				width += 26
			}
			return nsSize{Width: width, Height: max(36, message.Height+16)}
		}},
		objc.Method{Selector: "action:", Shape: "v:o", Function: sendAction},
		objc.Method{Selector: "dismiss:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromView(self, component.CloseEvent{})
		}},
	)
})

func (win *nativeWindow) NewInfoBar(isClosable bool, actions []ui.Action) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(infoBarClass(), nsRect{})
	bar := &infoBar{icon: newImageView(), message: wrappingLabelWithString("")}
	bar.close = buttonWithImage(systemSymbol("xmark", "Close"), view.id, selDismiss)
	bar.close.setBordered(false)
	bar.close.setHidden(!isClosable)
	bar.buttons = actionButtons(actions, view.id, selAction)
	objc.Bind(view.id, bar)
	view.addSubview(bar.icon.nsView)
	view.addSubview(bar.message.nsView)
	view.addSubview(bar.close.nsView)
	for _, button := range bar.buttons {
		view.addSubview(button.nsView)
	}
	view.setAccessibilityRole("NSAccessibilityGroupRole")
	return componentView(win.adoptNewView(view))
}

// SetInfoBar sets the severity, the title and the detail of an info bar.
func (view *nativeView) SetInfoBar(severity int, title, detail string) {
	defer objc.AutoreleasePool()()
	object := nsView{nsResponder{nsObject{view.object}}}
	bar, ok := objc.Bound(object.id).(*infoBar)
	if !ok {
		return
	}
	bar.severity = severity
	bar.icon.setImage(severityImage(severity, 15))
	bar.icon.setContentTintColor(severityColor(severity))
	fontKey := constantString("NSFontAttributeName").id
	text := newMutableAttributedString()
	text.appendAttributedString(newAttributedString(title,
		newDictionary([]id{fontKey}, []id{boldSystemFontOfSize(systemFontSize()).id})))
	if detail != "" {
		text.appendAttributedString(newAttributedString("  "+detail,
			newDictionary([]id{fontKey}, []id{systemFontOfSize(systemFontSize()).id})))
	}
	bar.message.setAttributedStringValue(text.nsAttributedString)
	if detail != "" {
		object.setAccessibilityLabel(title + "  " + detail)
	} else {
		object.setAccessibilityLabel(title)
	}
	object.setNeedsLayout()
	object.setNeedsDisplay()
}

// ---- Badge ----

var badgeClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKBadge", "NSTextField", nil,
		objc.Method{Selector: "+cellClass", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(centeredTextFieldCellClass())
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			size := objc.SuperSendS(self, classNSTextField, selFittingSize)
			return nsSize{Width: max(18, size.Width+10), Height: 18}
		}},
	)
})

func (win *nativeWindow) NewBadge() component.NativeView {
	defer objc.AutoreleasePool()()
	badge := nsTextField{nsControl{newView(badgeClass(), nsRect{})}}
	badge.setEditable(false)
	badge.setSelectable(false)
	badge.setBordered(false)
	badge.setDrawsBackground(false)
	badge.setFont(systemFontOfSizeWeight(smallSystemFontSize(), "NSFontWeightSemibold"))
	badge.setTextColor(namedColor("whiteColor"))
	badge.setAlignment(nsTextAlignmentCenter)
	badge.setWantsLayer(true)
	badge.layer().setCornerRadius(9)
	badge.layer().setMasksToBounds(true)
	return componentView(win.adoptNewView(badge.nsView))
}

// SetBadgeValue sets the text, the severity and the accessible value of a
// badge. An empty accessible value is the text.
func (view *nativeView) SetBadgeValue(text string, severity int, accessibleValue string) {
	defer objc.AutoreleasePool()()
	badge := nsTextField{nsControl{nsView{nsResponder{nsObject{view.object}}}}}
	badge.setStringValue(text)
	badge.layer().setBackgroundColor(severityColor(severity))
	if accessibleValue == "" {
		accessibleValue = text
	}
	badge.setAccessibilityValueDescription(accessibleValue)
}

// ---- Inline validation ----

// inlineValidation is the state of GKInlineValidation: an icon and a message
// below a field.
type inlineValidation struct {
	icon  nsImageView
	label nsTextField
}

var inlineValidationClass = sync.OnceValue(func() id {
	layoutViewClass()
	return objc.DefineClass("GKInlineValidation", "GKLayoutView", nil,
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*inlineValidation).label.id)
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			validation := objc.Bound(self).(*inlineValidation)
			width := nsView{nsResponder{nsObject{self}}}.bounds().Size.Width
			validation.icon.setFrame(objc.MakeRect(0, 1, 14, 14))
			validation.label.setPreferredMaxLayoutWidth(max(0, width-18))
			size := validation.label.fittingSize()
			validation.label.setFrame(objc.MakeRect(18, 0, max(0, width-18), size.Height))
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			size := objc.Bound(self).(*inlineValidation).label.fittingSize()
			return nsSize{Width: size.Width + 18, Height: max(16, size.Height)}
		}},
	)
})

func (win *nativeWindow) NewInlineValidation() component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(inlineValidationClass(), nsRect{})
	validation := &inlineValidation{icon: newImageView(), label: wrappingLabelWithString("")}
	validation.label.setFont(systemFontOfSize(smallSystemFontSize()))
	objc.Bind(view.id, validation)
	view.addSubview(validation.icon.nsView)
	view.addSubview(validation.label.nsView)
	return componentView(win.adoptNewView(view))
}

// SetValidation sets the severity and the message of an inline validation.
func (view *nativeView) SetValidation(severity int, text string) {
	defer objc.AutoreleasePool()()
	object := nsView{nsResponder{nsObject{view.object}}}
	validation, ok := objc.Bound(object.id).(*inlineValidation)
	if !ok {
		return
	}
	validation.icon.setImage(severityImage(severity, 11))
	validation.icon.setContentTintColor(severityColor(severity))
	validation.label.setStringValue(text)
	if severity >= 2 {
		validation.label.setTextColor(severityColor(severity))
	} else {
		validation.label.setTextColor(namedColor("secondaryLabelColor"))
	}
	object.setNeedsLayout()
}

// ---- Empty state ----

// emptyState is the state of GKEmptyState: an icon, a title, a detail and
// the buttons of actions, centered in the view.
type emptyState struct {
	icon    nsImageView
	title   nsTextField
	detail  nsTextField
	buttons []nsButton
}

// contentHeight returns the height of the content in a width.
func (state *emptyState) contentHeight(width float64) float64 {
	height := 0.0
	if !state.icon.image().isNil() {
		height = 56
	}
	state.title.setPreferredMaxLayoutWidth(width)
	state.detail.setPreferredMaxLayoutWidth(width)
	height += state.title.fittingSize().Height + 6
	if state.detail.stringValue() != "" {
		height += state.detail.fittingSize().Height + 12
	}
	if len(state.buttons) > 0 {
		height += 32
	}
	return height
}

var emptyStateClass = sync.OnceValue(func() id {
	layoutViewClass()
	return objc.DefineClass("GKEmptyState", "GKLayoutView", nil,
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			state := objc.Bound(self).(*emptyState)
			bounds := nsView{nsResponder{nsObject{self}}}.bounds()
			width := min(bounds.Size.Width-32, 360)
			x := (bounds.Size.Width - width) / 2
			y := max(0, (bounds.Size.Height-state.contentHeight(width))/2)
			middle := bounds.Size.Width / 2
			if !state.icon.image().isNil() {
				state.icon.setFrame(objc.MakeRect(middle-24, y, 48, 48))
				y += 56
			}
			title := state.title.fittingSize()
			state.title.setFrame(objc.MakeRect(x, y, width, title.Height))
			y += title.Height + 6
			if state.detail.stringValue() != "" {
				detail := state.detail.fittingSize()
				state.detail.setFrame(objc.MakeRect(x, y, width, detail.Height))
				y += detail.Height + 12
			}
			total := 0.0
			for _, button := range state.buttons {
				total += button.fittingSize().Width + 8
			}
			buttonX := middle - (total-8)/2
			for _, button := range state.buttons {
				size := button.fittingSize()
				button.setFrame(objc.MakeRect(buttonX, y, size.Width, size.Height))
				buttonX += size.Width + 8
			}
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			return nsSize{Width: 280, Height: objc.Bound(self).(*emptyState).contentHeight(280)}
		}},
		objc.Method{Selector: "action:", Shape: "v:o", Function: sendAction},
	)
})

func (win *nativeWindow) NewEmptyState(source ui.IconSource, actions []ui.Action) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(emptyStateClass(), nsRect{})
	state := &emptyState{icon: newImageView(), title: wrappingLabelWithString(""),
		detail: wrappingLabelWithString("")}
	if icon := iconImage(source, 0); !icon.isNil() {
		icon.autorelease()
		configuration := id(objc.SendODD(classNSImageSymbolConfiguration, selConfigurationWithPointSizeWeight,
			40, objc.SymbolFloat("NSFontWeightLight")))
		if configured := id(objc.SendOO(icon.id, selImageWithSymbolConfiguration, uintptr(configuration))); configured != 0 {
			icon = nsImage{nsObject{configured}}
		}
		state.icon.setImage(icon)
	}
	state.icon.setContentTintColor(namedColor("tertiaryLabelColor"))
	title3 := constantString("NSFontTextStyleTitle3")
	state.title.setFont(nsFont{nsObject{id(objc.SendOOO(classNSFont, selPreferredFontForTextStyleOptions,
		uintptr(title3.id), uintptr(newDictionary(nil, nil).id)))}})
	state.title.setAlignment(nsTextAlignmentCenter)
	state.detail.setTextColor(namedColor("secondaryLabelColor"))
	state.detail.setAlignment(nsTextAlignmentCenter)
	state.buttons = actionButtons(actions, view.id, selAction)
	objc.Bind(view.id, state)
	view.addSubview(state.icon.nsView)
	view.addSubview(state.title.nsView)
	view.addSubview(state.detail.nsView)
	for _, button := range state.buttons {
		view.addSubview(button.nsView)
	}
	view.setAccessibilityRole("NSAccessibilityGroupRole")
	return componentView(win.adoptNewView(view))
}

// SetEmptyState sets the title and the detail of an empty state.
func (view *nativeView) SetEmptyState(title, detail string) {
	defer objc.AutoreleasePool()()
	object := nsView{nsResponder{nsObject{view.object}}}
	state, ok := objc.Bound(object.id).(*emptyState)
	if !ok {
		return
	}
	state.title.setStringValue(title)
	state.detail.setStringValue(detail)
	object.setAccessibilityLabel(title)
	object.setNeedsLayout()
}

// ---- Tooltip ----

// nativeTooltip is a tooltip that the application shows at a view: a panel
// with a label.
type nativeTooltip struct {
	panel nsWindow
	label nsTextField
	timer nsTimer
}

func (platform) NewTooltip() component.NativeTooltip {
	defer objc.AutoreleasePool()()
	tooltip := &nativeTooltip{
		panel: newPanel(objc.MakeRect(0, 0, 100, 24), nsWindowStyleMaskBorderless|nsWindowStyleMaskNonactivatingPanel),
		label: labelWithString(""),
	}
	tooltip.label.retain()
	panel := tooltip.panel.id
	objc.SendVO(panel, selSetHasShadow, 1)
	objc.SendVO(panel, selSetOpaque, 0)
	objc.SendVO(panel, selSetBackgroundColor, uintptr(namedColor("clearColor").id))
	objc.SendVO(panel, selSetLevel, nsStatusWindowLevel)
	objc.SendVO(panel, selSetIgnoresMouseEvents, 1)
	const (
		nsVisualEffectMaterialToolTip = 17
		nsVisualEffectStateActive     = 1
	)
	background := newView(classNSVisualEffectView, nsRect{})
	background.autorelease()
	objc.SendVO(background.id, selSetMaterial, nsVisualEffectMaterialToolTip)
	objc.SendVO(background.id, selSetState, nsVisualEffectStateActive)
	background.setWantsLayer(true)
	background.layer().setCornerRadius(5)
	tooltip.panel.setContentView(background)
	tooltip.label.setFont(nsFont{nsObject{id(objc.SendOD(classNSFont, selToolTipsFontOfSize, 0))}})
	background.addSubview(tooltip.label.nsView)
	tooltip.panel.setAccessibilityRole("NSAccessibilityHelpTagRole")
	return componentTooltip(tooltip)
}

func (tooltip *nativeTooltip) SetText(text string) {
	defer objc.AutoreleasePool()()
	tooltip.label.setStringValue(text)
}

// stopTimer stops the timer that shows the tooltip after its delay.
func (tooltip *nativeTooltip) stopTimer() {
	if !tooltip.timer.isNil() {
		tooltip.timer.invalidate()
		tooltip.timer.release()
		tooltip.timer = nsTimer{}
	}
}

// Show opens the tooltip at an edge of the anchor after a delay in seconds.
// It reports false when the anchor is not in a visible window.
func (tooltip *nativeTooltip) Show(anchorValue component.NativeView, edge int, delaySeconds float64) bool {
	defer objc.AutoreleasePool()()
	anchor, _ := anchorValue.(*nativeView)
	if anchor == nil {
		return false
	}
	view := nsView{nsResponder{nsObject{anchor.object}}}
	if window := view.window(); window.isNil() || !window.isVisible() {
		return false
	}
	tooltip.stopTimer()
	text := tooltip.label.fittingSize()
	size := nsSize{Width: text.Width + 12, Height: text.Height + 6}
	tooltip.label.setFrame(objc.MakeRect(6, 3, text.Width, text.Height))
	area := view.convertRectToScreen(view.bounds())
	middleX := area.Origin.X + area.Size.Width/2
	middleY := area.Origin.Y + area.Size.Height/2
	var origin nsPoint
	switch edge {
	case 0:
		origin = nsPoint{X: middleX - size.Width/2, Y: area.Origin.Y + area.Size.Height + 4}
	case 2:
		origin = nsPoint{X: area.Origin.X - size.Width - 4, Y: middleY - size.Height/2}
	case 3:
		origin = nsPoint{X: area.Origin.X + area.Size.Width + 4, Y: middleY - size.Height/2}
	default:
		origin = nsPoint{X: middleX - size.Width/2, Y: area.Origin.Y - size.Height - 4}
	}
	tooltip.panel.setFrame(nsRect{Origin: origin, Size: size}, false)
	if delaySeconds <= 0 {
		tooltip.panel.orderFront()
		return true
	}
	panel := tooltip.panel
	tooltip.timer = scheduleTimer(delaySeconds, func() {
		panel.orderFront()
	})
	return true
}

func (tooltip *nativeTooltip) Hide() {
	tooltip.stopTimer()
	tooltip.panel.orderOut()
}

func (tooltip *nativeTooltip) IsShown() bool {
	return tooltip.panel.isVisible() || !tooltip.timer.isNil() && tooltip.timer.isValid()
}

func (tooltip *nativeTooltip) Destroy() {
	tooltip.stopTimer()
	objc.SendV(tooltip.panel.id, selClose)
	tooltip.panel.release()
	tooltip.label.release()
}

// ---- Toast ----

// nativeToast is a message over the content of a window, a GKToast view,
// with the buttons of actions.
type nativeToast struct {
	view     nsView
	message  nsTextField
	buttons  []nsButton
	timer    nsTimer
	timeout  float64
	receiver component.EventReceiver
}

var toastClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKToast", "NSVisualEffectView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(self id) bool {
			return true
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			toast := objc.Bound(self).(*nativeToast)
			width := toast.message.fittingSize().Width + 32
			for _, button := range toast.buttons {
				width += button.fittingSize().Width + 8
			}
			return nsSize{Width: min(width, 480), Height: 40}
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, classNSVisualEffectView, selLayout)
			toast := objc.Bound(self).(*nativeToast)
			right := toast.view.bounds().Size.Width - 12
			for i := len(toast.buttons) - 1; i >= 0; i-- {
				size := toast.buttons[i].fittingSize()
				toast.buttons[i].setFrame(objc.MakeRect(right-size.Width, (40-size.Height)/2, size.Width, size.Height))
				right -= size.Width + 8
			}
			text := toast.message.fittingSize()
			toast.message.setFrame(objc.MakeRect(16, (40-text.Height)/2, max(0, right-16), text.Height))
		}},
		objc.Method{Selector: "action:", Shape: "v:o", Function: func(self id, sender uintptr) {
			toast := objc.Bound(self).(*nativeToast)
			identifier := nsButton{nsControl{nsView{nsResponder{nsObject{id(sender)}}}}}.identifier()
			if toast.receiver != nil {
				component.Send(toast.receiver, component.ActionEvent{ID: identifier})
			}
			toast.Dismiss()
		}},
	)
})

// NewToast makes a toast that reports to receiver the action that the user
// chooses, and that goes away after a timeout in seconds.
func (platform) NewToast(receiver component.EventReceiver, message string, actions []ui.Action,
	timeoutSeconds float64) component.NativeToast {
	defer objc.AutoreleasePool()()
	const (
		nsVisualEffectMaterialHUDWindow = 13
		nsVisualEffectStateActive       = 1
	)
	toast := &nativeToast{view: newView(toastClass(), objc.MakeRect(0, 0, 200, 40)), message: labelWithString(message),
		timeout: timeoutSeconds, receiver: receiver}
	objc.Bind(toast.view.id, toast)
	objc.SendVO(toast.view.id, selSetMaterial, nsVisualEffectMaterialHUDWindow)
	objc.SendVO(toast.view.id, selSetState, nsVisualEffectStateActive)
	toast.view.setWantsLayer(true)
	toast.view.layer().setCornerRadius(10)
	toast.message.setLineBreakMode(nsLineBreakByTruncatingTail)
	toast.buttons = actionButtons(actions, toast.view.id, selAction)
	toast.view.addSubview(toast.message.nsView)
	for _, button := range toast.buttons {
		button.setBezelStyle(nsBezelStyleAccessoryBarAction)
		toast.view.addSubview(button.nsView)
	}
	toast.view.setAccessibilityRole("NSAccessibilityGroupRole")
	toast.view.setAccessibilityLabel(message)
	return componentToast(toast)
}

// Show puts the toast over the content of a window. It reports false when the
// window cannot show it.
func (toast *nativeToast) Show(winValue component.NativeWindow) bool {
	defer objc.AutoreleasePool()()
	win, _ := winValue.(*nativeWindow)
	if win == nil {
		return false
	}
	content := nsWindow{nsResponder{nsObject{win.window.id}}}.contentView()
	if content.isNil() {
		return false
	}
	size := toast.view.fittingSize()
	bounds := content.bounds()
	y := 20.0
	vertical := nsViewMaxYMargin
	if content.isFlipped() {
		y = bounds.Origin.Y + bounds.Size.Height - size.Height - 20
		vertical = nsViewMinYMargin
	}
	toast.view.setFrame(objc.MakeRect(bounds.Origin.X+bounds.Size.Width/2-size.Width/2, y, size.Width, size.Height))
	toast.view.setAutoresizingMask(nsViewMinXMargin | nsViewMaxXMargin | vertical)
	content.addSubviewRelative(toast.view, nsWindowAbove, nsView{})
	toast.stopTimer()
	toast.timer = scheduleTimer(toast.timeout, func() {
		toast.Dismiss()
	})
	announce(0, toast.message.stringValue(), nsAccessibilityPriorityMedium)
	return true
}

func (toast *nativeToast) stopTimer() {
	if !toast.timer.isNil() {
		toast.timer.invalidate()
		toast.timer.release()
		toast.timer = nsTimer{}
	}
}

// Dismiss takes the toast off its window.
func (toast *nativeToast) Dismiss() {
	toast.stopTimer()
	toast.view.removeFromSuperview()
}

func (toast *nativeToast) IsShown() bool {
	return !toast.view.superview().isNil()
}

func (toast *nativeToast) Release() {
	toast.receiver = nil
	toast.Dismiss()
	toast.view.release()
}

// ---- Progress dialog ----

// nativeProgressDialog is a panel with a title, a message, a progress bar
// and a Cancel button, which shows as a sheet of a visible window.
type nativeProgressDialog struct {
	panel    nsWindow
	message  nsTextField
	progress nsProgressIndicator
	parent   nsWindow
	isSheet  bool
	target   id
	receiver component.EventReceiver
}

// progressTargetClass is GKProgressTarget, the target of the Cancel button.
var progressTargetClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKProgressTarget", "NSObject", nil,
		objc.Method{Selector: "cancel:", Shape: "v:o", Function: func(self id, _ uintptr) {
			if dialog, ok := objc.Bound(self).(*nativeProgressDialog); ok && dialog.receiver != nil {
				component.Send(dialog.receiver, component.CloseEvent{})
			}
		}},
	)
})

// NewProgressDialog makes a progress dialog. A cancellable dialog has a Cancel
// button that sends a CloseEvent to receiver.
func (platform) NewProgressDialog(receiver component.EventReceiver, title string,
	isCancellable bool) component.NativeProgressDialog {
	defer objc.AutoreleasePool()()
	dialog := &nativeProgressDialog{panel: newPanel(objc.MakeRect(0, 0, 360, 120), nsWindowStyleMaskTitled),
		target: newObject(progressTargetClass()), receiver: receiver}
	objc.Bind(dialog.target, dialog)
	dialog.panel.setTitle(title)
	content := dialog.panel.contentView()
	heading := labelWithString(title)
	heading.setFont(boldSystemFontOfSize(systemFontSize()))
	heading.setFrame(objc.MakeRect(20, 86, 320, 18))
	dialog.message = labelWithString("")
	dialog.message.setFrame(objc.MakeRect(20, 64, 320, 18))
	dialog.message.setLineBreakMode(nsLineBreakByTruncatingTail)
	dialog.progress = nsProgressIndicator{newView(classNSProgressIndicator, objc.MakeRect(20, 40, 320, 16))}
	dialog.progress.autorelease()
	dialog.progress.setMinValue(0)
	dialog.progress.setMaxValue(1)
	content.addSubview(heading.nsView)
	content.addSubview(dialog.message.nsView)
	content.addSubview(dialog.progress.nsView)
	if isCancellable {
		cancel := buttonWithTitle("Cancel", dialog.target, selCancel)
		cancel.setKeyEquivalent("\x1b")
		size := cancel.fittingSize()
		cancel.setFrame(objc.MakeRect(340-size.Width, 8, size.Width, size.Height))
		content.addSubview(cancel.nsView)
	}
	return componentProgressDialog(dialog)
}

// Set shows a message and a fraction from 0 to 1. A negative value makes the
// bar indeterminate.
func (dialog *nativeProgressDialog) Set(message string, value float64) {
	defer objc.AutoreleasePool()()
	dialog.message.setStringValue(message)
	if value < 0 {
		if !dialog.progress.isIndeterminate() {
			dialog.progress.setIndeterminate(true)
			dialog.progress.startAnimation()
		}
		return
	}
	if dialog.progress.isIndeterminate() {
		dialog.progress.stopAnimation()
		dialog.progress.setIndeterminate(false)
	}
	dialog.progress.setDoubleValue(min(1, value))
}

// Show shows the dialog as a sheet of a visible parent window, or as a panel
// in the middle of the screen.
func (dialog *nativeProgressDialog) Show(parentValue component.NativeWindow) {
	if dialog.panel.isVisible() {
		return
	}
	parent, _ := parentValue.(*nativeWindow)
	dialog.parent = nsWindow{}
	if parent != nil {
		dialog.parent = nsWindow{nsResponder{nsObject{parent.window.id}}}
	}
	dialog.isSheet = !dialog.parent.isNil() && dialog.parent.isVisible() && dialog.parent.attachedSheet().isNil()
	if dialog.isSheet {
		dialog.parent.beginSheet(dialog.panel)
		return
	}
	dialog.panel.center()
	dialog.panel.orderFront()
}

func (dialog *nativeProgressDialog) Release() {
	dialog.receiver = nil
	if dialog.isSheet && dialog.parent.attachedSheet().id == dialog.panel.id {
		dialog.parent.endSheetWindow(dialog.panel)
	}
	dialog.panel.orderOut()
	dialog.panel.release()
	(nsObject{dialog.target}).release()
}

// Announce asks assistive technologies to read a text for the view. A
// priority of 1 is polite and 2 interrupts; 0 says nothing.
func (view *nativeView) Announce(text string, priority int) {
	if text == "" || priority <= 0 {
		return
	}
	defer objc.AutoreleasePool()()
	level := nsAccessibilityPriorityMedium
	if priority == 2 {
		level = nsAccessibilityPriorityHigh
	}
	announce(view.object, text, level)
}
