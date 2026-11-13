//go:build linux && cgo

package gtk

import (
	"context"
	"time"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// nativeAlert is a modal window that shows an alert, a confirmation or a
// prompt.
type nativeAlert struct {
	window   *gtkWindow
	entry    *gtkWidget
	response int
}

// newAlert makes the window of an alert. It does not show it.
func newAlert(spec component.AlertSpec) *nativeAlert {
	title, message, details := spec.Title, spec.Message, spec.Details
	buttons, cancel, destructive, prompt := spec.Buttons, spec.Cancel, spec.Destructive, spec.Prompt
	var role gValue
	gValueInit(&role, gtkAccessibleRoleGetType())
	gValueSetEnum(&role, gtkAccessibleRoleAlertDialog)
	properties, free := nativeStringVector([]string{"accessible-role"})
	object := newGObjectWithProperties(gtkWindowGetType(), 1, properties, &role)
	free()
	gValueUnset(&role)
	alert := &nativeAlert{window: object.asWindow(), response: -1}
	objectRefSink(object)
	alert.window.setModal(true)
	alert.window.setResizable(false)
	alert.window.setTitle(title)
	connectNativeCloseRequest(alert.window, func() bool {
		alert.response = max(cancel, 0)
		return true
	})
	box := newGTKBox(gtkOrientationVertical, 10)
	box.setMarginStart(24)
	box.setMarginEnd(24)
	box.setMarginTop(20)
	box.setMarginBottom(16)
	box.setSizeRequest(320, -1)
	appendChild := func(child *gtkWidget) {
		box.asBox().append(child)
	}
	icon := newGTKImageFromIconName(alertIconName(spec.Severity))
	icon.asImage().setPixelSize(48)
	appendChild(icon)
	heading := newGTKLabel(title)
	heading.addCSSClass("title-3")
	heading.asLabel().setWrap(true)
	heading.asLabel().setMaxWidthChars(40)
	appendChild(heading)
	if message != "" {
		body := newGTKLabel(message)
		body.asLabel().setWrap(true)
		body.asLabel().setMaxWidthChars(50)
		body.asLabel().setJustify(gtkJustifyCenter)
		appendChild(body)
		var description gValue
		gValueInit(&description, gTypeString)
		gValueSetString(&description, stringPointer(message))
		property := gtkAccessibleProperty(gtkAccessiblePropertyDescription)
		alert.window.asAccessible().updatePropertyValue(1, &property, &description)
		gValueUnset(&description)
	}
	if details != "" {
		expander := newGTKExpander("Details")
		label := newGTKLabel(details)
		label.asLabel().setWrap(true)
		label.asLabel().setSelectable(true)
		label.asLabel().setXalign(0)
		label.addCSSClass("dim-label")
		expander.asExpander().setChild(label)
		appendChild(expander)
	}
	if prompt != nil {
		if prompt.Secure {
			alert.entry = newGTKPasswordEntry()
		} else {
			alert.entry = newGTKEntry()
		}
		alert.entry.asEditable().setText(prompt.Text)
		var placeholder gValue
		gValueInit(&placeholder, gTypeString)
		gValueSetString(&placeholder, stringPointer(prompt.Placeholder))
		alert.entry.asObject().setProperty("placeholder-text", &placeholder)
		gValueUnset(&placeholder)
		connectNativeSignal(alert.entry, "activate", func() {
			alert.response = 0
		})
		appendChild(alert.entry)
	}
	row := newGTKBox(gtkOrientationHorizontal, 8)
	row.setHalign(gtkAlignEnd)
	row.setMarginTop(6)
	for i := len(buttons) - 1; i >= 0; i-- {
		button := newGTKButtonWithLabel(buttons[i])
		if i < len(destructive) && destructive[i] {
			button.addCSSClass("destructive-action")
		} else if i == 0 {
			button.addCSSClass("suggested-action")
		}
		// Each button retains its own index until GTK destroys its signal.
		index := i
		connectNativeSignal(button, "clicked", func() {
			alert.response = index
		})
		row.asBox().append(button)
		if i == 0 {
			alert.window.setDefaultWidget(button)
		}
	}
	appendChild(row)
	alert.window.setChild(box)
	if cancel >= 0 {
		controller := newGTKShortcutController()
		shortcuts := controller.asShortcutController()
		shortcuts.setScope(gtkShortcutScopeGlobal)
		shortcuts.addShortcut(newGTKShortcut(gtkKeyvalTriggerNew(gdkKeyEscape, 0), gtkNamedActionNew(stringPointer("window.close"))))
		alert.window.asWidget().addController(controller)
	}
	return alert
}

func alertIconName(severity ui.Severity) string {
	switch severity {
	case ui.SeveritySuccess:
		return "object-select-symbolic"
	case ui.SeverityWarning:
		return "dialog-warning-symbolic"
	case ui.SeverityError:
		return "dialog-error-symbolic"
	default:
		return "dialog-information-symbolic"
	}
}

func (alert *nativeAlert) close() {
	alert.window.destroy()
	objectUnref(alert.window)
}

// RunAlert shows a modal alert for the window and waits until the user
// chooses a button or ctx ends. It returns the index of the button and, for a
// prompt, the text of the field. The GTK main loop stays responsive while the
// alert is open.
func (win *nativeWindow) RunAlert(ctx context.Context, spec component.AlertSpec) (int, string, error) {
	alert := newAlert(spec)
	defer alert.close()
	if parent := win.gtkWindow(); parent != nil && parent.asWidget().isVisible() {
		alert.window.setTransientFor(parent)
	}
	alert.window.present()
	defer alert.window.asWidget().setVisible(false)
	if alert.entry != nil {
		alert.entry.grabFocus()
	}
	for {
		runNativePending()
		if alert.response >= 0 {
			return alert.response, alert.text(), nil
		}
		if err := ctx.Err(); err != nil {
			return -1, "", err
		}
		time.Sleep(time.Millisecond)
	}
}

// text returns the text of the field of a prompt, or an empty string.
func (alert *nativeAlert) text() string {
	if alert.entry == nil {
		return ""
	}
	return alert.entry.asEditable().text()
}
