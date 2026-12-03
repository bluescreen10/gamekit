//go:build darwin && cgo

package cocoa

import (
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Status bar ----

// statusBar is the state of GKStatusBar, a band at the bottom of a window
// with a label.
type statusBar struct {
	view  nsView
	label nsTextField
}

var statusBarClass = sync.OnceValue(func() id {
	layoutViewClass()
	return objc.DefineClass("GKStatusBar", "GKLayoutView", nil,
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*statusBar).label.id)
		}},
		objc.Method{Selector: "drawRect:", Shape: "v:r", Function: func(self id, _ nsRect) {
			bounds := objc.Bound(self).(*statusBar).view.bounds()
			namedColor("windowBackgroundColor").setFill()
			fillRect(bounds)
			namedColor("separatorColor").setFill()
			fillRect(objc.MakeRect(0, 0, bounds.Size.Width, 1))
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			bar := objc.Bound(self).(*statusBar)
			bounds := bar.view.bounds()
			size := bar.label.fittingSize()
			bar.label.setFrame(objc.MakeRect(8, (bounds.Size.Height-size.Height)/2+0.5, max(0, bounds.Size.Width-16),
				size.Height))
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			return nsSize{Width: objc.Bound(self).(*statusBar).label.fittingSize().Width + 16, Height: 22}
		}},
	)
})

func (win *nativeWindow) NewStatusBar(text string) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(statusBarClass(), nsRect{})
	bar := &statusBar{view: view, label: labelWithString(text)}
	bar.label.setFont(systemFontOfSize(smallSystemFontSize()))
	bar.label.setTextColor(namedColor("secondaryLabelColor"))
	bar.label.setLineBreakMode(nsLineBreakByTruncatingTail)
	bar.label.setAccessibilityRole("NSAccessibilityStaticTextRole")
	view.setAccessibilityRole("NSAccessibilityGroupRole")
	view.addSubview(bar.label.nsView)
	objc.Bind(view.id, bar)
	return componentView(win.adoptNewView(view))
}

// SetStatus sets the text of a status bar, and tells assistive technologies
// that it changed.
func (view *nativeView) SetStatus(text string) {
	defer objc.AutoreleasePool()()
	bar, ok := objc.Bound(view.object).(*statusBar)
	if !ok {
		return
	}
	bar.label.setStringValue(text)
	accessibilityPostNotificationWithUserInfo(bar.label.id, constantString("NSAccessibilityValueChangedNotification"),
		nsDictionary{})
}

// ---- Command bar ----

// commandBar is the state of GKCommandBar, which shows one button per action
// and moves the actions that do not fit into an overflow menu.
type commandBar struct {
	view     nsView
	buttons  []nsButton
	overflow nsButton
}

var commandBarClass = sync.OnceValue(func() id {
	layoutViewClass()
	return objc.DefineClass("GKCommandBar", "GKLayoutView", nil,
		objc.Method{Selector: "activate:", Shape: "v:o", Function: sendAction},
		objc.Method{Selector: "chooseOverflow:", Shape: "v:o", Function: func(self id, sender uintptr) {
			item := id(objc.SendO(id(sender), selSelectedItem))
			identifier := nsString{nsObject{id(objc.SendO(item, selRepresentedObject))}}
			if !identifier.isNil() {
				sendFromView(self, component.ActionEvent{ID: identifier.goString()})
			}
		}},
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			objc.Bound(self).(*commandBar).layout()
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			width, height := 0.0, 0.0
			for _, button := range objc.Bound(self).(*commandBar).buttons {
				size := button.fittingSize()
				width += size.Width + 4
				height = max(height, size.Height)
			}
			return nsSize{Width: max(0, width-4), Height: height}
		}},
	)
})

// layout places the buttons that fit, and lists the others in the overflow
// menu.
func (bar *commandBar) layout() {
	bounds := bar.view.bounds()
	available := bounds.Size.Width
	overflowWidth := bar.overflow.fittingSize().Width
	menu := id(objc.SendO(bar.overflow.id, selMenu))
	objc.SendV(menu, selRemoveAllItems)
	first := id(objc.SendOOOO(menu, selAddItemWithTitleActionKeyEquivalent, uintptr(newString("").id), 0,
		uintptr(newString("").id)))
	objc.SendVO(first, selSetImage, uintptr(systemSymbol("ellipsis", "More").id))
	x, isOverflowing := 0.0, false
	for i, button := range bar.buttons {
		size := button.fittingSize()
		reserve := overflowWidth + 4
		if i == len(bar.buttons)-1 {
			reserve = 0
		}
		if isOverflowing || x+size.Width+reserve > available {
			isOverflowing = true
			button.setHidden(true)
			title := button.title()
			if title == "" {
				title = nsString{nsObject{id(objc.SendO(button.id, selToolTip))}}.goString()
			}
			item := id(objc.SendOOOO(menu, selAddItemWithTitleActionKeyEquivalent, uintptr(newString(title).id),
				0, uintptr(newString("").id)))
			objc.SendVO(item, selSetRepresentedObject, uintptr(newString(button.identifier()).id))
			objc.SendVO(item, selSetEnabled, boolArgument(button.isEnabled()))
			continue
		}
		button.setHidden(false)
		button.setFrame(objc.MakeRect(x, (bounds.Size.Height-size.Height)/2, size.Width, size.Height))
		x += size.Width + 4
	}
	bar.overflow.setHidden(!isOverflowing)
	size := bar.overflow.fittingSize()
	bar.overflow.setFrame(objc.MakeRect(min(x, available-size.Width), (bounds.Size.Height-size.Height)/2, size.Width,
		size.Height))
}

func (win *nativeWindow) NewCommandBar() component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(commandBarClass(), nsRect{})
	bar := &commandBar{view: view}
	object := id(objc.SendO(classNSPopUpButton, selAlloc))
	object = id(objc.SendORO(object, selInitWithFramePullsDown, nsRect{}, 1))
	bar.overflow = nsButton{nsControl{nsView{nsResponder{nsObject{object}}}}}
	bar.overflow.autorelease()
	bar.overflow.setBordered(false)
	bar.overflow.setTarget(view.id)
	bar.overflow.setAction(selChooseOverflow)
	bar.overflow.setHidden(true)
	view.setAccessibilityRole("NSAccessibilityToolbarRole")
	view.addSubview(bar.overflow.nsView)
	objc.Bind(view.id, bar)
	return componentView(win.adoptNewView(view))
}

// SetCommandBarActions replaces the actions of a command bar. A compact bar
// shows only the icons of the actions that have one.
func (view *nativeView) SetCommandBarActions(actions []ui.Action, isCompact bool) {
	defer objc.AutoreleasePool()()
	bar, ok := objc.Bound(view.object).(*commandBar)
	if !ok {
		return
	}
	for _, button := range bar.buttons {
		button.removeFromSuperview()
	}
	bar.buttons = bar.buttons[:0]
	const (
		nsNoImage      = 0
		nsImageOnly    = 1
		nsImageLeading = 7
	)
	for _, action := range actions {
		icon := iconImage(action.Icon, 0)
		if !icon.isNil() {
			icon.autorelease()
		}
		title := action.Text
		if isCompact && !icon.isNil() {
			title = ""
		}
		button := buttonWithTitle(title, bar.view.id, selActivate)
		button.setIdentifier(action.ID)
		button.setImage(icon)
		position := nsImageLeading
		switch {
		case icon.isNil():
			position = nsNoImage
		case isCompact:
			position = nsImageOnly
		}
		objc.SendVO(button.id, selSetImagePosition, uintptr(position))
		button.setBezelStyle(nsBezelStyleAccessoryBarAction)
		button.setToolTip(action.Text)
		button.setAccessibilityLabel(action.Text)
		button.setEnabled(action.Enabled)
		bar.buttons = append(bar.buttons, button)
		bar.view.addSubviewRelative(button.nsView, nsWindowBelow, bar.overflow.nsView)
	}
	bar.view.setNeedsLayout()
}
