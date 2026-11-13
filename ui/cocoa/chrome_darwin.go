//go:build darwin && cgo

package cocoa

import (
	"sync"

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
	return defineClass("GKStatusBar", "GKLayoutView", nil,
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*statusBar).label.id)
		}},
		method{"drawRect:", "v:r", func(self id, _ nsRect) {
			bounds := boundObject(self).(*statusBar).view.bounds()
			namedColor("windowBackgroundColor").setFill()
			fillRect(bounds)
			namedColor("separatorColor").setFill()
			fillRect(makeRect(0, 0, bounds.size.width, 1))
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			bar := boundObject(self).(*statusBar)
			bounds := bar.view.bounds()
			size := bar.label.fittingSize()
			bar.label.setFrame(makeRect(8, (bounds.size.height-size.height)/2+0.5, max(0, bounds.size.width-16),
				size.height))
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			return nsSize{width: boundObject(self).(*statusBar).label.fittingSize().width + 16, height: 22}
		}},
	)
})

func (win *nativeWindow) NewStatusBar(text string) component.NativeView {
	defer autoreleasePool()()
	view := newView(statusBarClass(), nsRect{})
	bar := &statusBar{view: view, label: labelWithString(text)}
	bar.label.setFont(systemFontOfSize(smallSystemFontSize()))
	bar.label.setTextColor(namedColor("secondaryLabelColor"))
	bar.label.setLineBreakMode(nsLineBreakByTruncatingTail)
	bar.label.setAccessibilityRole("NSAccessibilityStaticTextRole")
	view.setAccessibilityRole("NSAccessibilityGroupRole")
	view.addSubview(bar.label.nsView)
	bindObject(view.id, bar)
	return componentView(win.adoptNewView(view))
}

// SetStatus sets the text of a status bar, and tells assistive technologies
// that it changed.
func (view *nativeView) SetStatus(text string) {
	defer autoreleasePool()()
	bar, ok := boundObject(view.object).(*statusBar)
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
	return defineClass("GKCommandBar", "GKLayoutView", nil,
		method{"activate:", "v:o", sendAction},
		method{"chooseOverflow:", "v:o", func(self id, sender uintptr) {
			item := id(sendO(id(sender), selector("selectedItem")))
			identifier := nsString{nsObject{id(sendO(item, selector("representedObject")))}}
			if !identifier.isNil() {
				sendFromView(self, component.ActionEvent{ID: identifier.goString()})
			}
		}},
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			boundObject(self).(*commandBar).layout()
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			width, height := 0.0, 0.0
			for _, button := range boundObject(self).(*commandBar).buttons {
				size := button.fittingSize()
				width += size.width + 4
				height = max(height, size.height)
			}
			return nsSize{width: max(0, width-4), height: height}
		}},
	)
})

// layout places the buttons that fit, and lists the others in the overflow
// menu.
func (bar *commandBar) layout() {
	bounds := bar.view.bounds()
	available := bounds.size.width
	overflowWidth := bar.overflow.fittingSize().width
	menu := id(sendO(bar.overflow.id, selector("menu")))
	sendV(menu, selector("removeAllItems"))
	first := id(sendOOOO(menu, selector("addItemWithTitle:action:keyEquivalent:"), uintptr(newString("").id), 0,
		uintptr(newString("").id)))
	sendVO(first, selector("setImage:"), uintptr(systemSymbol("ellipsis", "More").id))
	x, isOverflowing := 0.0, false
	for i, button := range bar.buttons {
		size := button.fittingSize()
		reserve := overflowWidth + 4
		if i == len(bar.buttons)-1 {
			reserve = 0
		}
		if isOverflowing || x+size.width+reserve > available {
			isOverflowing = true
			button.setHidden(true)
			title := button.title()
			if title == "" {
				title = nsString{nsObject{id(sendO(button.id, selector("toolTip")))}}.goString()
			}
			item := id(sendOOOO(menu, selector("addItemWithTitle:action:keyEquivalent:"), uintptr(newString(title).id),
				0, uintptr(newString("").id)))
			sendVO(item, selector("setRepresentedObject:"), uintptr(newString(button.identifier()).id))
			sendVO(item, selector("setEnabled:"), boolArgument(button.isEnabled()))
			continue
		}
		button.setHidden(false)
		button.setFrame(makeRect(x, (bounds.size.height-size.height)/2, size.width, size.height))
		x += size.width + 4
	}
	bar.overflow.setHidden(!isOverflowing)
	size := bar.overflow.fittingSize()
	bar.overflow.setFrame(makeRect(min(x, available-size.width), (bounds.size.height-size.height)/2, size.width,
		size.height))
}

func (win *nativeWindow) NewCommandBar() component.NativeView {
	defer autoreleasePool()()
	view := newView(commandBarClass(), nsRect{})
	bar := &commandBar{view: view}
	object := id(sendO(classNamed("NSPopUpButton"), selector("alloc")))
	object = id(sendORO(object, selector("initWithFrame:pullsDown:"), nsRect{}, 1))
	bar.overflow = nsButton{nsControl{nsView{nsResponder{nsObject{object}}}}}
	bar.overflow.autorelease()
	bar.overflow.setBordered(false)
	bar.overflow.setTarget(view.id)
	bar.overflow.setAction(selector("chooseOverflow:"))
	bar.overflow.setHidden(true)
	view.setAccessibilityRole("NSAccessibilityToolbarRole")
	view.addSubview(bar.overflow.nsView)
	bindObject(view.id, bar)
	return componentView(win.adoptNewView(view))
}

// SetCommandBarActions replaces the actions of a command bar. A compact bar
// shows only the icons of the actions that have one.
func (view *nativeView) SetCommandBarActions(actions []ui.Action, isCompact bool) {
	defer autoreleasePool()()
	bar, ok := boundObject(view.object).(*commandBar)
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
		button := buttonWithTitle(title, bar.view.id, selector("activate:"))
		button.setIdentifier(action.ID)
		button.setImage(icon)
		position := nsImageLeading
		switch {
		case icon.isNil():
			position = nsNoImage
		case isCompact:
			position = nsImageOnly
		}
		sendVO(button.id, selector("setImagePosition:"), uintptr(position))
		button.setBezelStyle(nsBezelStyleAccessoryBarAction)
		button.setToolTip(action.Text)
		button.setAccessibilityLabel(action.Text)
		button.setEnabled(action.Enabled)
		bar.buttons = append(bar.buttons, button)
		bar.view.addSubviewRelative(button.nsView, nsWindowBelow, bar.overflow.nsView)
	}
	bar.view.setNeedsLayout()
}
