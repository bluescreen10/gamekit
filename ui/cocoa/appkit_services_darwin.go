//go:build darwin && cgo

package cocoa

import (
	"math"
	"unsafe"
)

// The types below are the AppKit and Foundation classes of the services of
// the system: the pasteboard, images, the workspace, files, recent documents
// and uniform types.

// ---- Pasteboard ----

// nsPasteboard is NSPasteboard.
type nsPasteboard struct {
	nsObject
}

func generalPasteboard() nsPasteboard {
	return nsPasteboard{nsObject{id(sendO(classNamed("NSPasteboard"), selector("generalPasteboard")))}}
}

func (p nsPasteboard) changeCount() int {
	return int(sendO(p.id, selector("changeCount")))
}

func (p nsPasteboard) clearContents() {
	sendO(p.id, selector("clearContents"))
}

func (p nsPasteboard) writeObjects(objects nsArray) bool {
	return sendBO(p.id, selector("writeObjects:"), uintptr(objects.id))
}

func (p nsPasteboard) stringForType(pasteboardType nsString) nsString {
	return nsString{nsObject{id(sendOO(p.id, selector("stringForType:"), uintptr(pasteboardType.id)))}}
}

func (p nsPasteboard) types() nsArray {
	return nsArray{nsObject{id(sendO(p.id, selector("types")))}}
}

func (p nsPasteboard) pasteboardItems() nsArray {
	return nsArray{nsObject{id(sendO(p.id, selector("pasteboardItems")))}}
}

func (p nsPasteboard) readObjectsForClasses(classes nsArray, options nsDictionary) nsArray {
	return nsArray{nsObject{id(sendOOO(p.id, selector("readObjectsForClasses:options:"), uintptr(classes.id),
		uintptr(options.id)))}}
}

func (p nsPasteboard) canReadObjectForClasses(classes nsArray, options nsDictionary) bool {
	return sendBOO(p.id, selector("canReadObjectForClasses:options:"), uintptr(classes.id), uintptr(options.id))
}

// nsPasteboardItem is NSPasteboardItem.
type nsPasteboardItem struct {
	nsObject
}

// newPasteboardItem returns an autoreleased empty item.
func newPasteboardItem() nsPasteboardItem {
	item := nsPasteboardItem{nsObject{newObject(classNamed("NSPasteboardItem"))}}
	item.autorelease()
	return item
}

func (i nsPasteboardItem) setString(text nsString, pasteboardType nsString) bool {
	return sendBOO(i.id, selector("setString:forType:"), uintptr(text.id), uintptr(pasteboardType.id))
}

func (i nsPasteboardItem) setData(data nsData, pasteboardType nsString) bool {
	return sendBOO(i.id, selector("setData:forType:"), uintptr(data.id), uintptr(pasteboardType.id))
}

func (i nsPasteboardItem) dataForType(pasteboardType nsString) nsData {
	return nsData{nsObject{id(sendOO(i.id, selector("dataForType:"), uintptr(pasteboardType.id)))}}
}

func (i nsPasteboardItem) types() nsArray {
	return nsArray{nsObject{id(sendO(i.id, selector("types")))}}
}

// The pasteboard types of AppKit.
var (
	nsPasteboardTypeString  = constantString("NSPasteboardTypeString")
	nsPasteboardTypeFileURL = constantString("NSPasteboardTypeFileURL")
	nsPasteboardTypePNG     = constantString("NSPasteboardTypePNG")
	nsPasteboardTypeTIFF    = constantString("NSPasteboardTypeTIFF")
	nsPasteboardTypeHTML    = constantString("NSPasteboardTypeHTML")
	nsPasteboardTypeRTF     = constantString("NSPasteboardTypeRTF")
)

// ---- Images ----

// nsImage is NSImage.
type nsImage struct {
	nsObject
}

// newImageWithPasteboard returns an autoreleased image of the pasteboard, or
// nil.
func newImageWithPasteboard(pasteboard nsPasteboard) nsImage {
	object := id(sendO(classNamed("NSImage"), selector("alloc")))
	image := nsImage{nsObject{id(sendOO(object, selector("initWithPasteboard:"), uintptr(pasteboard.id)))}}
	if !image.isNil() {
		image.autorelease()
	}
	return image
}

// imageFromPixels returns an autoreleased image of tightly packed
// non-premultiplied RGBA pixels, or nil when there are none.
func imageFromPixels(pixels []byte, width, height int) nsImage {
	if len(pixels) == 0 || width <= 0 || height <= 0 {
		return nsImage{}
	}
	bitmap := newBitmapImageRep(width, height)
	copy(unsafe.Slice((*byte)(bitmap.bitmapData()), width*height*4), pixels)
	image := newImageWithSize(nsSize{width: float64(width), height: float64(height)})
	image.addRepresentation(bitmap)
	return image
}

// newImageWithSize returns an autoreleased empty image of a size in points.
func newImageWithSize(size nsSize) nsImage {
	object := id(sendO(classNamed("NSImage"), selector("alloc")))
	image := nsImage{nsObject{id(sendOS(object, selector("initWithSize:"), size))}}
	image.autorelease()
	return image
}

// newBitmapImageRep returns an autoreleased bitmap of a size in pixels, with
// non-premultiplied RGBA pixels.
func newBitmapImageRep(width, height int) nsBitmapImageRep {
	const nsBitmapFormatAlphaNonpremultiplied = 1 << 1
	bitmap := nsBitmapImageRep{nsObject{id(sendO(classNamed("NSBitmapImageRep"), selector("alloc")))}}
	bitmap.id = id(sendOUOOOOOOOOOO(bitmap.id, selector(
		"initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:"+
			"colorSpaceName:bitmapFormat:bytesPerRow:bitsPerPixel:"), nil, uintptr(width), uintptr(height), 8, 4,
		1, 0, uintptr(constantString("NSCalibratedRGBColorSpace").id), nsBitmapFormatAlphaNonpremultiplied,
		uintptr(width*4), 32))
	bitmap.autorelease()
	return bitmap
}

// drawImage returns an autoreleased image of a size in points that draw
// draws into, at twice the resolution for Retina screens.
func drawImage(size nsSize, draw func()) nsImage {
	const scale = 2
	bitmap := newBitmapImageRep(int(math.Ceil(size.width*scale)), int(math.Ceil(size.height*scale)))
	sendVS(bitmap.id, selector("setSize:"), size)
	contextClass := classNamed("NSGraphicsContext")
	context := sendOO(contextClass, selector("graphicsContextWithBitmapImageRep:"), uintptr(bitmap.id))
	saveGraphicsState()
	sendVO(contextClass, selector("setCurrentContext:"), context)
	draw()
	restoreGraphicsState()
	image := newImageWithSize(size)
	image.addRepresentation(bitmap)
	return image
}

func (i nsImage) size() nsSize {
	return sendS(i.id, selector("size"))
}

func (i nsImage) setSize(size nsSize) {
	sendVS(i.id, selector("setSize:"), size)
}

func (i nsImage) addRepresentation(representation nsBitmapImageRep) {
	sendVO(i.id, selector("addRepresentation:"), uintptr(representation.id))
}

func (i nsImage) representations() nsArray {
	return nsArray{nsObject{id(sendO(i.id, selector("representations")))}}
}

func (i nsImage) tiffRepresentation() nsData {
	return nsData{nsObject{id(sendO(i.id, selector("TIFFRepresentation")))}}
}

// cgImage returns the CGImage of the image, which the image owns, or 0.
func (i nsImage) cgImage() id {
	return id(sendOOOO(i.id, selector("CGImageForProposedRect:context:hints:"), 0, 0, 0))
}

// pixels returns the image as tightly packed non-premultiplied RGBA pixels
// in sRGB, with its size in pixels. It returns nil for an empty image.
func (i nsImage) pixels() ([]byte, int, int) {
	image := i.cgImage()
	if image == 0 {
		return nil, 0, 0
	}
	width, height := cgImageGetWidth(image), cgImageGetHeight(image)
	if width == 0 || height == 0 {
		return nil, 0, 0
	}
	const imageAlphaPremultipliedLast = 1
	space := cgColorSpaceCreateWithName(symbolObject("kCGColorSpaceSRGB"))
	context := cgBitmapContextCreate(width, height, 8, width*4, space, imageAlphaPremultipliedLast)
	cgColorSpaceRelease(space)
	if context == 0 {
		return nil, 0, 0
	}
	defer cgContextRelease(context)
	cgContextDrawImage(context, makeRect(0, 0, float64(width), float64(height)), image)
	pixels := goBytesOf(cgBitmapContextGetData(context), width*height*4)
	// Go receives straight alpha.
	for p := 0; p+3 < len(pixels); p += 4 {
		alpha := int(pixels[p+3])
		if alpha != 0 && alpha != 255 {
			for c := range 3 {
				pixels[p+c] = byte(min(255, int(pixels[p+c])*255/alpha))
			}
		}
	}
	return pixels, width, height
}

// nsBitmapImageRep is NSBitmapImageRep.
type nsBitmapImageRep struct {
	nsObject
}

// bitmapData returns the pixels of the bitmap, which the bitmap owns.
func (b nsBitmapImageRep) bitmapData() unsafe.Pointer {
	return sendU(b.id, selector("bitmapData"))
}

// pngRepresentation returns the bitmap encoded as PNG.
func (b nsBitmapImageRep) pngRepresentation() nsData {
	const nsBitmapImageFileTypePNG = 4
	return nsData{nsObject{id(sendOOO(b.id, selector("representationUsingType:properties:"),
		nsBitmapImageFileTypePNG, uintptr(newDictionary(nil, nil).id)))}}
}

// ---- Workspace, files and recent documents ----

// nsWorkspace is NSWorkspace.
type nsWorkspace struct {
	nsObject
}

func sharedWorkspace() nsWorkspace {
	return nsWorkspace{nsObject{id(sendO(classNamed("NSWorkspace"), selector("sharedWorkspace")))}}
}

func (w nsWorkspace) openURL(url nsURL) bool {
	return sendBO(w.id, selector("openURL:"), uintptr(url.id))
}

// openURLInBackground opens a URL without activating the application that
// opens it.
func (w nsWorkspace) openURLInBackground(url nsURL) {
	configuration := id(sendO(classNamed("NSWorkspaceOpenConfiguration"), selector("configuration")))
	sendVO(configuration, selector("setActivates:"), 0)
	sendVOOO(w.id, selector("openURL:configuration:completionHandler:"), uintptr(url.id), uintptr(configuration), 0)
}

func (w nsWorkspace) activateFileViewerSelectingURLs(urls nsArray) {
	sendVO(w.id, selector("activateFileViewerSelectingURLs:"), uintptr(urls.id))
}

func (w nsWorkspace) urlForApplicationToOpenContentType(contentType utType) nsURL {
	return nsURL{nsObject{id(sendOO(w.id, selector("URLForApplicationToOpenContentType:"), uintptr(contentType.id)))}}
}

// nsFileManager is NSFileManager.
type nsFileManager struct {
	nsObject
}

func defaultFileManager() nsFileManager {
	return nsFileManager{nsObject{id(sendO(classNamed("NSFileManager"), selector("defaultManager")))}}
}

// fileExists reports whether a file exists at a path, and whether it is a
// directory.
func (m nsFileManager) fileExists(path string) (exists, directory bool) {
	var isDirectory int8
	exists = sendBOU(m.id, selector("fileExistsAtPath:isDirectory:"), uintptr(newString(path).id),
		unsafe.Pointer(&isDirectory))
	return exists, isDirectory != 0
}

// nsDocumentController is NSDocumentController.
type nsDocumentController struct {
	nsObject
}

func sharedDocumentController() nsDocumentController {
	return nsDocumentController{nsObject{id(sendO(classNamed("NSDocumentController"),
		selector("sharedDocumentController")))}}
}

func (c nsDocumentController) noteNewRecentDocumentURL(url nsURL) {
	sendVO(c.id, selector("noteNewRecentDocumentURL:"), uintptr(url.id))
}

func (c nsDocumentController) recentDocumentURLs() nsArray {
	return nsArray{nsObject{id(sendO(c.id, selector("recentDocumentURLs")))}}
}

func (c nsDocumentController) clearRecentDocuments() {
	sendVO(c.id, selector("clearRecentDocuments:"), 0)
}

// ---- Uniform types ----

// utType is UTType.
type utType struct {
	nsObject
}

func utTypeWithMIMEType(mime string) utType {
	return utType{nsObject{id(sendOO(classNamed("UTType"), selector("typeWithMIMEType:"), uintptr(newString(mime).id)))}}
}

func utTypeWithIdentifier(identifier nsString) utType {
	return utType{nsObject{id(sendOO(classNamed("UTType"), selector("typeWithIdentifier:"), uintptr(identifier.id)))}}
}

func utTypeWithFilenameExtension(extension string) utType {
	return utType{nsObject{id(sendOO(classNamed("UTType"), selector("typeWithFilenameExtension:"),
		uintptr(newString(extension).id)))}}
}

func (t utType) identifier() nsString {
	return nsString{nsObject{id(sendO(t.id, selector("identifier")))}}
}

func (t utType) preferredMIMEType() nsString {
	return nsString{nsObject{id(sendO(t.id, selector("preferredMIMEType")))}}
}

func (t utType) isDynamic() bool {
	return sendB(t.id, selector("isDynamic"))
}

func (t utType) tags() nsDictionary {
	return nsDictionary{nsObject{id(sendO(t.id, selector("tags")))}}
}
