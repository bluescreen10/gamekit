package component

import (
	"errors"
	"slices"
	"strings"

	"github.com/bluescreen10/gamekit/ui"
)

// imageIcons converts images to icon sources.
func imageIcons(count int, image func(int) ui.IconSource) []ui.IconSource {
	sources := make([]ui.IconSource, count)
	for i := range sources {
		sources[i] = image(i)
	}
	return sources
}

// ---- Table and list ----

// table is the native list of list views, table views, and the command
// palette. A table has a header row.
type table struct {
	*widgetBase
	columns   []ui.TableColumn
	rowIDs    []string
	selection ui.SelectionMode
	sort      ui.SortDescriptor
	selects   listeners[ui.SelectionIDsHandler]
	activates listeners[ui.ActionHandler]
	sorts     listeners[func(ui.SortDescriptor)]
}

func (w *Window) newTable(list bool, columns []ui.TableColumn, selection ui.SelectionMode, owner EventReceiver) (*table, error) {
	window, err := w.windowHandle()
	if err != nil {
		return nil, err
	}
	result := &table{columns: append([]ui.TableColumn(nil), columns...), selection: selection}
	if owner == nil {
		owner = result
	}
	native := window.NewTable(list, columns, selection)
	role := ui.RoleTable
	if list {
		role = ui.RoleList
	}
	if result.widgetBase, err = w.newComponent(native, role, owner); err != nil {
		return nil, err
	}
	return result, nil
}

// setRows replaces the rows of the table and keeps the selected rows that
// stay.
func (t *table) setRows(rows []TableRow) error {
	native := t.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	selected := t.SelectedIDs()
	native.SetRows(rows)
	t.rowIDs = make([]string, len(rows))
	for i, row := range rows {
		t.rowIDs[i] = row.ID
	}
	kept := slices.DeleteFunc(selected, func(id string) bool {
		return !slices.Contains(t.rowIDs, id)
	})
	t.selectIDs(kept)
	return nil
}

func (t *table) SelectedIDs() []string {
	native := t.nativeView()
	if native == nil {
		return nil
	}
	return native.SelectedRows()
}

func (t *table) selectIDs(ids []string) {
	if native := t.nativeView(); native != nil {
		native.SelectRows(ids)
	}
}

func (t *table) SetSelectedIDs(ids []string) error {
	if err := ui.ValidateSelectedIDs(t.rowIDs, ids, t.selection); err != nil {
		return err
	}
	if t.nativeView() == nil {
		return ui.ErrClosed
	}
	t.selectIDs(ids)
	return nil
}

func (t *table) ScrollToItem(id string) error {
	native := t.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	if !native.ScrollToRow(id) {
		return errors.New("ui: item does not exist")
	}
	return nil
}

func (t *table) OnSelectionChange(handler ui.SelectionIDsHandler) ui.Unsubscribe {
	return subscribe(&t.selects, handler, handler == nil)
}

func (t *table) OnActivate(handler ui.ActionHandler) ui.Unsubscribe {
	return subscribe(&t.activates, handler, handler == nil)
}

func (t *table) ReceiveEvent(event any) {
	switch event := event.(type) {
	case ChangeEvent:
		ids := t.SelectedIDs()
		each(&t.selects, func(handler ui.SelectionIDsHandler) {
			handler(append([]string(nil), ids...))
		})
	case ActivateEvent:
		id := event.ID
		each(&t.activates, func(handler ui.ActionHandler) {
			handler(id)
		})
	case SortEvent:
		t.sort = ui.SortDescriptor{ColumnID: event.Column, Ascending: event.Ascending}
		sort := t.sort
		each(&t.sorts, func(handler func(ui.SortDescriptor)) {
			handler(sort)
		})
	}
}

func (t *table) PreferredSize() ui.Size {
	return ui.Size{Width: 320, Height: 200}
}

type listView struct {
	*table
	items []ui.ListItem
}

// CreateListView implements ui.Window.CreateListView.
func (w *Window) CreateListView(options ui.ListViewOptions) (ui.ListView, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	result := &listView{}
	created, err := w.newTable(true, []ui.TableColumn{{ID: "text"}}, options.Selection, nil)
	if err != nil {
		return nil, err
	}
	result.table = created
	if err := result.SetItems(options.Items); err != nil {
		result.Close()
		return nil, err
	}
	if err := result.SetSelectedIDs(options.SelectedIDs); err != nil {
		result.Close()
		return nil, err
	}
	return result, nil
}

func (l *listView) Items() []ui.ListItem {
	return append([]ui.ListItem(nil), l.items...)
}

func (l *listView) SetItems(items []ui.ListItem) error {
	if err := (ui.ListViewOptions{Items: items}).Validate(); err != nil {
		return err
	}
	rows := make([]TableRow, len(items))
	for i, item := range items {
		rows[i] = TableRow{ID: item.ID, Cells: []string{item.Text}, Detail: item.Detail, Icon: item.Icon}
	}
	if err := l.setRows(rows); err != nil {
		return err
	}
	l.items = append([]ui.ListItem(nil), items...)
	return nil
}

type tableView struct {
	*table
	rows []ui.TableRow
}

// CreateTableView implements ui.Window.CreateTableView.
func (w *Window) CreateTableView(options ui.TableViewOptions) (ui.TableView, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	result := &tableView{}
	created, err := w.newTable(false, options.Columns, options.Selection, nil)
	if err != nil {
		return nil, err
	}
	result.table = created
	if err := result.SetRows(options.Rows); err != nil {
		result.Close()
		return nil, err
	}
	if err := result.SetSelectedIDs(options.SelectedIDs); err != nil {
		result.Close()
		return nil, err
	}
	return result, nil
}

func (t *tableView) Columns() []ui.TableColumn {
	return append([]ui.TableColumn(nil), t.columns...)
}

func (t *tableView) Rows() []ui.TableRow {
	return append([]ui.TableRow(nil), t.rows...)
}

func (t *tableView) SetRows(rows []ui.TableRow) error {
	if err := (ui.TableViewOptions{Columns: t.columns, Rows: rows}).Validate(); err != nil {
		return err
	}
	nativeRows := make([]TableRow, len(rows))
	for i, row := range rows {
		nativeRows[i] = TableRow{ID: row.ID, Cells: make([]string, len(t.columns))}
		for j, column := range t.columns {
			nativeRows[i].Cells[j] = row.Values[column.ID]
		}
	}
	if err := t.setRows(nativeRows); err != nil {
		return err
	}
	t.rows = append([]ui.TableRow(nil), rows...)
	return nil
}

func (t *tableView) Sort() ui.SortDescriptor {
	return t.sort
}

func (t *tableView) OnSortChange(handler func(ui.SortDescriptor)) ui.Unsubscribe {
	return subscribe(&t.sorts, handler, handler == nil)
}

func (t *tableView) PreferredSize() ui.Size {
	width := 0
	for _, column := range t.columns {
		width += max(column.Width, 80)
	}
	return ui.Size{Width: max(width, 200), Height: 200}
}

// ---- Outline ----

type OutlineNode struct {
	Depth       int
	HasChildren bool
	Group       bool
	ID, Text    string
	Badge       string
	Icon        ui.IconSource
}

type outline struct {
	*widgetBase
	selection ui.SelectionMode
	known     []string
	expands   listeners[ui.ActionHandler]
	selects   listeners[ui.SelectionIDsHandler]
}

func (w *Window) newOutline(navigation bool, selection ui.SelectionMode, role ui.AccessibilityRole, owner EventReceiver) (*outline, error) {
	window, err := w.windowHandle()
	if err != nil {
		return nil, err
	}
	result := &outline{selection: selection}
	native := window.NewOutline(navigation, selection == ui.SelectionMultiple)
	if result.widgetBase, err = w.newComponent(native, role, owner); err != nil {
		return nil, err
	}
	return result, nil
}

func (o *outline) setNodes(parent *string, nodes []OutlineNode) error {
	native := o.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	native.SetOutlineNodes(parent, nodes)
	return nil
}

func (o *outline) SelectedIDs() []string {
	native := o.nativeView()
	if native == nil {
		return nil
	}
	return native.SelectedOutlineItems()
}

func (o *outline) SetSelectedIDs(ids []string) error {
	if err := ui.ValidateSelectedIDs(o.known, ids, o.selection); err != nil {
		return err
	}
	native := o.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	native.SelectOutlineItems(ids)
	return nil
}

func (o *outline) OnSelectionChange(handler ui.SelectionIDsHandler) ui.Unsubscribe {
	return subscribe(&o.selects, handler, handler == nil)
}

func (o *outline) ReceiveEvent(event any) {
	switch event := event.(type) {
	case ChangeEvent:
		ids := o.SelectedIDs()
		each(&o.selects, func(handler ui.SelectionIDsHandler) {
			handler(append([]string(nil), ids...))
		})
	case ExpandEvent:
		id := event.ID
		each(&o.expands, func(handler ui.ActionHandler) {
			handler(id)
		})
	}
}

func (o *outline) PreferredSize() ui.Size {
	return ui.Size{Width: 240, Height: 300}
}

type treeView struct {
	*outline
	roots []ui.TreeNode
}

func flattenTree(nodes []ui.TreeNode, depth int, out *[]OutlineNode, ids *[]string) error {
	for _, node := range nodes {
		if node.ID == "" {
			return errors.New("ui: tree node has no ID")
		}
		if slices.Contains(*ids, node.ID) {
			return errors.New("ui: duplicate tree node ID " + node.ID)
		}
		*ids = append(*ids, node.ID)
		*out = append(*out, OutlineNode{
			Depth: depth, ID: node.ID, Text: node.Text, Icon: node.Icon,
			HasChildren: node.HasChildren || len(node.Children) > 0,
		})
		if err := flattenTree(node.Children, depth+1, out, ids); err != nil {
			return err
		}
	}
	return nil
}

// CreateTreeView implements ui.Window.CreateTreeView.
func (w *Window) CreateTreeView(options ui.TreeViewOptions) (ui.TreeView, error) {
	result := &treeView{}
	created, err := w.newOutline(false, options.Selection, ui.RoleTree, result)
	if err != nil {
		return nil, err
	}
	result.outline = created
	if err := result.SetRoots(options.Roots); err != nil {
		result.Close()
		return nil, err
	}
	return result, nil
}

func (t *treeView) Roots() []ui.TreeNode {
	return append([]ui.TreeNode(nil), t.roots...)
}

func (t *treeView) SetRoots(roots []ui.TreeNode) error {
	var nodes []OutlineNode
	var ids []string
	if err := flattenTree(roots, 0, &nodes, &ids); err != nil {
		return err
	}
	if err := t.setNodes(nil, nodes); err != nil {
		return err
	}
	t.roots = append([]ui.TreeNode(nil), roots...)
	t.known = ids
	return nil
}

// replaceChildren returns roots with the children of id replaced.
func replaceChildren(nodes []ui.TreeNode, id string, children []ui.TreeNode) ([]ui.TreeNode, bool) {
	result := append([]ui.TreeNode(nil), nodes...)
	for i := range result {
		if result[i].ID == id {
			result[i].Children = append([]ui.TreeNode(nil), children...)
			result[i].HasChildren = len(children) > 0
			return result, true
		}
		if updated, found := replaceChildren(result[i].Children, id, children); found {
			result[i].Children = updated
			return result, true
		}
	}
	return result, false
}

func (t *treeView) SetChildren(id string, children []ui.TreeNode) error {
	roots, found := replaceChildren(t.roots, id, children)
	if !found {
		return errors.New("ui: tree node does not exist")
	}
	var nodes []OutlineNode
	var ids []string
	if err := flattenTree(roots, 0, &nodes, &ids); err != nil {
		return err
	}
	var subtree []OutlineNode
	var subtreeIDs []string
	if err := flattenTree(children, 0, &subtree, &subtreeIDs); err != nil {
		return err
	}
	if err := t.setNodes(&id, subtree); err != nil {
		return err
	}
	t.roots = roots
	t.known = ids
	return nil
}

func (t *treeView) IsExpanded(id string) bool {
	native := t.nativeView()
	if native == nil {
		return false
	}
	return native.IsOutlineItemExpanded(id)
}

func (t *treeView) SetExpanded(id string, expanded bool) error {
	native := t.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	if !native.SetOutlineItemExpanded(id, expanded) {
		return errors.New("ui: tree node does not exist")
	}
	return nil
}

func (t *treeView) OnExpand(handler ui.ActionHandler) ui.Unsubscribe {
	return subscribe(&t.expands, handler, handler == nil)
}

type navigationList struct {
	*outline
	sections []ui.NavigationSection
	changes  listeners[ui.ActionHandler]
}

// CreateNavigationList implements ui.Window.CreateNavigationList.
func (w *Window) CreateNavigationList(options ui.NavigationListOptions) (ui.NavigationList, error) {
	result := &navigationList{}
	created, err := w.newOutline(true, ui.SelectionSingle, ui.RoleNavigation, result)
	if err != nil {
		return nil, err
	}
	result.outline = created
	if err := result.SetSections(options.Sections); err != nil {
		result.Close()
		return nil, err
	}
	if options.SelectedID != "" {
		if err := result.SetSelectedID(options.SelectedID); err != nil {
			result.Close()
			return nil, err
		}
	}
	return result, nil
}

func (n *navigationList) ReceiveEvent(event any) {
	n.outline.ReceiveEvent(event)
	if _, ok := event.(ChangeEvent); ok {
		id := n.SelectedID()
		each(&n.changes, func(handler ui.ActionHandler) {
			handler(id)
		})
	}
}

func (n *navigationList) Sections() []ui.NavigationSection {
	return append([]ui.NavigationSection(nil), n.sections...)
}

func (n *navigationList) SetSections(sections []ui.NavigationSection) error {
	var nodes []OutlineNode
	var ids []string
	for _, section := range sections {
		if section.Title != "" {
			nodes = append(nodes, OutlineNode{ID: "section:" + section.ID, Text: section.Title, Group: true, HasChildren: true})
		}
		depth := 0
		if section.Title != "" {
			depth = 1
		}
		for _, item := range section.Items {
			if item.ID == "" || slices.Contains(ids, item.ID) {
				return errors.New("ui: navigation items need unique IDs")
			}
			ids = append(ids, item.ID)
			nodes = append(nodes, OutlineNode{Depth: depth, ID: item.ID, Text: item.Text, Icon: item.Icon, Badge: item.Badge})
		}
	}
	if err := n.setNodes(nil, nodes); err != nil {
		return err
	}
	n.sections = append([]ui.NavigationSection(nil), sections...)
	n.known = ids
	return nil
}

func (n *navigationList) SelectedID() string {
	if ids := n.SelectedIDs(); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

func (n *navigationList) SetSelectedID(id string) error {
	if id == "" {
		return n.SetSelectedIDs(nil)
	}
	return n.SetSelectedIDs([]string{id})
}

func (n *navigationList) OnChange(handler ui.ActionHandler) ui.Unsubscribe {
	return subscribe(&n.changes, handler, handler == nil)
}

// ---- Collection view ----

type collectionView struct {
	*widgetBase
	items     []ui.CollectionItem
	selection ui.SelectionMode
	selects   listeners[ui.SelectionIDsHandler]
	activates listeners[ui.ActionHandler]
}

// CreateCollectionView implements ui.Window.CreateCollectionView.
func (w *Window) CreateCollectionView(options ui.CollectionViewOptions) (ui.CollectionView, error) {
	window, err := w.windowHandle()
	if err != nil {
		return nil, err
	}
	result := &collectionView{selection: options.Selection}
	native := window.NewCollection(options.ItemSize.Width, options.ItemSize.Height, options.Selection)
	if result.widgetBase, err = w.newComponent(native, ui.RoleGrid, result); err != nil {
		return nil, err
	}
	if err := result.SetItems(options.Items); err != nil {
		result.Close()
		return nil, err
	}
	return result, nil
}

func (c *collectionView) Items() []ui.CollectionItem {
	return append([]ui.CollectionItem(nil), c.items...)
}

func (c *collectionView) ids(items []ui.CollectionItem) []string {
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}

func (c *collectionView) SetItems(items []ui.CollectionItem) error {
	ids := c.ids(items)
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			return errors.New("ui: collection items need unique IDs")
		}
		seen[id] = true
	}
	native := c.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	native.SetCollectionItems(items)
	c.items = append([]ui.CollectionItem(nil), items...)
	return nil
}

func (c *collectionView) SelectedIDs() []string {
	native := c.nativeView()
	if native == nil {
		return nil
	}
	return native.SelectedCollectionItems()
}

func (c *collectionView) SetSelectedIDs(ids []string) error {
	if err := ui.ValidateSelectedIDs(c.ids(c.items), ids, c.selection); err != nil {
		return err
	}
	native := c.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	native.SelectCollectionItems(ids)
	return nil
}

func (c *collectionView) OnSelectionChange(handler ui.SelectionIDsHandler) ui.Unsubscribe {
	return subscribe(&c.selects, handler, handler == nil)
}

func (c *collectionView) OnActivate(handler ui.ActionHandler) ui.Unsubscribe {
	return subscribe(&c.activates, handler, handler == nil)
}

func (c *collectionView) ReceiveEvent(event any) {
	if _, ok := event.(ChangeEvent); ok {
		ids := c.SelectedIDs()
		each(&c.selects, func(handler ui.SelectionIDsHandler) {
			handler(append([]string(nil), ids...))
		})
	}
}

func (c *collectionView) PreferredSize() ui.Size {
	return ui.Size{Width: 320, Height: 240}
}

// ---- Breadcrumbs ----

type breadcrumbs struct {
	*widgetBase
	items     []ui.BreadcrumbItem
	activates listeners[ui.ActionHandler]
}

// CreateBreadcrumbs implements ui.Window.CreateBreadcrumbs.
func (w *Window) CreateBreadcrumbs(options ui.BreadcrumbsOptions) (ui.Breadcrumbs, error) {
	window, err := w.windowHandle()
	if err != nil {
		return nil, err
	}
	result := &breadcrumbs{}
	if result.widgetBase, err = w.newComponent(window.NewBreadcrumbs(), ui.RoleNavigation, result); err != nil {
		return nil, err
	}
	if err := result.SetItems(options.Items); err != nil {
		result.Close()
		return nil, err
	}
	return result, nil
}

func (b *breadcrumbs) Items() []ui.BreadcrumbItem {
	return append([]ui.BreadcrumbItem(nil), b.items...)
}

func (b *breadcrumbs) SetItems(items []ui.BreadcrumbItem) error {
	titles := make([]string, len(items))
	seen := map[string]bool{}
	for i, item := range items {
		if item.ID == "" || seen[item.ID] {
			return errors.New("ui: breadcrumb items need unique IDs")
		}
		seen[item.ID] = true
		titles[i] = item.Text
	}
	native := b.nativeView()
	if native == nil {
		return ui.ErrClosed
	}
	native.SetBreadcrumbs(titles)
	b.items = append([]ui.BreadcrumbItem(nil), items...)
	return nil
}

func (b *breadcrumbs) OnActivate(handler ui.ActionHandler) ui.Unsubscribe {
	return subscribe(&b.activates, handler, handler == nil)
}

func (b *breadcrumbs) ReceiveEvent(event any) {
	activate, ok := event.(ActivateEvent)
	if ok && activate.Index >= 0 && activate.Index < len(b.items) {
		id := b.items[activate.Index].ID
		each(&b.activates, func(handler ui.ActionHandler) {
			handler(id)
		})
	}
}

// ---- Pagination ----

type pagination struct {
	*widgetBase
	count, selected int
	changes         listeners[ui.SelectionChangeHandler]
}

// CreatePagination implements ui.Window.CreatePagination.
func (w *Window) CreatePagination(options ui.PaginationOptions) (ui.Pagination, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	window, err := w.windowHandle()
	if err != nil {
		return nil, err
	}
	result := &pagination{count: options.PageCount, selected: options.SelectedPage}
	native := window.NewPagination(options.PageCount, options.SelectedPage, options.Compact)
	if result.widgetBase, err = w.newComponent(native, ui.RoleNavigation, result); err != nil {
		return nil, err
	}
	return result, nil
}

func (p *pagination) PageCount() int {
	return p.count
}

func (p *pagination) SelectedPage() int {
	return p.selected
}

func (p *pagination) apply() {
	if native := p.nativeView(); native != nil {
		native.SetPagination(p.count, p.selected)
	}
}

func (p *pagination) SetPageCount(count int) error {
	if count <= 0 {
		return errors.New("ui: pagination requires at least one page")
	}
	p.count = count
	p.selected = min(p.selected, count-1)
	p.apply()
	return nil
}

func (p *pagination) SetSelectedPage(page int) error {
	if err := (ui.PaginationOptions{PageCount: p.count, SelectedPage: page}).Validate(); err != nil {
		return err
	}
	p.selected = page
	p.apply()
	return nil
}

func (p *pagination) OnChange(handler ui.SelectionChangeHandler) ui.Unsubscribe {
	return subscribe(&p.changes, handler, handler == nil)
}

func (p *pagination) ReceiveEvent(event any) {
	if change, ok := event.(PageChangeEvent); ok {
		p.selected = change.Page
		page := p.selected
		each(&p.changes, func(handler ui.SelectionChangeHandler) {
			handler(page)
		})
	}
}

// ---- Command palette ----

// commandPalette is a search field above a list of matching commands.
type commandPalette struct {
	*frameContainer
	search    ui.SearchField
	list      *listView
	commands  []ui.Command
	activates listeners[ui.ActionHandler]
}

// CreateCommandPalette implements ui.Window.CreateCommandPalette.
func (w *Window) CreateCommandPalette(options ui.CommandPaletteOptions) (ui.CommandPalette, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	result := &commandPalette{commands: append([]ui.Command(nil), options.Commands...)}
	container, err := w.newFrameContainer(ui.RoleDialog, nil)
	if err != nil {
		return nil, err
	}
	result.frameContainer = container
	placeholder := options.Placeholder
	if placeholder == "" {
		placeholder = "Search commands"
	}
	search, err := w.CreateSearchField(ui.SearchFieldOptions{Placeholder: placeholder})
	if err != nil {
		container.Close()
		return nil, err
	}
	list, err := w.CreateListView(ui.ListViewOptions{Selection: ui.SelectionSingle})
	if err != nil {
		search.Close()
		container.Close()
		return nil, err
	}
	result.search, result.list = search, list.(*listView)
	if err := container.setChildren([]ui.Widget{search, list}); err != nil {
		search.Close()
		list.Close()
		container.Close()
		return nil, err
	}
	container.arrange = func(size ui.Size) {
		height := search.PreferredSize().Height
		search.SetBounds(ui.Rect{Size: ui.Size{Width: size.Width, Height: height}})
		list.SetBounds(ui.Rect{Position: ui.Point{Y: height + 6}, Size: ui.Size{Width: size.Width, Height: max(0, size.Height-height-6)}})
	}
	container.preferred = func() ui.Size {
		return ui.Size{Width: 420, Height: 280}
	}
	search.OnChange(func(string) {
		result.filter()
	})
	search.OnSubmit(func(string) {
		result.activateSelection()
	})
	list.OnActivate(func(id string) {
		result.activate(id)
	})
	result.filter()
	return result, nil
}

func (c *commandPalette) Commands() []ui.Command {
	return append([]ui.Command(nil), c.commands...)
}

func (c *commandPalette) SetCommands(commands []ui.Command) error {
	if err := (ui.CommandPaletteOptions{Commands: commands}).Validate(); err != nil {
		return err
	}
	c.commands = append([]ui.Command(nil), commands...)
	c.filter()
	return nil
}

func (c *commandPalette) Query() string {
	return c.search.Text()
}

func (c *commandPalette) SetQuery(query string) {
	c.search.SetText(query)
	c.filter()
}

// filter shows enabled commands whose text contains every word of the query.
func (c *commandPalette) filter() {
	words := strings.Fields(strings.ToLower(c.search.Text()))
	var items []ui.ListItem
	for _, command := range c.commands {
		if !command.Enabled {
			continue
		}
		text := strings.ToLower(command.Text + " " + command.Detail)
		if slices.ContainsFunc(words, func(word string) bool {
			return !strings.Contains(text, word)
		}) {
			continue
		}
		detail := command.Detail
		if shortcut := platform.ShortcutText(command.Shortcut); shortcut != "" {
			detail = strings.TrimSpace(detail + "  " + shortcut)
		}
		items = append(items, ui.ListItem{ID: command.ID, Text: command.Text, Detail: detail})
	}
	_ = c.list.SetItems(items)
	if len(items) > 0 {
		_ = c.list.SetSelectedIDs([]string{items[0].ID})
	}
}

func (c *commandPalette) activateSelection() {
	if ids := c.list.SelectedIDs(); len(ids) > 0 {
		c.activate(ids[0])
	}
}

func (c *commandPalette) activate(id string) {
	each(&c.activates, func(handler ui.ActionHandler) {
		handler(id)
	})
}

func (c *commandPalette) OnActivate(handler ui.ActionHandler) ui.Unsubscribe {
	return subscribe(&c.activates, handler, handler == nil)
}

var (
	_ ui.ListView       = (*listView)(nil)
	_ ui.TableView      = (*tableView)(nil)
	_ ui.TreeView       = (*treeView)(nil)
	_ ui.NavigationList = (*navigationList)(nil)
	_ ui.CollectionView = (*collectionView)(nil)
	_ ui.Breadcrumbs    = (*breadcrumbs)(nil)
	_ ui.Pagination     = (*pagination)(nil)
	_ ui.CommandPalette = (*commandPalette)(nil)
)
