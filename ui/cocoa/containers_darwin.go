//go:build darwin && cgo

package cocoa

import (
	"math"
	"slices"
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// The views below hold other views: clip views, group boxes, split views,
// popovers and title bar accessories.

// newClipView returns a flipped view that clips its children. The caller owns
// it.
func newClipView(frame nsRect) nsView {
	view := newLayoutView(frame)
	view.setWantsLayer(true)
	view.layer().setMasksToBounds(true)
	return view
}

// NewClipView makes a view that holds the children of a container.
func (win *nativeWindow) NewClipView() component.NativeView {
	return componentView(win.adoptNewView(newClipView(nsRect{})))
}

// AddChild moves a child into the view, or into the content view of a
// container that has one.
func (view *nativeView) AddChild(childValue component.NativeView) {
	child, _ := childValue.(*nativeView)
	if view == nil || child == nil {
		return
	}
	container := nsView{nsResponder{nsObject{view.object}}}
	if container.respondsToSelector(selGkContentView) {
		container = nsView{nsResponder{nsObject{id(objc.SendO(container.id, selGkContentView))}}}
	}
	subview := nsView{nsResponder{nsObject{child.object}}}
	subview.removeFromSuperview()
	container.addSubview(subview)
}

// ---- Group box ----

// groupBox is the state of GKGroupBox: an NSBox with a title, whose content
// view holds a subtitle above the children.
type groupBox struct {
	box      nsView
	body     nsView
	subtitle nsTextField
}

var groupBoxClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKGroupBox", "NSBox", nil,
		objc.Method{Selector: "gkContentView", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*groupBox).body.id)
		}},
	)
})

// groupBoxOf returns the state of a group box, or nil.
func groupBoxOf(view *nativeView) *groupBox {
	state, _ := objc.Bound(view.object).(*groupBox)
	return state
}

func (win *nativeWindow) NewGroupBox(title, subtitle string) component.NativeView {
	defer objc.AutoreleasePool()()
	const (
		nsBoxPrimary = 0
		nsAtTop      = 2
	)
	box := newView(groupBoxClass(), nsRect{})
	objc.SendVO(box.id, selSetBoxType, nsBoxPrimary)
	objc.SendVO(box.id, selSetTitlePosition, nsAtTop)
	state := &groupBox{box: box, body: newLayoutView(nsRect{}),
		subtitle: wrappingLabelWithString("")}
	state.body.autorelease()
	state.subtitle.setTextColor(namedColor("secondaryLabelColor"))
	state.subtitle.setFont(systemFontOfSize(smallSystemFontSize()))
	state.body.addSubview(state.subtitle.nsView)
	objc.SendVO(box.id, selSetContentView, uintptr(state.body.id))
	objc.Bind(box.id, state)
	state.set(title, subtitle)
	return componentView(win.adoptNewView(box))
}

// set sets the title and the subtitle. An empty subtitle hides it.
func (state *groupBox) set(title, subtitle string) {
	objc.SendVO(state.box.id, selSetTitle, uintptr(newString(title).id))
	state.box.setAccessibilityLabel(title)
	state.subtitle.setStringValue(subtitle)
	state.subtitle.setHidden(subtitle == "")
}

func (view *nativeView) SetGroupBoxTitle(title, subtitle string) {
	defer objc.AutoreleasePool()()
	if state := groupBoxOf(view); state != nil {
		state.set(title, subtitle)
	}
}

// GroupBoxChrome returns the size that the box and its title add to the
// content.
func (view *nativeView) GroupBoxChrome() (width, height int) {
	state := groupBoxOf(view)
	if state == nil {
		return 0, 0
	}
	frame := state.box.frame()
	content := nsView{nsResponder{nsObject{id(objc.SendO(state.box.id, selContentView))}}}.frame().Size
	return int(math.Ceil(max(16, frame.Size.Width-content.Width))),
		int(math.Ceil(max(28, frame.Size.Height-content.Height)))
}

// GroupBoxSubtitleHeight returns the height that the subtitle takes above
// the content in a width, or 0 without a subtitle.
func (view *nativeView) GroupBoxSubtitleHeight(width int) int {
	state := groupBoxOf(view)
	if state == nil || state.subtitle.isHidden() {
		return 0
	}
	previous := objc.SendD(state.subtitle.id, selPreferredMaxLayoutWidth)
	state.subtitle.setPreferredMaxLayoutWidth(max(0, float64(width)-8))
	text := state.subtitle.fittingSize()
	state.subtitle.setPreferredMaxLayoutWidth(previous)
	return int(math.Ceil(text.Height + 6))
}

// GroupBoxBody returns the size of the area inside the box, and the distance
// from its top to the content. It places the subtitle at the top.
func (view *nativeView) GroupBoxBody() (width, height, top int) {
	state := groupBoxOf(view)
	if state == nil {
		return 0, 0, 0
	}
	objc.SendV(state.box.id, selLayoutSubtreeIfNeeded)
	size := nsView{nsResponder{nsObject{id(objc.SendO(state.box.id, selContentView))}}}.frame().Size
	subtitle := 0.0
	if !state.subtitle.isHidden() {
		state.subtitle.setPreferredMaxLayoutWidth(max(0, size.Width-8))
		text := state.subtitle.fittingSize()
		state.subtitle.setFrame(objc.MakeRect(4, 2, max(0, size.Width-8), text.Height))
		subtitle = text.Height + 6
	}
	return int(math.Floor(size.Width)), int(math.Floor(size.Height)), int(math.Ceil(subtitle))
}

// ---- Split view ----

// splitPane is the configuration of a pane of a split view.
type splitPane struct {
	minimum       float64
	isCollapsible bool
}

// splitView is the state of GKSplitView.
type splitView struct {
	split nsView
	panes []splitPane
}

// arrangedPanes returns the panes of the split view.
func (state *splitView) arrangedPanes() []id {
	return nsArray{nsObject{id(objc.SendO(state.split.id, selArrangedSubviews))}}.objects()
}

func (state *splitView) isVertical() bool {
	return objc.SendB(state.split.id, selIsVertical)
}

// minimum returns the minimum size of the pane at index.
func (state *splitView) minimum(index int) float64 {
	if index >= 0 && index < len(state.panes) {
		return state.panes[index].minimum
	}
	return 0
}

var splitViewClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKSplitView", "NSSplitView", []string{"NSSplitViewDelegate"},
		objc.Method{Selector: "splitView:constrainMinCoordinate:ofSubviewAt:", Shape: "d:odo", Function: func(self id, _ uintptr, proposed float64, index uintptr) float64 {
			state := objc.Bound(self).(*splitView)
			start := 0.0
			if panes := state.arrangedPanes(); int(index) < len(panes) {
				frame := (nsView{nsResponder{nsObject{panes[index]}}}).frame()
				start = frame.Origin.Y
				if state.isVertical() {
					start = frame.Origin.X
				}
			}
			return max(proposed, start+state.minimum(int(index)))
		}},
		objc.Method{Selector: "splitView:constrainMaxCoordinate:ofSubviewAt:", Shape: "d:odo", Function: func(self id, _ uintptr, proposed float64, index uintptr) float64 {
			state := objc.Bound(self).(*splitView)
			panes := state.arrangedPanes()
			if int(index)+1 >= len(panes) {
				return proposed
			}
			next := (nsView{nsResponder{nsObject{panes[index+1]}}}).frame()
			end := next.Origin.Y + next.Size.Height
			if state.isVertical() {
				end = next.Origin.X + next.Size.Width
			}
			thickness := objc.SendD(self, selDividerThickness)
			return min(proposed, end-state.minimum(int(index)+1)-thickness)
		}},
		objc.Method{Selector: "splitView:canCollapseSubview:", Shape: "b:oo", Function: func(self id, _, subview uintptr) bool {
			state := objc.Bound(self).(*splitView)
			index := slices.Index(state.arrangedPanes(), id(subview))
			return index >= 0 && index < len(state.panes) && state.panes[index].isCollapsible
		}},
		objc.Method{Selector: "splitViewDidResizeSubviews:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromView(self, component.LayoutChangeEvent{})
		}},
	)
})

// splitViewOf returns the state of a split view, or nil.
func splitViewOf(view *nativeView) *splitView {
	state, _ := objc.Bound(view.object).(*splitView)
	return state
}

func (win *nativeWindow) NewSplitView(isHorizontal bool, count int) component.NativeView {
	defer objc.AutoreleasePool()()
	const (
		nsSplitViewDividerStyleThin = 2
		nsLayoutPriorityDefaultLow  = 250
	)
	split := newView(splitViewClass(), objc.MakeRect(0, 0, 400, 300))
	objc.SendVO(split.id, selSetVertical, boolArgument(isHorizontal))
	objc.SendVO(split.id, selSetDividerStyle, nsSplitViewDividerStyleThin)
	state := &splitView{split: split, panes: make([]splitPane, count)}
	objc.Bind(split.id, state)
	for i := range count {
		pane := newClipView(objc.MakeRect(0, 0, 100, 100))
		pane.autorelease()
		objc.SendVO(split.id, selAddArrangedSubview, uintptr(pane.id))
		// The last pane takes the change when the split view resizes, as in
		// GTK. The other panes keep their size.
		priority := float32(nsLayoutPriorityDefaultLow + 10)
		if i == count-1 {
			priority = nsLayoutPriorityDefaultLow
		}
		objc.SendVFO(split.id, selSetHoldingPriorityForSubviewAtIndex, priority, uintptr(i))
	}
	objc.SendVO(split.id, selSetDelegate, uintptr(split.id))
	return componentView(win.adoptNewView(split))
}

// PaneView returns the view that holds the content of the pane at index. The
// split view owns the pane.
func (view *nativeView) PaneView(index int) component.NativeView {
	state := splitViewOf(view)
	if state == nil {
		return nil
	}
	panes := state.arrangedPanes()
	if index < 0 || index >= len(panes) {
		return nil
	}
	return componentView(&nativeView{object: panes[index], window: view.window})
}

// ConfigurePane sets the minimum size of a pane and whether the user can
// collapse it.
func (view *nativeView) ConfigurePane(index int, minimum float64, isCollapsible bool) {
	if state := splitViewOf(view); state != nil && index >= 0 && index < len(state.panes) {
		state.panes[index] = splitPane{minimum: minimum, isCollapsible: isCollapsible}
	}
}

// paneFrame returns the frame of the pane at index, which is empty for a
// hidden pane.
func (state *splitView) paneFrame(index int) nsRect {
	panes := state.arrangedPanes()
	if index < 0 || index >= len(panes) {
		return nsRect{}
	}
	pane := nsView{nsResponder{nsObject{panes[index]}}}
	frame := pane.frame()
	if pane.isHidden() {
		frame.Size = nsSize{}
	}
	return frame
}

// PaneFrame returns the frame of the pane at index in the split view.
func (view *nativeView) PaneFrame(index int) (x, y, width, height int) {
	state := splitViewOf(view)
	if state == nil {
		return 0, 0, 0, 0
	}
	frame := state.paneFrame(index)
	return int(frame.Origin.X), int(frame.Origin.Y), int(math.Floor(frame.Size.Width)),
		int(math.Floor(frame.Size.Height))
}

// DividerPosition returns the position of the divider after the pane at
// index.
func (view *nativeView) DividerPosition(index int) float64 {
	state := splitViewOf(view)
	if state == nil {
		return 0
	}
	panes := state.arrangedPanes()
	if index < 0 || index >= len(panes) {
		return 0
	}
	frame := (nsView{nsResponder{nsObject{panes[index]}}}).frame()
	if state.isVertical() {
		return frame.Origin.X + frame.Size.Width
	}
	return frame.Origin.Y + frame.Size.Height
}

func (view *nativeView) SetDividerPosition(index int, position float64) {
	split := view.object
	objc.SendV(split, selLayoutSubtreeIfNeeded)
	objc.SendVDO(split, selSetPositionOfDividerAtIndex, position, uintptr(index))
	objc.SendV(split, selAdjustSubviews)
}

// ---- Popover ----

// nativePopover is an NSPopover and the view that holds its content. A
// GKPopoverDelegate object is its delegate.
type nativePopover struct {
	popover  id
	delegate id
	receiver component.EventReceiver
	bodyView *nativeView
}

var popoverDelegateClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKPopoverDelegate", "NSObject", []string{"NSPopoverDelegate"},
		objc.Method{Selector: "popoverDidClose:", Shape: "v:o", Function: func(self id, _ uintptr) {
			if popover, ok := objc.Bound(self).(*nativePopover); ok && popover.receiver != nil {
				component.Send(popover.receiver, component.CloseEvent{})
			}
		}},
	)
})

// NewPopover makes a popover that reports to receiver when the user closes
// it. A transient popover closes when the user clicks outside it.
func (platform) NewPopover(receiver component.EventReceiver, isTransient bool) component.NativePopover {
	defer objc.AutoreleasePool()()
	const (
		nsPopoverBehaviorApplicationDefined = 0
		nsPopoverBehaviorTransient          = 1
	)
	popover := &nativePopover{popover: newObject(classNSPopover), delegate: newObject(popoverDelegateClass()),
		receiver: receiver}
	objc.Bind(popover.delegate, popover)
	body := newLayoutView(objc.MakeRect(0, 0, 200, 100))
	controller := newObject(classNSViewController)
	(nsObject{controller}).autorelease()
	objc.SendVO(controller, selSetView, uintptr(body.id))
	objc.SendVO(popover.popover, selSetContentViewController, uintptr(controller))
	behavior := nsPopoverBehaviorApplicationDefined
	if isTransient {
		behavior = nsPopoverBehaviorTransient
	}
	objc.SendVO(popover.popover, selSetBehavior, uintptr(behavior))
	objc.SendVO(popover.popover, selSetDelegate, uintptr(popover.delegate))
	// The body keeps the reference of newView, which its widget releases.
	popover.bodyView = adoptView(nil, body.id)
	return componentPopover(popover)
}

func (popover *nativePopover) Body() component.NativeView {
	return componentView(popover.bodyView)
}

// Show opens the popover at an edge of the anchor. It reports false when the
// anchor is not in a visible window.
func (popover *nativePopover) Show(anchorValue component.NativeView, edge, width, height int) bool {
	anchor, _ := anchorValue.(*nativeView)
	if anchor == nil {
		return false
	}
	view := nsView{nsResponder{nsObject{anchor.object}}}
	if window := view.window(); window.isNil() || !window.isVisible() {
		return false
	}
	const nsRectEdgeMinX, nsRectEdgeMaxX, nsRectEdgeMaxY = 0, 2, 3
	edges := [...]int{nsRectEdgeMaxY, nsRectEdgeMinY, nsRectEdgeMinX, nsRectEdgeMaxX}
	preferred := nsRectEdgeMinY
	if edge >= 0 && edge < len(edges) {
		preferred = edges[edge]
	}
	if view.isFlipped() && (preferred == nsRectEdgeMaxY || preferred == nsRectEdgeMinY) {
		preferred = nsRectEdgeMaxY + nsRectEdgeMinY - preferred
	}
	objc.SendVS(popover.popover, selSetContentSize,
		nsSize{Width: float64(max(1, width)), Height: float64(max(1, height))})
	objc.SendVROO(popover.popover, selShowRelativeToRectOfViewPreferredEdge, view.bounds(), uintptr(view.id),
		uintptr(preferred))
	return true
}

func (popover *nativePopover) Hide() {
	objc.SendV(popover.popover, selClose)
}

func (popover *nativePopover) IsShown() bool {
	return objc.SendB(popover.popover, selIsShown)
}

func (popover *nativePopover) Destroy() {
	popover.receiver = nil
	objc.SendV(popover.popover, selClose)
	objc.SendVO(popover.popover, selSetDelegate, 0)
	(nsObject{popover.popover}).release()
	(nsObject{popover.delegate}).release()
}

// ---- Title bar accessories ----

// nativeAccessory is a view in the title bar of a window, which an
// NSTitlebarAccessoryViewController holds.
type nativeAccessory struct {
	controller id
}

// AddTitleAccessory puts a view into the title bar. It returns nil for a
// window without a title bar.
func (win *nativeWindow) AddTitleAccessory(viewValue component.NativeView, alignment, width,
	height int) component.NativeAccessory {
	view, _ := viewValue.(*nativeView)
	window := nsWindow{nsResponder{nsObject{win.window.id}}}
	if view == nil || objc.SendO(window.id, selStyleMask)&nsWindowStyleMaskTitled == 0 {
		return nil
	}
	const (
		nsLayoutAttributeLeft   = 1
		nsLayoutAttributeRight  = 2
		nsLayoutAttributeBottom = 4
	)
	controller := newObject(classNSTitlebarAccessoryViewController)
	accessory := nsView{nsResponder{nsObject{view.object}}}
	accessory.setFrame(objc.MakeRect(0, 0, float64(max(1, width)), float64(max(1, height))))
	objc.SendVO(controller, selSetView, uintptr(accessory.id))
	attribute := nsLayoutAttributeBottom
	switch alignment {
	case 1:
		attribute = nsLayoutAttributeLeft
	case 3:
		attribute = nsLayoutAttributeRight
	}
	objc.SendVO(controller, selSetLayoutAttribute, uintptr(attribute))
	objc.SendVO(window.id, selAddTitlebarAccessoryViewController, uintptr(controller))
	return componentAccessory(&nativeAccessory{controller: controller})
}

func (accessory *nativeAccessory) Remove() {
	objc.SendV(accessory.controller, selRemoveFromParentViewController)
	(nsObject{accessory.controller}).release()
}
