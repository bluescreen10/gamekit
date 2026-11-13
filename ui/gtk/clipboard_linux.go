//go:build linux && cgo

package gtk

import (
	"image"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

var clipboardChanges atomic.Int64
var watchedClipboard *gdkClipboard

func nativeClipboard() *gdkClipboard {
	display := gdkDisplayGetDefault()
	if display == nil {
		return nil
	}
	clipboard := display.clipboard()
	if clipboard != watchedClipboard {
		watchedClipboard = clipboard
		connectNativeSignal(clipboard, "changed", func() {
			clipboardChanges.Add(1)
		})
	}
	return clipboard
}

// ClipboardChangeCount returns a count that changes when the content of the
// clipboard changes.
func (platform) ClipboardChangeCount() int {
	// Window event processing delivers changed signals before polling. Pumping
	// the main context here can interfere with widgets under construction.
	nativeClipboard()
	return int(clipboardChanges.Load())
}

// WriteClipboard replaces the content of the clipboard. It returns false when
// the clipboard rejects the content.
func (platform) WriteClipboard(content ui.ClipboardContent) bool {
	clipboard := nativeClipboard()
	if clipboard == nil {
		return false
	}
	provider := nativeContentProvider(content)
	if provider != nil {
		defer objectUnref(provider)
	}
	if !clipboard.setContent(provider) {
		return false
	}
	runNativePending()
	return true
}

// ClearClipboard removes the content of the clipboard.
func (platform) ClearClipboard() {
	if clipboard := nativeClipboard(); clipboard != nil {
		clipboard.setContent(nil)
	}
}

// ClipboardFormats returns the MIME types of the content of the clipboard.
func (platform) ClipboardFormats() []string {
	clipboard := nativeClipboard()
	if clipboard == nil {
		return nil
	}
	formats := clipboard.formats()
	names := nativeMimeTypes(formats)
	if formats.containGType(gTypeString) && !slices.Contains(names, "text/plain") {
		names = append(names, "text/plain")
	}
	if formats.containGType(gdkFileListGetType()) && !slices.Contains(names, "text/uri-list") {
		names = append(names, "text/uri-list")
	}
	return names
}

func nativeMimeTypes(formats *gdkContentFormats) []string {
	var count gSize
	mimes := formats.mimeTypes(&count)
	names := make([]string, int(count))
	for i, mime := range unsafe.Slice(mimes, int(count)) {
		names[i] = goString(mime)
	}
	return names
}

func standardClipboardMime(mime string) bool {
	if strings.HasPrefix(mime, "text/plain") || strings.HasPrefix(mime, "image/") {
		return true
	}
	switch mime {
	case "UTF8_STRING", "TEXT", "STRING", "COMPOUND_TEXT", "text/uri-list",
		"application/vnd.portal.filetransfer", "application/vnd.portal.files", "x-special/gnome-copied-files":
		return true
	}
	return false
}

type clipboardRead struct {
	content     ui.ClipboardContent
	pending     int
	finished    bool
	cancellable *gCancellable
}

// ReadClipboard returns the content of the clipboard. It waits up to two
// seconds for the asynchronous reads.
func (platform) ReadClipboard() ui.ClipboardContent {
	clipboard := nativeClipboard()
	if clipboard == nil {
		return ui.ClipboardContent{}
	}
	read := &clipboardRead{cancellable: newGCancellable()}
	defer objectUnref(read.cancellable)
	formats := clipboard.formats()
	hasType := func(kind gType, mimes ...string) bool {
		if formats.containGType(kind) {
			return true
		}
		for _, mime := range mimes {
			if formats.containMimeType(mime) {
				return true
			}
		}
		return false
	}
	if hasType(gTypeString, "text/plain;charset=utf-8", "text/plain") {
		read.pending++
		gdkClipboardReadTextAsync(clipboard, read.cancellable, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
			text := clipboard.readTextFinish(result, nil)
			if !read.finished {
				read.content.Text = text
			}
			read.pending--
		}))
	}
	if hasType(gdkFileListGetType(), "text/uri-list") {
		read.pending++
		gdkClipboardReadValueAsync(clipboard, gdkFileListGetType(), 0, read.cancellable, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
			value := clipboard.readValueFinish(result, nil)
			if value != nil && !read.finished {
				files := (*gdkFileList)(gValueGetBoxed(value)).files()
				for item := files; item != nil; item = item.next {
					if path := gFileGetPath((*gFile)(item.data)); path != nil {
						read.content.Files = append(read.content.Files, takeString(path))
					}
				}
				gSListFree(files)
			}
			read.pending--
		}))
	}
	if hasType(gdkTextureGetType(), "image/png") {
		read.pending++
		gdkClipboardReadTextureAsync(clipboard, read.cancellable, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
			texture := clipboard.readTextureFinish(result, nil)
			if texture != nil {
				if !read.finished {
					width, height := texture.width(), texture.height()
					pixels := image.NewNRGBA(image.Rect(0, 0, width, height))
					downloader := texture.downloaderNew()
					downloader.setFormat(gdkMemoryR8G8B8A8)
					downloader.downloadInto((*cUchar)(unsafe.Pointer(unsafe.SliceData(pixels.Pix))), pixels.Stride)
					downloader.free()
					read.content.Image = pixels
				}
				objectUnref(texture)
			}
			read.pending--
		}))
	}
	for _, mime := range nativeMimeTypes(formats) {
		if standardClipboardMime(mime) {
			continue
		}
		read.pending++
		mimes, free := nativeStringVector([]string{mime})
		gdkClipboardReadAsync(clipboard, mimes, 0, read.cancellable, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
			stream := clipboard.readFinish(result, nil, nil)
			if stream == nil || read.finished {
				if stream != nil {
					objectUnref(stream)
				}
				read.pending--
				return
			}
			read.readStream(stream, mime, nil)
		}))
		free()
	}
	deadline := time.Now().Add(2 * time.Second)
	for read.pending > 0 && time.Now().Before(deadline) {
		if gMainContextIteration(nil, 0) == 0 {
			time.Sleep(time.Millisecond)
		}
	}
	// Outstanding callbacks still own read through their handles. They must
	// finish their native requests but cannot mutate content after we return.
	read.finished = true
	read.cancellable.cancel()
	return read.content
}

func (read *clipboardRead) readStream(stream *gInputStream, mime string, data []byte) {
	gInputStreamReadBytesAsync(stream, 65536, 0, read.cancellable, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
		chunk := stream.readBytesFinish(result, nil)
		var size gSize
		if chunk != nil {
			bytes := chunk.data(&size)
			if !read.finished {
				data = append(data, unsafe.Slice((*byte)(bytes), int(size))...)
			}
			chunk.unref()
		}
		if size > 0 && !read.finished {
			read.readStream(stream, mime, data)
			return
		}
		if !read.finished {
			if read.content.Custom == nil {
				read.content.Custom = make(map[string][]byte)
			}
			read.content.Custom[mime] = data
		}
		objectUnref(stream)
		read.pending--
	}))
}

func nativeContentProvider(content ui.ClipboardContent) *gdkContentProvider {
	var providers []*gdkContentProvider
	if content.Text != "" {
		var value gValue
		gValueInit(&value, gTypeString)
		gValueSetString(&value, stringPointer(content.Text))
		providers = append(providers, newGDKContentProviderForValue(&value))
		gValueUnset(&value)
	}
	if len(content.Files) > 0 {
		files := make([]*gFile, len(content.Files))
		for i, path := range content.Files {
			files[i] = newGFileForPath(path)
		}
		list := newGDKFileListFromArray(unsafe.SliceData(files), len(files))
		for _, file := range files {
			objectUnref(file)
		}
		var value gValue
		gValueInit(&value, gdkFileListGetType())
		gValueSetBoxed(&value, unsafe.Pointer(list))
		providers = append(providers, newGDKContentProviderForValue(&value))
		gValueUnset(&value)
		gBoxedFree(gdkFileListGetType(), unsafe.Pointer(list))
	}
	if content.Image != nil && !content.Image.Bounds().Empty() {
		pixels, width, height := component.RGBAPixels(content.Image)
		bytes := gBytesNew(unsafe.Pointer(unsafe.SliceData(pixels)), gSize(len(pixels)))
		texture := gdkMemoryTextureNew(cInt(width), cInt(height), gdkMemoryR8G8B8A8, bytes, gSize(width*4))
		bytes.unref()
		var value gValue
		gValueInit(&value, gdkTextureGetType())
		gValueSetObject(&value, unsafe.Pointer(texture))
		providers = append(providers, newGDKContentProviderForValue(&value))
		gValueUnset(&value)
		objectUnref(texture)
	}
	for mime, data := range content.Custom {
		bytes := gBytesNew(unsafe.Pointer(unsafe.SliceData(data)), gSize(len(data)))
		providers = append(providers, newGDKContentProviderForBytes(mime, bytes))
		bytes.unref()
	}
	var provider *gdkContentProvider
	if len(providers) > 0 {
		// The union takes ownership of the individual provider references.
		provider = newGDKContentProviderUnion(unsafe.SliceData(providers), len(providers))
	}
	return provider
}
