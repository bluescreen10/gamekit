//go:build linux && cgo

package gtk

import (
	"errors"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// windowChrome returns the box above or below the content of a window. The
// menu bar, the toolbars and the accessory bar go into the top box.
func windowChrome(window *gtkWindow, isTop bool) *gtkBox {
	column := window.child().asOverlay().child()
	if isTop {
		return column.firstChild().asBox()
	}
	return column.lastChild().asBox()
}

// ---- Menu bars ----

// nativeMenuBar is a GtkPopoverMenuBar at the top of a window.
type nativeMenuBar struct {
	win    *nativeWindow
	model  *gMenu
	widget *gtkWidget
	// controller makes the shortcuts of the menus work in the whole window.
	controller *gtkEventController
	menus      []*nativeMenu
}

// NewMenuBar makes the menu bar of a window. It returns nil when a menu is in
// the bar two times, or already belongs to a menu bar.
func (win *nativeWindow) NewMenuBar(menus []component.BarMenu) component.NativeMenuBar {
	bar := &nativeMenuBar{win: win, menus: make([]*nativeMenu, len(menus))}
	for i, entry := range menus {
		menu, _ := entry.Menu.(*nativeMenu)
		if menu == nil || menu.bar != nil {
			return nil
		}
		for _, previous := range bar.menus[:i] {
			if previous == menu {
				return nil
			}
		}
		bar.menus[i] = menu
	}

	bar.model = newGMenu()
	shortcuts := newGListStore(gListModelGetType())
	for i, menu := range bar.menus {
		bar.model.appendSubmenu(menus[i].Title, menu.model.asMenuModel())
		menu.bar = bar
		win.widget.insertActionGroup(menu.prefix, menu.actions.asActionGroup())
		gListStoreAppend(shortcuts, unsafe.Pointer(menu.shortcuts))
	}

	bar.widget = gtkPopoverMenuBarNewFromModel(bar.model.asMenuModel())
	objectRefSink(bar.widget)
	top := windowChrome(win.gtkWindow(), true)
	top.append(bar.widget)
	top.reorderChildAfter(bar.widget, nil)

	// One model of the shortcuts of all menus follows the changes of each
	// menu.
	flattened := newGTKFlattenListModel(shortcuts.asListModel())
	bar.controller = newGTKShortcutControllerForModel(flattened.asListModel())
	objectRef(bar.controller)
	bar.controller.asShortcutController().setScope(gtkShortcutScopeGlobal)
	win.widget.addController(bar.controller)
	return componentMenuBar(bar)
}

// Install shows the menu bar.
func (bar *nativeMenuBar) Install() {
	bar.widget.setVisible(true)
}

func (bar *nativeMenuBar) Destroy() {
	if !bar.win.destroyed {
		bar.win.widget.removeController(bar.controller)
		for _, menu := range bar.menus {
			bar.win.widget.insertActionGroup(menu.prefix, nil)
		}
	}
	if parent := bar.widget.parent(); parent != nil {
		parent.asBox().remove(bar.widget)
	}
	for _, menu := range bar.menus {
		menu.bar = nil
	}
	objectUnref(bar.controller)
	objectUnref(bar.widget)
	objectUnref(bar.model)
}

// ---- Toolbars ----

// The kinds of toolbar items.
const (
	toolAction = iota
	toolSeparator
	toolSpace
	toolFlexibleSpace
)

// toolItem is an item of a toolbar. The toolbar takes the reference of the
// icon.
type toolItem struct {
	kind    int
	id      string
	label   string
	icon    *gdkPaintable
	enabled bool
}

// toolbarIconSize is the size of the icons of a toolbar in pixels.
const toolbarIconSize = 16

// toolItems returns the items of a toolbar for its ui items and the actions
// that they name.
func toolItems(items []ui.ToolbarItem, actions []ui.Action) ([]toolItem, error) {
	byID := map[string]ui.Action{}
	for _, action := range actions {
		byID[action.ID] = action
	}
	tools := make([]toolItem, len(items))
	for i, item := range items {
		switch {
		case item.Separator:
			tools[i] = toolItem{kind: toolSeparator}
		case item.Space:
			tools[i] = toolItem{kind: toolSpace}
		case item.FlexibleSpace:
			tools[i] = toolItem{kind: toolFlexibleSpace}
		default:
			action, ok := byID[item.ActionID]
			if !ok {
				return nil, errors.New("ui: toolbar item names an unknown action " + item.ActionID)
			}
			icon := action.Icon
			if icon.IsZero() {
				icon = ui.IconSource{SystemName: "circle"}
			}
			tools[i] = toolItem{
				kind:    toolAction,
				id:      action.ID,
				label:   action.Text,
				icon:    nativeIcon(icon, toolbarIconSize),
				enabled: action.Enabled,
			}
		}
	}
	return tools, nil
}

// nativeToolbar is a row of buttons in the top chrome of a window.
type nativeToolbar struct {
	receiver component.EventReceiver
	widget   *gtkWidget
	buttons  map[string]*gtkWidget
}

// newToolButton makes the button of an action: an icon over a label.
func (bar *nativeToolbar) newToolButton(tool toolItem, showsLabels bool) *gtkWidget {
	button := newGTKButton()
	button.addCSSClass("flat")
	content := newGTKBox(gtkOrientationVertical, 2)
	if tool.icon != nil {
		image := newGTKImageFromPaintable(tool.icon)
		image.asImage().setPixelSize(toolbarIconSize)
		content.asBox().append(image)
		objectUnref(tool.icon)
	}
	if showsLabels {
		label := newGTKLabel(tool.label)
		label.addCSSClass("caption")
		content.asBox().append(label)
	}
	button.asButton().setChild(content)
	button.setTooltipText(tool.label)
	button.setSensitive(tool.enabled)

	connectNativeSignal(button, "clicked", func() {
		component.Send(bar.receiver, component.ActionEvent{ID: tool.id})
	})
	bar.buttons[tool.id] = button
	return button
}

// NewToolbar adds a toolbar to the top of a window. The receiver gets an
// actionEvent when the user clicks a button.
func (platform) NewToolbar(receiver component.EventReceiver, winValue component.NativeWindow, items []ui.ToolbarItem, actions []ui.Action,
	showsLabels bool) (component.NativeToolbar, error) {
	win, _ := winValue.(*nativeWindow)
	tools, err := toolItems(items, actions)
	if err != nil {
		return nil, err
	}
	bar := &nativeToolbar{
		receiver: receiver,
		widget:   newGTKBox(gtkOrientationHorizontal, 4),
		buttons:  make(map[string]*gtkWidget),
	}
	objectRefSink(bar.widget)
	bar.widget.addCSSClass("toolbar")

	for _, tool := range tools {
		var child *gtkWidget
		switch tool.kind {
		case toolSeparator:
			child = gtkSeparatorNew(gtkOrientationVertical)
		case toolSpace:
			child = newGTKBox(gtkOrientationHorizontal, 0)
			child.setSizeRequest(12, -1)
		case toolFlexibleSpace:
			child = newGTKBox(gtkOrientationHorizontal, 0)
			child.setHexpand(true)
		default:
			child = bar.newToolButton(tool, showsLabels)
		}
		bar.widget.asBox().append(child)
	}
	windowChrome(win.gtkWindow(), true).append(bar.widget)
	return componentToolbar(bar), nil
}

func (bar *nativeToolbar) SetEnabled(actionID string, isEnabled bool) {
	if button := bar.buttons[actionID]; button != nil {
		button.setSensitive(isEnabled)
	}
}

func (bar *nativeToolbar) Destroy() {
	bar.receiver = nil
	if parent := bar.widget.parent(); parent != nil {
		parent.asBox().remove(bar.widget)
	}
	objectUnref(bar.widget)
}

// ---- Status bars ----

func (win *nativeWindow) NewStatusBar(text string) component.NativeView {
	bar := boxWithRole(gtkOrientationHorizontal, 0, gtkAccessibleRoleStatus)
	bar.addCSSClass("gk-status-bar")
	setNativeCSS("box.gk-status-bar",
		"border-top: 1px solid alpha(currentColor, 0.15); padding: 2px 8px; min-height: 18px;")

	label := newGTKLabel(text)
	label.asLabel().setXalign(0)
	label.asLabel().setEllipsize(pangoEllipsizeEnd)
	label.setHexpand(true)
	label.addCSSClass("dim-label")
	label.addCSSClass("caption")
	bar.asBox().append(label)
	return componentView(newView(win, bar, label, kindStatusBar))
}

func (view *nativeView) SetStatus(text string) {
	view.control.asLabel().setText(text)
}

// ---- Command bars ----

// commandBarSpacing is the distance between the buttons of a command bar.
const commandBarSpacing = 4

// commandBarState is the state of a command bar: a row of buttons, and a menu
// button that holds the actions that do not fit.
type commandBarState struct {
	view           *nativeView
	overflow, list *gtkWidget
	// buttons are the buttons in the bar, and items are the same actions in
	// the overflow list. Each action shows in one of the two places.
	buttons, items []*gtkWidget
	// width and height are the size that shows all buttons.
	width, height int
}

func (bar *commandBarState) preferredNative() (int, int) {
	return bar.width, bar.height
}

func (win *nativeWindow) NewCommandBar() component.NativeView {
	widget := createNativeLayout(gtkAccessibleRoleToolbar)
	bar := &commandBarState{overflow: newGTKMenuButton(), list: newGTKBox(gtkOrientationVertical, 0)}
	bar.overflow.asMenuButton().setIconName("view-more-symbolic")
	bar.overflow.addCSSClass("flat")
	setAccessibleText(bar.overflow, gtkAccessiblePropertyLabel, "More")
	popover := newGTKPopover()
	popover.asPopover().setChild(bar.list)
	bar.overflow.asMenuButton().setPopover(popover)
	bar.overflow.setParent(widget)
	moveNativeWidget(bar.overflow, 0, 0, 0, 0)

	bar.view = newView(win, widget, nil, kindCommandBar)
	bar.view.state = bar
	layoutState(widget).allocate = bar.arrange
	return componentView(bar.view)
}

// arrange places the buttons that fit in the width, and shows the other
// actions in the overflow list. A frame of no size hides a widget.
func (bar *commandBarState) arrange(width, height int) {
	overflowWidth, overflowHeight := preferredWidgetSize(bar.overflow)
	x := 0
	isOverflowing := false
	for i, button := range bar.buttons {
		buttonWidth, buttonHeight := preferredWidgetSize(button)
		// Each button but the last one leaves room for the overflow button.
		reserved := 0
		if i < len(bar.buttons)-1 {
			reserved = overflowWidth + commandBarSpacing
		}
		if isOverflowing || x+buttonWidth+reserved > width {
			isOverflowing = true
			moveNativeWidget(button, 0, 0, 0, 0)
			bar.items[i].setVisible(true)
			continue
		}
		bar.items[i].setVisible(false)
		moveNativeWidget(button, x, (height-buttonHeight)/2, buttonWidth, buttonHeight)
		x += buttonWidth + commandBarSpacing
	}

	if isOverflowing {
		moveNativeWidget(bar.overflow, min(x, width-overflowWidth), (height-overflowHeight)/2,
			overflowWidth, overflowHeight)
	} else {
		moveNativeWidget(bar.overflow, 0, 0, 0, 0)
	}
}

// newActionButton makes the button of an action for the bar, or for the
// overflow list. A compact bar shows only the icon of an action that has one.
func (bar *commandBarState) newActionButton(action ui.Action, icon *gdkPaintable, isCompact, isInList bool) *gtkWidget {
	button := newGTKButton()
	if isInList {
		button.addCSSClass("flat")
	}
	row := newGTKBox(gtkOrientationHorizontal, 6)
	if icon != nil {
		image := newGTKImageFromPaintable(icon)
		image.asImage().setPixelSize(16)
		row.asBox().append(image)
	}
	if !isCompact || icon == nil || isInList {
		label := newGTKLabel(action.Text)
		label.asLabel().setXalign(0)
		row.asBox().append(label)
	}
	button.asButton().setChild(row)
	button.setTooltipText(action.Text)
	setAccessibleText(button, gtkAccessiblePropertyLabel, action.Text)
	button.setSensitive(action.Enabled)

	connectNativeSignal(button, "clicked", func() {
		if isInList {
			bar.overflow.asMenuButton().popdown()
		}
		bar.view.send(component.ActionEvent{ID: action.ID})
	})
	return button
}

// SetCommandBarActions replaces the actions of a command bar.
func (view *nativeView) SetCommandBarActions(actions []ui.Action, isCompact bool) {
	bar := view.state.(*commandBarState)
	for _, button := range bar.buttons {
		button.unparent()
	}
	for _, item := range bar.items {
		bar.list.asBox().remove(item)
	}
	bar.buttons, bar.items = nil, nil
	bar.width, bar.height = 0, 0

	for _, action := range actions {
		icon := nativeIcon(action.Icon, 0)
		button := bar.newActionButton(action, icon, isCompact, false)
		item := bar.newActionButton(action, icon, isCompact, true)
		releaseIcon(icon)

		button.insertBefore(view.outer, bar.overflow)
		moveNativeWidget(button, 0, 0, 0, 0)
		bar.buttons = append(bar.buttons, button)
		item.setVisible(false)
		bar.list.asBox().append(item)
		bar.items = append(bar.items, item)

		buttonWidth, buttonHeight := preferredWidgetSize(button)
		bar.width += buttonWidth + commandBarSpacing
		bar.height = max(bar.height, buttonHeight)
	}
	bar.width = max(0, bar.width-commandBarSpacing)
	view.outer.queueAllocate()
}
