//go:build linux && cgo

package gtk

import (
	"time"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// CanBecomeKey reports whether GTK lets window take keyboard focus.
func CanBecomeKey(window ui.Window) bool {
	native, ok := window.(*component.Window)
	return ok && component.CanBecomeKey(native)
}

// ExportPrint exercises the print callbacks without opening a print dialog or
// requiring a printer. The caller must run on GTK's main thread.
func ExportPrint(options ui.PrintOptions, path string) (int, error) {
	pageCount, page, err := component.PrintCallbacks(options)
	operation := newGTKPrintOperation()
	defer objectUnref(operation)
	operation.setUnit(gtkUnitPoints)
	operation.setExportFilename(path)
	pages := runPrintOperation(operation, gtkPrintOperationActionExport, nil, pageCount, page)
	return pages, err()
}

// ScheduleNativeResponse clicks a real GTK button after a dialog or popover
// becomes visible. The caller must run it and its cleanup on GTK's main thread.
func ScheduleNativeResponse(title, button, text string, closeWindow bool) func() {
	var id cUint
	deadline := time.Now().Add(2 * time.Second)
	id = gIdleAddFull(200, gtkSourceCallback(), newNativeCallback(func() bool {
		windows := gtkWindowListToplevels()
		defer gListFree(windows)
		for item := windows; item != nil; item = item.next {
			window := (*gtkWindow)(item.data)
			widget := window.asWidget()
			if window.title() != title || !widget.isVisible() {
				continue
			}
			if closeWindow {
				window.close()
				id = 0
				return false
			}
			var visit func(*gtkWidget) *gtkWidget
			visit = func(widget *gtkWidget) *gtkWidget {
				name := widget.name()
				if name == "GtkEntry" || name == "GtkPasswordEntry" {
					widget.asEditable().setText(text)
				}
				if name == "GtkLabel" && widget.asLabel().text() == button {
					return widget
				}
				for child := widget.firstChild(); child != nil; child = child.nextSibling() {
					if found := visit(child); found != nil {
						return found
					}
				}
				return nil
			}
			if label := visit(widget); label != nil {
				// A label can be wrapped in the share button's icon row.
				for parent := label.parent(); parent != nil; parent = parent.parent() {
					if parent.name() == "GtkButton" {
						parent.activate()
						id = 0
						return false
					}
				}
			}
		}
		if time.Now().After(deadline) {
			id = 0
			return false
		}
		return true
	}), gtkDestroyCallback())
	return func() {
		if id != 0 {
			gSourceRemove(id)
		}
	}
}
