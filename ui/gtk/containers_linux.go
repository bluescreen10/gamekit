//go:build linux && cgo

package gtk

import (
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"math"
	"unsafe"
)

// ---- Clip views ----

// NewClipView makes a layout that holds the children of a container.
func (win *nativeWindow) NewClipView() component.NativeView {
	widget := createNativeLayout(gtkAccessibleRoleGroup)
	view := newView(win, widget, nil, kindClip)
	view.body = widget
	return componentView(view)
}

// AddChild moves a child into the layout of the view.
func (view *nativeView) AddChild(childValue component.NativeView) {
	child, _ := childValue.(*nativeView)
	if view == nil || child == nil {
		return
	}
	putNativeLayout(view.container(), child.outer)
}

// ---- Group boxes ----

// groupBoxParts are the widgets of a group box: a GtkFrame with a title, and a
// layout that holds the subtitle and the content.
type groupBoxParts struct {
	title, subtitle, body *gtkWidget
}

func (win *nativeWindow) NewGroupBox(title, subtitle string) component.NativeView {
	frame := widgetWithRole(gtkFrameGetType(), gtkAccessibleRoleGroup)
	parts := &groupBoxParts{
		title:    newGTKLabel(title),
		subtitle: newGTKLabel(subtitle),
		body:     createNativeLayout(gtkAccessibleRoleGroup),
	}

	parts.title.addCSSClass("heading")
	frame.asFrame().setLabelWidget(parts.title)
	parts.subtitle.asLabel().setWrap(true)
	parts.subtitle.asLabel().setXalign(0)
	parts.subtitle.addCSSClass("dim-label")
	parts.subtitle.addCSSClass("caption")
	parts.subtitle.setParent(parts.body)
	parts.subtitle.setVisible(subtitle != "")
	frame.asFrame().setChild(parts.body)

	view := newView(win, frame, nil, kindGroupBox)
	view.body, view.state = parts.body, parts
	layoutState(parts.body).allocate = func(width, _ int) {
		if parts.subtitle.isVisible() {
			width = max(0, width-8)
			moveNativeWidget(parts.subtitle, 4, 2, width, measureWidget(parts.subtitle, gtkOrientationVertical, width))
		}
	}
	setAccessibleText(frame, gtkAccessiblePropertyLabel, title)
	return componentView(view)
}

func (view *nativeView) SetGroupBoxTitle(title, subtitle string) {
	parts := view.state.(*groupBoxParts)
	parts.title.asLabel().setText(title)
	parts.subtitle.asLabel().setText(subtitle)
	parts.subtitle.setVisible(subtitle != "")
	setAccessibleText(view.outer, gtkAccessiblePropertyLabel, title)
	parts.body.queueAllocate()
}

// GroupBoxChrome returns the size that the frame and the title add to the
// content.
func (view *nativeView) GroupBoxChrome() (width, height int) {
	parts := view.state.(*groupBoxParts)
	var frame cInt
	view.outer.measure(gtkOrientationVertical, -1, &frame, nil, nil, nil)
	return 2, max(int(frame), measureWidget(parts.title, gtkOrientationVertical, -1)+2)
}

// GroupBoxSubtitleHeight returns the height that the subtitle takes at a
// width, or 0 without a subtitle.
func (view *nativeView) GroupBoxSubtitleHeight(width int) int {
	parts := view.state.(*groupBoxParts)
	if !parts.subtitle.isVisible() {
		return 0
	}
	return measureWidget(parts.subtitle, gtkOrientationVertical, max(0, width-8)) + 6
}

// GroupBoxBody returns the size of the area inside the frame, and the distance
// from its top to the content.
func (view *nativeView) GroupBoxBody() (width, height, top int) {
	chromeWidth, chromeHeight := view.GroupBoxChrome()
	width, height = max(0, view.width-chromeWidth), max(0, view.height-chromeHeight)
	return width, height, view.GroupBoxSubtitleHeight(width)
}

// ---- Split views ----

// splitParts are the widgets of a split view. GtkPaned has two children, so a
// split view of more panes nests one GtkPaned in the end of the one before.
type splitParts struct {
	view            *nativeView
	panes, dividers []*gtkWidget
	// positions are the distances of the dividers from the start of the
	// view. A negative position is not set yet.
	positions, minimums []float64
	// isHorizontal is true when the panes are side by side.
	isHorizontal bool
	// isApplying is true while the backend moves the dividers.
	isApplying bool
}

// length returns the size of the view along the axis of the panes.
func (split *splitParts) length() int {
	if split.isHorizontal {
		return split.view.width
	}
	return split.view.height
}

// setDefaultPositions gives each divider without a position an equal share of
// the view.
func (split *splitParts) setDefaultPositions() {
	for i, position := range split.positions {
		if position < 0 {
			share := float64(split.length()-len(split.positions)) * float64(i+1) / float64(len(split.panes))
			split.positions[i] = share + float64(i)
		}
	}
}

// applyPositions moves the dividers of GTK to the positions. Each GtkPaned
// counts its position from its own start.
func (split *splitParts) applyPositions() {
	split.isApplying = true
	defer func() {
		split.isApplying = false
	}()

	origin := 0.0
	for i, divider := range split.dividers {
		divider.asPaned().setPosition(int(math.Round(max(0, split.positions[i]-origin))))
		origin = split.positions[i] + 1
	}
}

// readPositions reads the positions after the user moved a divider.
func (split *splitParts) readPositions() {
	origin := 0.0
	for i, divider := range split.dividers {
		split.positions[i] = origin + float64(divider.asPaned().position())
		origin = split.positions[i] + 1
	}
}

func (win *nativeWindow) NewSplitView(isHorizontal bool, count int) component.NativeView {
	count = max(1, count)
	split := &splitParts{
		panes:        make([]*gtkWidget, count),
		positions:    make([]float64, count-1),
		minimums:     make([]float64, count),
		isHorizontal: isHorizontal,
	}
	for i := range split.panes {
		split.panes[i] = createNativeLayout(gtkAccessibleRoleGroup)
	}
	for i := range split.positions {
		split.positions[i] = -1
	}

	var outer *gtkWidget
	if count == 1 {
		outer = createNativeLayout(gtkAccessibleRoleGroup)
		split.panes[0].setParent(outer)
		moveNativeWidget(split.panes[0], 0, 0, 1, 1)
	} else {
		outer = split.nestDividers()
	}

	split.view = newView(win, outer, nil, kindSplit)
	split.view.state = split
	return componentView(split.view)
}

// nestDividers makes one GtkPaned for each divider, from the last to the
// first, and returns the outermost one.
func (split *splitParts) nestDividers() *gtkWidget {
	orientation := gtkOrientation(gtkOrientationVertical)
	if split.isHorizontal {
		orientation = gtkOrientationHorizontal
	}

	count := len(split.panes)
	split.dividers = make([]*gtkWidget, count-1)
	tail := split.panes[count-1]
	for i := count - 2; i >= 0; i-- {
		divider := newGTKPaned(orientation)
		paned := divider.asPaned()
		paned.setStartChild(split.panes[i])
		paned.setEndChild(tail)
		paned.setResizeStartChild(false)
		paned.setShrinkStartChild(false)
		paned.setShrinkEndChild(false)
		split.dividers[i], tail = divider, divider

		connectNativeNotify(divider, "notify::position", func() {
			if split.isApplying || !split.view.outer.isMapped() {
				return
			}
			split.readPositions()
			split.view.send(component.LayoutChangeEvent{})
		})
	}
	return tail
}

// PaneView returns the view that holds the content of the pane at index.
func (view *nativeView) PaneView(index int) component.NativeView {
	split := view.state.(*splitParts)
	pane := split.panes[index]
	if existing := viewState(unsafe.Pointer(pane)); existing != nil {
		return componentView(existing)
	}

	// The split view owns the pane, so the pane view gives its reference
	// back.
	paneView := newView(nil, pane, nil, kindClip)
	paneView.window, paneView.body = view.window, pane
	objectUnref(pane)
	return componentView(paneView)
}

// ConfigurePane sets the minimum length of a pane, and whether the user can
// make the pane smaller than that.
func (view *nativeView) ConfigurePane(index int, minimum float64, isCollapsible bool) {
	split := view.state.(*splitParts)
	split.minimums[index] = max(0, minimum)
	if split.isHorizontal {
		setNativeLayoutMinimum(split.panes[index], int(minimum), 0)
	} else {
		setNativeLayoutMinimum(split.panes[index], 0, int(minimum))
	}

	if index < len(split.dividers) {
		split.dividers[index].asPaned().setShrinkStartChild(isCollapsible)
	} else if len(split.dividers) > 0 {
		split.dividers[len(split.dividers)-1].asPaned().setShrinkEndChild(isCollapsible)
	}
}

// PaneFrame returns the frame of the pane at index in the split view.
func (view *nativeView) PaneFrame(index int) (x, y, width, height int) {
	split := view.state.(*splitParts)
	split.setDefaultPositions()

	start, end := 0.0, float64(split.length())
	if index > 0 {
		start = split.positions[index-1] + 1
	}
	if index < len(split.positions) {
		end = split.positions[index]
	}
	length := int(math.Floor(max(0, end-start)))
	if split.isHorizontal {
		return int(start), 0, length, view.height
	}
	return 0, int(start), view.width, length
}

func (view *nativeView) DividerPosition(index int) float64 {
	split := view.state.(*splitParts)
	if index < 0 || index >= len(split.positions) {
		return 0
	}
	split.setDefaultPositions()
	return split.positions[index]
}

// SetDividerPosition moves a divider. The position stays between the dividers
// beside it, and leaves each pane its minimum length.
func (view *nativeView) SetDividerPosition(index int, position float64) {
	split := view.state.(*splitParts)
	if index < 0 || index >= len(split.positions) {
		return
	}
	split.setDefaultPositions()

	lower, upper := split.minimums[index], float64(split.length())
	if index > 0 {
		lower += split.positions[index-1] + 1
	}
	if index+1 < len(split.positions) {
		upper = split.positions[index+1]
	}
	upper -= 1 + split.minimums[index+1]
	split.positions[index] = max(lower, min(upper, position))
	split.applyPositions()
}

// ---- Popovers ----

// nativePopover is a GtkPopover and the view that holds its content.
type nativePopover struct {
	receiver component.EventReceiver
	widget   *gtkWidget
	bodyView *nativeView
	// isDestroyed stops the close event while the popover goes away.
	isDestroyed bool
}

// NewPopover makes a popover that reports to receiver when the user closes
// it. A transient popover closes when the user clicks outside it.
func (platform) NewPopover(receiver component.EventReceiver, isTransient bool) component.NativePopover {
	popover := &nativePopover{receiver: receiver, widget: newGTKPopover()}
	objectRefSink(popover.widget)
	popover.widget.asPopover().setAutohide(isTransient)

	body := createNativeLayout(gtkAccessibleRoleGroup)
	popover.bodyView = newView(nil, body, nil, kindClip)
	popover.bodyView.body = body
	popover.widget.asPopover().setChild(body)

	connectNativeSignal(popover.widget, "closed", func() {
		if !popover.isDestroyed {
			component.Send(popover.receiver, component.CloseEvent{})
		}
	})
	return componentPopover(popover)
}

func (popover *nativePopover) Body() component.NativeView {
	return componentView(popover.bodyView)
}

// Show opens the popover at an edge of the anchor. It reports false when the
// anchor is not in a visible window.
func (popover *nativePopover) Show(anchorValue component.NativeView, edge, width, height int) bool {
	anchor, _ := anchorValue.(*nativeView)
	if !anchorPopover(popover.widget, anchor.outer, edge) {
		return false
	}
	if win := nativeWinFromWidget(anchor.outer); win != nil {
		popover.bodyView.window = win
	}
	popover.bodyView.outer.setSizeRequest(max(1, width), max(1, height))
	popover.widget.asPopover().popup()
	return true
}

func (popover *nativePopover) Hide() {
	popover.widget.asPopover().popdown()
}

func (popover *nativePopover) IsShown() bool {
	return popover.widget.isVisible()
}

func (popover *nativePopover) Destroy() {
	popover.isDestroyed = true
	closeNativePopover(popover.widget)
}

// ---- Title bar accessories ----

var accessoryKey = gQuarkFromString(stringPointer("gamekit-accessories"))

// nativeAccessory is a view in the accessory bar of a window.
type nativeAccessory struct {
	bar, widget *gtkWidget
}

// accessoryBar returns the bar under the title bar that holds the accessories
// of a window. It makes the bar for the first accessory.
func accessoryBar(window *gtkWindow) *gtkWidget {
	object := window.asObject()
	if data := gObjectGetQdata(object, accessoryKey); data != nil {
		return (*gtkWidget)(data)
	}

	bar := newGTKCenterBox()
	bar.addCSSClass("toolbar")
	bar.asCenterBox().setStartWidget(newGTKBox(gtkOrientationHorizontal, 6))
	bar.asCenterBox().setCenterWidget(newGTKBox(gtkOrientationHorizontal, 6))
	bar.asCenterBox().setEndWidget(newGTKBox(gtkOrientationHorizontal, 6))
	windowChrome(window, true).append(bar)
	bar.setVisible(false)
	gObjectSetQdataFull(object, accessoryKey, unsafe.Pointer(bar), nil)
	return bar
}

// updateAccessoryBar shows the bar while it has an accessory.
func updateAccessoryBar(bar *gtkWidget) {
	box := bar.asCenterBox()
	hasAccessory := box.startWidget().firstChild() != nil || box.centerWidget().firstChild() != nil ||
		box.endWidget().firstChild() != nil
	bar.setVisible(hasAccessory)
}

// AddTitleAccessory puts a view into the accessory bar. Alignment 1 is the
// start of the bar, 3 the end, and another value the center. It returns nil
// for a window without a title bar.
func (win *nativeWindow) AddTitleAccessory(viewValue component.NativeView, alignment, width, height int) component.NativeAccessory {
	view, _ := viewValue.(*nativeView)
	if win.borderless {
		return nil
	}
	bar := accessoryBar(win.gtkWindow())
	box := bar.asCenterBox()
	part := box.centerWidget()
	switch alignment {
	case 1:
		part = box.startWidget()
	case 3:
		part = box.endWidget()
	}

	widget := view.outer
	removeNativeWidget(widget)
	widget.setSizeRequest(max(1, width), max(1, height))
	widget.setChildVisible(true)
	part.asBox().append(widget)
	updateAccessoryBar(bar)
	objectRef(widget)
	return componentAccessory(&nativeAccessory{bar: bar, widget: widget})
}

func (accessory *nativeAccessory) Remove() {
	removeNativeWidget(accessory.widget)
	updateAccessoryBar(accessory.bar)
	objectUnref(accessory.widget)
}
