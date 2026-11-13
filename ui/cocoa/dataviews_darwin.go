//go:build darwin && cgo

package cocoa

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// The views below show data: tables and lists, outlines, collections,
// breadcrumbs and pagination. Each one is a view class that Go defines, with
// its state in Go: the class is the data source and the delegate of the
// AppKit view in it.

// nsNotFound is NSNotFound, which AppKit returns for no index.
const nsNotFound = math.MaxInt

// ---- Auto Layout ----

// anchor returns an anchor of a view, such as leadingAnchor.
func anchor(view nsView, name string) id {
	return id(sendO(view.id, selector(name)))
}

// equalAnchors returns the constraint that an anchor equals another plus a
// constant.
func equalAnchors(first, second id, constant float64) id {
	return id(sendOOD(first, selector("constraintEqualToAnchor:constant:"), uintptr(second), constant))
}

// atLeastAnchor returns the constraint that an anchor is at least another
// plus a constant.
func atLeastAnchor(first, second id, constant float64) id {
	return id(sendOOD(first, selector("constraintGreaterThanOrEqualToAnchor:constant:"), uintptr(second), constant))
}

// equalConstant returns the constraint that a dimension equals a constant.
func equalConstant(dimension id, constant float64) id {
	return id(sendOD(dimension, selector("constraintEqualToConstant:"), constant))
}

// activateConstraints activates layout constraints.
func activateConstraints(constraints ...id) {
	sendVO(classNamed("NSLayoutConstraint"), selector("activateConstraints:"), uintptr(newArray(constraints...).id))
}

// useConstraints makes a view take its frame from constraints.
func useConstraints(view nsView) {
	sendVO(view.id, selector("setTranslatesAutoresizingMaskIntoConstraints:"), 0)
}

// ---- Scroll views and index sets ----

// configureScrollView makes a scroll view scroll vertically with a scroller
// that hides itself, and sets its border.
func configureScrollView(scroll nsView, border int) {
	sendVO(scroll.id, selector("setHasVerticalScroller:"), 1)
	sendVO(scroll.id, selector("setAutohidesScrollers:"), 1)
	sendVO(scroll.id, selector("setBorderType:"), uintptr(border))
}

// Scroll view borders.
const (
	nsNoBorder    = 0
	nsBezelBorder = 2
)

// indexesOf returns the indexes of an NSIndexSet.
func indexesOf(set id) []int {
	var indexes []int
	for index := int(sendO(set, selector("firstIndex"))); index != nsNotFound; {
		indexes = append(indexes, index)
		index = int(sendOO(set, selector("indexGreaterThanIndex:"), uintptr(index)))
	}
	return indexes
}

// newIndexSet returns an autoreleased NSIndexSet of indexes.
func newIndexSet(indexes []int) id {
	set := id(sendO(classNamed("NSMutableIndexSet"), selector("indexSet")))
	for _, index := range indexes {
		sendVO(set, selector("addIndex:"), uintptr(index))
	}
	return set
}

// sendFromScroll reports an event of a data view, unless the view changes
// its data now.
func sendFromScroll(self id, isQuiet bool, event any) {
	if !isQuiet {
		sendFromView(self, event)
	}
}

// newTableCell returns an autoreleased cell with an icon of an icon width and
// a text, which constraints place.
func newTableCell(identifier string, iconWidth float64) nsView {
	cell := newView(classNamed("NSTableCellView"), nsRect{})
	cell.autorelease()
	sendVO(cell.id, selector("setIdentifier:"), uintptr(newString(identifier).id))
	text := labelWithString("")
	text.setLineBreakMode(nsLineBreakByTruncatingTail)
	useConstraints(text.nsView)
	image := newImageView()
	useConstraints(image.nsView)
	cell.addSubview(text.nsView)
	cell.addSubview(image.nsView)
	sendVO(cell.id, selector("setTextField:"), uintptr(text.id))
	sendVO(cell.id, selector("setImageView:"), uintptr(image.id))
	activateConstraints(
		equalAnchors(anchor(image.nsView, "leadingAnchor"), anchor(cell, "leadingAnchor"), 2),
		equalAnchors(anchor(image.nsView, "centerYAnchor"), anchor(cell, "centerYAnchor"), 0),
		equalConstant(anchor(image.nsView, "widthAnchor"), iconWidth),
		equalConstant(anchor(image.nsView, "heightAnchor"), 16),
		equalAnchors(anchor(text.nsView, "leadingAnchor"), anchor(image.nsView, "trailingAnchor"), 4),
		equalAnchors(anchor(text.nsView, "centerYAnchor"), anchor(cell, "centerYAnchor"), 0),
	)
	return cell
}

// cellText returns the text field of a table cell.
func cellText(cell id) nsTextField {
	return nsTextField{nsControl{nsView{nsResponder{nsObject{id(sendO(cell, selector("textField")))}}}}}
}

// cellImage returns the image view of a table cell.
func cellImage(cell id) nsImageView {
	return nsImageView{nsControl{nsView{nsResponder{nsObject{id(sendO(cell, selector("imageView")))}}}}}
}

// ---- Tables and lists ----

// table is the state of GKTable, a scroll view with a table. Each row has an
// identifier, a text per column, and the detail and the icon of a list.
type table struct {
	table   id
	columns []string
	rows    []component.TableRow
	icons   []nsImage
	isList  bool
	isQuiet bool
}

// tableViewClass is GKTableView, a table that activates the selected row for
// Return.
var tableViewClass = sync.OnceValue(func() id {
	return defineClass("GKTableView", "NSTableView", nil,
		method{"keyDown:", "v:o", func(self id, event uintptr) {
			code := sendO(id(event), selector("keyCode"))
			if (code == 36 || code == 76) && int(sendO(self, selector("selectedRow"))) >= 0 {
				sendVO(id(sendO(self, selector("target"))), selector("activate:"), uintptr(self))
				return
			}
			superSendVO(self, classNamed("NSTableView"), selector("keyDown:"), event)
		}},
	)
})

var tableClass = sync.OnceValue(func() id {
	return defineClass("GKTable", "NSScrollView", []string{"NSTableViewDataSource", "NSTableViewDelegate"},
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*table).table)
		}},
		method{"numberOfRowsInTableView:", "o:o", func(self id, _ uintptr) uintptr {
			return uintptr(len(boundObject(self).(*table).rows))
		}},
		method{"tableView:viewForTableColumn:row:", "o:ooo", func(self id, tableView, column, row uintptr) uintptr {
			return uintptr(boundObject(self).(*table).cell(id(tableView), id(column), int(row)))
		}},
		method{"tableViewSelectionDidChange:", "v:o", func(self id, _ uintptr) {
			sendFromScroll(self, boundObject(self).(*table).isQuiet, component.ChangeEvent{})
		}},
		method{"tableView:sortDescriptorsDidChange:", "v:oo", func(self id, tableView, _ uintptr) {
			descriptors := nsArray{nsObject{id(sendO(id(tableView), selector("sortDescriptors")))}}
			sort := descriptors.firstObject()
			if sort == 0 {
				return
			}
			key := nsString{nsObject{id(sendO(sort, selector("key")))}}.goString()
			sendFromView(self, component.SortEvent{Column: key, Ascending: sendB(sort, selector("ascending"))})
		}},
		method{"activate:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*table)
			row := int(sendO(state.table, selector("clickedRow")))
			if row < 0 {
				row = int(sendO(state.table, selector("selectedRow")))
			}
			if row >= 0 && row < len(state.rows) {
				sendFromView(self, component.ActivateEvent{ID: state.rows[row].ID})
			}
		}},
	)
})

// cell returns the cell of a row in a column.
func (state *table) cell(tableView, column id, row int) id {
	identifier, iconWidth := "cell", 0.0
	if state.isList {
		identifier, iconWidth = "list", 16
	}
	cell := id(sendOOO(tableView, selector("makeViewWithIdentifier:owner:"), uintptr(newString(identifier).id), 0))
	if cell == 0 {
		cell = newTableCell(identifier, iconWidth).id
	}
	index := 0
	if column != 0 {
		name := nsString{nsObject{id(sendO(column, selector("identifier")))}}.goString()
		index = max(0, slices.Index(state.columns, name))
	}
	var value, detail string
	var icon nsImage
	if row >= 0 && row < len(state.rows) {
		if index < len(state.rows[row].Cells) {
			value = state.rows[row].Cells[index]
		}
		detail, icon = state.rows[row].Detail, state.icons[row]
	}
	text := cellText(cell)
	if state.isList && detail != "" {
		styled := newMutableAttributedString()
		styled.appendAttributedString(newAttributedString(value, newDictionary(nil, nil)))
		styled.appendAttributedString(newAttributedString("  "+detail, newDictionary(
			[]id{constantString("NSForegroundColorAttributeName").id}, []id{namedColor("secondaryLabelColor").id})))
		text.setAttributedStringValue(styled.nsAttributedString)
	} else {
		text.setStringValue(value)
	}
	cellImage(cell).setImage(icon)
	return cell
}

// tableOf returns the state of a table view, or nil.
func tableOf(view *nativeView) *table {
	state, _ := boundObject(view.object).(*table)
	return state
}

// NewTable makes a list of items, or a table with a header and columns.
func (win *nativeWindow) NewTable(isList bool, columns []ui.TableColumn, selection ui.SelectionMode) component.NativeView {
	defer autoreleasePool()()
	scroll := newView(tableClass(), makeRect(0, 0, 320, 200))
	configureScrollView(scroll, nsBezelBorder)
	state := &table{table: newView(tableViewClass(), nsRect{}).id, isList: isList}
	(nsObject{state.table}).autorelease()
	bindObject(scroll.id, state)
	sendVO(state.table, selector("setUsesAlternatingRowBackgroundColors:"), boolArgument(!isList))
	sendVO(state.table, selector("setAllowsMultipleSelection:"), boolArgument(selection == ui.SelectionMultiple))
	sendVO(state.table, selector("setAllowsEmptySelection:"), 1)
	const (
		nsTableColumnAutoresizingMask    = 1 << 0
		nsTableColumnUserResizingMask    = 1 << 1
		nsUniformColumnAutoresizingStyle = 1
	)
	// NSTableViewSelectionHighlightStyleNone is -1.
	const nsSelectionHighlightStyleNone = ^uintptr(0)
	for _, each := range columns {
		state.columns = append(state.columns, each.ID)
		identifier := newString(each.ID)
		column := id(sendO(classNamed("NSTableColumn"), selector("alloc")))
		column = id(sendOO(column, selector("initWithIdentifier:"), uintptr(identifier.id)))
		(nsObject{column}).autorelease()
		sendVO(column, selector("setTitle:"), uintptr(newString(each.Title).id))
		if each.Width > 0 {
			sendVD(column, selector("setWidth:"), float64(each.Width))
		}
		if each.Sortable {
			sort := sendOOO(classNamed("NSSortDescriptor"), selector("sortDescriptorWithKey:ascending:"),
				uintptr(identifier.id), 1)
			sendVO(column, selector("setSortDescriptorPrototype:"), sort)
		}
		sendVO(column, selector("setResizingMask:"), nsTableColumnUserResizingMask|nsTableColumnAutoresizingMask)
		sendVO(state.table, selector("addTableColumn:"), uintptr(column))
	}
	if isList {
		sendVO(state.table, selector("setHeaderView:"), 0)
		sendVO(state.table, selector("setColumnAutoresizingStyle:"), nsUniformColumnAutoresizingStyle)
	}
	sendVO(state.table, selector("setDataSource:"), uintptr(scroll.id))
	sendVO(state.table, selector("setDelegate:"), uintptr(scroll.id))
	sendVO(state.table, selector("setTarget:"), uintptr(scroll.id))
	sendVO(state.table, selector("setDoubleAction:"), uintptr(selector("activate:")))
	sendVO(scroll.id, selector("setDocumentView:"), uintptr(state.table))
	if selection == ui.SelectionNone {
		sendVO(state.table, selector("setSelectionHighlightStyle:"), nsSelectionHighlightStyleNone)
	}
	return componentView(win.adoptNewView(scroll))
}

// SetRows replaces the rows of a table or a list.
func (view *nativeView) SetRows(rows []component.TableRow) {
	defer autoreleasePool()()
	state := tableOf(view)
	if state == nil {
		return
	}
	icons := make([]nsImage, len(rows))
	for i, row := range rows {
		icons[i] = iconImage(row.Icon, 16)
	}
	old := state.icons
	state.isQuiet = true
	state.rows, state.icons = slices.Clone(rows), icons
	sendV(state.table, selector("reloadData"))
	state.isQuiet = false
	for _, icon := range old {
		if !icon.isNil() {
			icon.release()
		}
	}
}

// SelectedRows returns the identifiers of the selected rows.
func (view *nativeView) SelectedRows() []string {
	state := tableOf(view)
	if state == nil {
		return nil
	}
	var ids []string
	for _, index := range indexesOf(id(sendO(state.table, selector("selectedRowIndexes")))) {
		if index < len(state.rows) {
			ids = append(ids, state.rows[index].ID)
		}
	}
	return ids
}

// SelectRows selects the rows with the identifiers.
func (view *nativeView) SelectRows(ids []string) {
	defer autoreleasePool()()
	state := tableOf(view)
	if state == nil {
		return
	}
	var indexes []int
	for _, identifier := range ids {
		if index := slices.IndexFunc(state.rows, func(row component.TableRow) bool {
			return row.ID == identifier
		}); index >= 0 {
			indexes = append(indexes, index)
		}
	}
	state.isQuiet = true
	sendVOO(state.table, selector("selectRowIndexes:byExtendingSelection:"), uintptr(newIndexSet(indexes)), 0)
	state.isQuiet = false
}

// ScrollToRow makes a row visible. It reports false for an unknown row.
func (view *nativeView) ScrollToRow(identifier string) bool {
	state := tableOf(view)
	if state == nil {
		return false
	}
	index := slices.IndexFunc(state.rows, func(row component.TableRow) bool {
		return row.ID == identifier
	})
	if index < 0 {
		return false
	}
	sendVO(state.table, selector("scrollRowToVisible:"), uintptr(index))
	return true
}

// ---- Outlines ----

// outlineItem is a row of an outline. Its object, a GKOutlineItem, is the
// item of the outline view, which names the row by identity.
type outlineItem struct {
	object      id
	id          string
	text        string
	badge       string
	icon        nsImage
	hasChildren bool
	isGroup     bool
	children    []*outlineItem
}

// release releases the objects of an item and of its children.
func (item *outlineItem) release() {
	for _, child := range item.children {
		child.release()
	}
	if !item.icon.isNil() {
		item.icon.release()
	}
	(nsObject{item.object}).release()
}

// outline is the state of GKOutline, a scroll view with an outline view: a
// tree, or the source list of a navigation.
type outline struct {
	outline      id
	roots        []*outlineItem
	isNavigation bool
	isQuiet      bool
}

var outlineItemClass = sync.OnceValue(func() id {
	return defineClass("GKOutlineItem", "NSObject", nil)
})

// itemOf returns the row of an item of the outline view.
func itemOf(object uintptr) *outlineItem {
	item, _ := boundObject(id(object)).(*outlineItem)
	return item
}

// childrenOf returns the children of a row, or the top rows for nil.
func (state *outline) childrenOf(item *outlineItem) []*outlineItem {
	if item == nil {
		return state.roots
	}
	return item.children
}

// find returns the row with an identifier, or nil.
func (state *outline) find(identifier string, items []*outlineItem) *outlineItem {
	for _, item := range items {
		if item.id == identifier {
			return item
		}
		if found := state.find(identifier, item.children); found != nil {
			return found
		}
	}
	return nil
}

var outlineClass = sync.OnceValue(func() id {
	return defineClass("GKOutline", "NSScrollView", []string{"NSOutlineViewDataSource", "NSOutlineViewDelegate"},
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*outline).outline)
		}},
		// tile makes the only column as wide as the visible area. The column
		// otherwise keeps its first width, and the rows truncate their text.
		method{"tile", "v:", func(self id) {
			superSendV(self, classNamed("NSScrollView"), selector("tile"))
			state, ok := boundObject(self).(*outline)
			if !ok {
				return
			}
			column := nsArray{nsObject{id(sendO(state.outline, selector("tableColumns")))}}.firstObject()
			if column == 0 {
				return
			}
			visible := nsView{nsResponder{nsObject{id(sendO(self, selector("contentView")))}}}.bounds().size.width
			spacing := sendS(state.outline, selector("intercellSpacing")).width
			width := max(sendD(column, selector("minWidth")), visible-spacing)
			if math.Abs(sendD(column, selector("width"))-width) >= 0.5 {
				sendVD(column, selector("setWidth:"), width)
			}
		}},
		method{"outlineView:numberOfChildrenOfItem:", "o:oo", func(self id, _, item uintptr) uintptr {
			return uintptr(len(boundObject(self).(*outline).childrenOf(itemOf(item))))
		}},
		method{"outlineView:child:ofItem:", "o:ooo", func(self id, _, index, item uintptr) uintptr {
			children := boundObject(self).(*outline).childrenOf(itemOf(item))
			return uintptr(children[int(index)].object)
		}},
		method{"outlineView:isItemExpandable:", "b:oo", func(self id, _, item uintptr) bool {
			row := itemOf(item)
			return row != nil && (row.hasChildren || len(row.children) > 0)
		}},
		method{"outlineView:isGroupItem:", "b:oo", func(self id, _, item uintptr) bool {
			row := itemOf(item)
			return row != nil && row.isGroup
		}},
		method{"outlineView:shouldSelectItem:", "b:oo", func(self id, _, item uintptr) bool {
			row := itemOf(item)
			return row != nil && !row.isGroup
		}},
		method{"outlineView:shouldExpandItem:", "b:oo", func(self id, _, item uintptr) bool {
			if row := itemOf(item); row != nil && row.hasChildren && len(row.children) == 0 {
				sendFromView(self, component.ExpandEvent{ID: row.id, Expanded: true})
			}
			return true
		}},
		method{"outlineView:viewForTableColumn:item:", "o:ooo", func(self id, outlineView, _, item uintptr) uintptr {
			return uintptr(outlineCell(id(outlineView), itemOf(item)))
		}},
		method{"outlineViewSelectionDidChange:", "v:o", func(self id, _ uintptr) {
			sendFromScroll(self, boundObject(self).(*outline).isQuiet, component.ChangeEvent{})
		}},
	)
})

// badgeTag is the tag of the badge of an outline cell.
const badgeTag = 7

// outlineCell returns the cell of a row: an icon, a text and a badge.
func outlineCell(outlineView id, item *outlineItem) id {
	if item == nil {
		return 0
	}
	identifier, iconWidth := "node", 16.0
	if item.isGroup {
		identifier, iconWidth = "group", 0
	}
	cell := id(sendOOO(outlineView, selector("makeViewWithIdentifier:owner:"), uintptr(newString(identifier).id), 0))
	if cell == 0 {
		view := newTableCell(identifier, iconWidth)
		cell = view.id
		text := cellText(cell)
		badge := badgeLabel("", namedColor("systemGrayColor"))
		useConstraints(badge.nsView)
		sendVO(badge.id, selector("setTag:"), badgeTag)
		view.addSubview(badge.nsView)
		if item.isGroup {
			text.setFont(systemFontOfSizeWeight(smallSystemFontSize(), "NSFontWeightSemibold"))
			text.setTextColor(namedColor("secondaryLabelColor"))
		}
		activateConstraints(
			atLeastAnchor(anchor(badge.nsView, "leadingAnchor"), anchor(text.nsView, "trailingAnchor"), 4),
			equalAnchors(anchor(badge.nsView, "trailingAnchor"), anchor(view, "trailingAnchor"), -4),
			equalAnchors(anchor(badge.nsView, "centerYAnchor"), anchor(view, "centerYAnchor"), 0),
		)
	}
	cellText(cell).setStringValue(item.text)
	cellImage(cell).setImage(item.icon)
	badge := nsTextField{nsControl{nsView{nsResponder{nsObject{id(sendOO(cell, selector("viewWithTag:"), badgeTag))}}}}}
	badge.setStringValue(item.badge)
	badge.setHidden(item.badge == "")
	return cell
}

// badgeLabel returns an autoreleased pill-shaped label with a text and a
// background color, or red for nil.
func badgeLabel(text string, color nsColor) nsTextField {
	if color.isNil() {
		color = namedColor("systemRedColor")
	}
	badge := nsTextField{nsControl{newView(badgeFieldClass(), nsRect{})}}
	badge.autorelease()
	badge.setEditable(false)
	badge.setSelectable(false)
	sendVO(badge.id, selector("setBezeled:"), 0)
	badge.setBordered(false)
	badge.setDrawsBackground(false)
	badge.setStringValue(text)
	badge.setFont(systemFontOfSizeWeight(smallSystemFontSize(), "NSFontWeightSemibold"))
	badge.setTextColor(namedColor("whiteColor"))
	badge.setAlignment(nsTextAlignmentCenter)
	badge.setWantsLayer(true)
	badge.layer().setBackgroundColor(color)
	badge.layer().setCornerRadius(8)
	badge.layer().setMasksToBounds(true)
	return badge
}

// outlineOf returns the state of an outline view, or nil.
func outlineOf(view *nativeView) *outline {
	state, _ := boundObject(view.object).(*outline)
	return state
}

func (win *nativeWindow) NewOutline(isNavigation, isMultiple bool) component.NativeView {
	defer autoreleasePool()()
	const (
		nsUniformColumnAutoresizingStyle = 1
		nsTableViewStyleSourceList       = 3
	)
	scroll := newView(outlineClass(), makeRect(0, 0, 240, 300))
	border := nsBezelBorder
	if isNavigation {
		border = nsNoBorder
	}
	configureScrollView(scroll, border)
	state := &outline{outline: newView(classNamed("NSOutlineView"), nsRect{}).id, isNavigation: isNavigation}
	(nsObject{state.outline}).autorelease()
	bindObject(scroll.id, state)
	column := id(sendO(classNamed("NSTableColumn"), selector("alloc")))
	column = id(sendOO(column, selector("initWithIdentifier:"), uintptr(newString("text").id)))
	(nsObject{column}).autorelease()
	sendVO(state.outline, selector("addTableColumn:"), uintptr(column))
	sendVO(state.outline, selector("setOutlineTableColumn:"), uintptr(column))
	sendVO(state.outline, selector("setHeaderView:"), 0)
	sendVO(state.outline, selector("setAllowsMultipleSelection:"), boolArgument(isMultiple))
	sendVO(state.outline, selector("setColumnAutoresizingStyle:"), nsUniformColumnAutoresizingStyle)
	if isNavigation {
		sendVO(state.outline, selector("setStyle:"), nsTableViewStyleSourceList)
		sendVO(state.outline, selector("setFloatsGroupRows:"), 0)
	}
	sendVO(state.outline, selector("setDataSource:"), uintptr(scroll.id))
	sendVO(state.outline, selector("setDelegate:"), uintptr(scroll.id))
	sendVO(scroll.id, selector("setDocumentView:"), uintptr(state.outline))
	if isNavigation {
		sendVO(scroll.id, selector("setDrawsBackground:"), 0)
	}
	return componentView(win.adoptNewView(scroll))
}

// SetOutlineNodes replaces the children of the row with the identifier parent,
// or the top rows for a nil parent. The nodes are in the order of the tree,
// each with its depth below the parent.
func (view *nativeView) SetOutlineNodes(parent *string, nodes []component.OutlineNode) {
	defer autoreleasePool()()
	state := outlineOf(view)
	if state == nil {
		return
	}
	items := outlineItems(nodes)
	state.isQuiet = true
	defer func() {
		state.isQuiet = false
	}()
	if parent != nil {
		item := state.find(*parent, state.roots)
		if item == nil {
			for _, each := range items {
				each.release()
			}
			return
		}
		old := item.children
		item.children, item.hasChildren = items, len(items) > 0
		sendVOO(state.outline, selector("reloadItem:reloadChildren:"), uintptr(item.object), 1)
		for _, each := range old {
			each.release()
		}
		return
	}
	old := state.roots
	state.roots = items
	sendV(state.outline, selector("reloadData"))
	if state.isNavigation {
		sendVOO(state.outline, selector("expandItem:expandChildren:"), 0, 1)
	}
	for _, each := range old {
		each.release()
	}
}

// outlineItems makes the rows of nodes in the order of the tree, and returns
// the top rows.
func outlineItems(nodes []component.OutlineNode) []*outlineItem {
	var roots, stack []*outlineItem
	for _, node := range nodes {
		item := &outlineItem{object: newObject(outlineItemClass()), id: node.ID, text: node.Text, badge: node.Badge,
			icon: iconImage(node.Icon, 16), hasChildren: node.HasChildren, isGroup: node.Group}
		bindObject(item.object, item)
		if len(stack) > node.Depth {
			stack = stack[:node.Depth]
		}
		if len(stack) == 0 {
			roots = append(roots, item)
		} else {
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, item)
		}
		stack = append(stack, item)
	}
	return roots
}

func (view *nativeView) SelectedOutlineItems() []string {
	state := outlineOf(view)
	if state == nil {
		return nil
	}
	var ids []string
	for _, row := range indexesOf(id(sendO(state.outline, selector("selectedRowIndexes")))) {
		if item := itemOf(sendOO(state.outline, selector("itemAtRow:"), uintptr(row))); item != nil {
			ids = append(ids, item.id)
		}
	}
	return ids
}

func (view *nativeView) SelectOutlineItems(ids []string) {
	defer autoreleasePool()()
	state := outlineOf(view)
	if state == nil {
		return
	}
	var rows []int
	for _, identifier := range ids {
		if item := state.find(identifier, state.roots); item != nil {
			if row := int(sendOO(state.outline, selector("rowForItem:"), uintptr(item.object))); row >= 0 {
				rows = append(rows, row)
			}
		}
	}
	state.isQuiet = true
	sendVOO(state.outline, selector("selectRowIndexes:byExtendingSelection:"), uintptr(newIndexSet(rows)), 0)
	state.isQuiet = false
}

func (view *nativeView) IsOutlineItemExpanded(identifier string) bool {
	state := outlineOf(view)
	if state == nil {
		return false
	}
	item := state.find(identifier, state.roots)
	return item != nil && sendBO(state.outline, selector("isItemExpanded:"), uintptr(item.object))
}

// SetOutlineItemExpanded expands or collapses a row. It reports false for an
// unknown row.
func (view *nativeView) SetOutlineItemExpanded(identifier string, isExpanded bool) bool {
	state := outlineOf(view)
	if state == nil {
		return false
	}
	item := state.find(identifier, state.roots)
	if item == nil {
		return false
	}
	if isExpanded {
		sendVO(state.outline, selector("expandItem:"), uintptr(item.object))
	} else {
		sendVO(state.outline, selector("collapseItem:"), uintptr(item.object))
	}
	return true
}

// ---- Collections ----

// collection is the state of GKCollection, a scroll view with a collection
// view of items with an image and a text.
type collection struct {
	collection id
	items      []ui.CollectionItem
	images     []nsImage
	isQuiet    bool
}

// collectionItemClass is GKCollectionItem, an item with an image above a
// text, which shows its selection with a tint.
var collectionItemClass = sync.OnceValue(func() id {
	return defineClass("GKCollectionItem", "NSCollectionViewItem", nil,
		method{"loadView", "v:", func(self id) {
			view := newView(classNamed("NSView"), makeRect(0, 0, 96, 96))
			view.autorelease()
			view.setWantsLayer(true)
			view.layer().setCornerRadius(6)
			const nsImageScaleProportionallyUpOrDown = 3
			image := newImageView()
			sendVO(image.id, selector("setImageScaling:"), nsImageScaleProportionallyUpOrDown)
			useConstraints(image.nsView)
			text := labelWithString("")
			text.setAlignment(nsTextAlignmentCenter)
			text.setLineBreakMode(nsLineBreakByTruncatingTail)
			useConstraints(text.nsView)
			view.addSubview(image.nsView)
			view.addSubview(text.nsView)
			activateConstraints(
				equalAnchors(anchor(image.nsView, "topAnchor"), anchor(view, "topAnchor"), 4),
				equalAnchors(anchor(image.nsView, "leadingAnchor"), anchor(view, "leadingAnchor"), 4),
				equalAnchors(anchor(image.nsView, "trailingAnchor"), anchor(view, "trailingAnchor"), -4),
				equalAnchors(anchor(text.nsView, "topAnchor"), anchor(image.nsView, "bottomAnchor"), 2),
				equalAnchors(anchor(text.nsView, "leadingAnchor"), anchor(view, "leadingAnchor"), 2),
				equalAnchors(anchor(text.nsView, "trailingAnchor"), anchor(view, "trailingAnchor"), -2),
				equalAnchors(anchor(text.nsView, "bottomAnchor"), anchor(view, "bottomAnchor"), -4),
			)
			sendVO(self, selector("setView:"), uintptr(view.id))
			sendVO(self, selector("setImageView:"), uintptr(image.id))
			sendVO(self, selector("setTextField:"), uintptr(text.id))
		}},
		method{"setSelected:", "v:o", func(self id, isSelected uintptr) {
			superSendVO(self, classNamed("NSCollectionViewItem"), selector("setSelected:"), isSelected)
			view := nsView{nsResponder{nsObject{id(sendO(self, selector("view")))}}}
			var color uintptr
			if isSelected != 0 {
				tint := namedColor("selectedContentBackgroundColor").colorWithAlphaComponent(0.3)
				color = sendO(tint.id, selector("CGColor"))
			}
			sendVO(view.layer().id, selector("setBackgroundColor:"), color)
		}},
	)
})

var collectionClass = sync.OnceValue(func() id {
	report := func(self id, _, _ uintptr) {
		sendFromScroll(self, boundObject(self).(*collection).isQuiet, component.ChangeEvent{})
	}
	return defineClass("GKCollection", "NSScrollView", []string{"NSCollectionViewDataSource",
		"NSCollectionViewDelegate"},
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*collection).collection)
		}},
		method{"collectionView:numberOfItemsInSection:", "o:oo", func(self id, _, _ uintptr) uintptr {
			return uintptr(len(boundObject(self).(*collection).items))
		}},
		method{"collectionView:itemForRepresentedObjectAtIndexPath:", "o:oo", func(self id, view, path uintptr) uintptr {
			state := boundObject(self).(*collection)
			item := id(sendOOO(id(view), selector("makeItemWithIdentifier:forIndexPath:"),
				uintptr(newString("item").id), path))
			index := int(sendO(id(path), selector("item")))
			var text string
			var image nsImage
			if index < len(state.items) {
				text, image = state.items[index].Text, state.images[index]
			}
			cellText(item).setStringValue(text)
			cellImage(item).setImage(image)
			return uintptr(item)
		}},
		method{"collectionView:didSelectItemsAtIndexPaths:", "v:oo", report},
		method{"collectionView:didDeselectItemsAtIndexPaths:", "v:oo", report},
	)
})

// collectionOf returns the state of a collection view, or nil.
func collectionOf(view *nativeView) *collection {
	state, _ := boundObject(view.object).(*collection)
	return state
}

func (win *nativeWindow) NewCollection(itemWidth, itemHeight int, selection ui.SelectionMode) component.NativeView {
	defer autoreleasePool()()
	scroll := newView(collectionClass(), makeRect(0, 0, 320, 240))
	sendVO(scroll.id, selector("setHasVerticalScroller:"), 1)
	sendVO(scroll.id, selector("setAutohidesScrollers:"), 1)
	if itemWidth <= 0 {
		itemWidth = 96
	}
	if itemHeight <= 0 {
		itemHeight = 96
	}
	layout := newObject(classNamed("NSCollectionViewFlowLayout"))
	(nsObject{layout}).autorelease()
	sendVS(layout, selector("setItemSize:"), nsSize{width: float64(itemWidth), height: float64(itemHeight)})
	sendVD(layout, selector("setMinimumInteritemSpacing:"), 8)
	sendVD(layout, selector("setMinimumLineSpacing:"), 8)
	sendVE(layout, selector("setSectionInset:"), nsEdgeInsets{top: 8, left: 8, bottom: 8, right: 8})
	state := &collection{collection: newView(classNamed("NSCollectionView"), nsRect{}).id}
	(nsObject{state.collection}).autorelease()
	bindObject(scroll.id, state)
	sendVO(state.collection, selector("setCollectionViewLayout:"), uintptr(layout))
	sendVO(state.collection, selector("setSelectable:"), boolArgument(selection != ui.SelectionNone))
	sendVO(state.collection, selector("setAllowsMultipleSelection:"), boolArgument(selection == ui.SelectionMultiple))
	sendVOO(state.collection, selector("registerClass:forItemWithIdentifier:"), uintptr(collectionItemClass()),
		uintptr(newString("item").id))
	sendVO(state.collection, selector("setDataSource:"), uintptr(scroll.id))
	sendVO(state.collection, selector("setDelegate:"), uintptr(scroll.id))
	sendVO(scroll.id, selector("setDocumentView:"), uintptr(state.collection))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) SetCollectionItems(items []ui.CollectionItem) {
	defer autoreleasePool()()
	state := collectionOf(view)
	if state == nil {
		return
	}
	images := make([]nsImage, len(items))
	for i, item := range items {
		images[i] = iconImage(ui.IconSource{Image: item.Image}, 0)
	}
	old := state.images
	state.isQuiet = true
	state.items, state.images = slices.Clone(items), images
	sendV(state.collection, selector("reloadData"))
	state.isQuiet = false
	for _, image := range old {
		if !image.isNil() {
			image.release()
		}
	}
}

func (view *nativeView) SelectedCollectionItems() []string {
	defer autoreleasePool()()
	state := collectionOf(view)
	if state == nil {
		return nil
	}
	paths := nsArray{nsObject{id(sendO(id(sendO(state.collection, selector("selectionIndexPaths"))),
		selector("allObjects")))}}
	var indexes []int
	for _, path := range paths.objects() {
		indexes = append(indexes, int(sendO(path, selector("item"))))
	}
	slices.Sort(indexes)
	var ids []string
	for _, index := range indexes {
		if index < len(state.items) {
			ids = append(ids, state.items[index].ID)
		}
	}
	return ids
}

func (view *nativeView) SelectCollectionItems(ids []string) {
	defer autoreleasePool()()
	state := collectionOf(view)
	if state == nil {
		return
	}
	var paths []id
	for _, identifier := range ids {
		index := slices.IndexFunc(state.items, func(item ui.CollectionItem) bool {
			return item.ID == identifier
		})
		if index >= 0 {
			paths = append(paths, id(sendOOO(classNamed("NSIndexPath"), selector("indexPathForItem:inSection:"),
				uintptr(index), 0)))
		}
	}
	set := sendOO(classNamed("NSSet"), selector("setWithArray:"), uintptr(newArray(paths...).id))
	state.isQuiet = true
	sendVO(state.collection, selector("setSelectionIndexPaths:"), set)
	state.isQuiet = false
}

// ---- Breadcrumbs ----

// breadcrumbs is the state of the target of a path control.
type breadcrumbs struct {
	path id
}

var pathTargetClass = sync.OnceValue(func() id {
	return defineClass("GKPathTarget", "NSObject", nil,
		method{"clicked:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*breadcrumbs)
			item := id(sendO(state.path, selector("clickedPathItem")))
			if item == 0 {
				return
			}
			items := nsArray{nsObject{id(sendO(state.path, selector("pathItems")))}}
			if index := slices.Index(items.objects(), item); index >= 0 {
				sendFromView(state.path, component.ActivateEvent{Index: index})
			}
		}},
	)
})

func (win *nativeWindow) NewBreadcrumbs() component.NativeView {
	defer autoreleasePool()()
	path := newView(classNamed("NSPathControl"), nsRect{})
	const nsPathStyleStandard = 0
	sendVO(path.id, selector("setPathStyle:"), nsPathStyleStandard)
	target := newObject(pathTargetClass())
	bindObject(target, &breadcrumbs{path: path.id})
	sendVO(path.id, selector("setTarget:"), uintptr(target))
	sendVO(path.id, selector("setAction:"), uintptr(selector("clicked:")))
	view := win.adoptNewView(path)
	if view == nil {
		(nsObject{target}).release()
		return nil
	}
	// A control does not retain its target.
	view.owned = append(view.owned, target)
	return componentView(view)
}

func (view *nativeView) SetBreadcrumbs(titles []string) {
	defer autoreleasePool()()
	items := make([]id, len(titles))
	for i, title := range titles {
		item := newObject(classNamed("NSPathControlItem"))
		(nsObject{item}).autorelease()
		sendVO(item, selector("setTitle:"), uintptr(newString(title).id))
		items[i] = item
	}
	sendVO(view.object, selector("setPathItems:"), uintptr(newArray(items...).id))
}

// ---- Pagination ----

// pagination is the state of GKPagination: previous and next buttons around
// the page buttons, or around "Page n of m" when compact.
type pagination struct {
	view      nsView
	previous  nsButton
	next      nsButton
	label     nsTextField
	pages     nsControl
	count     int
	selected  int
	isCompact bool
}

// windowStart returns the first page that the page buttons show.
func (state *pagination) windowStart() int {
	visible := min(state.count, 7)
	return max(0, min(state.selected-visible/2, state.count-visible))
}

// update shows the state.
func (state *pagination) update() {
	state.previous.setEnabled(state.selected > 0)
	state.next.setEnabled(state.selected+1 < state.count)
	state.label.setStringValue(fmt.Sprintf("Page %d of %d", state.selected+1, state.count))
	state.label.setHidden(!state.isCompact)
	state.pages.setHidden(state.isCompact)
	if !state.isCompact {
		visible, start := min(state.count, 7), state.windowStart()
		sendVO(state.pages.id, selector("setSegmentCount:"), uintptr(visible))
		for i := range visible {
			sendVOO(state.pages.id, selector("setLabel:forSegment:"), uintptr(newString(fmt.Sprint(start+i+1)).id),
				uintptr(i))
			sendVDO(state.pages.id, selector("setWidth:forSegment:"), 0, uintptr(i))
		}
		sendVO(state.pages.id, selector("setSelectedSegment:"), uintptr(state.selected-start))
	}
	state.view.setAccessibilityValueDescription(state.label.stringValue())
	state.view.setNeedsLayout()
}

// middle returns the view between the buttons.
func (state *pagination) middle() nsView {
	if state.isCompact {
		return state.label.nsView
	}
	return state.pages.nsView
}

// choose selects a page that the user chose.
func (state *pagination) choose(page int) {
	page = max(0, min(state.count-1, page))
	if page == state.selected {
		return
	}
	state.selected = page
	state.update()
	sendFromView(state.view.id, component.PageChangeEvent{Page: page})
}

var paginationClass = sync.OnceValue(func() id {
	layoutViewClass()
	return defineClass("GKPagination", "GKLayoutView", nil,
		method{"layout", "v:", func(self id) {
			superSendV(self, layoutViewClass(), selector("layout"))
			state := boundObject(self).(*pagination)
			bounds := state.view.bounds()
			button := state.previous.fittingSize()
			height := bounds.size.height
			state.previous.setFrame(makeRect(0, (height-button.height)/2, button.width, button.height))
			state.next.setFrame(makeRect(bounds.size.width-button.width, (height-button.height)/2, button.width,
				button.height))
			middle := state.middle()
			size := middle.fittingSize()
			middle.setFrame(makeRect((bounds.size.width-size.width)/2, (height-size.height)/2, size.width, size.height))
		}},
		method{"fittingSize", "s:", func(self id) nsSize {
			state := boundObject(self).(*pagination)
			button := state.previous.fittingSize()
			size := state.middle().fittingSize()
			return nsSize{width: button.width*2 + size.width + 16, height: max(button.height, size.height)}
		}},
		method{"goPrevious:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*pagination)
			state.choose(state.selected - 1)
		}},
		method{"goNext:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*pagination)
			state.choose(state.selected + 1)
		}},
		method{"pick:", "v:o", func(self id, _ uintptr) {
			state := boundObject(self).(*pagination)
			state.choose(state.windowStart() + int(sendO(state.pages.id, selector("selectedSegment"))))
		}},
	)
})

func (win *nativeWindow) NewPagination(count, selected int, isCompact bool) component.NativeView {
	defer autoreleasePool()()
	view := newView(paginationClass(), nsRect{})
	state := &pagination{view: view, label: labelWithString(""), count: count, selected: selected,
		isCompact: isCompact}
	state.previous = buttonWithImage(systemSymbol("chevron.left", "Previous page"), view.id, selector("goPrevious:"))
	state.next = buttonWithImage(systemSymbol("chevron.right", "Next page"), view.id, selector("goNext:"))
	state.pages = nsControl{newView(classNamed("NSSegmentedControl"), nsRect{})}
	state.pages.autorelease()
	const nsSegmentSwitchTrackingSelectOne = 0
	sendVO(state.pages.id, selector("setTrackingMode:"), nsSegmentSwitchTrackingSelectOne)
	state.pages.setTarget(view.id)
	state.pages.setAction(selector("pick:"))
	bindObject(view.id, state)
	view.addSubview(state.previous.nsView)
	view.addSubview(state.label.nsView)
	view.addSubview(state.pages.nsView)
	view.addSubview(state.next.nsView)
	view.setAccessibilityRole("NSAccessibilityGroupRole")
	view.setAccessibilityLabel("Pagination")
	state.update()
	return componentView(win.adoptNewView(view))
}

// SetPagination sets the number of pages and the selected page.
func (view *nativeView) SetPagination(count, selected int) {
	defer autoreleasePool()()
	state, ok := boundObject(view.object).(*pagination)
	if !ok {
		return
	}
	state.count, state.selected = count, selected
	state.update()
}
