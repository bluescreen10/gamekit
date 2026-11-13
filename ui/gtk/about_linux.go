//go:build linux && cgo

package gtk

import (
	"github.com/bluescreen10/gamekit/ui"
)

// ShowAbout shows the About dialog of GTK. It returns once the dialog is
// visible; the dialog is not modal.
func (platform) ShowAbout(options ui.AboutOptions) {
	widget := newGTKAboutDialog()
	dialog := widget.asAboutDialog()
	name := gGetApplicationName()
	if options.Name != "" {
		name = stringPointer(options.Name)
	}
	gtkAboutDialogSetProgramName(dialog, name)
	if options.Version != "" {
		dialog.setVersion(options.Version)
	}
	if options.Copyright != "" {
		dialog.setCopyright(options.Copyright)
	}
	if options.Website != "" {
		dialog.setWebsite(options.Website)
	}
	if options.Credits != "" {
		dialog.setComments(options.Credits)
	}
	if icon := nativeIcon(options.Icon, 64); icon != nil {
		dialog.setLogo(icon)
		objectUnref(icon)
	}
	// GTK owns the top-level window until it is closed and destroyed.
	window := widget.asWindow()
	window.setHideOnClose(false)
	window.present()
}
