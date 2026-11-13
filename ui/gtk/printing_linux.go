//go:build linux && cgo

package gtk

import (
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"runtime/cgo"
	"unsafe"
)

// printPass is the print operation that runs. Its callbacks lay out and draw
// the pages.
type printPass struct {
	pageCount func() int
	page      func(index int, width, height float64) bool
	pages     int
}

// printContext is the Cairo context of the page that draws, or nil between
// pages.
var printContext *cairoContext

// PrintPages prints the pages that page draws, after the print dialog when
// showDialog is true. It returns the number of pages, or -1 when the user
// cancels or a page fails.
func (platform) PrintPages(title string, showDialog bool, winValue component.NativeWindow, pageCount func() int,
	page func(index int, width, height float64) bool) int {
	win, _ := winValue.(*nativeWindow)
	operation := newGTKPrintOperation()
	defer objectUnref(operation)
	if title == "" {
		title = "GameKit"
	}
	operation.setJobName(title)
	operation.setUnit(gtkUnitPoints)
	operation.setUseFullPage(false)
	action := gtkPrintOperationAction(gtkPrintOperationActionPrint)
	if showDialog {
		action = gtkPrintOperationActionPrintDialog
	}
	var parent *gtkWindow
	if win != nil {
		parent = win.gtkWindow()
	}
	if parent != nil && !parent.asWidget().isVisible() {
		parent = nil
	}
	return runPrintOperation(operation, action, parent, pageCount, page)
}

// runPrintOperation runs operation with the callbacks of a print pass. It
// returns the number of pages, or -1 when the operation does not complete.
func runPrintOperation(operation *gtkPrintOperation, action gtkPrintOperationAction, parent *gtkWindow,
	pageCount func() int, page func(index int, width, height float64) bool) int {
	pass := &printPass{pageCount: pageCount, page: page}
	handle := cgo.NewHandle(pass)
	defer handle.Delete()
	// GTK retains signal data while the operation runs. Store only an integer
	// handle in native memory, and disconnect signals before freeing it.
	data := gMalloc(gSize(unsafe.Sizeof(uintptr(0))))
	*(*uintptr)(data) = uintptr(handle)
	defer gFree(data)
	begin := gSignalConnectData(unsafe.Pointer(operation), stringPointer("begin-print"), gtkPrintBeginCallback(), data, nil, 0)
	defer gSignalHandlerDisconnect(unsafe.Pointer(operation), begin)
	draw := gSignalConnectData(unsafe.Pointer(operation), stringPointer("draw-page"), gtkPrintDrawCallback(), data, nil, 0)
	defer gSignalHandlerDisconnect(unsafe.Pointer(operation), draw)
	var err *gError
	result := operation.run(action, parent, &err)
	if err != nil {
		err.free()
	}
	if result != gtkPrintOperationResultApply {
		return -1
	}
	return max(1, pass.pages)
}

func nativePrintPass(data unsafe.Pointer) *printPass {
	return cgo.Handle(*(*uintptr)(data)).Value().(*printPass)
}

func beginNativePrint(operation *gtkPrintOperation, _ *gtkPrintContext, data unsafe.Pointer) {
	pass := nativePrintPass(data)
	pass.pages = pass.pageCount()
	operation.setNPages(max(1, pass.pages))
}

func drawNativePrint(operation *gtkPrintOperation, context *gtkPrintContext, page int, data unsafe.Pointer) {
	pass := nativePrintPass(data)
	printContext = context.cairoContext()
	defer func() {
		printContext = nil
	}()
	if !pass.page(page, float64(context.width()), float64(context.height())) {
		operation.cancel()
	}
}

// PrintImage draws RGBA pixels into a rectangle of the page that draws.
func (platform) PrintImage(pixels []byte, width int, height int, x float64, y float64, w float64, h float64) {
	context := printContext
	if context == nil {
		return
	}
	surface := cairoImageSurfaceCreate(cairoFormatARGB32, cInt(width), cInt(height))
	defer surface.destroy()
	stride := int(cairoImageSurfaceGetStride(surface)) / 4
	data := cairoImageSurfaceGetData(surface)
	target := unsafe.Slice((*uint32)(unsafe.Pointer(data)), stride*height)
	for row := range height {
		for column := range width {
			i := (row*width + column) * 4
			alpha := uint32(pixels[i+3])
			red := uint32(pixels[i]) * alpha / 255
			green := uint32(pixels[i+1]) * alpha / 255
			blue := uint32(pixels[i+2]) * alpha / 255
			target[row*stride+column] = alpha<<24 | red<<16 | green<<8 | blue
		}
	}
	surface.markDirty()
	cairoSave(context)
	cairoTranslate(context, cDouble(x), cDouble(y))
	cairoScale(context, cDouble(w)/cDouble(width), cDouble(h)/cDouble(height))
	cairoSetSourceSurface(context, surface, 0, 0)
	cairoPaint(context)
	cairoRestore(context)
}

// PrintText draws text at a point of the page that draws. It returns false
// when the font family is not installed.
func (platform) PrintText(text string, x float64, y float64, family string, size float64, weight int, italic bool) bool {
	if !nativeFontFamilyInstalled(family) {
		return false
	}
	context := printContext
	if context == nil {
		return true
	}
	layout := pangoCairoCreateLayout(context)
	defer objectUnref(layout)
	description := newPangoFontDescription()
	defer description.free()
	if family == "" || family == "System" {
		family = "Sans"
	}
	if size <= 0 {
		size = 12
	}
	fontWeight := pangoWeight(weight)
	if fontWeight == 0 {
		fontWeight = pangoWeightNormal
	}
	style := pangoStyle(pangoStyleNormal)
	if italic {
		style = pangoStyleItalic
	}
	description.setFamily(family)
	description.setSize(int(size * pangoScale))
	description.setWeight(fontWeight)
	description.setStyle(style)
	layout.setFontDescription(description)
	layout.setText(text, -1)
	cairoMoveTo(context, cDouble(x), cDouble(y))
	cairoSetSourceRGB(context, 0, 0, 0)
	pangoCairoShowLayout(context, layout)
	return true
}

func nativeFontFamilyInstalled(family string) bool {
	if family == "" || family == "System" || family == "Monospace" {
		return true
	}
	var families **pangoFontFamily
	var count cInt
	pangoCairoFontMapGetDefault().listFamilies(&families, &count)
	defer gFree(unsafe.Pointer(families))
	name := stringPointer(family)
	for _, candidate := range unsafe.Slice(families, int(count)) {
		if gASCIIStrcasecmp(pangoFontFamilyGetName(candidate), name) == 0 {
			return true
		}
	}
	return false
}
