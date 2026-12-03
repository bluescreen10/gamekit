//go:build darwin && cgo

package cocoa

import (
	"context"
	"errors"
	stdimage "image"
	"math"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Clipboard ----

// ReadClipboard returns the content of the general pasteboard.
func (platform) ReadClipboard() ui.ClipboardContent {
	defer objc.AutoreleasePool()()
	pasteboard := generalPasteboard()
	var content ui.ClipboardContent
	if text := pasteboard.stringForType(nsPasteboardTypeString); !text.isNil() {
		content.Text = text.goString()
	}
	options := newDictionary([]id{constantString("NSPasteboardURLReadingFileURLsOnlyKey").id},
		[]id{numberWithBool(true).id})
	for _, url := range pasteboard.readObjectsForClasses(newArray(classNSURL), options).objects() {
		content.Files = append(content.Files, nsURL{nsObject{url}}.path())
	}
	types := pasteboard.types()
	if pasteboard.canReadObjectForClasses(newArray(classNSImage), nsDictionary{}) &&
		(types.containsObject(nsPasteboardTypePNG.id) || types.containsObject(nsPasteboardTypeTIFF.id)) {
		if image := newImageWithPasteboard(pasteboard); !image.isNil() {
			if pixels, width, height := image.pixels(); pixels != nil {
				picture := stdimage.NewNRGBA(stdimage.Rect(0, 0, width, height))
				copy(picture.Pix, pixels)
				content.Image = picture
			}
		}
	}
	content.Custom = customClipboardData(pasteboard)
	return content
}

// customClipboardData returns the data of the first item of the pasteboard, by
// MIME type. It takes only an item that has a MIME type and is not text, a file
// or an image.
func customClipboardData(pasteboard nsPasteboard) map[string][]byte {
	item := nsPasteboardItem{nsObject{pasteboard.pasteboardItems().firstObject()}}
	if item.isNil() {
		return nil
	}
	var custom map[string][]byte
	for _, typeObject := range item.types().objects() {
		pasteboardType := nsString{nsObject{typeObject}}
		if isStandardPasteboardType(pasteboardType) ||
			!pasteboardType.hasPrefix("dyn.") && pasteboardType.hasPrefix("com.apple.") {
			continue
		}
		mime := mimeForPasteboardType(pasteboardType)
		data := item.dataForType(pasteboardType)
		if mime == "" || data.isNil() {
			continue
		}
		if custom == nil {
			custom = map[string][]byte{}
		}
		custom[mime] = data.goBytes()
	}
	return custom
}

// isStandardPasteboardType reports whether a pasteboard type is text, a file
// or an image, which the fields of ui.ClipboardContent carry.
func isStandardPasteboardType(pasteboardType nsString) bool {
	for _, standard := range []nsString{nsPasteboardTypeString, nsPasteboardTypeFileURL, nsPasteboardTypePNG,
		nsPasteboardTypeTIFF} {
		if pasteboardType.isEqualToString(standard) {
			return true
		}
	}
	return false
}

// WriteClipboard replaces the content of the general pasteboard. It reports
// false when the pasteboard rejects the content. The paths of the files must
// be absolute.
func (platform) WriteClipboard(content ui.ClipboardContent) bool {
	defer objc.AutoreleasePool()()
	pasteboard := generalPasteboard()
	pasteboard.clearContents()
	item := newPasteboardItem()
	hasItem := false
	if content.Text != "" {
		item.setString(newString(content.Text), nsPasteboardTypeString)
		hasItem = true
	}
	if content.Image != nil && !content.Image.Bounds().Empty() {
		pixels, width, height := component.RGBAPixels(content.Image)
		image := imageFromPixels(pixels, width, height)
		bitmap := nsBitmapImageRep{nsObject{image.representations().firstObject()}}
		if png := bitmap.pngRepresentation(); !png.isNil() {
			item.setData(png, nsPasteboardTypePNG)
		}
		item.setData(image.tiffRepresentation(), nsPasteboardTypeTIFF)
		hasItem = true
	}
	for mime, data := range content.Custom {
		item.setData(newData(data), pasteboardTypeForMIME(mime))
		hasItem = true
	}
	var objects []id
	for i, path := range content.Files {
		url := fileURLWithPath(path).absoluteString()
		if i == 0 {
			// The first file shares the item with the other representations.
			item.setString(url, nsPasteboardTypeFileURL)
			hasItem = true
			continue
		}
		fileItem := newPasteboardItem()
		fileItem.setString(url, nsPasteboardTypeFileURL)
		objects = append(objects, fileItem.id)
	}
	if hasItem {
		objects = append([]id{item.id}, objects...)
	}
	return len(objects) == 0 || pasteboard.writeObjects(newArray(objects...))
}

// pasteboardTypeForMIME returns the pasteboard type of a MIME type.
func pasteboardTypeForMIME(mime string) nsString {
	switch mime {
	case "text/plain":
		return nsPasteboardTypeString
	case "text/uri-list":
		return nsPasteboardTypeFileURL
	case "image/png":
		return nsPasteboardTypePNG
	case "image/tiff":
		return nsPasteboardTypeTIFF
	case "text/html":
		return nsPasteboardTypeHTML
	case "application/rtf", "text/rtf":
		return nsPasteboardTypeRTF
	}
	if uniformType := utTypeWithMIMEType(mime); !uniformType.isNil() {
		return uniformType.identifier()
	}
	return newString(mime)
}

// mimeForPasteboardType returns the MIME type of a pasteboard type, or an
// empty string.
func mimeForPasteboardType(pasteboardType nsString) string {
	switch {
	case pasteboardType.isEqualToString(nsPasteboardTypeString):
		return "text/plain"
	case pasteboardType.isEqualToString(nsPasteboardTypeFileURL):
		return "text/uri-list"
	}
	uniformType := utTypeWithIdentifier(pasteboardType)
	if uniformType.isNil() {
		return ""
	}
	if mime := uniformType.preferredMIMEType(); !mime.isNil() {
		return mime.goString()
	}
	if uniformType.isDynamic() {
		// Dynamic types made from MIME types remember them.
		mimes := nsArray{nsObject{uniformType.tags().objectForKey(constantString("UTTagClassMIMEType").id)}}
		return nsString{nsObject{mimes.firstObject()}}.goString()
	}
	return ""
}

func (platform) ClearClipboard() {
	generalPasteboard().clearContents()
}

// ClipboardFormats returns the MIME types of the data on the pasteboard.
func (platform) ClipboardFormats() []string {
	defer objc.AutoreleasePool()()
	var mimes []string
	seen := map[string]bool{}
	for _, pasteboardType := range generalPasteboard().types().objects() {
		mime := mimeForPasteboardType(nsString{nsObject{pasteboardType}})
		if mime != "" && !seen[mime] {
			seen[mime] = true
			mimes = append(mimes, mime)
		}
	}
	return mimes
}

// ClipboardChangeCount returns a number that changes each time an application
// changes the pasteboard.
func (platform) ClipboardChangeCount() int {
	return generalPasteboard().changeCount()
}

// ---- Files, recent documents and file associations ----

// RevealFile shows a file in Finder, and selects it when selectFile is true.
func (platform) RevealFile(path string, selectFile bool) bool {
	defer objc.AutoreleasePool()()
	url := fileURLWithPath(path)
	exists, directory := defaultFileManager().fileExists(url.path())
	if !exists {
		return false
	}
	workspace := sharedWorkspace()
	if selectFile {
		workspace.activateFileViewerSelectingURLs(newArray(url.id))
		return true
	}
	if !directory {
		url = url.urlByDeletingLastPathComponent()
	}
	return workspace.openURL(url)
}

// AddRecentDocument adds a document to the recent documents, which macOS
// shows in the Dock menu and the Open Recent menu.
func (platform) AddRecentDocument(path string) {
	defer objc.AutoreleasePool()()
	sharedDocumentController().noteNewRecentDocumentURL(fileURLWithPath(path))
}

// RemoveRecentDocument removes a document from the recent documents. AppKit
// has no way to remove one, so the list is made again without it.
func (platform) RemoveRecentDocument(path string) {
	defer objc.AutoreleasePool()()
	controller := sharedDocumentController()
	target := fileURLWithPath(path).urlByStandardizingPath().path()
	urls := controller.recentDocumentURLs().objects()
	controller.clearRecentDocuments()
	for i := len(urls) - 1; i >= 0; i-- {
		url := nsURL{nsObject{urls[i]}}
		if url.urlByStandardizingPath().path() != target {
			controller.noteNewRecentDocumentURL(url)
		}
	}
}

func (platform) ClearRecentDocuments() {
	sharedDocumentController().clearRecentDocuments()
}

func (platform) ReadRecentDocuments() []string {
	defer objc.AutoreleasePool()()
	var paths []string
	for _, url := range sharedDocumentController().recentDocumentURLs().objects() {
		paths = append(paths, nsURL{nsObject{url}}.path())
	}
	return paths
}

// DefaultApplication returns the path of the application bundle that Launch
// Services opens files of an extension with, or an empty string.
func (platform) DefaultApplication(extension string) string {
	defer objc.AutoreleasePool()()
	uniformType := utTypeWithFilenameExtension(strings.TrimPrefix(extension, "."))
	if uniformType.isNil() {
		return ""
	}
	application := sharedWorkspace().urlForApplicationToOpenContentType(uniformType)
	if application.isNil() {
		return ""
	}
	return application.path()
}

// ---- Printing ----

// printView is the view that a print operation draws: the pages of a job,
// one below the other. The job lays out and draws the pages.
type printView struct {
	pageCount func() int
	page      func(index int, width, height float64) bool
	pages     int
}

// printViewClass is GKPrintView, the class of the print view.
var printViewClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKPrintView", "NSView", nil,
		objc.Method{Selector: "isFlipped", Shape: "b:", Function: func(self id) bool {
			return true
		}},
		objc.Method{Selector: "knowsPageRange:", Shape: "b:u", Function: func(self id, pageRange unsafe.Pointer) bool {
			view := objc.Bound(self).(*printView)
			view.pages = max(0, view.pageCount())
			*nsRangeAt(pageRange) = nsRange{Location: 1, Length: uint(view.pages)}
			return true
		}},
		objc.Method{Selector: "rectForPage:", Shape: "r:o", Function: func(self id, page uintptr) nsRect {
			size := currentPrintOperation().printInfo().imageablePageBounds().Size
			return objc.MakeRect(0, float64(int(page)-1)*size.Height, size.Width, size.Height)
		}},
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, dirty nsRect) {
			view := objc.Bound(self).(*printView)
			size := currentPrintOperation().printInfo().imageablePageBounds().Size
			page := 0
			if size.Height > 0 {
				page = int(math.Floor(dirty.Origin.Y / size.Height))
			}
			saveGraphicsState()
			translateCurrentContext(0, float64(page)*size.Height)
			view.page(page, size.Width, size.Height)
			restoreGraphicsState()
		}},
	)
})

// PrintPages prints the pages of a job and returns the number of pages that it
// printed, or -1 when the user cancels or printing fails. pageCount returns
// the number of pages, and page draws one in a size in points and reports
// whether it succeeded.
func (platform) PrintPages(title string, showDialog bool, winValue component.NativeWindow, pageCount func() int,
	page func(index int, width, height float64) bool) int {
	defer objc.AutoreleasePool()()
	info := copyOfSharedPrintInfo()
	paper := info.imageablePageBounds().Size
	state := &printView{pageCount: pageCount, page: page}
	view := newView(printViewClass(), objc.MakeRect(0, 0, paper.Width, paper.Height))
	objc.Bind(view.id, state)
	defer objc.Unbind(view.id)
	view.autorelease()
	state.pages = max(0, pageCount())
	view.setFrameSize(nsSize{Width: paper.Width, Height: paper.Height * float64(max(1, state.pages))})
	operation := printOperationWithView(view, info)
	operation.setJobTitle(title)
	operation.setShowsPrintPanel(showDialog)
	operation.setShowsProgressPanel(showDialog)
	if !operation.runOperation() {
		return -1
	}
	return state.pages
}

// PrintImage draws RGBA pixels on the current page.
func (platform) PrintImage(pixels []byte, width, height int, x, y, drawWidth, drawHeight float64) {
	defer objc.AutoreleasePool()()
	imageFromPixels(pixels, width, height).drawInRect(objc.MakeRect(x, y, drawWidth, drawHeight))
}

// PrintText draws text on the current page and returns false when its font
// family is not installed.
func (platform) PrintText(text string, x, y float64, family string, size float64, weight int, isItalic bool) bool {
	defer objc.AutoreleasePool()()
	font := fontFor(family, size, weight, isItalic)
	if font.isNil() {
		return false
	}
	attributes := newDictionary(
		[]id{constantString("NSFontAttributeName").id, constantString("NSForegroundColorAttributeName").id},
		[]id{font.id, namedColor("blackColor").id})
	newString(text).drawAtPoint(nsPoint{X: x, Y: y}, attributes)
	return true
}

// ---- Sharing ----

// sharePicker is the delegate of a share picker. It records the service
// that the user chooses.
type sharePicker struct {
	service string
	isDone  bool
}

// sharePickerClass is GKSharePicker, the class of the delegate.
var sharePickerClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKSharePicker", "NSObject", []string{"NSSharingServicePickerDelegate"},
		objc.Method{Selector: "sharingServicePicker:didChooseSharingService:", Shape: "v:oo", Function: func(self id, _, service uintptr) {
			picker := objc.Bound(self).(*sharePicker)
			if service != 0 {
				picker.service = nsString{nsObject{id(objc.SendO(id(service), selTitle))}}.goString()
			}
			picker.isDone = true
		}},
	)
})

// Share shows the share picker of macOS at the view and returns the name of
// the service that the user chooses. The paths of the files must be absolute.
// Closing the picker without a choice returns ui.ErrCancelled.
func (view *nativeView) Share(ctx context.Context, items []ui.ShareItem) (string, error) {
	defer objc.AutoreleasePool()()
	var objects []id
	for _, item := range items {
		if item.Text != "" {
			objects = append(objects, newString(item.Text).id)
		}
		if item.URL != "" {
			if url := urlWithString(item.URL); !url.isNil() {
				objects = append(objects, url.id)
			}
		}
		if item.File != "" {
			objects = append(objects, fileURLWithPath(item.File).id)
		}
	}
	anchor := nsView{nsResponder{nsObject{view.object}}}
	if anchor.isNil() || anchor.window().isNil() {
		return "", errors.New("ui/cocoa: the share picker needs a visible window")
	}
	state := &sharePicker{}
	delegate := newObject(sharePickerClass())
	objc.Bind(delegate, state)
	picker := newSharingServicePicker(newArray(objects...))
	picker.setDelegate(delegate)
	defer func() {
		picker.setDelegate(0)
		picker.release()
		objc.Unbind(delegate)
		nsObject{delegate}.release()
	}()
	picker.showRelativeToRect(anchor.bounds(), anchor, nsRectEdgeMinY)

	application := sharedApplication()
	for !state.isDone {
		application.processNextEvent(0.01)
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	if state.service == "" {
		return "", ui.ErrCancelled
	}
	return state.service, nil
}

// ---- Dialogs ----

// RunAlert shows a modal NSAlert over the window and returns the zero-based
// index of the chosen button and the text that a prompt holds. A context that
// ends while the alert is visible closes it.
func (win *nativeWindow) RunAlert(ctx context.Context, spec component.AlertSpec) (index int, answer string, err error) {
	defer objc.AutoreleasePool()()
	alert := newAlertFor(spec)
	defer alert.release()

	application := sharedApplication()
	parent := nsWindow{nsResponder{nsObject{win.window.id}}}
	response, isDone := 0, false
	isSheet := !parent.isNil() && parent.isVisible() && parent.attachedSheet().isNil()
	var session uintptr
	if isSheet {
		alert.beginSheetModalForWindow(parent, func(value int) {
			response, isDone = value, true
		})
	} else {
		alert.layout()
		alert.window().center()
		session = application.beginModalSession(alert.window())
	}
	end := func() {
		if isSheet {
			if !isDone {
				parent.endSheet(alert.window(), nsModalResponseAbort)
			}
			return
		}
		application.endModalSession(session)
		alert.window().orderOut()
	}
	for !isDone {
		if isSheet {
			application.processNextEvent(0.01)
		} else if value := application.runModalSession(session); value != nsModalResponseContinue {
			response, isDone = value, true
		}
		if isDone {
			break
		}
		if err := ctx.Err(); err != nil {
			end()
			return -1, "", err
		}
		time.Sleep(time.Millisecond)
	}
	end()
	if spec.Prompt != nil {
		if field := alert.accessoryView(); !field.isNil() && field.isKindOfClass(classNSTextField) {
			answer = nsControl{field}.stringValue()
		}
	}
	return response - nsAlertFirstButtonReturn, answer, nil
}

// newAlertFor makes the alert of a spec. The caller owns it.
func newAlertFor(spec component.AlertSpec) nsAlert {
	alert := newAlert()
	alert.setAlertStyle(alertStyle(spec.Severity))
	if icon := alertIcon(spec.Severity); !icon.isNil() {
		alert.setIcon(icon)
		// The critical style draws a caution triangle and shows the icon only
		// as a small badge on it. The icon shows the severity.
		alert.setAlertStyle(nsAlertStyleWarning)
	}
	heading, body := spec.Title, spec.Message
	if heading != "" {
		alert.setMessageText(heading)
	} else {
		alert.setMessageText(body)
	}
	var informative []string
	if heading != "" && body != "" {
		informative = append(informative, body)
	}
	if spec.Details != "" {
		informative = append(informative, spec.Details)
	}
	alert.setInformativeText(strings.Join(informative, "\n\n"))
	for i, title := range spec.Buttons {
		button := alert.addButtonWithTitle(title)
		if i == spec.Cancel {
			button.setKeyEquivalent("\x1b")
		}
		if i < len(spec.Destructive) && spec.Destructive[i] {
			button.setHasDestructiveAction(true)
		}
	}
	if spec.Prompt != nil {
		class := classNSTextField
		if spec.Prompt.Secure {
			class = classNSSecureTextField
		}
		field := nsTextField{nsControl{newView(class, objc.MakeRect(0, 0, 260, 24))}}
		field.autorelease()
		field.setStringValue(spec.Prompt.Text)
		field.setPlaceholderString(spec.Prompt.Placeholder)
		alert.setAccessoryView(field.nsView)
		alert.layout()
		alert.window().setInitialFirstResponder(field.nsView)
	}
	return alert
}

// alertStyle returns the NSAlertStyle of a severity.
func alertStyle(severity ui.Severity) int {
	switch severity {
	case ui.SeverityWarning:
		return nsAlertStyleWarning
	case ui.SeverityError:
		return nsAlertStyleCritical
	default:
		return nsAlertStyleInformational
	}
}

// alertIcon returns a colored symbol for a severity. An alert otherwise shows
// the application icon, and a program without a bundle has none.
func alertIcon(severity ui.Severity) nsImage {
	name, color := "info.circle.fill", "systemBlueColor"
	switch severity {
	case ui.SeveritySuccess:
		name, color = "checkmark.circle.fill", "systemGreenColor"
	case ui.SeverityWarning:
		name, color = "exclamationmark.triangle.fill", "systemOrangeColor"
	case ui.SeverityError:
		name, color = "xmark.octagon.fill", "systemRedColor"
	}
	return symbolImage(name, 48, namedColor("whiteColor"), namedColor(color))
}

// ShowFilePanel shows an NSOpenPanel and returns the chosen paths, or none
// when the user cancels. The panel is modal and ends before ctx can end.
func (win *nativeWindow) ShowFilePanel(ctx context.Context, options ui.OpenFileOptions, multiple,
	directories bool) ([]string, error) {
	defer objc.AutoreleasePool()()
	panel := openPanel()
	configurePanel(panel.nsSavePanel, options.Title, options.Directory, options.Filename,
		component.FileExtensions(options.Filters))
	panel.setShowsHiddenFiles(options.ShowHiddenFiles)
	panel.setTreatsFilePackagesAsDirectories(!options.SelectPackages)
	panel.setAllowsMultipleSelection(multiple)
	panel.setCanChooseDirectories(directories)
	panel.setCanChooseFiles(!directories)
	if panel.runModal() != nsModalResponseOK {
		return nil, nil
	}
	var paths []string
	for _, url := range panel.urls().objects() {
		paths = append(paths, nsURL{nsObject{url}}.path())
	}
	return paths, nil
}

// ShowSaveFilePanel shows an NSSavePanel and returns the chosen path, or
// none when the user cancels.
func (win *nativeWindow) ShowSaveFilePanel(ctx context.Context, options ui.SaveFileOptions) ([]string, error) {
	defer objc.AutoreleasePool()()
	panel := savePanel()
	configurePanel(panel, options.Title, options.Directory, options.Filename, component.FileExtensions(options.Filters))
	panel.setShowsHiddenFiles(options.ShowHiddenFiles)
	if extension := strings.TrimPrefix(options.DefaultExtension, "."); extension != "" {
		uniformType := utTypeWithFilenameExtension(extension)
		if !uniformType.isNil() && panel.allowedContentTypes().count() == 0 {
			panel.setAllowedContentTypes(newArray(uniformType.id))
			panel.setAllowsOtherFileTypes(true)
		}
	}
	if panel.runModal() != nsModalResponseOK {
		return nil, nil
	}
	return []string{panel.url().path()}, nil
}

// configurePanel sets the title, the folder, the file name and the allowed
// extensions, separated by commas, of a panel. Empty values keep the
// defaults.
func configurePanel(panel nsSavePanel, title, directory, filename, extensions string) {
	if title != "" {
		panel.setTitle(title)
	}
	if directory != "" {
		panel.setDirectoryURL(fileURLWithPath(directory))
	}
	if filename != "" {
		panel.setNameFieldStringValue(filename)
	}
	if extensions != "" {
		panel.setAllowedFileTypes(newStringArray(strings.Split(extensions, ",")))
	}
}

// ShowAbout shows the standard About panel of AppKit. It returns once the
// panel is visible; the panel is not modal.
func (platform) ShowAbout(options ui.AboutOptions) {
	defer objc.AutoreleasePool()()
	panel := newMutableDictionary()
	if options.Name != "" {
		panel.setObject(newString(options.Name).id, constantString("NSAboutPanelOptionApplicationName").id)
	}
	if options.Version != "" {
		panel.setObject(newString(options.Version).id, constantString("NSAboutPanelOptionApplicationVersion").id)
		panel.setObject(newString("").id, constantString("NSAboutPanelOptionVersion").id)
	}
	icon := iconImage(options.Icon, 64)
	defer icon.release()
	if !icon.isNil() {
		panel.setObject(icon.id, constantString("NSAboutPanelOptionApplicationIcon").id)
	}
	if credits := aboutCredits(options.Credits, options.Website); credits.length() > 0 {
		panel.setObject(credits.id, constantString("NSAboutPanelOptionCredits").id)
	}
	if options.Copyright != "" {
		panel.setObject(newString(options.Copyright).id, newString("Copyright").id)
	}
	sharedApplication().orderFrontStandardAboutPanelWithOptions(panel.nsDictionary)
}

// aboutCredits returns the credits of the About panel: the credits text, and
// the website as a link below it.
func aboutCredits(credits, website string) nsMutableAttributedString {
	fontKey, colorKey := constantString("NSFontAttributeName"), constantString("NSForegroundColorAttributeName")
	keys := []id{fontKey.id, colorKey.id}
	values := []id{systemFontOfSize(smallSystemFontSize()).id, namedColor("labelColor").id}
	text := newMutableAttributedString()
	if credits != "" {
		text.appendAttributedString(newAttributedString(credits, newDictionary(keys, values)))
	}
	if website != "" {
		if text.length() > 0 {
			text.appendAttributedString(newAttributedString("\n", newDictionary(nil, nil)))
		}
		link := newString(website).id
		if url := urlWithString(website); !url.isNil() {
			link = url.id
		}
		linkKeys := append(keys, constantString("NSLinkAttributeName").id)
		linkValues := append(values, link)
		text.appendAttributedString(newAttributedString(website, newDictionary(linkKeys, linkValues)))
	}
	return text
}
