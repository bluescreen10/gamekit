//go:build darwin && cgo

package cocoa

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// The views below show data: tables and lists, outlines, collections,
// breadcrumbs and pagination. Each one is a view class that Go defines, with
// its state in Go. The class is the data source and the delegate of the AppKit
// view in it.

// nsNotFound is NSNotFound, which AppKit returns for no index.
const nsNotFound = math.MaxInt

// ---- Auto Layout ----

// anchor returns an anchor of a view, such as leadingAnchor.
func anchor(view nsView, name string) id {
	return id(objc.SendO(view.id, objc.Selector(name)))
}

// equalAnchors returns the constraint that an anchor equals another plus a
// constant.
func equalAnchors(first, second id, constant float64) id {
	return id(objc.SendOOD(first, selConstraintEqualToAnchorConstant, uintptr(second), constant))
}

// atLeastAnchor returns the constraint that an anchor is at least another
// plus a constant.
func atLeastAnchor(first, second id, constant float64) id {
	return id(objc.SendOOD(first, selConstraintGreaterThanOrEqualToAnchorConstant, uintptr(second), constant))
}

// equalConstant returns the constraint that a dimension equals a constant.
func equalConstant(dimension id, constant float64) id {
	return id(objc.SendOD(dimension, selConstraintEqualToConstant, constant))
}

// activateConstraints activates layout constraints.
func activateConstraints(constraints ...id) {
	objc.SendVO(classNSLayoutConstraint, selActivateConstraints, uintptr(newArray(constraints...).id))
}

// useConstraints makes a view take its frame from constraints.
func useConstraints(view nsView) {
	objc.SendVO(view.id, selSetTranslatesAutoresizingMaskIntoConstraints, 0)
}

// ---- Scroll views and index sets ----

// configureScrollView makes a scroll view scroll vertically with a scroller
// that hides itself, and sets its border.
func configureScrollView(scroll nsView, border int) {
	objc.SendVO(scroll.id, selSetHasVerticalScroller, 1)
	objc.SendVO(scroll.id, selSetAutohidesScrollers, 1)
	objc.SendVO(scroll.id, selSetBorderType, uintptr(border))
}

// Scroll view borders.
const (
	nsNoBorder    = 0
	nsBezelBorder = 2
)

// indexesOf returns the indexes of an NSIndexSet.
func indexesOf(set id) []int {
	var indexes []int
	for index := int(objc.SendO(set, selFirstIndex)); index != nsNotFound; {
		indexes = append(indexes, index)
		index = int(objc.SendOO(set, selIndexGreaterThanIndex, uintptr(index)))
	}
	return indexes
}

// newIndexSet returns an autoreleased NSIndexSet of indexes.
func newIndexSet(indexes []int) id {
	set := id(objc.SendO(classNSMutableIndexSet, selIndexSet))
	for _, index := range indexes {
		objc.SendVO(set, selAddIndex, uintptr(index))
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
	cell := newView(classNSTableCellView, nsRect{})
	cell.autorelease()
	objc.SendVO(cell.id, selSetIdentifier, uintptr(newString(identifier).id))
	text := labelWithString("")
	text.setLineBreakMode(nsLineBreakByTruncatingTail)
	useConstraints(text.nsView)
	image := newImageView()
	useConstraints(image.nsView)
	cell.addSubview(text.nsView)
	cell.addSubview(image.nsView)
	objc.SendVO(cell.id, selSetTextField, uintptr(text.id))
	objc.SendVO(cell.id, selSetImageView, uintptr(image.id))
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
	return nsTextField{nsControl{nsView{nsResponder{nsObject{id(objc.SendO(cell, selTextField))}}}}}
}

// cellImage returns the image view of a table cell.
func cellImage(cell id) nsImageView {
	return nsImageView{nsControl{nsView{nsResponder{nsObject{id(objc.SendO(cell, selImageView))}}}}}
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
	return objc.DefineClass("GKTableView", "NSTableView", nil,
		objc.Method{Selector: "keyDown:", Shape: "v:o", Function: func(self id, event uintptr) {
			code := objc.SendO(id(event), selKeyCode)
			if (code == 36 || code == 76) && int(objc.SendO(self, selSelectedRow)) >= 0 {
				objc.SendVO(id(objc.SendO(self, selTarget)), selActivate, uintptr(self))
				return
			}
			objc.SuperSendVO(self, classNSTableView, selKeyDown, event)
		}},
	)
})

var tableClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKTable", "NSScrollView", []string{"NSTableViewDataSource", "NSTableViewDelegate"},
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*table).table)
		}},
		objc.Method{Selector: "numberOfRowsInTableView:", Shape: "o:o", Function: func(self id, _ uintptr) uintptr {
			return uintptr(len(objc.Bound(self).(*table).rows))
		}},
		objc.Method{Selector: "tableView:viewForTableColumn:row:", Shape: "o:ooo", Function: func(self id, tableView, column, row uintptr) uintptr {
			return uintptr(objc.Bound(self).(*table).cell(id(tableView), id(column), int(row)))
		}},
		objc.Method{Selector: "tableViewSelectionDidChange:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromScroll(self, objc.Bound(self).(*table).isQuiet, component.ChangeEvent{})
		}},
		objc.Method{Selector: "tableView:sortDescriptorsDidChange:", Shape: "v:oo", Function: func(self id, tableView, _ uintptr) {
			descriptors := nsArray{nsObject{id(objc.SendO(id(tableView), selSortDescriptors))}}
			sort := descriptors.firstObject()
			if sort == 0 {
				return
			}
			key := nsString{nsObject{id(objc.SendO(sort, selKey))}}.goString()
			sendFromView(self, component.SortEvent{Column: key, Ascending: objc.SendB(sort, selAscending)})
		}},
		objc.Method{Selector: "activate:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*table)
			row := int(objc.SendO(state.table, selClickedRow))
			if row < 0 {
				row = int(objc.SendO(state.table, selSelectedRow))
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
	cell := id(objc.SendOOO(tableView, selMakeViewWithIdentifierOwner, uintptr(newString(identifier).id), 0))
	if cell == 0 {
		cell = newTableCell(identifier, iconWidth).id
	}
	index := 0
	if column != 0 {
		name := nsString{nsObject{id(objc.SendO(column, selIdentifier))}}.goString()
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
	state, _ := objc.Bound(view.object).(*table)
	return state
}

// NewTable makes a list of items, or a table with a header and columns.
func (win *nativeWindow) NewTable(isList bool, columns []ui.TableColumn, selection ui.SelectionMode) component.NativeView {
	defer objc.AutoreleasePool()()
	scroll := newView(tableClass(), objc.MakeRect(0, 0, 320, 200))
	configureScrollView(scroll, nsBezelBorder)
	state := &table{table: newView(tableViewClass(), nsRect{}).id, isList: isList}
	(nsObject{state.table}).autorelease()
	objc.Bind(scroll.id, state)
	objc.SendVO(state.table, selSetUsesAlternatingRowBackgroundColors, boolArgument(!isList))
	objc.SendVO(state.table, selSetAllowsMultipleSelection, boolArgument(selection == ui.SelectionMultiple))
	objc.SendVO(state.table, selSetAllowsEmptySelection, 1)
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
		column := id(objc.SendO(classNSTableColumn, selAlloc))
		column = id(objc.SendOO(column, selInitWithIdentifier, uintptr(identifier.id)))
		(nsObject{column}).autorelease()
		objc.SendVO(column, selSetTitle, uintptr(newString(each.Title).id))
		if each.Width > 0 {
			objc.SendVD(column, selSetWidth, float64(each.Width))
		}
		if each.Sortable {
			sort := objc.SendOOO(classNSSortDescriptor, selSortDescriptorWithKeyAscending,
				uintptr(identifier.id), 1)
			objc.SendVO(column, selSetSortDescriptorPrototype, sort)
		}
		objc.SendVO(column, selSetResizingMask, nsTableColumnUserResizingMask|nsTableColumnAutoresizingMask)
		objc.SendVO(state.table, selAddTableColumn, uintptr(column))
	}
	if isList {
		objc.SendVO(state.table, selSetHeaderView, 0)
		objc.SendVO(state.table, selSetColumnAutoresizingStyle, nsUniformColumnAutoresizingStyle)
	}
	objc.SendVO(state.table, selSetDataSource, uintptr(scroll.id))
	objc.SendVO(state.table, selSetDelegate, uintptr(scroll.id))
	objc.SendVO(state.table, selSetTarget, uintptr(scroll.id))
	objc.SendVO(state.table, selSetDoubleAction, uintptr(selActivate))
	objc.SendVO(scroll.id, selSetDocumentView, uintptr(state.table))
	if selection == ui.SelectionNone {
		objc.SendVO(state.table, selSetSelectionHighlightStyle, nsSelectionHighlightStyleNone)
	}
	return componentView(win.adoptNewView(scroll))
}

// SetRows replaces the rows of a table or a list.
func (view *nativeView) SetRows(rows []component.TableRow) {
	defer objc.AutoreleasePool()()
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
	objc.SendV(state.table, selReloadData)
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
	for _, index := range indexesOf(id(objc.SendO(state.table, selSelectedRowIndexes))) {
		if index < len(state.rows) {
			ids = append(ids, state.rows[index].ID)
		}
	}
	return ids
}

// SelectRows selects the rows with the identifiers.
func (view *nativeView) SelectRows(ids []string) {
	defer objc.AutoreleasePool()()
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
	objc.SendVOO(state.table, selSelectRowIndexesByExtendingSelection, uintptr(newIndexSet(indexes)), 0)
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
	objc.SendVO(state.table, selScrollRowToVisible, uintptr(index))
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
	return objc.DefineClass("GKOutlineItem", "NSObject", nil)
})

// itemOf returns the row of an item of the outline view.
func itemOf(object uintptr) *outlineItem {
	item, _ := objc.Bound(id(object)).(*outlineItem)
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
	return objc.DefineClass("GKOutline", "NSScrollView", []string{"NSOutlineViewDataSource", "NSOutlineViewDelegate"},
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*outline).outline)
		}},
		// tile makes the only column as wide as the visible area. The column
		// otherwise keeps its first width, and the rows truncate their text.
		objc.Method{Selector: "tile", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, classNSScrollView, selTile)
			state, ok := objc.Bound(self).(*outline)
			if !ok {
				return
			}
			column := nsArray{nsObject{id(objc.SendO(state.outline, selTableColumns))}}.firstObject()
			if column == 0 {
				return
			}
			visible := nsView{nsResponder{nsObject{id(objc.SendO(self, selContentView))}}}.bounds().Size.Width
			spacing := objc.SendS(state.outline, selIntercellSpacing).Width
			width := max(objc.SendD(column, selMinWidth), visible-spacing)
			if math.Abs(objc.SendD(column, selWidth)-width) >= 0.5 {
				objc.SendVD(column, selSetWidth, width)
			}
		}},
		objc.Method{Selector: "outlineView:numberOfChildrenOfItem:", Shape: "o:oo", Function: func(self id, _, item uintptr) uintptr {
			return uintptr(len(objc.Bound(self).(*outline).childrenOf(itemOf(item))))
		}},
		objc.Method{Selector: "outlineView:child:ofItem:", Shape: "o:ooo", Function: func(self id, _, index, item uintptr) uintptr {
			children := objc.Bound(self).(*outline).childrenOf(itemOf(item))
			return uintptr(children[int(index)].object)
		}},
		objc.Method{Selector: "outlineView:isItemExpandable:", Shape: "b:oo", Function: func(self id, _, item uintptr) bool {
			row := itemOf(item)
			return row != nil && (row.hasChildren || len(row.children) > 0)
		}},
		objc.Method{Selector: "outlineView:isGroupItem:", Shape: "b:oo", Function: func(self id, _, item uintptr) bool {
			row := itemOf(item)
			return row != nil && row.isGroup
		}},
		objc.Method{Selector: "outlineView:shouldSelectItem:", Shape: "b:oo", Function: func(self id, _, item uintptr) bool {
			row := itemOf(item)
			return row != nil && !row.isGroup
		}},
		objc.Method{Selector: "outlineView:shouldExpandItem:", Shape: "b:oo", Function: func(self id, _, item uintptr) bool {
			if row := itemOf(item); row != nil && row.hasChildren && len(row.children) == 0 {
				sendFromView(self, component.ExpandEvent{ID: row.id, Expanded: true})
			}
			return true
		}},
		objc.Method{Selector: "outlineView:viewForTableColumn:item:", Shape: "o:ooo", Function: func(self id, outlineView, _, item uintptr) uintptr {
			return uintptr(outlineCell(id(outlineView), itemOf(item)))
		}},
		objc.Method{Selector: "outlineViewSelectionDidChange:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromScroll(self, objc.Bound(self).(*outline).isQuiet, component.ChangeEvent{})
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
	cell := id(objc.SendOOO(outlineView, selMakeViewWithIdentifierOwner, uintptr(newString(identifier).id), 0))
	if cell == 0 {
		view := newTableCell(identifier, iconWidth)
		cell = view.id
		text := cellText(cell)
		badge := badgeLabel("", namedColor("systemGrayColor"))
		useConstraints(badge.nsView)
		objc.SendVO(badge.id, selSetTag, badgeTag)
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
	badge := nsTextField{nsControl{nsView{nsResponder{nsObject{id(objc.SendOO(cell, selViewWithTag, badgeTag))}}}}}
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
	objc.SendVO(badge.id, selSetBezeled, 0)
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
	state, _ := objc.Bound(view.object).(*outline)
	return state
}

func (win *nativeWindow) NewOutline(isNavigation, isMultiple bool) component.NativeView {
	defer objc.AutoreleasePool()()
	const (
		nsUniformColumnAutoresizingStyle = 1
		nsTableViewStyleSourceList       = 3
	)
	scroll := newView(outlineClass(), objc.MakeRect(0, 0, 240, 300))
	border := nsBezelBorder
	if isNavigation {
		border = nsNoBorder
	}
	configureScrollView(scroll, border)
	state := &outline{outline: newView(classNSOutlineView, nsRect{}).id, isNavigation: isNavigation}
	(nsObject{state.outline}).autorelease()
	objc.Bind(scroll.id, state)
	column := id(objc.SendO(classNSTableColumn, selAlloc))
	column = id(objc.SendOO(column, selInitWithIdentifier, uintptr(newString("text").id)))
	(nsObject{column}).autorelease()
	objc.SendVO(state.outline, selAddTableColumn, uintptr(column))
	objc.SendVO(state.outline, selSetOutlineTableColumn, uintptr(column))
	objc.SendVO(state.outline, selSetHeaderView, 0)
	objc.SendVO(state.outline, selSetAllowsMultipleSelection, boolArgument(isMultiple))
	objc.SendVO(state.outline, selSetColumnAutoresizingStyle, nsUniformColumnAutoresizingStyle)
	if isNavigation {
		objc.SendVO(state.outline, selSetStyle, nsTableViewStyleSourceList)
		objc.SendVO(state.outline, selSetFloatsGroupRows, 0)
	}
	objc.SendVO(state.outline, selSetDataSource, uintptr(scroll.id))
	objc.SendVO(state.outline, selSetDelegate, uintptr(scroll.id))
	objc.SendVO(scroll.id, selSetDocumentView, uintptr(state.outline))
	if isNavigation {
		objc.SendVO(scroll.id, selSetDrawsBackground, 0)
	}
	return componentView(win.adoptNewView(scroll))
}

// SetOutlineNodes replaces the children of the row with the identifier parent,
// or the top rows for a nil parent. The nodes are in the order of the tree,
// each with its depth below the parent.
func (view *nativeView) SetOutlineNodes(parent *string, nodes []component.OutlineNode) {
	defer objc.AutoreleasePool()()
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
		objc.SendVOO(state.outline, selReloadItemReloadChildren, uintptr(item.object), 1)
		for _, each := range old {
			each.release()
		}
		return
	}
	old := state.roots
	state.roots = items
	objc.SendV(state.outline, selReloadData)
	if state.isNavigation {
		objc.SendVOO(state.outline, selExpandItemExpandChildren, 0, 1)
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
		objc.Bind(item.object, item)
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
	for _, row := range indexesOf(id(objc.SendO(state.outline, selSelectedRowIndexes))) {
		if item := itemOf(objc.SendOO(state.outline, selItemAtRow, uintptr(row))); item != nil {
			ids = append(ids, item.id)
		}
	}
	return ids
}

func (view *nativeView) SelectOutlineItems(ids []string) {
	defer objc.AutoreleasePool()()
	state := outlineOf(view)
	if state == nil {
		return
	}
	var rows []int
	for _, identifier := range ids {
		if item := state.find(identifier, state.roots); item != nil {
			if row := int(objc.SendOO(state.outline, selRowForItem, uintptr(item.object))); row >= 0 {
				rows = append(rows, row)
			}
		}
	}
	state.isQuiet = true
	objc.SendVOO(state.outline, selSelectRowIndexesByExtendingSelection, uintptr(newIndexSet(rows)), 0)
	state.isQuiet = false
}

func (view *nativeView) IsOutlineItemExpanded(identifier string) bool {
	state := outlineOf(view)
	if state == nil {
		return false
	}
	item := state.find(identifier, state.roots)
	return item != nil && objc.SendBO(state.outline, selIsItemExpanded, uintptr(item.object))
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
		objc.SendVO(state.outline, selExpandItem, uintptr(item.object))
	} else {
		objc.SendVO(state.outline, selCollapseItem, uintptr(item.object))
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
	return objc.DefineClass("GKCollectionItem", "NSCollectionViewItem", nil,
		objc.Method{Selector: "loadView", Shape: "v:", Function: func(self id) {
			view := newView(classNSView, objc.MakeRect(0, 0, 96, 96))
			view.autorelease()
			view.setWantsLayer(true)
			view.layer().setCornerRadius(6)
			const nsImageScaleProportionallyUpOrDown = 3
			image := newImageView()
			objc.SendVO(image.id, selSetImageScaling, nsImageScaleProportionallyUpOrDown)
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
			objc.SendVO(self, selSetView, uintptr(view.id))
			objc.SendVO(self, selSetImageView, uintptr(image.id))
			objc.SendVO(self, selSetTextField, uintptr(text.id))
		}},
		objc.Method{Selector: "setSelected:", Shape: "v:o", Function: func(self id, isSelected uintptr) {
			objc.SuperSendVO(self, classNSCollectionViewItem, selSetSelected, isSelected)
			view := nsView{nsResponder{nsObject{id(objc.SendO(self, selView))}}}
			var color uintptr
			if isSelected != 0 {
				tint := namedColor("selectedContentBackgroundColor").colorWithAlphaComponent(0.3)
				color = objc.SendO(tint.id, selCGColor)
			}
			objc.SendVO(view.layer().id, selSetBackgroundColor, color)
		}},
	)
})

var collectionClass = sync.OnceValue(func() id {
	report := func(self id, _, _ uintptr) {
		sendFromScroll(self, objc.Bound(self).(*collection).isQuiet, component.ChangeEvent{})
	}
	return objc.DefineClass("GKCollection", "NSScrollView", []string{"NSCollectionViewDataSource",
		"NSCollectionViewDelegate"},
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*collection).collection)
		}},
		objc.Method{Selector: "collectionView:numberOfItemsInSection:", Shape: "o:oo", Function: func(self id, _, _ uintptr) uintptr {
			return uintptr(len(objc.Bound(self).(*collection).items))
		}},
		objc.Method{Selector: "collectionView:itemForRepresentedObjectAtIndexPath:", Shape: "o:oo", Function: func(self id, view, path uintptr) uintptr {
			state := objc.Bound(self).(*collection)
			item := id(objc.SendOOO(id(view), selMakeItemWithIdentifierForIndexPath,
				uintptr(newString("item").id), path))
			index := int(objc.SendO(id(path), selItem))
			var text string
			var image nsImage
			if index < len(state.items) {
				text, image = state.items[index].Text, state.images[index]
			}
			cellText(item).setStringValue(text)
			cellImage(item).setImage(image)
			return uintptr(item)
		}},
		objc.Method{Selector: "collectionView:didSelectItemsAtIndexPaths:", Shape: "v:oo", Function: report},
		objc.Method{Selector: "collectionView:didDeselectItemsAtIndexPaths:", Shape: "v:oo", Function: report},
	)
})

// collectionOf returns the state of a collection view, or nil.
func collectionOf(view *nativeView) *collection {
	state, _ := objc.Bound(view.object).(*collection)
	return state
}

func (win *nativeWindow) NewCollection(itemWidth, itemHeight int, selection ui.SelectionMode) component.NativeView {
	defer objc.AutoreleasePool()()
	scroll := newView(collectionClass(), objc.MakeRect(0, 0, 320, 240))
	objc.SendVO(scroll.id, selSetHasVerticalScroller, 1)
	objc.SendVO(scroll.id, selSetAutohidesScrollers, 1)
	if itemWidth <= 0 {
		itemWidth = 96
	}
	if itemHeight <= 0 {
		itemHeight = 96
	}
	layout := newObject(classNSCollectionViewFlowLayout)
	(nsObject{layout}).autorelease()
	objc.SendVS(layout, selSetItemSize, nsSize{Width: float64(itemWidth), Height: float64(itemHeight)})
	objc.SendVD(layout, selSetMinimumInteritemSpacing, 8)
	objc.SendVD(layout, selSetMinimumLineSpacing, 8)
	objc.SendVE(layout, selSetSectionInset, nsEdgeInsets{Top: 8, Left: 8, Bottom: 8, Right: 8})
	state := &collection{collection: newView(classNSCollectionView, nsRect{}).id}
	(nsObject{state.collection}).autorelease()
	objc.Bind(scroll.id, state)
	objc.SendVO(state.collection, selSetCollectionViewLayout, uintptr(layout))
	objc.SendVO(state.collection, selSetSelectable, boolArgument(selection != ui.SelectionNone))
	objc.SendVO(state.collection, selSetAllowsMultipleSelection, boolArgument(selection == ui.SelectionMultiple))
	objc.SendVOO(state.collection, selRegisterClassForItemWithIdentifier, uintptr(collectionItemClass()),
		uintptr(newString("item").id))
	objc.SendVO(state.collection, selSetDataSource, uintptr(scroll.id))
	objc.SendVO(state.collection, selSetDelegate, uintptr(scroll.id))
	objc.SendVO(scroll.id, selSetDocumentView, uintptr(state.collection))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) SetCollectionItems(items []ui.CollectionItem) {
	defer objc.AutoreleasePool()()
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
	objc.SendV(state.collection, selReloadData)
	state.isQuiet = false
	for _, image := range old {
		if !image.isNil() {
			image.release()
		}
	}
}

func (view *nativeView) SelectedCollectionItems() []string {
	defer objc.AutoreleasePool()()
	state := collectionOf(view)
	if state == nil {
		return nil
	}
	paths := nsArray{nsObject{id(objc.SendO(id(objc.SendO(state.collection, selSelectionIndexPaths)),
		selAllObjects))}}
	var indexes []int
	for _, path := range paths.objects() {
		indexes = append(indexes, int(objc.SendO(path, selItem)))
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
	defer objc.AutoreleasePool()()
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
			paths = append(paths, id(objc.SendOOO(classNSIndexPath, selIndexPathForItemInSection,
				uintptr(index), 0)))
		}
	}
	set := objc.SendOO(classNSSet, selSetWithArray, uintptr(newArray(paths...).id))
	state.isQuiet = true
	objc.SendVO(state.collection, selSetSelectionIndexPaths, set)
	state.isQuiet = false
}

// ---- Breadcrumbs ----

// breadcrumbs is the state of the target of a path control.
type breadcrumbs struct {
	path id
}

var pathTargetClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKPathTarget", "NSObject", nil,
		objc.Method{Selector: "clicked:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*breadcrumbs)
			item := id(objc.SendO(state.path, selClickedPathItem))
			if item == 0 {
				return
			}
			items := nsArray{nsObject{id(objc.SendO(state.path, selPathItems))}}
			if index := slices.Index(items.objects(), item); index >= 0 {
				sendFromView(state.path, component.ActivateEvent{Index: index})
			}
		}},
	)
})

func (win *nativeWindow) NewBreadcrumbs() component.NativeView {
	defer objc.AutoreleasePool()()
	path := newView(classNSPathControl, nsRect{})
	const nsPathStyleStandard = 0
	objc.SendVO(path.id, selSetPathStyle, nsPathStyleStandard)
	target := newObject(pathTargetClass())
	objc.Bind(target, &breadcrumbs{path: path.id})
	objc.SendVO(path.id, selSetTarget, uintptr(target))
	objc.SendVO(path.id, selSetAction, uintptr(selClicked))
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
	defer objc.AutoreleasePool()()
	items := make([]id, len(titles))
	for i, title := range titles {
		item := newObject(classNSPathControlItem)
		(nsObject{item}).autorelease()
		objc.SendVO(item, selSetTitle, uintptr(newString(title).id))
		items[i] = item
	}
	objc.SendVO(view.object, selSetPathItems, uintptr(newArray(items...).id))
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
		objc.SendVO(state.pages.id, selSetSegmentCount, uintptr(visible))
		for i := range visible {
			objc.SendVOO(state.pages.id, selSetLabelForSegment, uintptr(newString(fmt.Sprint(start+i+1)).id),
				uintptr(i))
			objc.SendVDO(state.pages.id, selSetWidthForSegment, 0, uintptr(i))
		}
		objc.SendVO(state.pages.id, selSetSelectedSegment, uintptr(state.selected-start))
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
	return objc.DefineClass("GKPagination", "GKLayoutView", nil,
		objc.Method{Selector: "layout", Shape: "v:", Function: func(self id) {
			objc.SuperSendV(self, layoutViewClass(), selLayout)
			state := objc.Bound(self).(*pagination)
			bounds := state.view.bounds()
			button := state.previous.fittingSize()
			height := bounds.Size.Height
			state.previous.setFrame(objc.MakeRect(0, (height-button.Height)/2, button.Width, button.Height))
			state.next.setFrame(objc.MakeRect(bounds.Size.Width-button.Width, (height-button.Height)/2, button.Width,
				button.Height))
			middle := state.middle()
			size := middle.fittingSize()
			middle.setFrame(objc.MakeRect((bounds.Size.Width-size.Width)/2, (height-size.Height)/2, size.Width, size.Height))
		}},
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			state := objc.Bound(self).(*pagination)
			button := state.previous.fittingSize()
			size := state.middle().fittingSize()
			return nsSize{Width: button.Width*2 + size.Width + 16, Height: max(button.Height, size.Height)}
		}},
		objc.Method{Selector: "goPrevious:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*pagination)
			state.choose(state.selected - 1)
		}},
		objc.Method{Selector: "goNext:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*pagination)
			state.choose(state.selected + 1)
		}},
		objc.Method{Selector: "pick:", Shape: "v:o", Function: func(self id, _ uintptr) {
			state := objc.Bound(self).(*pagination)
			state.choose(state.windowStart() + int(objc.SendO(state.pages.id, selSelectedSegment)))
		}},
	)
})

func (win *nativeWindow) NewPagination(count, selected int, isCompact bool) component.NativeView {
	defer objc.AutoreleasePool()()
	view := newView(paginationClass(), nsRect{})
	state := &pagination{view: view, label: labelWithString(""), count: count, selected: selected,
		isCompact: isCompact}
	state.previous = buttonWithImage(systemSymbol("chevron.left", "Previous page"), view.id, selGoPrevious)
	state.next = buttonWithImage(systemSymbol("chevron.right", "Next page"), view.id, selGoNext)
	state.pages = nsControl{newView(classNSSegmentedControl, nsRect{})}
	state.pages.autorelease()
	const nsSegmentSwitchTrackingSelectOne = 0
	objc.SendVO(state.pages.id, selSetTrackingMode, nsSegmentSwitchTrackingSelectOne)
	state.pages.setTarget(view.id)
	state.pages.setAction(selPick)
	objc.Bind(view.id, state)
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
	defer objc.AutoreleasePool()()
	state, ok := objc.Bound(view.object).(*pagination)
	if !ok {
		return
	}
	state.count, state.selected = count, selected
	state.update()
}
