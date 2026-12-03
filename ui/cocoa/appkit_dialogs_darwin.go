//go:build darwin && cgo

package cocoa

import (
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// The types below are the AppKit classes of alerts, panels, printing and
// sharing.

// ---- Alerts ----

// nsAlert is NSAlert.
type nsAlert struct {
	nsObject
}

// newAlert makes an alert. The caller owns it.
func newAlert() nsAlert {
	return nsAlert{nsObject{newObject(classNSAlert)}}
}

// Alert styles.
const (
	nsAlertStyleWarning       = 0
	nsAlertStyleInformational = 1
	nsAlertStyleCritical      = 2
)

func (a nsAlert) setAlertStyle(style int) {
	objc.SendVO(a.id, selSetAlertStyle, uintptr(style))
}

func (a nsAlert) setIcon(icon nsImage) {
	objc.SendVO(a.id, selSetIcon, uintptr(icon.id))
}

func (a nsAlert) setMessageText(text string) {
	objc.SendVO(a.id, selSetMessageText, uintptr(newString(text).id))
}

func (a nsAlert) setInformativeText(text string) {
	objc.SendVO(a.id, selSetInformativeText, uintptr(newString(text).id))
}

func (a nsAlert) addButtonWithTitle(title string) nsButton {
	return nsButton{nsControl{nsView{nsResponder{nsObject{id(objc.SendOO(a.id, selAddButtonWithTitle,
		uintptr(newString(title).id)))}}}}}
}

func (a nsAlert) setAccessoryView(view nsView) {
	objc.SendVO(a.id, selSetAccessoryView, uintptr(view.id))
}

func (a nsAlert) accessoryView() nsView {
	return nsView{nsResponder{nsObject{id(objc.SendO(a.id, selAccessoryView))}}}
}

func (a nsAlert) layout() {
	objc.SendV(a.id, selLayout)
}

func (a nsAlert) window() nsWindow {
	return nsWindow{nsResponder{nsObject{id(objc.SendO(a.id, selWindow))}}}
}

// beginSheetModalForWindow shows the alert as a sheet of a window. completion
// gets the response when the user chooses a button.
func (a nsAlert) beginSheetModalForWindow(window nsWindow, completion func(response int)) {
	block := objc.NewBlock(true, func(response, _, _ uintptr) {
		completion(int(response))
	})
	objc.SendVOO(a.id, selBeginSheetModalForWindowCompletionHandler, uintptr(window.id), uintptr(block))
	objc.ReleaseBlock(block)
}

// systemSymbol returns the system symbol of a name in its natural size, with
// an accessibility description, or nil.
func systemSymbol(name, description string) nsImage {
	var text uintptr
	if description != "" {
		text = uintptr(newString(description).id)
	}
	return nsImage{nsObject{id(objc.SendOOO(classNSImage, selImageWithSystemSymbolNameAccessibilityDescription,
		uintptr(newString(name).id), text))}}
}

// symbolImage returns the system symbol of a name in a point size, colored
// with a palette, or nil when the system has no such symbol.
func symbolImage(name string, pointSize float64, palette ...nsColor) nsImage {
	image := nsImage{nsObject{id(objc.SendOOO(classNSImage, selImageWithSystemSymbolNameAccessibilityDescription,
		uintptr(newString(name).id), 0))}}
	if image.isNil() {
		return image
	}
	class := classNSImageSymbolConfiguration
	configuration := id(objc.SendODD(class, selConfigurationWithPointSizeWeight, pointSize,
		objc.SymbolFloat("NSFontWeightRegular")))
	if len(palette) > 0 {
		colors := make([]id, len(palette))
		for i, color := range palette {
			colors[i] = color.id
		}
		paletteConfiguration := id(objc.SendOO(class, selConfigurationWithPaletteColors,
			uintptr(newArray(colors...).id)))
		configuration = id(objc.SendOO(configuration, selConfigurationByApplyingConfiguration,
			uintptr(paletteConfiguration)))
	}
	return nsImage{nsObject{id(objc.SendOO(image.id, selImageWithSymbolConfiguration, uintptr(configuration)))}}
}

// ---- Panels ----

// nsSavePanel is NSSavePanel.
type nsSavePanel struct {
	nsWindow
}

func savePanel() nsSavePanel {
	return nsSavePanel{nsWindow{nsResponder{nsObject{id(objc.SendO(classNSSavePanel, selSavePanel))}}}}
}

func (p nsSavePanel) setTitle(title string) {
	objc.SendVO(p.id, selSetTitle, uintptr(newString(title).id))
}

func (p nsSavePanel) setDirectoryURL(url nsURL) {
	objc.SendVO(p.id, selSetDirectoryURL, uintptr(url.id))
}

func (p nsSavePanel) setNameFieldStringValue(name string) {
	objc.SendVO(p.id, selSetNameFieldStringValue, uintptr(newString(name).id))
}

// setAllowedFileTypes limits the panel to files with the extensions. AppKit
// deprecates it for content types, but it takes extensions that have no type.
func (p nsSavePanel) setAllowedFileTypes(extensions nsArray) {
	objc.SendVO(p.id, selSetAllowedFileTypes, uintptr(extensions.id))
}

func (p nsSavePanel) setShowsHiddenFiles(shows bool) {
	objc.SendVO(p.id, selSetShowsHiddenFiles, boolArgument(shows))
}

func (p nsSavePanel) allowedContentTypes() nsArray {
	return nsArray{nsObject{id(objc.SendO(p.id, selAllowedContentTypes))}}
}

func (p nsSavePanel) setAllowedContentTypes(types nsArray) {
	objc.SendVO(p.id, selSetAllowedContentTypes, uintptr(types.id))
}

func (p nsSavePanel) setAllowsOtherFileTypes(allows bool) {
	objc.SendVO(p.id, selSetAllowsOtherFileTypes, boolArgument(allows))
}

// runModal shows the panel and returns its response.
func (p nsSavePanel) runModal() int {
	return int(objc.SendO(p.id, selRunModal))
}

func (p nsSavePanel) url() nsURL {
	return nsURL{nsObject{id(objc.SendO(p.id, selURL))}}
}

// nsOpenPanel is NSOpenPanel.
type nsOpenPanel struct {
	nsSavePanel
}

func openPanel() nsOpenPanel {
	return nsOpenPanel{nsSavePanel{nsWindow{nsResponder{nsObject{id(objc.SendO(classNSOpenPanel,
		selOpenPanel))}}}}}
}

func (p nsOpenPanel) setTreatsFilePackagesAsDirectories(treats bool) {
	objc.SendVO(p.id, selSetTreatsFilePackagesAsDirectories, boolArgument(treats))
}

func (p nsOpenPanel) setAllowsMultipleSelection(allows bool) {
	objc.SendVO(p.id, selSetAllowsMultipleSelection, boolArgument(allows))
}

func (p nsOpenPanel) setCanChooseDirectories(can bool) {
	objc.SendVO(p.id, selSetCanChooseDirectories, boolArgument(can))
}

func (p nsOpenPanel) setCanChooseFiles(can bool) {
	objc.SendVO(p.id, selSetCanChooseFiles, boolArgument(can))
}

func (p nsOpenPanel) urls() nsArray {
	return nsArray{nsObject{id(objc.SendO(p.id, selURLs))}}
}

// ---- Printing ----

// nsPrintInfo is NSPrintInfo.
type nsPrintInfo struct {
	nsObject
}

// copyOfSharedPrintInfo returns an autoreleased copy of the shared print
// information.
func copyOfSharedPrintInfo() nsPrintInfo {
	shared := id(objc.SendO(classNSPrintInfo, selSharedPrintInfo))
	info := nsPrintInfo{nsObject{id(objc.SendO(shared, selCopy))}}
	info.autorelease()
	return info
}

func (i nsPrintInfo) imageablePageBounds() nsRect {
	return objc.SendR(i.id, selImageablePageBounds)
}

// nsPrintOperation is NSPrintOperation.
type nsPrintOperation struct {
	nsObject
}

func printOperationWithView(view nsView, info nsPrintInfo) nsPrintOperation {
	return nsPrintOperation{nsObject{id(objc.SendOOO(classNSPrintOperation, selPrintOperationWithViewPrintInfo,
		uintptr(view.id), uintptr(info.id)))}}
}

// currentPrintOperation returns the print operation that runs, or nil.
func currentPrintOperation() nsPrintOperation {
	return nsPrintOperation{nsObject{id(objc.SendO(classNSPrintOperation, selCurrentOperation))}}
}

func (o nsPrintOperation) printInfo() nsPrintInfo {
	return nsPrintInfo{nsObject{id(objc.SendO(o.id, selPrintInfo))}}
}

func (o nsPrintOperation) setJobTitle(title string) {
	objc.SendVO(o.id, selSetJobTitle, uintptr(newString(title).id))
}

func (o nsPrintOperation) setShowsPrintPanel(shows bool) {
	objc.SendVO(o.id, selSetShowsPrintPanel, boolArgument(shows))
}

func (o nsPrintOperation) setShowsProgressPanel(shows bool) {
	objc.SendVO(o.id, selSetShowsProgressPanel, boolArgument(shows))
}

func (o nsPrintOperation) runOperation() bool {
	return objc.SendB(o.id, selRunOperation)
}

// ---- Sharing ----

// nsSharingServicePicker is NSSharingServicePicker.
type nsSharingServicePicker struct {
	nsObject
}

// newSharingServicePicker makes a picker for items. The caller owns it.
func newSharingServicePicker(items nsArray) nsSharingServicePicker {
	object := id(objc.SendO(classNSSharingServicePicker, selAlloc))
	return nsSharingServicePicker{nsObject{id(objc.SendOO(object, selInitWithItems, uintptr(items.id)))}}
}

func (p nsSharingServicePicker) setDelegate(delegate id) {
	objc.SendVO(p.id, selSetDelegate, uintptr(delegate))
}

// showRelativeToRect shows the picker at a rectangle of a view, on an edge.
func (p nsSharingServicePicker) showRelativeToRect(rect nsRect, view nsView, edge int) {
	objc.SendVROO(p.id, selShowRelativeToRectOfViewPreferredEdge, rect, uintptr(view.id), uintptr(edge))
}

// nsRectEdgeMinY is the bottom edge, or the top edge of a flipped view.
const nsRectEdgeMinY = 1

// nsRangeAt returns the range that a pointer argument of a method names.
func nsRangeAt(pointer unsafe.Pointer) *nsRange {
	return (*nsRange)(pointer)
}
