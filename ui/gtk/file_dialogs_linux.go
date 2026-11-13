//go:build linux && cgo

package gtk

import (
	"context"
	"strings"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// filePanelMode is the operation of a file dialog.
type filePanelMode uint8

const (
	openFilePanel filePanelMode = iota
	openFilesPanel
	selectFolderPanel
	saveFilePanel
)

// ShowFilePanel shows a modal dialog that chooses files or, when directories
// is true, a folder. It returns the chosen paths, or none when the user
// cancels.
func (win *nativeWindow) ShowFilePanel(ctx context.Context, options ui.OpenFileOptions,
	multiple, directories bool) ([]string, error) {
	mode := openFilePanel
	filters := options.Filters
	if directories {
		mode = selectFolderPanel
		filters = nil
	} else if multiple {
		mode = openFilesPanel
	}
	dialog := newFileDialog(options.Title, options.Directory, options.Filename, filters)
	return win.runFilePanel(ctx, dialog, mode)
}

// ShowSaveFilePanel shows a modal dialog that chooses the path of a new file.
// A file name without an extension gets the default extension.
func (win *nativeWindow) ShowSaveFilePanel(ctx context.Context, options ui.SaveFileOptions) ([]string, error) {
	filename := options.Filename
	if filename != "" && options.DefaultExtension != "" && !strings.Contains(filename, ".") {
		filename += "." + strings.TrimPrefix(options.DefaultExtension, ".")
	}
	dialog := newFileDialog(options.Title, options.Directory, filename, options.Filters)
	return win.runFilePanel(ctx, dialog, saveFilePanel)
}

// newFileDialog makes a file dialog. A filter limits it to the extensions of
// the filters.
func newFileDialog(title, directory, filename string, filters []ui.FileFilter) *gtkFileDialog {
	dialog := newGTKFileDialog()
	dialog.setModal(true)
	if title != "" {
		dialog.setTitle(title)
	}
	if directory != "" {
		folder := newGFileForPath(directory)
		dialog.setInitialFolder(folder)
		objectUnref(folder)
	}
	if filename != "" {
		dialog.setInitialName(filename)
	}
	if extensions := component.FileExtensions(filters); extensions != "" {
		filter := newGTKFileFilter()
		var patterns []string
		for _, extension := range strings.Split(extensions, ",") {
			extension = strings.TrimPrefix(strings.TrimSpace(extension), ".")
			if extension != "" {
				filter.addSuffix(extension)
				patterns = append(patterns, "*."+extension)
			}
		}
		filter.setName(strings.Join(patterns, ", "))
		store := newGListStore(gtkFileFilterGetType())
		gListStoreAppend(store, unsafe.Pointer(filter))
		dialog.setFilters(store.asListModel())
		dialog.setDefaultFilter(filter)
		objectUnref(store)
		objectUnref(filter)
	}
	return dialog
}

// runFilePanel shows dialog and waits until the user chooses or ctx ends.
func (win *nativeWindow) runFilePanel(ctx context.Context, dialog *gtkFileDialog, mode filePanelMode) ([]string, error) {
	defer objectUnref(dialog)
	cancellable := newGCancellable()
	defer objectUnref(cancellable)
	parent := win.gtkWindow()
	if parent != nil && !parent.asWidget().isVisible() {
		parent = nil
	}
	var paths []string
	var done bool
	callback := asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
		var file *gFile
		var files *gListModel
		switch mode {
		case openFilePanel:
			file = dialog.openFinish(result, nil)
		case openFilesPanel:
			files = dialog.openMultipleFinish(result, nil)
		case selectFolderPanel:
			file = dialog.selectFolderFinish(result, nil)
		case saveFilePanel:
			file = dialog.saveFinish(result, nil)
		}
		appendFile := func(file *gFile) {
			if path := gFileGetPath(file); path != nil {
				paths = append(paths, takeString(path))
			}
			objectUnref(file)
		}
		if files != nil {
			for i := cUint(0); i < cUint(files.nItems()); i++ {
				appendFile((*gFile)(files.item(uint(i))))
			}
			objectUnref(files)
		}
		if file != nil {
			appendFile(file)
		}
		done = true
	})
	switch mode {
	case openFilePanel:
		gtkFileDialogOpen(dialog, parent, cancellable, gtkAsyncReadyCallback(), callback)
	case openFilesPanel:
		gtkFileDialogOpenMultiple(dialog, parent, cancellable, gtkAsyncReadyCallback(), callback)
	case selectFolderPanel:
		gtkFileDialogSelectFolder(dialog, parent, cancellable, gtkAsyncReadyCallback(), callback)
	case saveFilePanel:
		gtkFileDialogSave(dialog, parent, cancellable, gtkAsyncReadyCallback(), callback)
	}
	for !done {
		if err := ctx.Err(); err != nil {
			// GTK's async task retains the dialog and callback until its finish
			// function consumes the cancelled result in a later event iteration.
			cancellable.cancel()
			return nil, err
		}
		if gMainContextIteration(nil, 0) == 0 {
			time.Sleep(time.Millisecond)
		}
	}
	return paths, nil
}
