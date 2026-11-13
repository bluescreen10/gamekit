//go:build darwin && cgo

package cocoa

import (
	"sync"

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
	return defineClass("GKInfoBar", "GKLayoutView", nil,
		method{"drawRect:", "v:r", func(self id, _ nsRect) {
			bar := boundObject(self).(*infoBar)
			bounds := insetRect(nsView{nsResponder{nsObject{self}}}.bounds(), 0.5, 0.5)
			path := bezierPathWithRoundedRect(bounds, 6)
			color := severityColor(bar.severity)
			color.colorWithAlphaComponent(0.12).setFill()
			path.fill()
			color.colorWithAlphaComponent(0.45).setStroke()
			path.stroke()
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			bar := boundObject(self).(*infoBar)
			bounds := nsView{nsResponder{nsObject{self}}}.bounds()
			height := bounds.size.height
			bar.icon.setFrame(makeRect(10, (height-18)/2, 18, 18))
			right := bounds.size.width - 8
			if !bar.close.isHidden() {
				bar.close.setFrame(makeRect(right-18, (height-18)/2, 18, 18))
				right -= 26
			}
			for i := len(bar.buttons) - 1; i >= 0; i-- {
				size := bar.buttons[i].fittingSize()
				bar.buttons[i].setFrame(makeRect(right-size.width, (height-size.height)/2, size.width, size.height))
				right -= size.width + 6
			}
			bar.message.setPreferredMaxLayoutWidth(max(0, right-36))
			text := bar.message.fittingSize()
			bar.message.setFrame(makeRect(36, (height-text.height)/2, max(0, right-36), text.height))
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			bar := boundObject(self).(*infoBar)
			message := bar.message.fittingSize()
			width := 36 + message.width + 8
			for _, button := range bar.buttons {
				width += button.fittingSize().width + 6
			}
			if !bar.close.isHidden() {
				width += 26
			}
			return nsSize{width: width, height: max(36, message.height+16)}
		}},
		method{"action:", "v:o", sendAction},
		method{"dismiss:", "v:o", func(self id, _ uintptr) {
			sendFromView(self, component.CloseEvent{})
		}},
	)
})

func (win *nativeWindow) NewInfoBar(isClosable bool, actions []ui.Action) component.NativeView {
	defer autoreleasePool()()
	view := newView(infoBarClass(), nsRect{})
	bar := &infoBar{icon: newImageView(), message: wrappingLabelWithString("")}
	bar.close = buttonWithImage(systemSymbol("xmark", "Close"), view.id, selector("dismiss:"))
	bar.close.setBordered(false)
	bar.close.setHidden(!isClosable)
	bar.buttons = actionButtons(actions, view.id, selector("action:"))
	bindObject(view.id, bar)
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
	defer autoreleasePool()()
	object := nsView{nsResponder{nsObject{view.object}}}
	bar, ok := boundObject(object.id).(*infoBar)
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
	return defineClass("GKBadge", "NSTextField", nil,
		method{"+cellClass", "o:", func(self id) uintptr {
			return uintptr(centeredTextFieldCellClass())
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			size := superSendS(self, classNamed("NSTextField"), selector("fittingSize"))
			return nsSize{width: max(18, size.width+10), height: 18}
		}},
	)
})

func (win *nativeWindow) NewBadge() component.NativeView {
	defer autoreleasePool()()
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
	defer autoreleasePool()()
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
	return defineClass("GKInlineValidation", "GKLayoutView", nil,
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*inlineValidation).label.id)
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			validation := boundObject(self).(*inlineValidation)
			width := nsView{nsResponder{nsObject{self}}}.bounds().size.width
			validation.icon.setFrame(makeRect(0, 1, 14, 14))
			validation.label.setPreferredMaxLayoutWidth(max(0, width-18))
			size := validation.label.fittingSize()
			validation.label.setFrame(makeRect(18, 0, max(0, width-18), size.height))
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			size := boundObject(self).(*inlineValidation).label.fittingSize()
			return nsSize{width: size.width + 18, height: max(16, size.height)}
		}},
	)
})

func (win *nativeWindow) NewInlineValidation() component.NativeView {
	defer autoreleasePool()()
	view := newView(inlineValidationClass(), nsRect{})
	validation := &inlineValidation{icon: newImageView(), label: wrappingLabelWithString("")}
	validation.label.setFont(systemFontOfSize(smallSystemFontSize()))
	bindObject(view.id, validation)
	view.addSubview(validation.icon.nsView)
	view.addSubview(validation.label.nsView)
	return componentView(win.adoptNewView(view))
}

// SetValidation sets the severity and the message of an inline validation.
func (view *nativeView) SetValidation(severity int, text string) {
	defer autoreleasePool()()
	object := nsView{nsResponder{nsObject{view.object}}}
	validation, ok := boundObject(object.id).(*inlineValidation)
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
	height += state.title.fittingSize().height + 6
	if state.detail.stringValue() != "" {
		height += state.detail.fittingSize().height + 12
	}
	if len(state.buttons) > 0 {
		height += 32
	}
	return height
}

var emptyStateClass = sync.OnceValue(func() id {
	layoutViewClass()
	return defineClass("GKEmptyState", "GKLayoutView", nil,
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			state := boundObject(self).(*emptyState)
			bounds := nsView{nsResponder{nsObject{self}}}.bounds()
			width := min(bounds.size.width-32, 360)
			x := (bounds.size.width - width) / 2
			y := max(0, (bounds.size.height-state.contentHeight(width))/2)
			middle := bounds.size.width / 2
			if !state.icon.image().isNil() {
				state.icon.setFrame(makeRect(middle-24, y, 48, 48))
				y += 56
			}
			title := state.title.fittingSize()
			state.title.setFrame(makeRect(x, y, width, title.height))
			y += title.height + 6
			if state.detail.stringValue() != "" {
				detail := state.detail.fittingSize()
				state.detail.setFrame(makeRect(x, y, width, detail.height))
				y += detail.height + 12
			}
			total := 0.0
			for _, button := range state.buttons {
				total += button.fittingSize().width + 8
			}
			buttonX := middle - (total-8)/2
			for _, button := range state.buttons {
				size := button.fittingSize()
				button.setFrame(makeRect(buttonX, y, size.width, size.height))
				buttonX += size.width + 8
			}
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			return nsSize{width: 280, height: boundObject(self).(*emptyState).contentHeight(280)}
		}},
		method{"action:", "v:o", sendAction},
	)
})

func (win *nativeWindow) NewEmptyState(source ui.IconSource, actions []ui.Action) component.NativeView {
	defer autoreleasePool()()
	view := newView(emptyStateClass(), nsRect{})
	state := &emptyState{icon: newImageView(), title: wrappingLabelWithString(""),
		detail: wrappingLabelWithString("")}
	if icon := iconImage(source, 0); !icon.isNil() {
		icon.autorelease()
		configuration := id(sendODD(classNamed("NSImageSymbolConfiguration"), selector("configurationWithPointSize:weight:"),
			40, symbolFloat("NSFontWeightLight")))
		if configured := id(sendOO(icon.id, selector("imageWithSymbolConfiguration:"), uintptr(configuration))); configured != 0 {
			icon = nsImage{nsObject{configured}}
		}
		state.icon.setImage(icon)
	}
	state.icon.setContentTintColor(namedColor("tertiaryLabelColor"))
	title3 := constantString("NSFontTextStyleTitle3")
	state.title.setFont(nsFont{nsObject{id(sendOOO(classNamed("NSFont"), selector("preferredFontForTextStyle:options:"),
		uintptr(title3.id), uintptr(newDictionary(nil, nil).id)))}})
	state.title.setAlignment(nsTextAlignmentCenter)
	state.detail.setTextColor(namedColor("secondaryLabelColor"))
	state.detail.setAlignment(nsTextAlignmentCenter)
	state.buttons = actionButtons(actions, view.id, selector("action:"))
	bindObject(view.id, state)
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
	defer autoreleasePool()()
	object := nsView{nsResponder{nsObject{view.object}}}
	state, ok := boundObject(object.id).(*emptyState)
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
	defer autoreleasePool()()
	tooltip := &nativeTooltip{
		panel: newPanel(makeRect(0, 0, 100, 24), nsWindowStyleMaskBorderless|nsWindowStyleMaskNonactivatingPanel),
		label: labelWithString(""),
	}
	tooltip.label.retain()
	panel := tooltip.panel.id
	sendVO(panel, selector("setHasShadow:"), 1)
	sendVO(panel, selector("setOpaque:"), 0)
	sendVO(panel, selector("setBackgroundColor:"), uintptr(namedColor("clearColor").id))
	sendVO(panel, selector("setLevel:"), nsStatusWindowLevel)
	sendVO(panel, selector("setIgnoresMouseEvents:"), 1)
	const (
		nsVisualEffectMaterialToolTip = 17
		nsVisualEffectStateActive     = 1
	)
	background := newView(classNamed("NSVisualEffectView"), nsRect{})
	background.autorelease()
	sendVO(background.id, selector("setMaterial:"), nsVisualEffectMaterialToolTip)
	sendVO(background.id, selector("setState:"), nsVisualEffectStateActive)
	background.setWantsLayer(true)
	background.layer().setCornerRadius(5)
	tooltip.panel.setContentView(background)
	tooltip.label.setFont(nsFont{nsObject{id(sendOD(classNamed("NSFont"), selector("toolTipsFontOfSize:"), 0))}})
	background.addSubview(tooltip.label.nsView)
	tooltip.panel.setAccessibilityRole("NSAccessibilityHelpTagRole")
	return componentTooltip(tooltip)
}

func (tooltip *nativeTooltip) SetText(text string) {
	defer autoreleasePool()()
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
	defer autoreleasePool()()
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
	size := nsSize{width: text.width + 12, height: text.height + 6}
	tooltip.label.setFrame(makeRect(6, 3, text.width, text.height))
	area := view.convertRectToScreen(view.bounds())
	middleX := area.origin.x + area.size.width/2
	middleY := area.origin.y + area.size.height/2
	var origin nsPoint
	switch edge {
	case 0:
		origin = nsPoint{x: middleX - size.width/2, y: area.origin.y + area.size.height + 4}
	case 2:
		origin = nsPoint{x: area.origin.x - size.width - 4, y: middleY - size.height/2}
	case 3:
		origin = nsPoint{x: area.origin.x + area.size.width + 4, y: middleY - size.height/2}
	default:
		origin = nsPoint{x: middleX - size.width/2, y: area.origin.y - size.height - 4}
	}
	tooltip.panel.setFrame(nsRect{origin: origin, size: size}, false)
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
	sendV(tooltip.panel.id, selector("close"))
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
	return defineClass("GKToast", "NSVisualEffectView", nil,
		method{"isFlipped", "b:", func(self id) bool {
			return true
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			toast := boundObject(self).(*nativeToast)
			width := toast.message.fittingSize().width + 32
			for _, button := range toast.buttons {
				width += button.fittingSize().width + 8
			}
			return nsSize{width: min(width, 480), height: 40}
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, classNamed("NSVisualEffectView"), selector("layout"))
			toast := boundObject(self).(*nativeToast)
			right := toast.view.bounds().size.width - 12
			for i := len(toast.buttons) - 1; i >= 0; i-- {
				size := toast.buttons[i].fittingSize()
				toast.buttons[i].setFrame(makeRect(right-size.width, (40-size.height)/2, size.width, size.height))
				right -= size.width + 8
			}
			text := toast.message.fittingSize()
			toast.message.setFrame(makeRect(16, (40-text.height)/2, max(0, right-16), text.height))
		}},
		method{"action:", "v:o", func(self id, sender uintptr) {
			toast := boundObject(self).(*nativeToast)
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
	defer autoreleasePool()()
	const (
		nsVisualEffectMaterialHUDWindow = 13
		nsVisualEffectStateActive       = 1
	)
	toast := &nativeToast{view: newView(toastClass(), makeRect(0, 0, 200, 40)), message: labelWithString(message),
		timeout: timeoutSeconds, receiver: receiver}
	bindObject(toast.view.id, toast)
	sendVO(toast.view.id, selector("setMaterial:"), nsVisualEffectMaterialHUDWindow)
	sendVO(toast.view.id, selector("setState:"), nsVisualEffectStateActive)
	toast.view.setWantsLayer(true)
	toast.view.layer().setCornerRadius(10)
	toast.message.setLineBreakMode(nsLineBreakByTruncatingTail)
	toast.buttons = actionButtons(actions, toast.view.id, selector("action:"))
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
	defer autoreleasePool()()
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
		y = bounds.origin.y + bounds.size.height - size.height - 20
		vertical = nsViewMinYMargin
	}
	toast.view.setFrame(makeRect(bounds.origin.x+bounds.size.width/2-size.width/2, y, size.width, size.height))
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
	return defineClass("GKProgressTarget", "NSObject", nil,
		method{"cancel:", "v:o", func(self id, _ uintptr) {
			if dialog, ok := boundObject(self).(*nativeProgressDialog); ok && dialog.receiver != nil {
				component.Send(dialog.receiver, component.CloseEvent{})
			}
		}},
	)
})

// NewProgressDialog makes a progress dialog. A cancellable dialog has a Cancel
// button that sends a CloseEvent to receiver.
func (platform) NewProgressDialog(receiver component.EventReceiver, title string,
	isCancellable bool) component.NativeProgressDialog {
	defer autoreleasePool()()
	dialog := &nativeProgressDialog{panel: newPanel(makeRect(0, 0, 360, 120), nsWindowStyleMaskTitled),
		target: newObject(progressTargetClass()), receiver: receiver}
	bindObject(dialog.target, dialog)
	dialog.panel.setTitle(title)
	content := dialog.panel.contentView()
	heading := labelWithString(title)
	heading.setFont(boldSystemFontOfSize(systemFontSize()))
	heading.setFrame(makeRect(20, 86, 320, 18))
	dialog.message = labelWithString("")
	dialog.message.setFrame(makeRect(20, 64, 320, 18))
	dialog.message.setLineBreakMode(nsLineBreakByTruncatingTail)
	dialog.progress = nsProgressIndicator{newView(classNamed("NSProgressIndicator"), makeRect(20, 40, 320, 16))}
	dialog.progress.autorelease()
	dialog.progress.setMinValue(0)
	dialog.progress.setMaxValue(1)
	content.addSubview(heading.nsView)
	content.addSubview(dialog.message.nsView)
	content.addSubview(dialog.progress.nsView)
	if isCancellable {
		cancel := buttonWithTitle("Cancel", dialog.target, selector("cancel:"))
		cancel.setKeyEquivalent("\x1b")
		size := cancel.fittingSize()
		cancel.setFrame(makeRect(340-size.width, 8, size.width, size.height))
		content.addSubview(cancel.nsView)
	}
	return componentProgressDialog(dialog)
}

// Set shows a message and a fraction from 0 to 1. A negative value makes the
// bar indeterminate.
func (dialog *nativeProgressDialog) Set(message string, value float64) {
	defer autoreleasePool()()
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
	defer autoreleasePool()()
	level := nsAccessibilityPriorityMedium
	if priority == 2 {
		level = nsAccessibilityPriorityHigh
	}
	announce(view.object, text, level)
}
