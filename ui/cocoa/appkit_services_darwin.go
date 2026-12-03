//go:build darwin && cgo

package cocoa

import (
	"math"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// The types below are the AppKit and Foundation classes of the services of the
// system. They are the pasteboard, images, the workspace, files, recent
// documents and uniform types.

// ---- Pasteboard ----

// nsPasteboard is NSPasteboard.
type nsPasteboard struct {
	nsObject
}

func generalPasteboard() nsPasteboard {
	return nsPasteboard{nsObject{id(objc.SendO(classNSPasteboard, selGeneralPasteboard))}}
}

func (p nsPasteboard) changeCount() int {
	return int(objc.SendO(p.id, selChangeCount))
}

func (p nsPasteboard) clearContents() {
	objc.SendO(p.id, selClearContents)
}

func (p nsPasteboard) writeObjects(objects nsArray) bool {
	return objc.SendBO(p.id, selWriteObjects, uintptr(objects.id))
}

func (p nsPasteboard) stringForType(pasteboardType nsString) nsString {
	return nsString{nsObject{id(objc.SendOO(p.id, selStringForType, uintptr(pasteboardType.id)))}}
}

func (p nsPasteboard) types() nsArray {
	return nsArray{nsObject{id(objc.SendO(p.id, selTypes))}}
}

func (p nsPasteboard) pasteboardItems() nsArray {
	return nsArray{nsObject{id(objc.SendO(p.id, selPasteboardItems))}}
}

func (p nsPasteboard) readObjectsForClasses(classes nsArray, options nsDictionary) nsArray {
	return nsArray{nsObject{id(objc.SendOOO(p.id, selReadObjectsForClassesOptions, uintptr(classes.id),
		uintptr(options.id)))}}
}

func (p nsPasteboard) canReadObjectForClasses(classes nsArray, options nsDictionary) bool {
	return objc.SendBOO(p.id, selCanReadObjectForClassesOptions, uintptr(classes.id), uintptr(options.id))
}

// nsPasteboardItem is NSPasteboardItem.
type nsPasteboardItem struct {
	nsObject
}

// newPasteboardItem returns an autoreleased empty item.
func newPasteboardItem() nsPasteboardItem {
	item := nsPasteboardItem{nsObject{newObject(classNSPasteboardItem)}}
	item.autorelease()
	return item
}

func (i nsPasteboardItem) setString(text nsString, pasteboardType nsString) bool {
	return objc.SendBOO(i.id, selSetStringForType, uintptr(text.id), uintptr(pasteboardType.id))
}

func (i nsPasteboardItem) setData(data nsData, pasteboardType nsString) bool {
	return objc.SendBOO(i.id, selSetDataForType, uintptr(data.id), uintptr(pasteboardType.id))
}

func (i nsPasteboardItem) dataForType(pasteboardType nsString) nsData {
	return nsData{nsObject{id(objc.SendOO(i.id, selDataForType, uintptr(pasteboardType.id)))}}
}

func (i nsPasteboardItem) types() nsArray {
	return nsArray{nsObject{id(objc.SendO(i.id, selTypes))}}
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
	object := id(objc.SendO(classNSImage, selAlloc))
	image := nsImage{nsObject{id(objc.SendOO(object, selInitWithPasteboard, uintptr(pasteboard.id)))}}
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
	image := newImageWithSize(nsSize{Width: float64(width), Height: float64(height)})
	image.addRepresentation(bitmap)
	return image
}

// newImageWithSize returns an autoreleased empty image of a size in points.
func newImageWithSize(size nsSize) nsImage {
	object := id(objc.SendO(classNSImage, selAlloc))
	image := nsImage{nsObject{id(objc.SendOS(object, selInitWithSize, size))}}
	image.autorelease()
	return image
}

// newBitmapImageRep returns an autoreleased bitmap of a size in pixels, with
// non-premultiplied RGBA pixels.
func newBitmapImageRep(width, height int) nsBitmapImageRep {
	const nsBitmapFormatAlphaNonpremultiplied = 1 << 1
	bitmap := nsBitmapImageRep{nsObject{id(objc.SendO(classNSBitmapImageRep, selAlloc))}}
	bitmap.id = id(objc.SendOUOOOOOOOOOO(bitmap.id, objc.Selector(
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
	bitmap := newBitmapImageRep(int(math.Ceil(size.Width*scale)), int(math.Ceil(size.Height*scale)))
	objc.SendVS(bitmap.id, selSetSize, size)
	contextClass := classNSGraphicsContext
	context := objc.SendOO(contextClass, selGraphicsContextWithBitmapImageRep, uintptr(bitmap.id))
	saveGraphicsState()
	objc.SendVO(contextClass, selSetCurrentContext, context)
	draw()
	restoreGraphicsState()
	image := newImageWithSize(size)
	image.addRepresentation(bitmap)
	return image
}

func (i nsImage) size() nsSize {
	return objc.SendS(i.id, selSize)
}

func (i nsImage) setSize(size nsSize) {
	objc.SendVS(i.id, selSetSize, size)
}

func (i nsImage) addRepresentation(representation nsBitmapImageRep) {
	objc.SendVO(i.id, selAddRepresentation, uintptr(representation.id))
}

func (i nsImage) representations() nsArray {
	return nsArray{nsObject{id(objc.SendO(i.id, selRepresentations))}}
}

func (i nsImage) tiffRepresentation() nsData {
	return nsData{nsObject{id(objc.SendO(i.id, selTIFFRepresentation))}}
}

// cgImage returns the CGImage of the image, which the image owns, or 0.
func (i nsImage) cgImage() id {
	return id(objc.SendOOOO(i.id, selCGImageForProposedRectContextHints, 0, 0, 0))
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
	space := cgColorSpaceCreateWithName(objc.SymbolObject("kCGColorSpaceSRGB"))
	context := cgBitmapContextCreate(width, height, 8, width*4, space, imageAlphaPremultipliedLast)
	cgColorSpaceRelease(space)
	if context == 0 {
		return nil, 0, 0
	}
	defer cgContextRelease(context)
	cgContextDrawImage(context, objc.MakeRect(0, 0, float64(width), float64(height)), image)
	pixels := objc.GoBytes(cgBitmapContextGetData(context), width*height*4)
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
	return objc.SendU(b.id, selBitmapData)
}

// pngRepresentation returns the bitmap encoded as PNG.
func (b nsBitmapImageRep) pngRepresentation() nsData {
	const nsBitmapImageFileTypePNG = 4
	return nsData{nsObject{id(objc.SendOOO(b.id, selRepresentationUsingTypeProperties,
		nsBitmapImageFileTypePNG, uintptr(newDictionary(nil, nil).id)))}}
}

// ---- Workspace, files and recent documents ----

// nsWorkspace is NSWorkspace.
type nsWorkspace struct {
	nsObject
}

func sharedWorkspace() nsWorkspace {
	return nsWorkspace{nsObject{id(objc.SendO(classNSWorkspace, selSharedWorkspace))}}
}

func (w nsWorkspace) openURL(url nsURL) bool {
	return objc.SendBO(w.id, selOpenURL, uintptr(url.id))
}

// openURLInBackground opens a URL without activating the application that
// opens it.
func (w nsWorkspace) openURLInBackground(url nsURL) {
	configuration := id(objc.SendO(classNSWorkspaceOpenConfiguration, selConfiguration))
	objc.SendVO(configuration, selSetActivates, 0)
	objc.SendVOOO(w.id, selOpenURLConfigurationCompletionHandler, uintptr(url.id), uintptr(configuration), 0)
}

func (w nsWorkspace) activateFileViewerSelectingURLs(urls nsArray) {
	objc.SendVO(w.id, selActivateFileViewerSelectingURLs, uintptr(urls.id))
}

func (w nsWorkspace) urlForApplicationToOpenContentType(contentType utType) nsURL {
	return nsURL{nsObject{id(objc.SendOO(w.id, selURLForApplicationToOpenContentType, uintptr(contentType.id)))}}
}

// nsFileManager is NSFileManager.
type nsFileManager struct {
	nsObject
}

func defaultFileManager() nsFileManager {
	return nsFileManager{nsObject{id(objc.SendO(classNSFileManager, selDefaultManager))}}
}

// fileExists reports whether a file exists at a path, and whether it is a
// directory.
func (m nsFileManager) fileExists(path string) (exists, directory bool) {
	var isDirectory int8
	exists = objc.SendBOU(m.id, selFileExistsAtPathIsDirectory, uintptr(newString(path).id),
		unsafe.Pointer(&isDirectory))
	return exists, isDirectory != 0
}

// nsDocumentController is NSDocumentController.
type nsDocumentController struct {
	nsObject
}

func sharedDocumentController() nsDocumentController {
	return nsDocumentController{nsObject{id(objc.SendO(classNSDocumentController,
		selSharedDocumentController))}}
}

func (c nsDocumentController) noteNewRecentDocumentURL(url nsURL) {
	objc.SendVO(c.id, selNoteNewRecentDocumentURL, uintptr(url.id))
}

func (c nsDocumentController) recentDocumentURLs() nsArray {
	return nsArray{nsObject{id(objc.SendO(c.id, selRecentDocumentURLs))}}
}

func (c nsDocumentController) clearRecentDocuments() {
	objc.SendVO(c.id, selClearRecentDocuments, 0)
}

// ---- Uniform types ----

// utType is UTType.
type utType struct {
	nsObject
}

func utTypeWithMIMEType(mime string) utType {
	return utType{nsObject{id(objc.SendOO(classUTType, selTypeWithMIMEType, uintptr(newString(mime).id)))}}
}

func utTypeWithIdentifier(identifier nsString) utType {
	return utType{nsObject{id(objc.SendOO(classUTType, selTypeWithIdentifier, uintptr(identifier.id)))}}
}

func utTypeWithFilenameExtension(extension string) utType {
	return utType{nsObject{id(objc.SendOO(classUTType, selTypeWithFilenameExtension,
		uintptr(newString(extension).id)))}}
}

func (t utType) identifier() nsString {
	return nsString{nsObject{id(objc.SendO(t.id, selIdentifier))}}
}

func (t utType) preferredMIMEType() nsString {
	return nsString{nsObject{id(objc.SendO(t.id, selPreferredMIMEType))}}
}

func (t utType) isDynamic() bool {
	return objc.SendB(t.id, selIsDynamic)
}

func (t utType) tags() nsDictionary {
	return nsDictionary{nsObject{id(objc.SendO(t.id, selTags))}}
}
