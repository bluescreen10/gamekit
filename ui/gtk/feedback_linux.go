//go:build linux && cgo

package gtk

import (
	"html"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Severity styles ----

// severityClasses are the CSS classes of the ui.Severity values, and
// severityColors are their theme colors.
var (
	severityClasses = [...]string{"gk-info", "gk-success", "gk-warning", "gk-error"}
	severityColors  = [...]string{"@theme_selected_bg_color", "@success_color", "@warning_color", "@error_color"}
)

var severityStylesOnce sync.Once

func severityClass(severity int) string {
	if severity < 0 || severity >= len(severityClasses) {
		severity = 0
	}
	return severityClasses[severity]
}

// installSeverityStyles adds the CSS rules of info bars, badges and toasts the
// first time a component needs them.
func installSeverityStyles() {
	severityStylesOnce.Do(func() {
		setNativeCSS(".gk-info-bar", "border-radius: 6px; padding: 6px 8px; border: 1px solid;")
		for i, color := range severityColors {
			class := severityClasses[i]
			setNativeCSS(".gk-info-bar."+class,
				"background-color: alpha("+color+", 0.12); border-color: alpha("+color+", 0.45);")
			setNativeCSS("image."+class+", label."+class, "color: "+color+";")
			setNativeCSS("label.gk-pill."+class, "background-color: "+color+"; color: white;")
		}
		setNativeCSS("label.gk-pill", "border-radius: 9px; padding: 0 6px; min-width: 6px; min-height: 18px; "+
			"font-size: smaller; font-weight: bold; color: white;")
		setNativeCSS(".gk-toast", "border-radius: 10px; padding: 6px 12px;")
	})
}

// setSeverityClass gives a widget the CSS class of a severity and removes the
// classes of the other severities.
func setSeverityClass(widget *gtkWidget, severity int) {
	for _, class := range severityClasses {
		widget.removeCSSClass(class)
	}
	widget.addCSSClass(severityClass(severity))
}

// appendActionButtons adds one button for each action to a box. A click sends
// an actionEvent with the identifier of the action.
func (view *nativeView) appendActionButtons(box *gtkWidget, actions []ui.Action) {
	for _, action := range actions {
		button := newGTKButtonWithLabel(action.Text)
		button.setValign(gtkAlignCenter)
		button.setSensitive(action.Enabled)
		connectNativeSignal(button, "clicked", func() {
			view.send(component.ActionEvent{ID: action.ID})
		})
		box.asBox().append(button)
	}
}

// ---- Info bars ----

type infoBarParts struct {
	icon, message *gtkWidget
}

func (win *nativeWindow) NewInfoBar(isClosable bool, actions []ui.Action) component.NativeView {
	installSeverityStyles()
	box := boxWithRole(gtkOrientationHorizontal, 8, gtkAccessibleRoleAlert)
	box.addCSSClass("gk-info-bar")
	parts := &infoBarParts{icon: newGTKImage(), message: newGTKLabel("")}
	parts.icon.setValign(gtkAlignCenter)
	parts.message.asLabel().setWrap(true)
	parts.message.asLabel().setXalign(0)
	parts.message.setHexpand(true)
	box.asBox().append(parts.icon)
	box.asBox().append(parts.message)

	view := newView(win, box, parts.message, kindInfoBar)
	view.state = parts
	view.appendActionButtons(box, actions)
	if isClosable {
		button := newGTKButtonFromIconName("window-close-symbolic")
		button.addCSSClass("flat")
		button.setValign(gtkAlignCenter)
		setAccessibleText(button, gtkAccessiblePropertyLabel, "Close")
		connectNativeSignal(button, "clicked", func() {
			view.send(component.CloseEvent{})
		})
		box.asBox().append(button)
	}
	return componentView(view)
}

// SetInfoBar shows a severity, a title in bold, and a detail after it.
func (view *nativeView) SetInfoBar(severity int, title, detail string) {
	parts := view.state.(*infoBarParts)
	parts.icon.asImage().setFromIconName(alertIconName(ui.Severity(severity)))
	setSeverityClass(parts.icon, severity)
	setSeverityClass(view.outer, severity)

	markup := "<b>" + html.EscapeString(title) + "</b>"
	accessibleText := title
	if detail != "" {
		markup += "  " + html.EscapeString(detail)
		accessibleText += " " + detail
	}
	parts.message.asLabel().setMarkup(markup)
	setAccessibleText(view.outer, gtkAccessiblePropertyLabel, accessibleText)
}

// ---- Badges ----

func (win *nativeWindow) NewBadge() component.NativeView {
	installSeverityStyles()
	label := widgetWithRole(gtkLabelGetType(), gtkAccessibleRoleStatus)
	label.addCSSClass("gk-pill")
	label.setValign(gtkAlignCenter)
	label.setHalign(gtkAlignCenter)
	return componentView(newView(win, label, nil, kindBadge))
}

// SetBadgeValue sets the text and the severity of a badge. Assistive
// technologies read accessibleValue, or the text when it is empty.
func (view *nativeView) SetBadgeValue(text string, severity int, accessibleValue string) {
	view.outer.asLabel().setText(text)
	setSeverityClass(view.outer, severity)
	if accessibleValue == "" {
		accessibleValue = text
	}
	setAccessibleText(view.outer, gtkAccessiblePropertyValueText, accessibleValue)
}

// ---- Inline validation ----

type validationParts struct {
	icon, label *gtkWidget
}

func (win *nativeWindow) NewInlineValidation() component.NativeView {
	installSeverityStyles()
	box := newGTKBox(gtkOrientationHorizontal, 4)
	parts := &validationParts{icon: newGTKImage(), label: newGTKLabel("")}
	parts.icon.asImage().setPixelSize(14)
	parts.icon.setValign(gtkAlignStart)
	parts.label.asLabel().setWrap(true)
	parts.label.asLabel().setXalign(0)
	parts.label.addCSSClass("caption")
	parts.label.setHexpand(true)
	box.asBox().append(parts.icon)
	box.asBox().append(parts.label)

	view := newView(win, box, parts.label, kindValidation)
	view.state = parts
	return componentView(view)
}

// SetValidation shows a message. A warning or an error has the color of its
// severity, and a lower severity is dim.
func (view *nativeView) SetValidation(severity int, text string) {
	parts := view.state.(*validationParts)
	parts.icon.asImage().setFromIconName(alertIconName(ui.Severity(severity)))
	setSeverityClass(parts.icon, severity)
	parts.label.asLabel().setText(text)

	for _, class := range severityClasses {
		parts.label.removeCSSClass(class)
	}
	if severity >= 2 {
		parts.label.addCSSClass(severityClass(severity))
		parts.label.removeCSSClass("dim-label")
	} else {
		parts.label.addCSSClass("dim-label")
	}
}

// ---- Empty states ----

type emptyStateParts struct {
	title, detail *gtkWidget
}

func (win *nativeWindow) NewEmptyState(source ui.IconSource, actions []ui.Action) component.NativeView {
	icon := nativeIcon(source, 0)
	defer releaseIcon(icon)
	box := boxWithRole(gtkOrientationVertical, 8, gtkAccessibleRoleGroup)
	parts := &emptyStateParts{title: newGTKLabel(""), detail: newGTKLabel("")}
	if icon != nil {
		image := newGTKImageFromPaintable(icon)
		image.asImage().setPixelSize(48)
		box.asBox().append(image)
	}
	parts.title.addCSSClass("title-2")
	parts.title.asLabel().setWrap(true)
	parts.detail.asLabel().setWrap(true)
	parts.detail.addCSSClass("dim-label")
	box.asBox().append(parts.title)
	box.asBox().append(parts.detail)

	view := newView(win, box, nil, kindEmptyState)
	view.state = parts
	if len(actions) > 0 {
		buttons := newGTKBox(gtkOrientationHorizontal, 8)
		buttons.setHalign(gtkAlignCenter)
		buttons.setMarginTop(6)
		view.appendActionButtons(buttons, actions)
		box.asBox().append(buttons)
	}
	return componentView(view)
}

func (view *nativeView) SetEmptyState(title, detail string) {
	parts := view.state.(*emptyStateParts)
	parts.title.asLabel().setText(title)
	parts.detail.asLabel().setText(detail)
	parts.detail.setVisible(detail != "")
	setAccessibleText(view.outer, gtkAccessiblePropertyLabel, title)
}

// ---- Tooltips ----

// nativeTooltip is a popover with a label that the application shows at a
// widget.
type nativeTooltip struct {
	widget, label *gtkWidget
	// showTimer is the timeout source that shows the tooltip after its
	// delay, or 0.
	showTimer cUint
}

func (platform) NewTooltip() component.NativeTooltip {
	tooltip := &nativeTooltip{
		widget: widgetWithRole(gtkPopoverGetType(), gtkAccessibleRoleTooltip),
		label:  newGTKLabel(""),
	}
	objectRefSink(tooltip.widget)
	tooltip.widget.asPopover().setAutohide(false)
	tooltip.widget.asPopover().setHasArrow(false)
	tooltip.widget.setCanTarget(false)
	tooltip.widget.setCanFocus(false)
	tooltip.widget.addCSSClass("tooltip")
	tooltip.widget.asPopover().setChild(tooltip.label)
	return componentTooltip(tooltip)
}

func (tooltip *nativeTooltip) SetText(text string) {
	tooltip.label.asLabel().setText(text)
}

func (tooltip *nativeTooltip) Hide() {
	if tooltip.showTimer != 0 {
		gSourceRemove(tooltip.showTimer)
		tooltip.showTimer = 0
	}
	tooltip.widget.asPopover().popdown()
}

func (tooltip *nativeTooltip) Destroy() {
	tooltip.Hide()
	closeNativePopover(tooltip.widget)
}

// Show opens the tooltip at an edge of the anchor after a delay in seconds.
// It reports false when the anchor is not in a visible window.
func (tooltip *nativeTooltip) Show(anchorValue component.NativeView, edge int, delaySeconds float64) bool {
	anchor, _ := anchorValue.(*nativeView)
	if !anchorPopover(tooltip.widget, anchor.outer, edge) {
		return false
	}
	tooltip.Hide()
	if delaySeconds <= 0 {
		tooltip.widget.asPopover().popup()
		return true
	}
	delay := time.Duration(delaySeconds * float64(time.Second))
	tooltip.showTimer = gTimeoutAddFull(0, cUint(delay.Milliseconds()), gtkSourceCallback(),
		newNativeCallback(func() bool {
			tooltip.showTimer = 0
			tooltip.widget.asPopover().popup()
			return false
		}), gtkDestroyCallback())
	return true
}

// IsShown reports whether the tooltip shows or waits for its delay.
func (tooltip *nativeTooltip) IsShown() bool {
	return tooltip.widget.isVisible() || tooltip.showTimer != 0
}

// ---- Toasts ----

// nativeToast is a message over the bottom of the content of a window.
type nativeToast struct {
	receiver        component.EventReceiver
	widget, message *gtkWidget
	// overlay is the overlay of the window that shows the toast, or nil.
	overlay *gtkWidget
	// dismissTimer is the timeout source that hides the toast, or 0.
	dismissTimer cUint
	timeout      time.Duration
	isReleased   bool
}

// NewToast makes a toast that reports to receiver the action that the user
// chooses. A timeout of 0 seconds keeps the toast until it is dismissed.
func (platform) NewToast(receiver component.EventReceiver, message string, actions []ui.Action, timeoutSeconds float64) component.NativeToast {
	installSeverityStyles()
	toast := &nativeToast{
		receiver: receiver,
		widget:   boxWithRole(gtkOrientationHorizontal, 8, gtkAccessibleRoleStatus),
		message:  newGTKLabel(message),
		timeout:  time.Duration(timeoutSeconds * float64(time.Second)),
	}
	objectRefSink(toast.widget)
	toast.widget.addCSSClass("osd")
	toast.widget.addCSSClass("gk-toast")
	toast.widget.setHalign(gtkAlignCenter)
	toast.widget.setValign(gtkAlignEnd)
	toast.widget.setMarginBottom(20)
	toast.message.asLabel().setEllipsize(pangoEllipsizeEnd)
	toast.message.asLabel().setMaxWidthChars(60)
	toast.widget.asBox().append(toast.message)

	for _, action := range actions {
		button := newGTKButtonWithLabel(action.Text)
		button.setSensitive(action.Enabled)
		connectNativeSignal(button, "clicked", func() {
			if !toast.isReleased {
				component.Send(toast.receiver, component.ActionEvent{ID: action.ID})
				toast.Dismiss()
			}
		})
		toast.widget.asBox().append(button)
	}
	setAccessibleText(toast.widget, gtkAccessiblePropertyLabel, message)
	return componentToast(toast)
}

// Dismiss hides the toast.
func (toast *nativeToast) Dismiss() {
	if toast.dismissTimer != 0 {
		gSourceRemove(toast.dismissTimer)
		toast.dismissTimer = 0
	}
	if toast.overlay != nil {
		toast.overlay.asOverlay().removeOverlay(toast.widget)
		toast.overlay = nil
	}
}

func (toast *nativeToast) Release() {
	toast.isReleased = true
	toast.Dismiss()
	objectUnref(toast.widget)
}

// Show puts the toast over the content of a window and reads it to assistive
// technologies.
func (toast *nativeToast) Show(winValue component.NativeWindow) bool {
	win, _ := winValue.(*nativeWindow)
	toast.Dismiss()
	toast.overlay = win.gtkWindow().child()
	toast.overlay.asOverlay().addOverlay(toast.widget)
	if toast.timeout > 0 {
		toast.dismissTimer = gTimeoutAddFull(0, cUint(toast.timeout.Milliseconds()), gtkSourceCallback(),
			newNativeCallback(func() bool {
				toast.dismissTimer = 0
				toast.Dismiss()
				return false
			}), gtkDestroyCallback())
	}
	announceText(toast.widget, toast.message.asLabel().text(), 1)
	return true
}

func (toast *nativeToast) IsShown() bool {
	return toast.overlay != nil
}

// ---- Progress dialogs ----

// nativeProgressDialog is a modal window with a message and a progress bar.
type nativeProgressDialog struct {
	receiver          component.EventReceiver
	window            *gtkWindow
	message, progress *gtkWidget
	isIndeterminate   bool
	// lastPulse is the frame time of the last move of the block of an
	// indeterminate bar.
	lastPulse  int64
	isReleased bool
}

// NewProgressDialog makes a progress dialog. A cancellable dialog has a Cancel
// button that sends a closeEvent to receiver.
func (platform) NewProgressDialog(receiver component.EventReceiver, title string, isCancellable bool) component.NativeProgressDialog {
	dialog := &nativeProgressDialog{
		receiver: receiver,
		window:   newGTKWindow().asWindow(),
		message:  newGTKLabel(""),
		progress: newGTKProgressBar(),
	}
	objectRefSink(dialog.window)
	dialog.window.setTitle(title)
	dialog.window.setModal(true)
	dialog.window.setResizable(false)
	dialog.window.setDefaultSize(360, -1)
	dialog.window.setDeletable(false)
	// The user cannot close the window: only the application ends the work.
	connectNativeCloseRequest(dialog.window, func() bool {
		return true
	})

	box := newGTKBox(gtkOrientationVertical, 8)
	box.setMarginStart(20)
	box.setMarginEnd(20)
	box.setMarginTop(16)
	box.setMarginBottom(12)
	heading := newGTKLabel(title)
	heading.addCSSClass("heading")
	heading.asLabel().setXalign(0)
	dialog.message.asLabel().setXalign(0)
	dialog.message.asLabel().setEllipsize(pangoEllipsizeEnd)
	for _, child := range []*gtkWidget{heading, dialog.message, dialog.progress} {
		box.asBox().append(child)
	}
	if isCancellable {
		button := newGTKButtonWithLabel("Cancel")
		installActivationShortcut(button, "Escape")
		button.setHalign(gtkAlignEnd)
		connectNativeSignal(button, "clicked", func() {
			if !dialog.isReleased {
				component.Send(dialog.receiver, component.CloseEvent{})
			}
		})
		box.asBox().append(button)
	}
	dialog.window.setChild(box)

	gtkWidgetAddTickCallback(dialog.progress, gtkTickCallbackAddress(),
		newNativeCallback(func(clock *gdkFrameClock) bool {
			if now := clock.frameTime(); dialog.isIndeterminate && now-dialog.lastPulse > 100000 {
				dialog.lastPulse = now
				dialog.progress.asProgressBar().pulse()
			}
			return true
		}), gtkDestroyCallback())
	return componentProgressDialog(dialog)
}

// Set shows a message and a fraction from 0 to 1. A negative value makes the
// bar indeterminate.
func (dialog *nativeProgressDialog) Set(message string, value float64) {
	dialog.message.asLabel().setText(message)
	dialog.isIndeterminate = value < 0
	if value >= 0 {
		dialog.progress.asProgressBar().setFraction(min(1, value))
	}
}

// Show opens the dialog over a window.
func (dialog *nativeProgressDialog) Show(parentValue component.NativeWindow) {
	parent, _ := parentValue.(*nativeWindow)
	if parent != nil && parent.widget.isVisible() {
		dialog.window.setTransientFor(parent.gtkWindow())
	}
	dialog.window.present()
}

func (dialog *nativeProgressDialog) Release() {
	dialog.isReleased = true
	dialog.window.destroy()
	objectUnref(dialog.window)
}
