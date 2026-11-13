//go:build linux && cgo

package gtk

import "unsafe"

// GTK objects have one address for each class and each interface that they
// have. These methods give an object as another of its classes, as the cast
// macros of GTK do. They do not check the class.

func (object *gAction) asSimpleAction() *gSimpleAction {
	return (*gSimpleAction)(unsafe.Pointer(object))
}

func (object *gListModel) asStringList() *gtkStringList {
	return (*gtkStringList)(unsafe.Pointer(object))
}

func (object *gListStore) asListModel() *gListModel {
	return (*gListModel)(unsafe.Pointer(object))
}

func (object *gMenu) asMenuModel() *gMenuModel {
	return (*gMenuModel)(unsafe.Pointer(object))
}

func (object *gMenu) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gObject) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *gObject) asWindow() *gtkWindow {
	return (*gtkWindow)(unsafe.Pointer(object))
}

func (object *gSimpleAction) asAction() *gAction {
	return (*gAction)(unsafe.Pointer(object))
}

func (object *gSimpleActionGroup) asActionGroup() *gActionGroup {
	return (*gActionGroup)(unsafe.Pointer(object))
}

func (object *gSimpleActionGroup) asActionMap() *gActionMap {
	return (*gActionMap)(unsafe.Pointer(object))
}

func (object *gdkPaintable) asIcon() *gIcon {
	return (*gIcon)(unsafe.Pointer(object))
}

func (object *gdkSurface) asToplevel() *gdkToplevel {
	return (*gdkToplevel)(unsafe.Pointer(object))
}

func (object *gtkAccessible) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *gtkCssProvider) asStyleProvider() *gtkStyleProvider {
	return (*gtkStyleProvider)(unsafe.Pointer(object))
}

func (object *gtkCustomSorter) asSorter() *gtkSorter {
	return (*gtkSorter)(unsafe.Pointer(object))
}

func (object *gtkDragSource) asEventController() *gtkEventController {
	return (*gtkEventController)(unsafe.Pointer(object))
}

func (object *gtkDropTarget) asEventController() *gtkEventController {
	return (*gtkEventController)(unsafe.Pointer(object))
}

func (object *gtkDropTargetAsync) asEventController() *gtkEventController {
	return (*gtkEventController)(unsafe.Pointer(object))
}

func (object *gtkEventController) asShortcutController() *gtkShortcutController {
	return (*gtkShortcutController)(unsafe.Pointer(object))
}

func (object *gtkFlattenListModel) asListModel() *gListModel {
	return (*gListModel)(unsafe.Pointer(object))
}

func (object *gtkGesture) asEventController() *gtkEventController {
	return (*gtkEventController)(unsafe.Pointer(object))
}

func (object *gtkGesture) asGestureSingle() *gtkGestureSingle {
	return (*gtkGestureSingle)(unsafe.Pointer(object))
}

func (object *gtkMediaStream) asPaintable() *gdkPaintable {
	return (*gdkPaintable)(unsafe.Pointer(object))
}

func (object *gtkMultiSelection) asSelectionModel() *gtkSelectionModel {
	return (*gtkSelectionModel)(unsafe.Pointer(object))
}

func (object *gtkNative) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *gtkNoSelection) asSelectionModel() *gtkSelectionModel {
	return (*gtkSelectionModel)(unsafe.Pointer(object))
}

func (object *gtkRoot) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *gtkScrolledWindow) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *gtkSelectionModel) asSingleSelection() *gtkSingleSelection {
	return (*gtkSingleSelection)(unsafe.Pointer(object))
}

func (object *gtkSingleSelection) asSelectionModel() *gtkSelectionModel {
	return (*gtkSelectionModel)(unsafe.Pointer(object))
}

func (object *gtkSorter) asColumnViewSorter() *gtkColumnViewSorter {
	return (*gtkColumnViewSorter)(unsafe.Pointer(object))
}

func (object *gtkStringList) asListModel() *gListModel {
	return (*gListModel)(unsafe.Pointer(object))
}

func (object *gtkTreeListModel) asListModel() *gListModel {
	return (*gListModel)(unsafe.Pointer(object))
}

func (object *gtkWidget) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkWidget) asTypeInstance() *gTypeInstance {
	return (*gTypeInstance)(unsafe.Pointer(object))
}

func (object *gtkWidget) asAboutDialog() *gtkAboutDialog {
	return (*gtkAboutDialog)(unsafe.Pointer(object))
}

func (object *gtkWidget) asAccessible() *gtkAccessible {
	return (*gtkAccessible)(unsafe.Pointer(object))
}

func (object *gtkWidget) asBox() *gtkBox {
	return (*gtkBox)(unsafe.Pointer(object))
}

func (object *gtkWidget) asButton() *gtkButton {
	return (*gtkButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asCalendar() *gtkCalendar {
	return (*gtkCalendar)(unsafe.Pointer(object))
}

func (object *gtkWidget) asCenterBox() *gtkCenterBox {
	return (*gtkCenterBox)(unsafe.Pointer(object))
}

func (object *gtkWidget) asCheckButton() *gtkCheckButton {
	return (*gtkCheckButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asColorDialogButton() *gtkColorDialogButton {
	return (*gtkColorDialogButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asColumnView() *gtkColumnView {
	return (*gtkColumnView)(unsafe.Pointer(object))
}

func (object *gtkWidget) asDrawingArea() *gtkDrawingArea {
	return (*gtkDrawingArea)(unsafe.Pointer(object))
}

func (object *gtkWidget) asDropDown() *gtkDropDown {
	return (*gtkDropDown)(unsafe.Pointer(object))
}

func (object *gtkWidget) asEditable() *gtkEditable {
	return (*gtkEditable)(unsafe.Pointer(object))
}

func (object *gtkWidget) asEntry() *gtkEntry {
	return (*gtkEntry)(unsafe.Pointer(object))
}

func (object *gtkWidget) asExpander() *gtkExpander {
	return (*gtkExpander)(unsafe.Pointer(object))
}

func (object *gtkWidget) asFlowBoxChild() *gtkFlowBoxChild {
	return (*gtkFlowBoxChild)(unsafe.Pointer(object))
}

func (object *gtkWidget) asFontDialogButton() *gtkFontDialogButton {
	return (*gtkFontDialogButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asFrame() *gtkFrame {
	return (*gtkFrame)(unsafe.Pointer(object))
}

func (object *gtkWidget) asGrid() *gtkGrid {
	return (*gtkGrid)(unsafe.Pointer(object))
}

func (object *gtkWidget) asGridView() *gtkGridView {
	return (*gtkGridView)(unsafe.Pointer(object))
}

func (object *gtkWidget) asImage() *gtkImage {
	return (*gtkImage)(unsafe.Pointer(object))
}

func (object *gtkWidget) asLabel() *gtkLabel {
	return (*gtkLabel)(unsafe.Pointer(object))
}

func (object *gtkWidget) asLevelBar() *gtkLevelBar {
	return (*gtkLevelBar)(unsafe.Pointer(object))
}

func (object *gtkWidget) asLinkButton() *gtkLinkButton {
	return (*gtkLinkButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asListBox() *gtkListBox {
	return (*gtkListBox)(unsafe.Pointer(object))
}

func (object *gtkWidget) asListView() *gtkListView {
	return (*gtkListView)(unsafe.Pointer(object))
}

func (object *gtkWidget) asMenuButton() *gtkMenuButton {
	return (*gtkMenuButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asNotebook() *gtkNotebook {
	return (*gtkNotebook)(unsafe.Pointer(object))
}

func (object *gtkWidget) asOrientable() *gtkOrientable {
	return (*gtkOrientable)(unsafe.Pointer(object))
}

func (object *gtkWidget) asOverlay() *gtkOverlay {
	return (*gtkOverlay)(unsafe.Pointer(object))
}

func (object *gtkWidget) asPaned() *gtkPaned {
	return (*gtkPaned)(unsafe.Pointer(object))
}

func (object *gtkWidget) asPasswordEntry() *gtkPasswordEntry {
	return (*gtkPasswordEntry)(unsafe.Pointer(object))
}

func (object *gtkWidget) asPicture() *gtkPicture {
	return (*gtkPicture)(unsafe.Pointer(object))
}

func (object *gtkWidget) asPopover() *gtkPopover {
	return (*gtkPopover)(unsafe.Pointer(object))
}

func (object *gtkWidget) asProgressBar() *gtkProgressBar {
	return (*gtkProgressBar)(unsafe.Pointer(object))
}

func (object *gtkWidget) asRange() *gtkRange {
	return (*gtkRange)(unsafe.Pointer(object))
}

func (object *gtkWidget) asRevealer() *gtkRevealer {
	return (*gtkRevealer)(unsafe.Pointer(object))
}

func (object *gtkWidget) asRoot() *gtkRoot {
	return (*gtkRoot)(unsafe.Pointer(object))
}

func (object *gtkWidget) asScale() *gtkScale {
	return (*gtkScale)(unsafe.Pointer(object))
}

func (object *gtkWidget) asScrolledWindow() *gtkScrolledWindow {
	return (*gtkScrolledWindow)(unsafe.Pointer(object))
}

func (object *gtkWidget) asSearchEntry() *gtkSearchEntry {
	return (*gtkSearchEntry)(unsafe.Pointer(object))
}

func (object *gtkWidget) asSpinButton() *gtkSpinButton {
	return (*gtkSpinButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asSpinner() *gtkSpinner {
	return (*gtkSpinner)(unsafe.Pointer(object))
}

func (object *gtkWidget) asStack() *gtkStack {
	return (*gtkStack)(unsafe.Pointer(object))
}

func (object *gtkWidget) asSwitch() *gtkSwitch {
	return (*gtkSwitch)(unsafe.Pointer(object))
}

func (object *gtkWidget) asText() *gtkText {
	return (*gtkText)(unsafe.Pointer(object))
}

func (object *gtkWidget) asTextView() *gtkTextView {
	return (*gtkTextView)(unsafe.Pointer(object))
}

func (object *gtkWidget) asToggleButton() *gtkToggleButton {
	return (*gtkToggleButton)(unsafe.Pointer(object))
}

func (object *gtkWidget) asTreeExpander() *gtkTreeExpander {
	return (*gtkTreeExpander)(unsafe.Pointer(object))
}

func (object *gtkWidget) asVideo() *gtkVideo {
	return (*gtkVideo)(unsafe.Pointer(object))
}

func (object *gtkWidget) asViewport() *gtkViewport {
	return (*gtkViewport)(unsafe.Pointer(object))
}

func (object *gtkWidget) asWindow() *gtkWindow {
	return (*gtkWindow)(unsafe.Pointer(object))
}

func (object *gtkWindow) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkWindow) asAccessible() *gtkAccessible {
	return (*gtkAccessible)(unsafe.Pointer(object))
}

func (object *gtkWindow) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *webkitWebView) asWidget() *gtkWidget {
	return (*gtkWidget)(unsafe.Pointer(object))
}

func (object *gtkEventController) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkPaintable) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gFile) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkListItemFactory) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkGesture) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkTreeListRow) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gListStore) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkSelectionModel) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkIMContext) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkTexture) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkSurface) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkTextBuffer) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkDropTargetAsync) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gInputStream) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkDropTarget) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkDragSource) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkAccessible) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gSettings) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gListModel) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkMonitor) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkDrop) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gDBusConnection) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gCancellable) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *pangoLayout) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkUriLauncher) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkTreeListModel) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkTextTag) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkStringList) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkSorter) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkShortcutAction) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkShortcut) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkSettings) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkPrintOperation) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkMediaStream) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkFileLauncher) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkFileFilter) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkFileDialog) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkCustomSorter) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gtkColumnViewColumn) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gSimpleActionGroup) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gSimpleAction) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gMenuItem) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gIcon) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkSeat) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkContentProvider) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gdkClipboard) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gAppInfo) asObject() *gObject {
	return (*gObject)(unsafe.Pointer(object))
}

func (object *gObject) asObject() *gObject {
	return object
}

func (object *gdkTexture) asPaintable() *gdkPaintable {
	return (*gdkPaintable)(unsafe.Pointer(object))
}
