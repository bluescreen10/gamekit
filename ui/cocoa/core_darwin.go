//go:build darwin && cgo

package cocoa

import (
	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// OpenURL opens a URL with its default application. A background open leaves
// the application in front.
func (platform) OpenURL(target string, background bool) bool {
	defer objc.AutoreleasePool()()
	url := urlWithString(target)
	if url.isNil() {
		return false
	}
	workspace := sharedWorkspace()
	if !background {
		return workspace.openURL(url)
	}
	workspace.openURLInBackground(url)
	return true
}

// ---- Views ----

// nativeView is a view of a window: an NSView with the state that the
// package keeps for it.
type nativeView struct {
	// object is the NSView.
	object id
	// receiver gets the events of the view.
	receiver component.EventReceiver
	window   *nativeWindow
	// canvas is the canvas that owns the view, for the input of a canvas.
	canvas component.EventReceiver

	// owned are the objects that live as long as the view, such as the
	// target of a control, which the control does not retain.
	owned []id

	// The cursor of the view: the owner of its tracking area, and the area.
	cursorTracker, cursorArea id
	// drag is what the user drags from the view, or nil.
	drag *dragSource
	// drop is what the view takes in a drop, or nil.
	drop *dropTarget

	// The range of a slider and whether it is inverted. AppKit has no
	// inverted slider, so the view maps the values.
	sliderMinimum, sliderMaximum float64
	isSliderInverted             bool
}

// viewsByObject holds the views of the package by their NSView, so that the
// methods of the view classes that Go defines find their view.
var viewsByObject = map[id]*nativeView{}

// owningView returns the view of an NSView or of its nearest ancestor that
// has one, or nil.
func owningView(object id) *nativeView {
	for current := (nsView{nsResponder{nsObject{object}}}); !current.isNil(); current = current.superview() {
		if view, ok := viewsByObject[current.id]; ok {
			return view
		}
	}
	return nil
}

// sendFromView reports an event of an NSView to the view that owns it.
func sendFromView(object id, event any) {
	if view := owningView(object); view != nil {
		view.send(event)
	}
}

// adoptView makes the record of a view of a window. It
// returns nil for a nil view.
func adoptView(win *nativeWindow, object id) *nativeView {
	if object == 0 {
		return nil
	}
	view := &nativeView{object: object, window: win}
	viewsByObject[object] = view
	return view
}

// send reports an event to the receiver of the view.
func (view *nativeView) send(event any) {
	component.Send(view.receiver, event)
}
