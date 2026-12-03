//go:build linux && cgo

package gtk

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/bluescreen10/gamekit/ui"
)

// Linux offers sharing through a popover of desktop services.
type sharePicker struct {
	popover *gtkPopover
	parent  *gtkWindow
	text    string
	urls    []string
	files   []string
	service string
	done    bool
}

// Share shows a popover of desktop services under the view, and returns the
// name of the service that the user chooses. Linux has no share sheet. So the
// popover offers the clipboard ("Copy"), e-mail ("Mail"), and the applications
// that open a link or a file ("Open With").
func (view *nativeView) Share(ctx context.Context, items []ui.ShareItem) (string, error) {
	source := view.outer
	var parent *gtkWindow
	if view.window != nil {
		parent = view.window.gtkWindow()
	}
	if parent == nil || !parent.asWidget().isVisible() || !source.isMapped() {
		return "", errors.New("ui/gtk: the share picker needs a visible window")
	}
	picker := &sharePicker{parent: parent}
	var texts []string
	for _, item := range items {
		if item.Text != "" {
			texts = append(texts, item.Text)
		}
		if item.URL != "" {
			picker.urls = append(picker.urls, item.URL)
		}
		if item.File != "" {
			picker.files = append(picker.files, item.File)
		}
	}
	picker.text = strings.Join(append(texts, picker.urls...), "\n")
	widget := newGTKPopover()
	picker.popover = widget.asPopover()
	objectRefSink(widget)
	defer func() {
		picker.done = true
		picker.popover.popdown()
		widget.unparent()
		objectUnref(widget)
	}()
	list := newGTKBox(gtkOrientationVertical, 0)
	appendButton := func(icon, label string, action func()) {
		button := newGTKButton()
		button.addCSSClass("flat")
		row := newGTKBox(gtkOrientationHorizontal, 8)
		row.asBox().append(newGTKImageFromIconName(icon))
		row.asBox().append(newGTKLabel(label))
		button.asButton().setChild(row)
		connectNativeSignal(button, "clicked", action)
		list.asBox().append(button)
	}
	appendButton("edit-copy-symbolic", "Copy", func() {
		platform{}.WriteClipboard(ui.ClipboardContent{Text: picker.text, Files: picker.files})
		picker.finish("Copy")
	})
	if picker.text != "" {
		appendButton("mail-send-symbolic", "Mail", func() {
			service := ""
			if (platform{}).OpenURL("mailto:?body="+url.QueryEscape(picker.text), false) {
				service = "Mail"
			}
			picker.finish(service)
		})
	}
	if len(picker.files) > 0 || len(picker.urls) > 0 {
		appendButton("document-open-symbolic", "Open With", picker.open)
	}
	picker.popover.setChild(list)
	widget.setParent(source)
	connectNativeSignal(widget, "closed", func() {
		picker.finish("")
	})
	picker.popover.popup()
	for !picker.done {
		runNativePending()
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if !picker.done {
			time.Sleep(time.Millisecond)
		}
	}
	if picker.service == "" {
		return "", ui.ErrCancelled
	}
	return picker.service, nil
}

func (picker *sharePicker) finish(service string) {
	if picker.done {
		return
	}
	picker.done = true
	picker.service = service
	picker.popover.popdown()
}

func (picker *sharePicker) open() {
	if len(picker.files) > 0 {
		file := newGFileForPath(picker.files[0])
		launcher := newGTKFileLauncher(file)
		objectUnref(file)
		launcher.setAlwaysAsk(true)
		gtkFileLauncherLaunch(launcher, picker.parent, nil, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
			launcher.launchFinish(result, nil)
			objectUnref(launcher)
		}))
	} else if len(picker.urls) > 0 {
		launcher := newGTKUriLauncher(picker.urls[0])
		gtkUriLauncherLaunch(launcher, picker.parent, nil, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
			launcher.launchFinish(result, nil)
			objectUnref(launcher)
		}))
	}
	picker.finish("Open With")
}
