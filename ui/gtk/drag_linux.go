//go:build linux && cgo

package gtk

import (
	"image"
	"slices"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

func nativeDragActions(operations int) gdkDragAction {
	var actions gdkDragAction
	if operations&1 != 0 {
		actions |= gdkActionCopy
	}
	if operations&2 != 0 {
		actions |= gdkActionMove
	}
	if operations&4 != 0 {
		actions |= gdkActionLink
	}
	return actions
}

func nativeDropOperation(actions gdkDragAction) (gdkDragAction, ui.DragOperation) {
	for _, choice := range []struct {
		native    gdkDragAction
		operation ui.DragOperation
	}{{gdkActionCopy, ui.DragCopy}, {gdkActionMove, ui.DragMove}, {gdkActionLink, ui.DragLink}} {
		if actions&choice.native != 0 {
			return choice.native, choice.operation
		}
	}
	return 0, 0
}

// SetDragSource lets the user drag the content of source from the view. No
// operations removes the drag source.
func (view *nativeView) SetDragSource(source ui.DragSource) {
	if view.dragSource != nil {
		view.outer.removeController(view.dragSource)
		view.dragSource = nil
	}
	if source.Operations == 0 {
		return
	}

	content := ui.ClipboardContent{
		Text:   source.Text,
		Files:  slices.Clone(source.Files),
		Custom: make(map[string][]byte, len(source.Custom)),
	}
	if source.Image != nil && !source.Image.Bounds().Empty() {
		pixels, width, height := component.RGBAPixels(source.Image)
		copied := image.NewNRGBA(image.Rect(0, 0, width, height))
		copy(copied.Pix, pixels)
		content.Image = copied
	}
	for mime, data := range source.Custom {
		content.Custom[mime] = slices.Clone(data)
	}

	controller := newGTKDragSource()
	controller.setActions(nativeDragActions(int(source.Operations)))
	connectNativeArgument(controller, "prepare", gtkDragPrepareCallback(), func(x, y float64) *gdkContentProvider {
		return nativeContentProvider(content)
	})
	// The picture that follows the pointer is the view itself.
	connectNativeArgument(controller, "drag-begin", gtkObjectSignalCallback(), func(_ unsafe.Pointer) {
		paintable := view.outer.paintableNew()
		controller.setIcon(paintable, 0, 0)
		objectUnref(paintable)
	})
	view.dragSource = controller.asEventController()
	view.dragSource.setPropagationPhase(gtkPhaseCapture)
	view.outer.addController(view.dragSource)
}

type nativeDropRead struct {
	view    *nativeView
	drop    *gdkDrop
	action  gdkDragAction
	event   ui.DropEvent
	pending int
}

func (read *nativeDropRead) complete() {
	read.pending--
	if read.pending > 0 {
		return
	}
	component.Send(read.view.receiver, read.event)
	read.drop.finish(read.action)
	objectUnref(read.drop)
	objectUnref(read.view.outer)
}

func nativeTextureImage(texture *gdkTexture) *image.NRGBA {
	width, height := texture.width(), texture.height()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	downloader := texture.downloaderNew()
	downloader.setFormat(gdkMemoryR8G8B8A8)
	downloader.downloadInto((*cUchar)(unsafe.Pointer(unsafe.SliceData(img.Pix))), img.Stride)
	downloader.free()
	return img
}

func (read *nativeDropRead) readValue(kind gType) {
	read.pending++
	read.drop.readValueAsync(kind, 0, nil, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
		defer read.complete()
		value := read.drop.readValueFinish(result, nil)
		if value == nil {
			return
		}
		switch kind {
		case gTypeString:
			read.event.Text = goString(gValueGetString(value))
		case gdkFileListGetType():
			files := (*gdkFileList)(gValueGetBoxed(value)).files()
			defer gSListFree(files)
			for item := files; item != nil; item = item.next {
				if path := gFileGetPath((*gFile)(item.data)); path != nil {
					read.event.Files = append(read.event.Files, takeString(path))
				}
			}
		case gdkTextureGetType():
			if texture := (*gdkTexture)(gValueGetObject(value)); texture != nil {
				read.event.Image = nativeTextureImage(texture)
			}
		}
	}))
}

func (read *nativeDropRead) readStream(stream *gInputStream, mime string, data []byte) {
	gInputStreamReadBytesAsync(stream, 65536, 0, nil, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
		chunk := stream.readBytesFinish(result, nil)
		var size gSize
		if chunk != nil {
			bytes := chunk.data(&size)
			data = append(data, unsafe.Slice((*byte)(bytes), int(size))...)
			chunk.unref()
		}
		if size > 0 {
			read.readStream(stream, mime, data)
			return
		}
		read.event.Custom[mime] = data
		objectUnref(stream)
		read.complete()
	}))
}

func (read *nativeDropRead) readCustom(mime string) {
	read.pending++
	mimes, free := nativeStringVector([]string{mime})
	read.drop.readAsync(mimes, 0, nil, gtkAsyncReadyCallback(), asyncNativeCallback(func(_ *gObject, result *gAsyncResult) {
		free()
		stream := read.drop.readFinish(result, nil, nil)
		if stream == nil {
			read.complete()
			return
		}
		read.readStream(stream, mime, nil)
	}))
}

func performNativeDrop(view *nativeView, drop *gdkDrop, actions gdkDragAction, types []string, x, y float64) bool {
	action, operation := nativeDropOperation(drop.actions() & actions)
	if action == 0 || view.receiver == nil {
		return false
	}
	objectRef(drop)
	objectRef(view.outer)
	read := &nativeDropRead{
		view:    view,
		drop:    drop,
		action:  action,
		pending: 1,
		event:   ui.DropEvent{Operation: operation, Position: ui.Point{X: int(x), Y: int(y)}, Custom: make(map[string][]byte)},
	}
	formats := drop.formats()
	if formats.containGType(gTypeString) {
		read.readValue(gTypeString)
	}
	if formats.containGType(gdkFileListGetType()) {
		read.readValue(gdkFileListGetType())
	} else if formats.containGType(gdkTextureGetType()) {
		read.readValue(gdkTextureGetType())
	}
	for _, mime := range types {
		if mime != "text/plain" && mime != "text/uri-list" && formats.containMimeType(mime) {
			read.readCustom(mime)
		}
	}
	read.complete()
	return true
}

// SetDropTarget lets the user drop data of the formats of target on the view.
// No formats accepts text and files. No operations removes the drop target.
func (view *nativeView) SetDropTarget(target ui.DropTarget) {
	if view.dropTarget != nil {
		view.outer.removeController(view.dropTarget)
		view.dropTarget = nil
	}
	if target.Operations == 0 {
		return
	}
	actions := nativeDragActions(int(target.Operations))
	formats := slices.Clone(target.Formats)

	builder := newGDKContentFormatsBuilder()
	if len(formats) == 0 {
		builder.addGType(gTypeString)
		builder.addGType(gdkFileListGetType())
	}
	for _, mime := range formats {
		switch mime {
		case "text/plain":
			builder.addGType(gTypeString)
		case "text/uri-list":
			builder.addGType(gdkFileListGetType())
		}
		builder.addMimeType(mime)
	}

	controller := newGTKDropTargetAsync(builder.freeToFormats(), actions)
	connectNativeArgument(controller, "accept", gtkDropAcceptCallback(), func(drop *gdkDrop) bool {
		action, _ := nativeDropOperation(drop.actions() & actions)
		return action != 0
	})
	for _, signal := range []string{"drag-enter", "drag-motion"} {
		connectNativeArgument(controller, signal, gtkDropMotionCallback(),
			func(drop *gdkDrop, x, y float64) gdkDragAction {
				action, _ := nativeDropOperation(drop.actions() & actions)
				return action
			})
	}
	connectNativeArgument(controller, "drop", gtkDropPerformCallback(), func(drop *gdkDrop, x, y float64) bool {
		return performNativeDrop(view, drop, actions, formats, x, y)
	})
	view.dropTarget = controller.asEventController()
	view.outer.addController(view.dropTarget)
}
