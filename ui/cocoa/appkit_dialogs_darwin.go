//go:build darwin && cgo

package cocoa

import "unsafe"

// The types below are the AppKit classes of alerts, panels, printing and
// sharing.

// ---- Alerts ----

// nsAlert is NSAlert.
type nsAlert struct {
	nsObject
}

// newAlert makes an alert. The caller owns it.
func newAlert() nsAlert {
	return nsAlert{nsObject{newObject(classNamed("NSAlert"))}}
}

// Alert styles.
const (
	nsAlertStyleWarning       = 0
	nsAlertStyleInformational = 1
	nsAlertStyleCritical      = 2
)

func (a nsAlert) setAlertStyle(style int) {
	sendVO(a.id, selector("setAlertStyle:"), uintptr(style))
}

func (a nsAlert) setIcon(icon nsImage) {
	sendVO(a.id, selector("setIcon:"), uintptr(icon.id))
}

func (a nsAlert) setMessageText(text string) {
	sendVO(a.id, selector("setMessageText:"), uintptr(newString(text).id))
}

func (a nsAlert) setInformativeText(text string) {
	sendVO(a.id, selector("setInformativeText:"), uintptr(newString(text).id))
}

func (a nsAlert) addButtonWithTitle(title string) nsButton {
	return nsButton{nsControl{nsView{nsResponder{nsObject{id(sendOO(a.id, selector("addButtonWithTitle:"),
		uintptr(newString(title).id)))}}}}}
}

func (a nsAlert) setAccessoryView(view nsView) {
	sendVO(a.id, selector("setAccessoryView:"), uintptr(view.id))
}

func (a nsAlert) accessoryView() nsView {
	return nsView{nsResponder{nsObject{id(sendO(a.id, selector("accessoryView")))}}}
}

func (a nsAlert) layout() {
	sendV(a.id, selector("layout"))
}

func (a nsAlert) window() nsWindow {
	return nsWindow{nsResponder{nsObject{id(sendO(a.id, selector("window")))}}}
}

// beginSheetModalForWindow shows the alert as a sheet of a window. completion
// gets the response when the user chooses a button.
func (a nsAlert) beginSheetModalForWindow(window nsWindow, completion func(response int)) {
	block := newBlock(true, func(response, _, _ uintptr) {
		completion(int(response))
	})
	sendVOO(a.id, selector("beginSheetModalForWindow:completionHandler:"), uintptr(window.id), uintptr(block))
	releaseBlock(block)
}

// systemSymbol returns the system symbol of a name in its natural size, with
// an accessibility description, or nil.
func systemSymbol(name, description string) nsImage {
	var text uintptr
	if description != "" {
		text = uintptr(newString(description).id)
	}
	return nsImage{nsObject{id(sendOOO(classNamed("NSImage"), selector("imageWithSystemSymbolName:accessibilityDescription:"),
		uintptr(newString(name).id), text))}}
}

// symbolImage returns the system symbol of a name in a point size, colored
// with a palette, or nil when the system has no such symbol.
func symbolImage(name string, pointSize float64, palette ...nsColor) nsImage {
	image := nsImage{nsObject{id(sendOOO(classNamed("NSImage"), selector("imageWithSystemSymbolName:accessibilityDescription:"),
		uintptr(newString(name).id), 0))}}
	if image.isNil() {
		return image
	}
	class := classNamed("NSImageSymbolConfiguration")
	configuration := id(sendODD(class, selector("configurationWithPointSize:weight:"), pointSize,
		symbolFloat("NSFontWeightRegular")))
	if len(palette) > 0 {
		colors := make([]id, len(palette))
		for i, color := range palette {
			colors[i] = color.id
		}
		paletteConfiguration := id(sendOO(class, selector("configurationWithPaletteColors:"),
			uintptr(newArray(colors...).id)))
		configuration = id(sendOO(configuration, selector("configurationByApplyingConfiguration:"),
			uintptr(paletteConfiguration)))
	}
	return nsImage{nsObject{id(sendOO(image.id, selector("imageWithSymbolConfiguration:"), uintptr(configuration)))}}
}

// ---- Panels ----

// nsSavePanel is NSSavePanel.
type nsSavePanel struct {
	nsWindow
}

func savePanel() nsSavePanel {
	return nsSavePanel{nsWindow{nsResponder{nsObject{id(sendO(classNamed("NSSavePanel"), selector("savePanel")))}}}}
}

func (p nsSavePanel) setTitle(title string) {
	sendVO(p.id, selector("setTitle:"), uintptr(newString(title).id))
}

func (p nsSavePanel) setDirectoryURL(url nsURL) {
	sendVO(p.id, selector("setDirectoryURL:"), uintptr(url.id))
}

func (p nsSavePanel) setNameFieldStringValue(name string) {
	sendVO(p.id, selector("setNameFieldStringValue:"), uintptr(newString(name).id))
}

// setAllowedFileTypes limits the panel to files with the extensions. AppKit
// deprecates it for content types, but it takes extensions that have no type.
func (p nsSavePanel) setAllowedFileTypes(extensions nsArray) {
	sendVO(p.id, selector("setAllowedFileTypes:"), uintptr(extensions.id))
}

func (p nsSavePanel) setShowsHiddenFiles(shows bool) {
	sendVO(p.id, selector("setShowsHiddenFiles:"), boolArgument(shows))
}

func (p nsSavePanel) allowedContentTypes() nsArray {
	return nsArray{nsObject{id(sendO(p.id, selector("allowedContentTypes")))}}
}

func (p nsSavePanel) setAllowedContentTypes(types nsArray) {
	sendVO(p.id, selector("setAllowedContentTypes:"), uintptr(types.id))
}

func (p nsSavePanel) setAllowsOtherFileTypes(allows bool) {
	sendVO(p.id, selector("setAllowsOtherFileTypes:"), boolArgument(allows))
}

// runModal shows the panel and returns its response.
func (p nsSavePanel) runModal() int {
	return int(sendO(p.id, selector("runModal")))
}

func (p nsSavePanel) url() nsURL {
	return nsURL{nsObject{id(sendO(p.id, selector("URL")))}}
}

// nsOpenPanel is NSOpenPanel.
type nsOpenPanel struct {
	nsSavePanel
}

func openPanel() nsOpenPanel {
	return nsOpenPanel{nsSavePanel{nsWindow{nsResponder{nsObject{id(sendO(classNamed("NSOpenPanel"),
		selector("openPanel")))}}}}}
}

func (p nsOpenPanel) setTreatsFilePackagesAsDirectories(treats bool) {
	sendVO(p.id, selector("setTreatsFilePackagesAsDirectories:"), boolArgument(treats))
}

func (p nsOpenPanel) setAllowsMultipleSelection(allows bool) {
	sendVO(p.id, selector("setAllowsMultipleSelection:"), boolArgument(allows))
}

func (p nsOpenPanel) setCanChooseDirectories(can bool) {
	sendVO(p.id, selector("setCanChooseDirectories:"), boolArgument(can))
}

func (p nsOpenPanel) setCanChooseFiles(can bool) {
	sendVO(p.id, selector("setCanChooseFiles:"), boolArgument(can))
}

func (p nsOpenPanel) urls() nsArray {
	return nsArray{nsObject{id(sendO(p.id, selector("URLs")))}}
}

// ---- Printing ----

// nsPrintInfo is NSPrintInfo.
type nsPrintInfo struct {
	nsObject
}

// copyOfSharedPrintInfo returns an autoreleased copy of the shared print
// information.
func copyOfSharedPrintInfo() nsPrintInfo {
	shared := id(sendO(classNamed("NSPrintInfo"), selector("sharedPrintInfo")))
	info := nsPrintInfo{nsObject{id(sendO(shared, selector("copy")))}}
	info.autorelease()
	return info
}

func (i nsPrintInfo) imageablePageBounds() nsRect {
	return sendR(i.id, selector("imageablePageBounds"))
}

// nsPrintOperation is NSPrintOperation.
type nsPrintOperation struct {
	nsObject
}

func printOperationWithView(view nsView, info nsPrintInfo) nsPrintOperation {
	return nsPrintOperation{nsObject{id(sendOOO(classNamed("NSPrintOperation"), selector("printOperationWithView:printInfo:"),
		uintptr(view.id), uintptr(info.id)))}}
}

// currentPrintOperation returns the print operation that runs, or nil.
func currentPrintOperation() nsPrintOperation {
	return nsPrintOperation{nsObject{id(sendO(classNamed("NSPrintOperation"), selector("currentOperation")))}}
}

func (o nsPrintOperation) printInfo() nsPrintInfo {
	return nsPrintInfo{nsObject{id(sendO(o.id, selector("printInfo")))}}
}

func (o nsPrintOperation) setJobTitle(title string) {
	sendVO(o.id, selector("setJobTitle:"), uintptr(newString(title).id))
}

func (o nsPrintOperation) setShowsPrintPanel(shows bool) {
	sendVO(o.id, selector("setShowsPrintPanel:"), boolArgument(shows))
}

func (o nsPrintOperation) setShowsProgressPanel(shows bool) {
	sendVO(o.id, selector("setShowsProgressPanel:"), boolArgument(shows))
}

func (o nsPrintOperation) runOperation() bool {
	return sendB(o.id, selector("runOperation"))
}

// ---- Sharing ----

// nsSharingServicePicker is NSSharingServicePicker.
type nsSharingServicePicker struct {
	nsObject
}

// newSharingServicePicker makes a picker for items. The caller owns it.
func newSharingServicePicker(items nsArray) nsSharingServicePicker {
	object := id(sendO(classNamed("NSSharingServicePicker"), selector("alloc")))
	return nsSharingServicePicker{nsObject{id(sendOO(object, selector("initWithItems:"), uintptr(items.id)))}}
}

func (p nsSharingServicePicker) setDelegate(delegate id) {
	sendVO(p.id, selector("setDelegate:"), uintptr(delegate))
}

// showRelativeToRect shows the picker at a rectangle of a view, on an edge.
func (p nsSharingServicePicker) showRelativeToRect(rect nsRect, view nsView, edge int) {
	sendVROO(p.id, selector("showRelativeToRect:ofView:preferredEdge:"), rect, uintptr(view.id), uintptr(edge))
}

// nsRectEdgeMinY is the bottom edge, or the top edge of a flipped view.
const nsRectEdgeMinY = 1

// nsRangeAt returns the range that a pointer argument of a method names.
func nsRangeAt(pointer unsafe.Pointer) *nsRange {
	return (*nsRange)(pointer)
}
