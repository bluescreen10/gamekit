//go:build linux && cgo

package gtk

import (
	"fmt"
	"slices"
	"strconv"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// dataRow is an item of a list model. GTK list models hold GObjects, so each
// row has an empty GObject that carries the Go record.
type dataRow struct {
	object *gObject

	id, detail string
	cells      []string
	icon       *gdkPaintable

	// The fields below are for the rows of an outline.
	children    *gListStore
	parent      *dataRow
	hasChildren bool
	isGroup     bool
	// wasRequested is true after the outline asked for the children.
	wasRequested bool
}

var dataRowKey = gQuarkFromString(stringPointer("gamekit-data-row"))

// releaseNative runs when GTK frees the object of the row.
func (row *dataRow) releaseNative() {
	if row.icon != nil {
		objectUnref(row.icon)
	}
	if row.children != nil {
		objectUnref(row.children)
	}
}

// newDataRow makes a row and its object. The row takes the reference of the
// icon. The caller owns the reference of the object.
func newDataRow(id string, icon *gdkPaintable) *dataRow {
	row := &dataRow{object: newGObjectWithProperties(gObjectGetType(), 0, nil, nil), id: id, icon: icon}
	gObjectSetQdataFull(row.object, dataRowKey, newNativeCallback(row), gtkDestroyCallback())
	return row
}

// dataRowOf returns the row of an object of a list model, or nil.
func dataRowOf(object unsafe.Pointer) *dataRow {
	if object == nil {
		return nil
	}
	data := gObjectGetQdata((*gObject)(object), dataRowKey)
	if data == nil {
		return nil
	}
	return nativeCallback(data).(*dataRow)
}

// dataState is the state of a table, a list, an outline or a collection. It has
// a list model, its selection, and the list widget that shows them.
type dataState struct {
	view *nativeView
	list *gtkWidget

	rows      *gListStore
	selection *gtkSelectionModel
	// tree is the model of an outline, which flattens the rows that are
	// expanded.
	tree *gtkTreeListModel
	// nodes are the rows of an outline by identifier.
	nodes map[string]*dataRow

	isList        bool
	selectionMode ui.SelectionMode
}

func (state *dataState) releaseNative() {
	objectUnref(state.selection)
	if state.tree != nil {
		objectUnref(state.tree)
	}
	objectUnref(state.rows)
}

// newDataSelection makes the selection model of a selection mode. The model
// takes a reference of the list model.
func newDataSelection(model *gListModel, mode ui.SelectionMode) *gtkSelectionModel {
	objectRef(model)
	switch mode {
	case ui.SelectionNone:
		return newGTKNoSelection(model).asSelectionModel()
	case ui.SelectionMultiple:
		return newGTKMultiSelection(model).asSelectionModel()
	}
	single := newGTKSingleSelection(model)
	single.setAutoselect(false)
	single.setCanUnselect(true)
	single.setSelected(gtkInvalidListPosition)
	return single.asSelectionModel()
}

// newDataFactory makes a factory that builds the widgets of an item with setup
// and fills them with bind.
func newDataFactory(setup, bind func(*gtkListItem)) *gtkListItemFactory {
	factory := gtkSignalListItemFactoryNew()
	connectNativeArgument(factory, "setup", gtkListItemCallback(), setup)
	connectNativeArgument(factory, "bind", gtkListItemCallback(), bind)
	return factory
}

// nativeEqualSort is the compare function of a sortable column. The table
// does not sort its rows: it reports the column, and the application sorts.
func nativeEqualSort() cInt {
	return 0
}

// finish puts the list widget into a scrolled window and makes the view.
func (state *dataState) finish(win *nativeWindow, list *gtkWidget, kind int, hasFrame bool) *nativeView {
	state.list = list
	outer := newGTKScrolledWindow()
	scroll := outer.asScrolledWindow()
	scroll.setHasFrame(hasFrame)
	scroll.setPolicy(gtkPolicyNever, gtkPolicyAutomatic)
	scroll.setChild(list)

	state.view = newView(win, outer, list, kind)
	state.view.state = state
	connectNativeArgument(state.selection, "selection-changed", gtkSelectionSignalCallback(), func() {
		state.view.send(component.ChangeEvent{})
	})
	return state.view
}

// rowAt returns the row at a position of the model that the list shows.
func (state *dataState) rowAt(position uint) *dataRow {
	if state.tree != nil {
		treeRow := state.tree.row(position)
		if treeRow == nil {
			return nil
		}
		object := treeRow.item()
		row := dataRowOf(object)
		gObjectUnref(object)
		objectUnref(treeRow)
		return row
	}

	object := state.rows.asListModel().item(position)
	if object == nil {
		return nil
	}
	row := dataRowOf(object)
	gObjectUnref(object)
	return row
}

// rowCount returns the number of rows that the list shows.
func (state *dataState) rowCount() uint {
	if state.tree != nil {
		return state.tree.asListModel().nItems()
	}
	return state.rows.asListModel().nItems()
}

func (state *dataState) selectedIDs() []string {
	var ids []string
	for position := range state.rowCount() {
		if !state.selection.isSelected(position) {
			continue
		}
		if row := state.rowAt(position); row != nil {
			ids = append(ids, row.id)
		}
	}
	return ids
}

// selectIDs selects the rows with the identifiers. A single selection takes
// the first one. It sends no event.
func (state *dataState) selectIDs(ids []string) {
	state.view.suppress++
	defer func() {
		state.view.suppress--
	}()

	// A row of an outline is in the model only while its parents are
	// expanded.
	if state.tree != nil {
		for _, id := range ids {
			if treeRow, _ := state.reveal(id); treeRow != nil {
				objectUnref(treeRow)
			}
		}
	}

	var positions []uint
	for position := range state.rowCount() {
		if row := state.rowAt(position); row != nil && slices.Contains(ids, row.id) {
			positions = append(positions, position)
		}
	}

	switch state.selectionMode {
	case ui.SelectionSingle:
		selected := gtkInvalidListPosition
		if len(positions) > 0 {
			selected = positions[0]
		}
		state.selection.asSingleSelection().setSelected(selected)
	case ui.SelectionMultiple:
		selected := newGTKBitsetEmpty()
		for _, position := range positions {
			selected.add(position)
		}
		mask := newGTKBitsetRange(0, state.rowCount())
		state.selection.setSelection(selected, mask)
		mask.unref()
		selected.unref()
	}
}

// ---- Tables and lists ----

// cellFactory makes the factory of the cells of a column: an icon, a text and
// a detail. Only a list shows the icon and the detail.
func (state *dataState) cellFactory(column int) *gtkListItemFactory {
	return newDataFactory(func(item *gtkListItem) {
		box := newGTKBox(gtkOrientationHorizontal, 6)
		image := newGTKImage()
		image.asImage().setPixelSize(16)
		text := newGTKLabel("")
		text.asLabel().setXalign(0)
		text.asLabel().setEllipsize(pangoEllipsizeEnd)
		detail := newGTKLabel("")
		detail.asLabel().setXalign(0)
		detail.addCSSClass("dim-label")
		detail.setHexpand(true)
		for _, child := range []*gtkWidget{image, text, detail} {
			box.asBox().append(child)
		}
		image.setVisible(state.isList)
		detail.setVisible(state.isList)
		item.setChild(box)
	}, func(item *gtkListItem) {
		row := dataRowOf(item.item())
		if row == nil {
			return
		}
		image := item.child().firstChild()
		text := image.nextSibling()
		detail := text.nextSibling()

		value := ""
		if column < len(row.cells) {
			value = row.cells[column]
		}
		text.asLabel().setText(value)
		detail.asLabel().setText(row.detail)
		image.asImage().setFromPaintable(row.icon)
		detail.setVisible(row.detail != "")
	})
}

// newColumnView makes the widget of a table with columns. It reports the
// column that the user sorts by.
func (state *dataState) newColumnView(columns []ui.TableColumn) *gtkWidget {
	widget := newGTKColumnView(state.selection)
	columnView := widget.asColumnView()
	columnView.setShowRowSeparators(false)
	columnView.setReorderable(false)

	for i, description := range columns {
		column := newGTKColumnViewColumn(description.Title, state.cellFactory(i))
		column.setId(description.ID)
		column.setResizable(true)
		if description.Width > 0 {
			column.setFixedWidth(description.Width)
		} else {
			column.setExpand(true)
		}
		if description.Sortable {
			sorter := gtkCustomSorterNew(gtkEqualSortCallback(), nil, nil)
			column.setSorter(sorter.asSorter())
			objectUnref(sorter)
		}
		columnView.appendColumn(column)
		objectUnref(column)
	}

	sorter := columnView.sorter()
	connectNativeArgument(sorter, "changed", gtkIntSignalCallback(), func() {
		columnSorter := sorter.asColumnViewSorter()
		if column := columnSorter.primarySortColumn(); column != nil {
			state.view.send(component.SortEvent{
				Column:    column.id(),
				Ascending: columnSorter.primarySortOrder() == gtkSortAscending,
			})
		}
	})
	return widget
}

// NewTable makes a list of items, or a table with a header and columns.
func (win *nativeWindow) NewTable(isList bool, columns []ui.TableColumn, selection ui.SelectionMode) component.NativeView {
	state := &dataState{rows: newGListStore(gObjectGetType()), isList: isList, selectionMode: selection}
	state.selection = newDataSelection(state.rows.asListModel(), selection)
	// The list widget takes one reference of the selection, and the state
	// keeps the other.
	objectRef(state.selection)

	var list *gtkWidget
	if isList {
		list = newGTKListView(state.selection, state.cellFactory(0))
		list.asListView().setSingleClickActivate(false)
	} else {
		list = state.newColumnView(columns)
	}
	view := state.finish(win, list, kindTable, true)

	connectNativeArgument(list, "activate", gtkUIntSignalCallback(), func(position uint32) {
		if row := state.rowAt(uint(position)); row != nil {
			view.send(component.ActivateEvent{ID: row.id})
		}
	})
	return componentView(view)
}

// replaceRows puts rows into a list store in place of its items. It sends no
// event.
func (state *dataState) replaceRows(store *gListStore, rows []*dataRow) {
	objects := make([]unsafe.Pointer, len(rows))
	for i, row := range rows {
		objects[i] = unsafe.Pointer(row.object)
	}
	state.view.suppress++
	store.splice(0, store.asListModel().nItems(), unsafe.SliceData(objects), uint(len(objects)))
	state.view.suppress--

	// The store has its own references now.
	for _, object := range objects {
		gObjectUnref(object)
	}
}

// SetRows replaces the rows of a table or a list.
func (view *nativeView) SetRows(rows []component.TableRow) {
	state := view.state.(*dataState)
	dataRows := make([]*dataRow, len(rows))
	for i, row := range rows {
		dataRows[i] = newDataRow(row.ID, nativeIcon(row.Icon, 16))
		dataRows[i].cells, dataRows[i].detail = row.Cells, row.Detail
	}
	state.replaceRows(state.rows, dataRows)
}

func (view *nativeView) SelectedRows() []string {
	return view.state.(*dataState).selectedIDs()
}

func (view *nativeView) SelectRows(ids []string) {
	view.state.(*dataState).selectIDs(ids)
}

// ScrollToRow makes a row visible. It reports false for an unknown row.
func (view *nativeView) ScrollToRow(id string) bool {
	state := view.state.(*dataState)
	for position := range state.rowCount() {
		if row := state.rowAt(position); row == nil || row.id != id {
			continue
		}
		if state.isList {
			state.list.asListView().scrollTo(position, 0, nil)
		} else {
			state.list.asColumnView().scrollTo(position, nil, 0, nil)
		}
		return true
	}
	return false
}

// ---- Outlines ----

// outlineChildren is the function that the tree model calls for the children
// of a row. It returns nil for a row that cannot expand. For a row whose
// children are not loaded, it reports an expand event so that the application
// loads them.
func (state *dataState) outlineChildren(object unsafe.Pointer) *gListModel {
	row := dataRowOf(object)
	if row == nil {
		return nil
	}
	isEmpty := row.children.asListModel().nItems() == 0
	if !row.hasChildren && isEmpty {
		return nil
	}
	if row.hasChildren && !row.wasRequested && isEmpty {
		row.wasRequested = true
		state.view.send(component.ExpandEvent{ID: row.id, Expanded: true})
	}
	objectRef(row.children)
	return row.children.asListModel()
}

// outlineFactory makes the factory of the rows of an outline: an expander
// with an icon, a text and a badge.
func outlineFactory(isNavigation bool) *gtkListItemFactory {
	return newDataFactory(func(item *gtkListItem) {
		expander := newGTKTreeExpander()
		box := newGTKBox(gtkOrientationHorizontal, 6)
		image := newGTKImage()
		image.asImage().setPixelSize(16)
		text := newGTKLabel("")
		text.asLabel().setXalign(0)
		text.asLabel().setEllipsize(pangoEllipsizeEnd)
		text.setHexpand(true)
		badge := newGTKLabel("")
		badge.addCSSClass("dim-label")
		for _, child := range []*gtkWidget{image, text, badge} {
			box.asBox().append(child)
		}
		expander.asTreeExpander().setChild(box)
		item.setChild(expander)
	}, func(item *gtkListItem) {
		treeRow := (*gtkTreeListRow)(item.item())
		object := treeRow.item()
		defer gObjectUnref(object)
		row := dataRowOf(object)
		if row == nil {
			return
		}
		expander := item.child().asTreeExpander()
		expander.setListRow(treeRow)
		image := expander.child().firstChild()
		text := image.nextSibling()
		badge := text.nextSibling()

		text.asLabel().setText(row.cells[0])
		badge.asLabel().setText(row.detail)
		badge.setVisible(row.detail != "")
		image.asImage().setFromPaintable(row.icon)
		image.setVisible(row.icon != nil && !row.isGroup)

		// A group is a heading that the user cannot select.
		for _, class := range []string{"heading", "dim-label"} {
			if row.isGroup {
				text.addCSSClass(class)
			} else {
				text.removeCSSClass(class)
			}
		}
		item.setSelectable(!row.isGroup)
		expander.setHideExpander(isNavigation && row.isGroup)
	})
}

// NewOutline makes a tree of rows. A navigation outline is a sidebar whose
// rows start expanded.
func (win *nativeWindow) NewOutline(isNavigation, isMultiple bool) component.NativeView {
	state := &dataState{
		rows:          newGListStore(gObjectGetType()),
		nodes:         make(map[string]*dataRow),
		selectionMode: ui.SelectionSingle,
	}
	if isMultiple {
		state.selectionMode = ui.SelectionMultiple
	}

	// The tree model takes one reference of the rows, and the state keeps
	// the other.
	objectRef(state.rows)
	state.tree = gtkTreeListModelNew(state.rows.asListModel(), 0, nativeBool(isNavigation), gtkTreeChildrenCallback(),
		newNativeCallback(state.outlineChildren), gtkDestroyCallback())
	state.selection = newDataSelection(state.tree.asListModel(), state.selectionMode)
	objectRef(state.selection)

	list := newGTKListView(state.selection, outlineFactory(isNavigation))
	if isNavigation {
		list.addCSSClass("navigation-sidebar")
	}
	return componentView(state.finish(win, list, kindOutline, !isNavigation))
}

// forgetNodes removes the rows under owner from the nodes. A nil owner
// removes all rows.
func (state *dataState) forgetNodes(owner *dataRow) {
	for id, row := range state.nodes {
		if owner == nil {
			delete(state.nodes, id)
			continue
		}
		for ancestor := row.parent; ancestor != nil; ancestor = ancestor.parent {
			if ancestor == owner {
				delete(state.nodes, id)
				break
			}
		}
	}
}

// SetOutlineNodes replaces the children of the row with the identifier parent,
// or the top rows for a nil parent. The nodes are in the order of the tree,
// each with its depth below the parent.
func (view *nativeView) SetOutlineNodes(parent *string, nodes []component.OutlineNode) {
	state := view.state.(*dataState)
	target := state.rows
	var owner *dataRow
	if parent != nil {
		owner = state.nodes[*parent]
		if owner == nil {
			return
		}
		target = owner.children
		owner.wasRequested = true
		owner.hasChildren = len(nodes) > 0
	}
	state.forgetNodes(owner)

	// ancestors are the rows from the top row to the row before, one for
	// each depth.
	var roots, ancestors []*dataRow
	for _, node := range nodes {
		row := newDataRow(node.ID, nativeIcon(node.Icon, 16))
		row.cells, row.detail = []string{node.Text}, node.Badge
		row.children = newGListStore(gObjectGetType())
		row.hasChildren, row.isGroup = node.HasChildren, node.Group

		ancestors = ancestors[:min(len(ancestors), node.Depth)]
		if len(ancestors) == 0 {
			row.parent = owner
			roots = append(roots, row)
		} else {
			row.parent = ancestors[len(ancestors)-1]
			gListStoreAppend(row.parent.children, unsafe.Pointer(row.object))
			objectUnref(row.object)
		}
		state.nodes[row.id] = row
		ancestors = append(ancestors, row)
	}
	state.replaceRows(target, roots)
}

// findTreeRow returns the row of the tree model for a row that the list
// shows, and its position. The caller owns the reference of the result.
func (state *dataState) findTreeRow(target *dataRow) (*gtkTreeListRow, uint) {
	for position := range state.rowCount() {
		treeRow := state.tree.row(position)
		object := treeRow.item()
		isTarget := dataRowOf(object) == target
		gObjectUnref(object)
		if isTarget {
			return treeRow, position
		}
		objectUnref(treeRow)
	}
	return nil, 0
}

// reveal expands the parents of a row, from the top, and returns the row of
// the tree model as findTreeRow does.
func (state *dataState) reveal(id string) (*gtkTreeListRow, uint) {
	target := state.nodes[id]
	if target == nil {
		return nil, 0
	}
	var parents []*dataRow
	for parent := target.parent; parent != nil; parent = parent.parent {
		parents = append(parents, parent)
	}
	for _, parent := range slices.Backward(parents) {
		if treeRow, _ := state.findTreeRow(parent); treeRow != nil {
			treeRow.setExpanded(true)
			objectUnref(treeRow)
		}
	}
	return state.findTreeRow(target)
}

func (view *nativeView) SelectedOutlineItems() []string {
	return view.state.(*dataState).selectedIDs()
}

func (view *nativeView) SelectOutlineItems(ids []string) {
	view.state.(*dataState).selectIDs(ids)
}

func (view *nativeView) IsOutlineItemExpanded(id string) bool {
	state := view.state.(*dataState)
	treeRow, _ := state.findTreeRow(state.nodes[id])
	if treeRow == nil {
		return false
	}
	defer objectUnref(treeRow)
	return treeRow.isExpanded()
}

// SetOutlineItemExpanded expands or collapses a row, and expands its parents.
// It reports false for an unknown row.
func (view *nativeView) SetOutlineItemExpanded(id string, isExpanded bool) bool {
	state := view.state.(*dataState)
	if state.nodes[id] == nil {
		return false
	}
	if treeRow, _ := state.reveal(id); treeRow != nil {
		treeRow.setExpanded(isExpanded)
		objectUnref(treeRow)
	}
	return true
}

// ---- Collections ----

// NewCollection makes a grid of items that have a picture and a text. A size
// of 0 is 96 pixels.
func (win *nativeWindow) NewCollection(itemWidth, itemHeight int, selection ui.SelectionMode) component.NativeView {
	state := &dataState{rows: newGListStore(gObjectGetType()), selectionMode: selection}
	state.selection = newDataSelection(state.rows.asListModel(), selection)
	objectRef(state.selection)
	if itemWidth <= 0 {
		itemWidth = 96
	}
	if itemHeight <= 0 {
		itemHeight = 96
	}

	factory := newDataFactory(func(item *gtkListItem) {
		box := newGTKBox(gtkOrientationVertical, 2)
		box.setSizeRequest(itemWidth, itemHeight)
		picture := newGTKPicture()
		picture.asPicture().setContentFit(gtkContentFitContain)
		picture.setVexpand(true)
		text := newGTKLabel("")
		text.asLabel().setEllipsize(pangoEllipsizeEnd)
		box.asBox().append(picture)
		box.asBox().append(text)
		item.setChild(box)
	}, func(item *gtkListItem) {
		row := dataRowOf(item.item())
		if row == nil {
			return
		}
		picture := item.child().firstChild()
		picture.nextSibling().asLabel().setText(row.cells[0])
		picture.asPicture().setPaintable(row.icon)
	})
	grid := newGTKGridView(state.selection, factory)
	grid.asGridView().setMaxColumns(64)
	return componentView(state.finish(win, grid, kindCollection, false))
}

func (view *nativeView) SetCollectionItems(items []ui.CollectionItem) {
	state := view.state.(*dataState)
	rows := make([]*dataRow, len(items))
	for i, item := range items {
		rows[i] = newDataRow(item.ID, nativeIcon(ui.IconSource{Image: item.Image}, 0))
		rows[i].cells = []string{item.Text}
	}
	state.replaceRows(state.rows, rows)
}

func (view *nativeView) SelectedCollectionItems() []string {
	return view.state.(*dataState).selectedIDs()
}

func (view *nativeView) SelectCollectionItems(ids []string) {
	view.state.(*dataState).selectIDs(ids)
}

// ---- Breadcrumbs ----

func (win *nativeWindow) NewBreadcrumbs() component.NativeView {
	box := boxWithRole(gtkOrientationHorizontal, 2, gtkAccessibleRoleNavigation)
	setAccessibleText(box, gtkAccessiblePropertyLabel, "Breadcrumbs")
	return componentView(newView(win, box, nil, kindBreadcrumbs))
}

// clearNativeBox removes the children of a box.
func clearNativeBox(box *gtkWidget) {
	for child := box.firstChild(); child != nil; child = box.firstChild() {
		box.asBox().remove(child)
	}
}

// SetBreadcrumbs shows one button for each title, with an arrow between them.
// The last one is the current place.
func (view *nativeView) SetBreadcrumbs(titles []string) {
	box := view.outer
	clearNativeBox(box)
	for i, title := range titles {
		if i > 0 {
			separator := newGTKImageFromIconName("go-next-symbolic")
			separator.addCSSClass("dim-label")
			box.asBox().append(separator)
		}
		button := newGTKButtonWithLabel(title)
		button.addCSSClass("flat")
		if i == len(titles)-1 {
			setAccessibleBoolState(button, gtkAccessibleStateSelected, true)
		}
		connectNativeSignal(button, "clicked", func() {
			view.send(component.ActivateEvent{Index: i})
		})
		box.asBox().append(button)
	}
}

// ---- Pagination ----

// paginationState is the state of a pagination control, which GTK does not
// have. It has a previous and a next button around the page buttons. In the
// compact form, the buttons are around a text.
type paginationState struct {
	view *nativeView

	previous, next, label, pages *gtkWidget
	count, selected              int
	isCompact                    bool
	// isUpdating is true while the backend makes the page buttons.
	isUpdating bool
	// pendingChoice is the idle source that selects a page, or 0.
	pendingChoice cUint
}

// maximumPageButtons is the number of page buttons that show at most.
const maximumPageButtons = 7

func (state *paginationState) releaseNative() {
	if state.pendingChoice != 0 {
		gSourceRemove(state.pendingChoice)
	}
}

// choose selects a page for the user and reports it.
func (state *paginationState) choose(page int) {
	page = max(0, min(state.count-1, page))
	if page == state.selected {
		return
	}
	state.selected = page
	state.update()
	state.view.send(component.PageChangeEvent{Page: page})
}

// chooseLater selects a page after the signal handler returns. update removes
// the button that sent the signal, which GTK does not allow in the handler.
func (state *paginationState) chooseLater(page int) {
	if state.pendingChoice != 0 {
		gSourceRemove(state.pendingChoice)
	}
	state.pendingChoice = gIdleAddFull(200, gtkSourceCallback(), newNativeCallback(func() bool {
		state.pendingChoice = 0
		state.choose(page)
		return false
	}), gtkDestroyCallback())
}

// update shows the selected page: the text, or page buttons around the
// selected page.
func (state *paginationState) update() {
	state.isUpdating = true
	defer func() {
		state.isUpdating = false
	}()

	state.previous.setSensitive(state.selected > 0)
	state.next.setSensitive(state.selected+1 < state.count)
	text := fmt.Sprintf("Page %d of %d", state.selected+1, state.count)
	state.label.asLabel().setText(text)
	state.label.setVisible(state.isCompact)
	state.pages.setVisible(!state.isCompact)
	setAccessibleText(state.view.outer, gtkAccessiblePropertyValueText, text)

	clearNativeBox(state.pages)
	if state.isCompact {
		return
	}
	visible := min(state.count, maximumPageButtons)
	first := max(0, min(state.selected-visible/2, state.count-visible))
	var group *gtkToggleButton
	for page := first; page < first+visible; page++ {
		button := newGTKToggleButtonWithLabel(strconv.Itoa(page + 1))
		toggle := button.asToggleButton()
		if group == nil {
			group = toggle
		} else {
			toggle.setGroup(group)
		}
		toggle.setActive(page == state.selected)
		connectNativeSignal(button, "toggled", func() {
			if !state.isUpdating && toggle.isActive() {
				state.chooseLater(page)
			}
		})
		state.pages.asBox().append(button)
	}
}

func (win *nativeWindow) NewPagination(count, selected int, isCompact bool) component.NativeView {
	box := boxWithRole(gtkOrientationHorizontal, 6, gtkAccessibleRoleGroup)
	state := &paginationState{
		previous:  newGTKButtonFromIconName("go-previous-symbolic"),
		next:      newGTKButtonFromIconName("go-next-symbolic"),
		label:     newGTKLabel(""),
		pages:     newGTKBox(gtkOrientationHorizontal, 0),
		count:     max(1, count),
		isCompact: isCompact,
	}
	state.selected = max(0, min(selected, state.count-1))
	setAccessibleText(box, gtkAccessiblePropertyLabel, "Pagination")
	setAccessibleText(state.previous, gtkAccessiblePropertyLabel, "Previous page")
	setAccessibleText(state.next, gtkAccessiblePropertyLabel, "Next page")
	state.pages.addCSSClass("linked")

	middle := newGTKCenterBox()
	middle.setHexpand(true)
	center := newGTKBox(gtkOrientationHorizontal, 0)
	center.asBox().append(state.label)
	center.asBox().append(state.pages)
	middle.asCenterBox().setCenterWidget(center)
	for _, child := range []*gtkWidget{state.previous, middle, state.next} {
		box.asBox().append(child)
	}

	state.view = newView(win, box, nil, kindPagination)
	state.view.state = state
	connectNativeSignal(state.previous, "clicked", func() {
		state.choose(state.selected - 1)
	})
	connectNativeSignal(state.next, "clicked", func() {
		state.choose(state.selected + 1)
	})
	state.update()
	return componentView(state.view)
}

// SetPagination sets the number of pages and the selected page. It sends no
// event.
func (view *nativeView) SetPagination(count, selected int) {
	state := view.state.(*paginationState)
	state.count = max(1, count)
	state.selected = max(0, min(selected, state.count-1))
	state.update()
}
