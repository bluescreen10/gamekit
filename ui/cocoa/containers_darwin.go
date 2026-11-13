//go:build darwin && cgo

package cocoa

import (
	"math"
	"slices"
	"sync"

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
	if container.respondsToSelector(selector("gkContentView")) {
		container = nsView{nsResponder{nsObject{id(sendO(container.id, selector("gkContentView")))}}}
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
	return defineClass("GKGroupBox", "NSBox", nil,
		method{"gkContentView", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*groupBox).body.id)
		}},
	)
})

// groupBoxOf returns the state of a group box, or nil.
func groupBoxOf(view *nativeView) *groupBox {
	state, _ := boundObject(view.object).(*groupBox)
	return state
}

func (win *nativeWindow) NewGroupBox(title, subtitle string) component.NativeView {
	defer autoreleasePool()()
	const (
		nsBoxPrimary = 0
		nsAtTop      = 2
	)
	box := newView(groupBoxClass(), nsRect{})
	sendVO(box.id, selector("setBoxType:"), nsBoxPrimary)
	sendVO(box.id, selector("setTitlePosition:"), nsAtTop)
	state := &groupBox{box: box, body: newLayoutView(nsRect{}),
		subtitle: wrappingLabelWithString("")}
	state.body.autorelease()
	state.subtitle.setTextColor(namedColor("secondaryLabelColor"))
	state.subtitle.setFont(systemFontOfSize(smallSystemFontSize()))
	state.body.addSubview(state.subtitle.nsView)
	sendVO(box.id, selector("setContentView:"), uintptr(state.body.id))
	bindObject(box.id, state)
	state.set(title, subtitle)
	return componentView(win.adoptNewView(box))
}

// set sets the title and the subtitle. An empty subtitle hides it.
func (state *groupBox) set(title, subtitle string) {
	sendVO(state.box.id, selector("setTitle:"), uintptr(newString(title).id))
	state.box.setAccessibilityLabel(title)
	state.subtitle.setStringValue(subtitle)
	state.subtitle.setHidden(subtitle == "")
}

func (view *nativeView) SetGroupBoxTitle(title, subtitle string) {
	defer autoreleasePool()()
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
	content := nsView{nsResponder{nsObject{id(sendO(state.box.id, selector("contentView")))}}}.frame().size
	return int(math.Ceil(max(16, frame.size.width-content.width))),
		int(math.Ceil(max(28, frame.size.height-content.height)))
}

// GroupBoxSubtitleHeight returns the height that the subtitle takes above
// the content in a width, or 0 without a subtitle.
func (view *nativeView) GroupBoxSubtitleHeight(width int) int {
	state := groupBoxOf(view)
	if state == nil || state.subtitle.isHidden() {
		return 0
	}
	previous := sendD(state.subtitle.id, selector("preferredMaxLayoutWidth"))
	state.subtitle.setPreferredMaxLayoutWidth(max(0, float64(width)-8))
	text := state.subtitle.fittingSize()
	state.subtitle.setPreferredMaxLayoutWidth(previous)
	return int(math.Ceil(text.height + 6))
}

// GroupBoxBody returns the size of the area inside the box, and the distance
// from its top to the content. It places the subtitle at the top.
func (view *nativeView) GroupBoxBody() (width, height, top int) {
	state := groupBoxOf(view)
	if state == nil {
		return 0, 0, 0
	}
	sendV(state.box.id, selector("layoutSubtreeIfNeeded"))
	size := nsView{nsResponder{nsObject{id(sendO(state.box.id, selector("contentView")))}}}.frame().size
	subtitle := 0.0
	if !state.subtitle.isHidden() {
		state.subtitle.setPreferredMaxLayoutWidth(max(0, size.width-8))
		text := state.subtitle.fittingSize()
		state.subtitle.setFrame(makeRect(4, 2, max(0, size.width-8), text.height))
		subtitle = text.height + 6
	}
	return int(math.Floor(size.width)), int(math.Floor(size.height)), int(math.Ceil(subtitle))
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
	return nsArray{nsObject{id(sendO(state.split.id, selector("arrangedSubviews")))}}.objects()
}

func (state *splitView) isVertical() bool {
	return sendB(state.split.id, selector("isVertical"))
}

// minimum returns the minimum size of the pane at index.
func (state *splitView) minimum(index int) float64 {
	if index >= 0 && index < len(state.panes) {
		return state.panes[index].minimum
	}
	return 0
}

var splitViewClass = sync.OnceValue(func() id {
	return defineClass("GKSplitView", "NSSplitView", []string{"NSSplitViewDelegate"},
		method{"splitView:constrainMinCoordinate:ofSubviewAt:", "d:odo",
			func(self id, _ uintptr, proposed float64, index uintptr) float64 {
				state := boundObject(self).(*splitView)
				start := 0.0
				if panes := state.arrangedPanes(); int(index) < len(panes) {
					frame := (nsView{nsResponder{nsObject{panes[index]}}}).frame()
					start = frame.origin.y
					if state.isVertical() {
						start = frame.origin.x
					}
				}
				return max(proposed, start+state.minimum(int(index)))
			}},
		method{"splitView:constrainMaxCoordinate:ofSubviewAt:", "d:odo",
			func(self id, _ uintptr, proposed float64, index uintptr) float64 {
				state := boundObject(self).(*splitView)
				panes := state.arrangedPanes()
				if int(index)+1 >= len(panes) {
					return proposed
				}
				next := (nsView{nsResponder{nsObject{panes[index+1]}}}).frame()
				end := next.origin.y + next.size.height
				if state.isVertical() {
					end = next.origin.x + next.size.width
				}
				thickness := sendD(self, selector("dividerThickness"))
				return min(proposed, end-state.minimum(int(index)+1)-thickness)
			}},
		method{"splitView:canCollapseSubview:", "b:oo", func(self id, _, subview uintptr) bool {
			state := boundObject(self).(*splitView)
			index := slices.Index(state.arrangedPanes(), id(subview))
			return index >= 0 && index < len(state.panes) && state.panes[index].isCollapsible
		}},
		method{"splitViewDidResizeSubviews:", "v:o", func(self id, _ uintptr) {
			sendFromView(self, component.LayoutChangeEvent{})
		}},
	)
})

// splitViewOf returns the state of a split view, or nil.
func splitViewOf(view *nativeView) *splitView {
	state, _ := boundObject(view.object).(*splitView)
	return state
}

func (win *nativeWindow) NewSplitView(isHorizontal bool, count int) component.NativeView {
	defer autoreleasePool()()
	const (
		nsSplitViewDividerStyleThin = 2
		nsLayoutPriorityDefaultLow  = 250
	)
	split := newView(splitViewClass(), makeRect(0, 0, 400, 300))
	sendVO(split.id, selector("setVertical:"), boolArgument(isHorizontal))
	sendVO(split.id, selector("setDividerStyle:"), nsSplitViewDividerStyleThin)
	state := &splitView{split: split, panes: make([]splitPane, count)}
	bindObject(split.id, state)
	for i := range count {
		pane := newClipView(makeRect(0, 0, 100, 100))
		pane.autorelease()
		sendVO(split.id, selector("addArrangedSubview:"), uintptr(pane.id))
		// The last pane takes the change when the split view resizes, as in
		// GTK. The other panes keep their size.
		priority := float32(nsLayoutPriorityDefaultLow + 10)
		if i == count-1 {
			priority = nsLayoutPriorityDefaultLow
		}
		sendVFO(split.id, selector("setHoldingPriority:forSubviewAtIndex:"), priority, uintptr(i))
	}
	sendVO(split.id, selector("setDelegate:"), uintptr(split.id))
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
		frame.size = nsSize{}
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
	return int(frame.origin.x), int(frame.origin.y), int(math.Floor(frame.size.width)),
		int(math.Floor(frame.size.height))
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
		return frame.origin.x + frame.size.width
	}
	return frame.origin.y + frame.size.height
}

func (view *nativeView) SetDividerPosition(index int, position float64) {
	split := view.object
	sendV(split, selector("layoutSubtreeIfNeeded"))
	sendVDO(split, selector("setPosition:ofDividerAtIndex:"), position, uintptr(index))
	sendV(split, selector("adjustSubviews"))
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
	return defineClass("GKPopoverDelegate", "NSObject", []string{"NSPopoverDelegate"},
		method{"popoverDidClose:", "v:o", func(self id, _ uintptr) {
			if popover, ok := boundObject(self).(*nativePopover); ok && popover.receiver != nil {
				component.Send(popover.receiver, component.CloseEvent{})
			}
		}},
	)
})

// NewPopover makes a popover that reports to receiver when the user closes
// it. A transient popover closes when the user clicks outside it.
func (platform) NewPopover(receiver component.EventReceiver, isTransient bool) component.NativePopover {
	defer autoreleasePool()()
	const (
		nsPopoverBehaviorApplicationDefined = 0
		nsPopoverBehaviorTransient          = 1
	)
	popover := &nativePopover{popover: newObject(classNamed("NSPopover")), delegate: newObject(popoverDelegateClass()),
		receiver: receiver}
	bindObject(popover.delegate, popover)
	body := newLayoutView(makeRect(0, 0, 200, 100))
	controller := newObject(classNamed("NSViewController"))
	(nsObject{controller}).autorelease()
	sendVO(controller, selector("setView:"), uintptr(body.id))
	sendVO(popover.popover, selector("setContentViewController:"), uintptr(controller))
	behavior := nsPopoverBehaviorApplicationDefined
	if isTransient {
		behavior = nsPopoverBehaviorTransient
	}
	sendVO(popover.popover, selector("setBehavior:"), uintptr(behavior))
	sendVO(popover.popover, selector("setDelegate:"), uintptr(popover.delegate))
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
	sendVS(popover.popover, selector("setContentSize:"),
		nsSize{width: float64(max(1, width)), height: float64(max(1, height))})
	sendVROO(popover.popover, selector("showRelativeToRect:ofView:preferredEdge:"), view.bounds(), uintptr(view.id),
		uintptr(preferred))
	return true
}

func (popover *nativePopover) Hide() {
	sendV(popover.popover, selector("close"))
}

func (popover *nativePopover) IsShown() bool {
	return sendB(popover.popover, selector("isShown"))
}

func (popover *nativePopover) Destroy() {
	popover.receiver = nil
	sendV(popover.popover, selector("close"))
	sendVO(popover.popover, selector("setDelegate:"), 0)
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
	if view == nil || sendO(window.id, selector("styleMask"))&nsWindowStyleMaskTitled == 0 {
		return nil
	}
	const (
		nsLayoutAttributeLeft   = 1
		nsLayoutAttributeRight  = 2
		nsLayoutAttributeBottom = 4
	)
	controller := newObject(classNamed("NSTitlebarAccessoryViewController"))
	accessory := nsView{nsResponder{nsObject{view.object}}}
	accessory.setFrame(makeRect(0, 0, float64(max(1, width)), float64(max(1, height))))
	sendVO(controller, selector("setView:"), uintptr(accessory.id))
	attribute := nsLayoutAttributeBottom
	switch alignment {
	case 1:
		attribute = nsLayoutAttributeLeft
	case 3:
		attribute = nsLayoutAttributeRight
	}
	sendVO(controller, selector("setLayoutAttribute:"), uintptr(attribute))
	sendVO(window.id, selector("addTitlebarAccessoryViewController:"), uintptr(controller))
	return componentAccessory(&nativeAccessory{controller: controller})
}

func (accessory *nativeAccessory) Remove() {
	sendV(accessory.controller, selector("removeFromParentViewController"))
	(nsObject{accessory.controller}).release()
}
