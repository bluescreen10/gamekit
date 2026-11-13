//go:build linux && cgo

package gtk

import "unsafe"

// The methods and the constructors of the GTK classes. Each one calls the
// function of GTK with the same name, and has Go parameter types: a string
// for a C string, a bool for a gboolean, and an int or a float64 for a number.

func newGCancellable() *gCancellable {
	return gCancellableNew()
}

func newGDBusConnectionForAddressSync(address string, flags gDBusConnectionFlags, observer *gDBusAuthObserver, cancellable *gCancellable, error **gError) *gDBusConnection {
	return gDBusConnectionNewForAddressSync(stringPointer(address), flags, observer, cancellable, error)
}

func newGDBusNodeInfoForXml(xml_data string, error **gError) *gDBusNodeInfo {
	return gDBusNodeInfoNewForXml(stringPointer(xml_data), error)
}

func newGDKContentFormatsBuilder() *gdkContentFormatsBuilder {
	return gdkContentFormatsBuilderNew()
}

func newGDKContentProviderForBytes(mime string, bytes *gBytes) *gdkContentProvider {
	return gdkContentProviderNewForBytes(stringPointer(mime), bytes)
}

func newGDKContentProviderForValue(value *gValue) *gdkContentProvider {
	return gdkContentProviderNewForValue(value)
}

func newGDKContentProviderUnion(providers **gdkContentProvider, count int) *gdkContentProvider {
	return gdkContentProviderNewUnion(providers, gSize(count))
}

func newGDKFileListFromArray(files **gFile, count int) *gdkFileList {
	return gdkFileListNewFromArray(files, gSize(count))
}

func newGDKTextureFromBytes(bytes *gBytes, error **gError) *gdkTexture {
	return gdkTextureNewFromBytes(bytes, error)
}

func newGDateTimeFromUnixUtc(t int64) *gDateTime {
	return gDateTimeNewFromUnixUtc(cInt64(t))
}

func newGDateTimeLocal(year int, month int, day int, hour int, minute int, seconds float64) *gDateTime {
	return gDateTimeNewLocal(gint(year), gint(month), gint(day), gint(hour), gint(minute), gdouble(seconds))
}

func newGDateTimeUtc(year int, month int, day int, hour int, minute int, seconds float64) *gDateTime {
	return gDateTimeNewUtc(gint(year), gint(month), gint(day), gint(hour), gint(minute), gdouble(seconds))
}

func newGFileForPath(path string) *gFile {
	return gFileNewForPath(stringPointer(path))
}

func newGFileForURI(uri string) *gFile {
	return gFileNewForURI(stringPointer(uri))
}

func newGListStore(kind gType) *gListStore {
	return gListStoreNew(kind)
}

func newGMenu() *gMenu {
	return gMenuNew()
}

func newGMenuItem(label string, detailed_action string) *gMenuItem {
	return gMenuItemNew(stringPointer(label), stringPointer(detailed_action))
}

func newGObjectWithProperties(kind gType, count uint, names **cChar, values *gValue) *gObject {
	return gObjectNewWithProperties(kind, cUint(count), names, values)
}

func newGSettings(schema_id string) *gSettings {
	return gSettingsNew(stringPointer(schema_id))
}

func newGSimpleAction(name string, parameter_type *gVariantType) *gSimpleAction {
	return gSimpleActionNew(stringPointer(name), parameter_type)
}

func newGSimpleActionGroup() *gSimpleActionGroup {
	return gSimpleActionGroupNew()
}

func newGSimpleActionStateful(name string, parameter_type *gVariantType, state *gVariant) *gSimpleAction {
	return gSimpleActionNewStateful(stringPointer(name), parameter_type, state)
}

func newGTKAboutDialog() *gtkWidget {
	return gtkAboutDialogNew()
}

func newGTKAdjustment(value float64, lower float64, upper float64, step_increment float64, page_increment float64, page_size float64) *gtkAdjustment {
	return gtkAdjustmentNew(cDouble(value), cDouble(lower), cDouble(upper), cDouble(step_increment), cDouble(page_increment), cDouble(page_size))
}

func newGTKBitsetEmpty() *gtkBitset {
	return gtkBitsetNewEmpty()
}

func newGTKBitsetRange(start uint, n_items uint) *gtkBitset {
	return gtkBitsetNewRange(cUint(start), cUint(n_items))
}

func newGTKBox(orientation gtkOrientation, spacing int) *gtkWidget {
	return gtkBoxNew(orientation, cInt(spacing))
}

func newGTKButton() *gtkWidget {
	return gtkButtonNew()
}

func newGTKButtonFromIconName(icon_name string) *gtkWidget {
	return gtkButtonNewFromIconName(stringPointer(icon_name))
}

func newGTKButtonWithLabel(label string) *gtkWidget {
	return gtkButtonNewWithLabel(stringPointer(label))
}

func newGTKCalendar() *gtkWidget {
	return gtkCalendarNew()
}

func newGTKCenterBox() *gtkWidget {
	return gtkCenterBoxNew()
}

func newGTKCheckButtonWithLabel(label string) *gtkWidget {
	return gtkCheckButtonNewWithLabel(stringPointer(label))
}

func newGTKColorDialog() *gtkColorDialog {
	return gtkColorDialogNew()
}

func newGTKColumnView(model *gtkSelectionModel) *gtkWidget {
	return gtkColumnViewNew(model)
}

func newGTKColumnViewColumn(title string, factory *gtkListItemFactory) *gtkColumnViewColumn {
	return gtkColumnViewColumnNew(stringPointer(title), factory)
}

func newGTKCssProvider() *gtkCssProvider {
	return gtkCSSProviderNew()
}

func newGTKDragSource() *gtkDragSource {
	return gtkDragSourceNew()
}

func newGTKDropDown(model *gListModel, expression *gtkExpression) *gtkWidget {
	return gtkDropDownNew(model, expression)
}

func newGTKDropDownFromStrings(strings **cChar) *gtkWidget {
	return gtkDropDownNewFromStrings(strings)
}

func newGTKDropTarget(arg0 gType, actions gdkDragAction) *gtkDropTarget {
	return gtkDropTargetNew(arg0, actions)
}

func newGTKDropTargetAsync(formats *gdkContentFormats, actions gdkDragAction) *gtkDropTargetAsync {
	return gtkDropTargetAsyncNew(formats, actions)
}

func newGTKEntry() *gtkWidget {
	return gtkEntryNew()
}

func newGTKExpander(label string) *gtkWidget {
	return gtkExpanderNew(stringPointer(label))
}

func newGTKFileDialog() *gtkFileDialog {
	return gtkFileDialogNew()
}

func newGTKFileFilter() *gtkFileFilter {
	return gtkFileFilterNew()
}

func newGTKFileLauncher(file *gFile) *gtkFileLauncher {
	return gtkFileLauncherNew(file)
}

func newGTKFlattenListModel(model *gListModel) *gtkFlattenListModel {
	return gtkFlattenListModelNew(model)
}

func newGTKFontDialog() *gtkFontDialog {
	return gtkFontDialogNew()
}

func newGTKGridView(model *gtkSelectionModel, factory *gtkListItemFactory) *gtkWidget {
	return gtkGridViewNew(model, factory)
}

func newGTKImage() *gtkWidget {
	return gtkImageNew()
}

func newGTKImageFromIconName(name string) *gtkWidget {
	return gtkImageNewFromIconName(stringPointer(name))
}

func newGTKImageFromPaintable(paintable *gdkPaintable) *gtkWidget {
	return gtkImageNewFromPaintable(paintable)
}

func newGTKLabel(text string) *gtkWidget {
	return gtkLabelNew(stringPointer(text))
}

func newGTKLinkButtonWithLabel(uri string, label string) *gtkWidget {
	return gtkLinkButtonNewWithLabel(stringPointer(uri), stringPointer(label))
}

func newGTKListBox() *gtkWidget {
	return gtkListBoxNew()
}

func newGTKListView(model *gtkSelectionModel, factory *gtkListItemFactory) *gtkWidget {
	return gtkListViewNew(model, factory)
}

func newGTKMenuButton() *gtkWidget {
	return gtkMenuButtonNew()
}

func newGTKMultiSelection(model *gListModel) *gtkMultiSelection {
	return gtkMultiSelectionNew(model)
}

func newGTKNoSelection(model *gListModel) *gtkNoSelection {
	return gtkNoSelectionNew(model)
}

func newGTKNotebook() *gtkWidget {
	return gtkNotebookNew()
}

func newGTKOverlay() *gtkWidget {
	return gtkOverlayNew()
}

func newGTKPaned(orientation gtkOrientation) *gtkWidget {
	return gtkPanedNew(orientation)
}

func newGTKPasswordEntry() *gtkWidget {
	return gtkPasswordEntryNew()
}

func newGTKPicture() *gtkWidget {
	return gtkPictureNew()
}

func newGTKPictureForPaintable(paintable *gdkPaintable) *gtkWidget {
	return gtkPictureNewForPaintable(paintable)
}

func newGTKPopover() *gtkWidget {
	return gtkPopoverNew()
}

func newGTKPrintOperation() *gtkPrintOperation {
	return gtkPrintOperationNew()
}

func newGTKProgressBar() *gtkWidget {
	return gtkProgressBarNew()
}

func newGTKRevealer() *gtkWidget {
	return gtkRevealerNew()
}

func newGTKScale(orientation gtkOrientation, adjustment *gtkAdjustment) *gtkWidget {
	return gtkScaleNew(orientation, adjustment)
}

func newGTKScrolledWindow() *gtkWidget {
	return gtkScrolledWindowNew()
}

func newGTKSearchEntry() *gtkWidget {
	return gtkSearchEntryNew()
}

func newGTKShortcut(trigger *gtkShortcutTrigger, action *gtkShortcutAction) *gtkShortcut {
	return gtkShortcutNew(trigger, action)
}

func newGTKShortcutController() *gtkEventController {
	return gtkShortcutControllerNew()
}

func newGTKShortcutControllerForModel(model *gListModel) *gtkEventController {
	return gtkShortcutControllerNewForModel(model)
}

func newGTKSingleSelection(model *gListModel) *gtkSingleSelection {
	return gtkSingleSelectionNew(model)
}

func newGTKSpinButtonWithRange(min float64, max float64, step float64) *gtkWidget {
	return gtkSpinButtonNewWithRange(cDouble(min), cDouble(max), cDouble(step))
}

func newGTKSpinner() *gtkWidget {
	return gtkSpinnerNew()
}

func newGTKStringList(strings **cChar) *gtkStringList {
	return gtkStringListNew(strings)
}

func newGTKSwitch() *gtkWidget {
	return gtkSwitchNew()
}

func newGTKTextTag(name string) *gtkTextTag {
	return gtkTextTagNew(stringPointer(name))
}

func newGTKTextView() *gtkWidget {
	return gtkTextViewNew()
}

func newGTKToggleButton() *gtkWidget {
	return gtkToggleButtonNew()
}

func newGTKToggleButtonWithLabel(label string) *gtkWidget {
	return gtkToggleButtonNewWithLabel(stringPointer(label))
}

func newGTKTreeExpander() *gtkWidget {
	return gtkTreeExpanderNew()
}

func newGTKUriLauncher(uri string) *gtkUriLauncher {
	return gtkUriLauncherNew(stringPointer(uri))
}

func newGTKVideo() *gtkWidget {
	return gtkVideoNew()
}

func newGTKWindow() *gtkWidget {
	return gtkWindowNew()
}

func newGVariantArray(elementType *gVariantType, children **gVariant, count int) *gVariant {
	return gVariantNewArray(elementType, children, gSize(count))
}

func newGVariantBoolean(value bool) *gVariant {
	return gVariantNewBoolean(nativeBool(value))
}

func newGVariantInt32(value int) *gVariant {
	return gVariantNewInt32(cInt(value))
}

func newGVariantInt64(value int64) *gVariant {
	return gVariantNewInt64(cInt64(value))
}

func newGVariantObjectPath(object_path string) *gVariant {
	return gVariantNewObjectPath(stringPointer(object_path))
}

func newGVariantString(value string) *gVariant {
	return gVariantNewString(stringPointer(value))
}

func newGVariantTuple(children **gVariant, count int) *gVariant {
	return gVariantNewTuple(children, gSize(count))
}

func newGVariantType(signature string) *gVariantType {
	return gVariantTypeNew(stringPointer(signature))
}

func newGVariantUint32(value cUint32) *gVariant {
	return gVariantNewUint32(value)
}

func newPangoFontDescription() *pangoFontDescription {
	return pangoFontDescriptionNew()
}

func newWebkitWebView() *webkitWebView {
	return webkitWebViewNew()
}

func (surface *cairoSurface) destroy() {
	cairoSurfaceDestroy(surface)
}

func (surface *cairoSurface) markDirty() {
	cairoSurfaceMarkDirty(surface)
}

func (action *gAction) isEnabled() bool {
	return gActionGetEnabled(action) != 0
}

func (action *gAction) state() *gVariant {
	return gActionGetState(action)
}

func (action *gAction) stateType() *gVariantType {
	return gActionGetStateType(action)
}

func (action_group *gActionGroup) activateAction(action_name string, parameter *gVariant) {
	gActionGroupActivateAction(action_group, stringPointer(action_name), parameter)
}

func (action_map *gActionMap) addAction(action *gAction) {
	gActionMapAddAction(action_map, action)
}

func (action_map *gActionMap) lookupAction(action_name string) *gAction {
	return gActionMapLookupAction(action_map, stringPointer(action_name))
}

func (action_map *gActionMap) removeAction(action_name string) {
	gActionMapRemoveAction(action_map, stringPointer(action_name))
}

func (info *gAppInfo) displayName() string {
	return goString(gAppInfoGetDisplayName(info))
}

func (bytes *gBytes) data(size *gSize) unsafe.Pointer {
	return gBytesGetData(bytes, size)
}

func (bytes *gBytes) unref() {
	gBytesUnref(bytes)
}

func (cancellable *gCancellable) cancel() {
	gCancellableCancel(cancellable)
}

func (connection *gDBusConnection) callSync(busName string, objectPath string, interfaceName string, methodName string, parameters *gVariant, replyType *gVariantType, flags gDBusCallFlags, timeout int, cancellable *gCancellable, err **gError) *gVariant {
	return gDBusConnectionCallSync(connection, stringPointer(busName), stringPointer(objectPath), stringPointer(interfaceName), stringPointer(methodName), parameters, replyType, flags, cInt(timeout), cancellable, err)
}

func (connection *gDBusConnection) closeSync(cancellable *gCancellable, error **gError) bool {
	return gDBusConnectionCloseSync(connection, cancellable, error) != 0
}

func (connection *gDBusConnection) emitSignal(destination string, path string, iface string, signal string, parameters *gVariant, err **gError) bool {
	return gDBusConnectionEmitSignal(connection, stringPointer(destination), stringPointer(path), stringPointer(iface), stringPointer(signal), parameters, err) != 0
}

func (connection *gDBusConnection) flushSync(cancellable *gCancellable, err **gError) bool {
	return gDBusConnectionFlushSync(connection, cancellable, err) != 0
}

func (connection *gDBusConnection) setExitOnClose(exit_on_close bool) {
	gDBusConnectionSetExitOnClose(connection, nativeBool(exit_on_close))
}

func (connection *gDBusConnection) uniqueName() string {
	return goString(gDBusConnectionGetUniqueName(connection))
}

func (connection *gDBusConnection) unregisterObject(registration_id uint) bool {
	return gDBusConnectionUnregisterObject(connection, cUint(registration_id)) != 0
}

func (invocation *gDBusMethodInvocation) returnDbusError(error_name string, error_message string) {
	gDBusMethodInvocationReturnDbusError(invocation, stringPointer(error_name), stringPointer(error_message))
}

func (invocation *gDBusMethodInvocation) returnValue(parameters *gVariant) {
	gDBusMethodInvocationReturnValue(invocation, parameters)
}

func (info *gDBusNodeInfo) unref() {
	gDBusNodeInfoUnref(info)
}

func (datetime *gDateTime) dayOfMonth() int {
	return int(gDateTimeGetDayOfMonth(datetime))
}

func (datetime *gDateTime) format(format string) string {
	return takeString(gDateTimeFormat(datetime, stringPointer(format)))
}

func (datetime *gDateTime) month() int {
	return int(gDateTimeGetMonth(datetime))
}

func (datetime *gDateTime) unref() {
	gDateTimeUnref(datetime)
}

func (datetime *gDateTime) year() int {
	return int(gDateTimeGetYear(datetime))
}

func (err *gError) free() {
	gErrorFree(err)
}

func (file *gFile) parent() *gFile {
	return gFileGetParent(file)
}

func (file *gFile) path() string {
	return takeString(gFileGetPath(file))
}

func (file *gFile) queryFileType(flags gFileQueryInfoFlags, cancellable *gCancellable) gFileType {
	return gFileQueryFileType(file, flags, cancellable)
}

func (file *gFile) uri() string {
	return takeString(gFileGetURI(file))
}

func (stream *gInputStream) readBytesFinish(result *gAsyncResult, err **gError) *gBytes {
	return gInputStreamReadBytesFinish(stream, result, err)
}

func (model *gListModel) item(position uint) unsafe.Pointer {
	return gListModelGetItem(model, cUint(position))
}

func (model *gListModel) nItems() uint {
	return uint(gListModelGetNItems(model))
}

func (store *gListStore) removeAll() {
	gListStoreRemoveAll(store)
}

func (store *gListStore) splice(position uint, n_removals uint, additions *unsafe.Pointer, n_additions uint) {
	gListStoreSplice(store, cUint(position), cUint(n_removals), additions, cUint(n_additions))
}

func (context *gMainContext) iteration(block bool) bool {
	return gMainContextIteration(context, nativeBool(block)) != 0
}

func (menu *gMenu) appendItem(item *gMenuItem) {
	gMenuAppendItem(menu, item)
}

func (menu *gMenu) appendSection(label string, section *gMenuModel) {
	gMenuAppendSection(menu, stringPointer(label), section)
}

func (menu *gMenu) appendSubmenu(label string, submenu *gMenuModel) {
	gMenuAppendSubmenu(menu, stringPointer(label), submenu)
}

func (menu *gMenu) removeAll() {
	gMenuRemoveAll(menu)
}

func (menu_item *gMenuItem) setAttributeValue(attribute string, value *gVariant) {
	gMenuItemSetAttributeValue(menu_item, stringPointer(attribute), value)
}

func (menu_item *gMenuItem) setIcon(icon *gIcon) {
	gMenuItemSetIcon(menu_item, icon)
}

func (module *gModule) symbol(symbol_name string, symbol *unsafe.Pointer) bool {
	return gModuleSymbol(module, stringPointer(symbol_name), symbol) != 0
}

func (object *gObject) property(property_name string, value *gValue) {
	gObjectGetProperty(object, stringPointer(property_name), value)
}

func (object *gObject) setProperty(name string, value *gValue) {
	gObjectSetProperty(object, stringPointer(name), value)
}

func (oclass *gObjectClass) findProperty(property_name string) *gParamSpec {
	return gObjectClassFindProperty(oclass, stringPointer(property_name))
}

func (settings *gSettings) string(key string) string {
	return takeString(gSettingsGetString(settings, stringPointer(key)))
}

func (schema *gSettingsSchema) hasKey(name string) bool {
	return gSettingsSchemaHasKey(schema, stringPointer(name)) != 0
}

func (schema *gSettingsSchema) unref() {
	gSettingsSchemaUnref(schema)
}

func (source *gSettingsSchemaSource) lookup(schema_id string, recursive bool) *gSettingsSchema {
	return gSettingsSchemaSourceLookup(source, stringPointer(schema_id), nativeBool(recursive))
}

func (simple *gSimpleAction) setEnabled(enabled bool) {
	gSimpleActionSetEnabled(simple, nativeBool(enabled))
}

func (simple *gSimpleAction) setState(value *gVariant) {
	gSimpleActionSetState(simple, value)
}

func (value *gVariant) childValue(index int) *gVariant {
	return gVariantGetChildValue(value, gSize(index))
}

func (value *gVariant) int32() gint32 {
	return gVariantGetInt32(value)
}

func (value *gVariant) isBoolean() bool {
	return gVariantGetBoolean(value) != 0
}

func (value *gVariant) nChildren() int {
	return int(gVariantNChildren(value))
}

func (key *gVariant) newDictEntry(value *gVariant) *gVariant {
	return gVariantNewDictEntry(key, value)
}

func (value *gVariant) newVariant() *gVariant {
	return gVariantNewVariant(value)
}

func (value *gVariant) ref() *gVariant {
	return gVariantRef(value)
}

func (value *gVariant) refSink() *gVariant {
	return gVariantRefSink(value)
}

func (value *gVariant) string(size *gSize) string {
	return goString(gVariantGetString(value, size))
}

func (value *gVariant) uint32() cUint32 {
	return gVariantGetUint32(value)
}

func (value *gVariant) unref() {
	gVariantUnref(value)
}

func (value *gVariant) variant() *gVariant {
	return gVariantGetVariant(value)
}

func (kind *gVariantType) free() {
	gVariantTypeFree(kind)
}

func (clipboard *gdkClipboard) formats() *gdkContentFormats {
	return gdkClipboardGetFormats(clipboard)
}

func (clipboard *gdkClipboard) readFinish(result *gAsyncResult, mime **cChar, err **gError) *gInputStream {
	return gdkClipboardReadFinish(clipboard, result, mime, err)
}

func (clipboard *gdkClipboard) readTextFinish(result *gAsyncResult, err **gError) string {
	return takeString(gdkClipboardReadTextFinish(clipboard, result, err))
}

func (clipboard *gdkClipboard) readTextureFinish(result *gAsyncResult, err **gError) *gdkTexture {
	return gdkClipboardReadTextureFinish(clipboard, result, err)
}

func (clipboard *gdkClipboard) readValueFinish(result *gAsyncResult, err **gError) *gValue {
	return gdkClipboardReadValueFinish(clipboard, result, err)
}

func (clipboard *gdkClipboard) setContent(provider *gdkContentProvider) bool {
	return gdkClipboardSetContent(clipboard, provider) != 0
}

func (formats *gdkContentFormats) containGType(kind gType) bool {
	return gdkContentFormatsContainGType(formats, kind) != 0
}

func (formats *gdkContentFormats) containMimeType(mime string) bool {
	return gdkContentFormatsContainMimeType(formats, stringPointer(mime)) != 0
}

func (formats *gdkContentFormats) mimeTypes(count *gSize) **cChar {
	return gdkContentFormatsGetMimeTypes(formats, count)
}

func (builder *gdkContentFormatsBuilder) addGType(arg1 gType) {
	gdkContentFormatsBuilderAddGType(builder, arg1)
}

func (builder *gdkContentFormatsBuilder) addMimeType(mime_type string) {
	gdkContentFormatsBuilderAddMimeType(builder, stringPointer(mime_type))
}

func (builder *gdkContentFormatsBuilder) freeToFormats() *gdkContentFormats {
	return gdkContentFormatsBuilderFreeToFormats(builder)
}

func (device *gdkDevice) name() string {
	return goString(gdkDeviceGetName(device))
}

func (device *gdkDevice) source() gdkInputSource {
	return gdkDeviceGetSource(device)
}

func (tool *gdkDeviceTool) toolType() gdkDeviceToolType {
	return gdkDeviceToolGetToolType(tool)
}

func (display *gdkDisplay) clipboard() *gdkClipboard {
	return gdkDisplayGetClipboard(display)
}

func (display *gdkDisplay) defaultSeat() *gdkSeat {
	return gdkDisplayGetDefaultSeat(display)
}

func (display *gdkDisplay) monitorAtSurface(surface *gdkSurface) *gdkMonitor {
	return gdkDisplayGetMonitorAtSurface(display, surface)
}

func (self *gdkDisplay) monitors() *gListModel {
	return gdkDisplayGetMonitors(self)
}

func (self *gdkDrop) actions() gdkDragAction {
	return gdkDropGetActions(self)
}

func (self *gdkDrop) finish(action gdkDragAction) {
	gdkDropFinish(self, action)
}

func (self *gdkDrop) formats() *gdkContentFormats {
	return gdkDropGetFormats(self)
}

func (self *gdkDrop) readAsync(mime_types **cChar, io_priority int, cancellable *gCancellable, callback gAsyncReadyCallback, user_data unsafe.Pointer) {
	gdkDropReadAsync(self, mime_types, cInt(io_priority), cancellable, callback, user_data)
}

func (self *gdkDrop) readFinish(result *gAsyncResult, out_mime_type **cChar, error **gError) *gInputStream {
	return gdkDropReadFinish(self, result, out_mime_type, error)
}

func (self *gdkDrop) readValueAsync(arg1 gType, io_priority int, cancellable *gCancellable, callback gAsyncReadyCallback, user_data unsafe.Pointer) {
	gdkDropReadValueAsync(self, arg1, cInt(io_priority), cancellable, callback, user_data)
}

func (self *gdkDrop) readValueFinish(result *gAsyncResult, error **gError) *gValue {
	return gdkDropReadValueFinish(self, result, error)
}

func (event *gdkEvent) device() *gdkDevice {
	return gdkEventGetDevice(event)
}

func (event *gdkEvent) deviceTool() *gdkDeviceTool {
	return gdkEventGetDeviceTool(event)
}

func (event *gdkEvent) eventSequence() *gdkEventSequence {
	return gdkEventGetEventSequence(event)
}

func (event *gdkEvent) eventType() gdkEventType {
	return gdkEventGetEventType(event)
}

func (event *gdkEvent) isAxis(axis_use gdkAxisUse, value *cDouble) bool {
	return gdkEventGetAxis(event, axis_use, value) != 0
}

func (event *gdkEvent) isPosition(x *cDouble, y *cDouble) bool {
	return gdkEventGetPosition(event, x, y) != 0
}

func (event *gdkEvent) modifierState() gdkModifierType {
	return gdkEventGetModifierState(event)
}

func (files *gdkFileList) files() *gSList {
	return gdkFileListGetFiles(files)
}

func (frame_clock *gdkFrameClock) frameTime() int64 {
	return int64(gdkFrameClockGetFrameTime(frame_clock))
}

func (frame_clock *gdkFrameClock) refreshInfo(base_time int64, refresh_interval_return *cInt64, presentation_time_return *cInt64) {
	gdkFrameClockGetRefreshInfo(frame_clock, cInt64(base_time), refresh_interval_return, presentation_time_return)
}

func (monitor *gdkMonitor) connector() string {
	return goString(gdkMonitorGetConnector(monitor))
}

func (monitor *gdkMonitor) description() string {
	return goString(gdkMonitorGetDescription(monitor))
}

func (monitor *gdkMonitor) geometry(geometry *gdkRectangle) {
	gdkMonitorGetGeometry(monitor, geometry)
}

func (monitor *gdkMonitor) refreshRate() int {
	return int(gdkMonitorGetRefreshRate(monitor))
}

func (monitor *gdkMonitor) scale() float64 {
	return float64(gdkMonitorGetScale(monitor))
}

func (monitor *gdkMonitor) widthMm() int {
	return int(gdkMonitorGetWidthMm(monitor))
}

func (paintable *gdkPaintable) intrinsicHeight() int {
	return int(gdkPaintableGetIntrinsicHeight(paintable))
}

func (paintable *gdkPaintable) intrinsicWidth() int {
	return int(gdkPaintableGetIntrinsicWidth(paintable))
}

func (seat *gdkSeat) pointer() *gdkDevice {
	return gdkSeatGetPointer(seat)
}

func (surface *gdkSurface) display() *gdkDisplay {
	return gdkSurfaceGetDisplay(surface)
}

func (surface *gdkSurface) isDevicePosition(device *gdkDevice, x *cDouble, y *cDouble, mask *gdkModifierType) bool {
	return gdkSurfaceGetDevicePosition(surface, device, x, y, mask) != 0
}

func (texture *gdkTexture) downloaderNew() *gdkTextureDownloader {
	return gdkTextureDownloaderNew(texture)
}

func (texture *gdkTexture) height() int {
	return int(gdkTextureGetHeight(texture))
}

func (texture *gdkTexture) width() int {
	return int(gdkTextureGetWidth(texture))
}

func (downloader *gdkTextureDownloader) downloadInto(data *cUchar, stride int) {
	gdkTextureDownloaderDownloadInto(downloader, data, gSize(stride))
}

func (downloader *gdkTextureDownloader) free() {
	gdkTextureDownloaderFree(downloader)
}

func (downloader *gdkTextureDownloader) setFormat(format gdkMemoryFormat) {
	gdkTextureDownloaderSetFormat(downloader, format)
}

func (toplevel *gdkToplevel) state() gdkToplevelState {
	return gdkToplevelGetState(toplevel)
}

func (next *gskTransform) scale(factor_x float32, factor_y float32) *gskTransform {
	return gskTransformScale(next, cFloat(factor_x), cFloat(factor_y))
}

func (next *gskTransform) translate(point *graphenePoint) *gskTransform {
	return gskTransformTranslate(next, point)
}

func (dialog *gtkAboutDialog) setComments(comments string) {
	gtkAboutDialogSetComments(dialog, stringPointer(comments))
}

func (dialog *gtkAboutDialog) setCopyright(copyright string) {
	gtkAboutDialogSetCopyright(dialog, stringPointer(copyright))
}

func (dialog *gtkAboutDialog) setLogo(logo *gdkPaintable) {
	gtkAboutDialogSetLogo(dialog, logo)
}

func (dialog *gtkAboutDialog) setProgramName(name string) {
	gtkAboutDialogSetProgramName(dialog, stringPointer(name))
}

func (dialog *gtkAboutDialog) setVersion(version string) {
	gtkAboutDialogSetVersion(dialog, stringPointer(version))
}

func (dialog *gtkAboutDialog) setWebsite(website string) {
	gtkAboutDialogSetWebsite(dialog, stringPointer(website))
}

func (self *gtkAccessible) accessibleRole() gtkAccessibleRole {
	return gtkAccessibleGetAccessibleRole(self)
}

func (self *gtkAccessible) announce(message string, priority gtkAccessibleAnnouncementPriority) {
	gtkAccessibleAnnounce(self, stringPointer(message), priority)
}

func (self *gtkAccessible) firstAccessibleChild() *gtkAccessible {
	return gtkAccessibleGetFirstAccessibleChild(self)
}

func (self *gtkAccessible) nextAccessibleSibling() *gtkAccessible {
	return gtkAccessibleGetNextAccessibleSibling(self)
}

func (self *gtkAccessible) resetProperty(property gtkAccessibleProperty) {
	gtkAccessibleResetProperty(self, property)
}

func (self *gtkAccessible) resetRelation(relation gtkAccessibleRelation) {
	gtkAccessibleResetRelation(self, relation)
}

func (accessible *gtkAccessible) updatePropertyValue(count int, properties *gtkAccessibleProperty, values *gValue) {
	gtkAccessibleUpdatePropertyValue(accessible, cInt(count), properties, values)
}

func (self *gtkAccessible) updateRelationValue(n_relations int, relations *gtkAccessibleRelation, values *gValue) {
	gtkAccessibleUpdateRelationValue(self, cInt(n_relations), relations, values)
}

func (self *gtkAccessible) updateStateValue(n_states int, states *gtkAccessibleState, values *gValue) {
	gtkAccessibleUpdateStateValue(self, cInt(n_states), states, values)
}

func (adjustment *gtkAdjustment) configure(value float64, lower float64, upper float64, step_increment float64, page_increment float64, page_size float64) {
	gtkAdjustmentConfigure(adjustment, cDouble(value), cDouble(lower), cDouble(upper), cDouble(step_increment), cDouble(page_increment), cDouble(page_size))
}

func (adjustment *gtkAdjustment) lower() float64 {
	return float64(gtkAdjustmentGetLower(adjustment))
}

func (adjustment *gtkAdjustment) pageIncrement() float64 {
	return float64(gtkAdjustmentGetPageIncrement(adjustment))
}

func (adjustment *gtkAdjustment) pageSize() float64 {
	return float64(gtkAdjustmentGetPageSize(adjustment))
}

func (adjustment *gtkAdjustment) setValue(value float64) {
	gtkAdjustmentSetValue(adjustment, cDouble(value))
}

func (adjustment *gtkAdjustment) stepIncrement() float64 {
	return float64(gtkAdjustmentGetStepIncrement(adjustment))
}

func (adjustment *gtkAdjustment) upper() float64 {
	return float64(gtkAdjustmentGetUpper(adjustment))
}

func (adjustment *gtkAdjustment) value() float64 {
	return float64(gtkAdjustmentGetValue(adjustment))
}

func (self *gtkBitset) add(value uint) bool {
	return gtkBitsetAdd(self, cUint(value)) != 0
}

func (self *gtkBitset) unref() {
	gtkBitsetUnref(self)
}

func (box *gtkBox) append(child *gtkWidget) {
	gtkBoxAppend(box, child)
}

func (box *gtkBox) remove(child *gtkWidget) {
	gtkBoxRemove(box, child)
}

func (box *gtkBox) reorderChildAfter(child *gtkWidget, sibling *gtkWidget) {
	gtkBoxReorderChildAfter(box, child, sibling)
}

func (box *gtkBox) setSpacing(spacing int) {
	gtkBoxSetSpacing(box, cInt(spacing))
}

func (button *gtkButton) label() string {
	return goString(gtkButtonGetLabel(button))
}

func (button *gtkButton) setChild(child *gtkWidget) {
	gtkButtonSetChild(button, child)
}

func (button *gtkButton) setLabel(label string) {
	gtkButtonSetLabel(button, stringPointer(label))
}

func (calendar *gtkCalendar) clearMarks() {
	gtkCalendarClearMarks(calendar)
}

func (self *gtkCalendar) date() *gDateTime {
	return gtkCalendarGetDate(self)
}

func (calendar *gtkCalendar) markDay(day uint) {
	gtkCalendarMarkDay(calendar, cUint(day))
}

func (self *gtkCalendar) selectDay(date *gDateTime) {
	gtkCalendarSelectDay(self, date)
}

func (self *gtkCalendar) setShowDayNames(value bool) {
	gtkCalendarSetShowDayNames(self, nativeBool(value))
}

func (self *gtkCenterBox) centerWidget() *gtkWidget {
	return gtkCenterBoxGetCenterWidget(self)
}

func (self *gtkCenterBox) endWidget() *gtkWidget {
	return gtkCenterBoxGetEndWidget(self)
}

func (self *gtkCenterBox) setCenterWidget(child *gtkWidget) {
	gtkCenterBoxSetCenterWidget(self, child)
}

func (self *gtkCenterBox) setEndWidget(child *gtkWidget) {
	gtkCenterBoxSetEndWidget(self, child)
}

func (self *gtkCenterBox) setStartWidget(child *gtkWidget) {
	gtkCenterBoxSetStartWidget(self, child)
}

func (self *gtkCenterBox) startWidget() *gtkWidget {
	return gtkCenterBoxGetStartWidget(self)
}

func (self *gtkCheckButton) isActive() bool {
	return gtkCheckButtonGetActive(self) != 0
}

func (check_button *gtkCheckButton) isInconsistent() bool {
	return gtkCheckButtonGetInconsistent(check_button) != 0
}

func (self *gtkCheckButton) label() string {
	return goString(gtkCheckButtonGetLabel(self))
}

func (self *gtkCheckButton) setActive(setting bool) {
	gtkCheckButtonSetActive(self, nativeBool(setting))
}

func (button *gtkCheckButton) setChild(child *gtkWidget) {
	gtkCheckButtonSetChild(button, child)
}

func (self *gtkCheckButton) setGroup(group *gtkCheckButton) {
	gtkCheckButtonSetGroup(self, group)
}

func (check_button *gtkCheckButton) setInconsistent(inconsistent bool) {
	gtkCheckButtonSetInconsistent(check_button, nativeBool(inconsistent))
}

func (self *gtkCheckButton) setLabel(label string) {
	gtkCheckButtonSetLabel(self, stringPointer(label))
}

func (dialog *gtkColorDialog) buttonNew() *gtkWidget {
	return gtkColorDialogButtonNew(dialog)
}

func (self *gtkColorDialog) setWithAlpha(with_alpha bool) {
	gtkColorDialogSetWithAlpha(self, nativeBool(with_alpha))
}

func (self *gtkColorDialogButton) rgba() *gdkRGBA {
	return gtkColorDialogButtonGetRgba(self)
}

func (self *gtkColorDialogButton) setRgba(color *gdkRGBA) {
	gtkColorDialogButtonSetRgba(self, color)
}

func (self *gtkColumnView) appendColumn(column *gtkColumnViewColumn) {
	gtkColumnViewAppendColumn(self, column)
}

func (self *gtkColumnView) scrollTo(pos uint, column *gtkColumnViewColumn, flags gtkListScrollFlags, scroll *gtkScrollInfo) {
	gtkColumnViewScrollTo(self, cUint(pos), column, flags, scroll)
}

func (self *gtkColumnView) setReorderable(reorderable bool) {
	gtkColumnViewSetReorderable(self, nativeBool(reorderable))
}

func (self *gtkColumnView) setShowRowSeparators(show_row_separators bool) {
	gtkColumnViewSetShowRowSeparators(self, nativeBool(show_row_separators))
}

func (self *gtkColumnView) sorter() *gtkSorter {
	return gtkColumnViewGetSorter(self)
}

func (self *gtkColumnViewColumn) id() string {
	return goString(gtkColumnViewColumnGetId(self))
}

func (self *gtkColumnViewColumn) setExpand(expand bool) {
	gtkColumnViewColumnSetExpand(self, nativeBool(expand))
}

func (self *gtkColumnViewColumn) setFixedWidth(fixed_width int) {
	gtkColumnViewColumnSetFixedWidth(self, cInt(fixed_width))
}

func (self *gtkColumnViewColumn) setId(id string) {
	gtkColumnViewColumnSetId(self, stringPointer(id))
}

func (self *gtkColumnViewColumn) setResizable(resizable bool) {
	gtkColumnViewColumnSetResizable(self, nativeBool(resizable))
}

func (self *gtkColumnViewColumn) setSorter(sorter *gtkSorter) {
	gtkColumnViewColumnSetSorter(self, sorter)
}

func (self *gtkColumnViewSorter) primarySortColumn() *gtkColumnViewColumn {
	return gtkColumnViewSorterGetPrimarySortColumn(self)
}

func (self *gtkColumnViewSorter) primarySortOrder() gtkSortType {
	return gtkColumnViewSorterGetPrimarySortOrder(self)
}

func (css_provider *gtkCssProvider) loadFromString(string string) {
	gtkCSSProviderLoadFromString(css_provider, stringPointer(string))
}

func (source *gtkDragSource) setActions(actions gdkDragAction) {
	gtkDragSourceSetActions(source, actions)
}

func (source *gtkDragSource) setIcon(paintable *gdkPaintable, hot_x int, hot_y int) {
	gtkDragSourceSetIcon(source, paintable, cInt(hot_x), cInt(hot_y))
}

func (self *gtkDrawingArea) setContentHeight(height int) {
	gtkDrawingAreaSetContentHeight(self, cInt(height))
}

func (self *gtkDrawingArea) setContentWidth(width int) {
	gtkDrawingAreaSetContentWidth(self, cInt(width))
}

func (self *gtkDrawingArea) setDrawFunc(draw_func gtkDrawingAreaDrawFunc, user_data unsafe.Pointer, destroy gDestroyNotify) {
	gtkDrawingAreaSetDrawFunc(self, draw_func, user_data, destroy)
}

func (self *gtkDropDown) model() *gListModel {
	return gtkDropDownGetModel(self)
}

func (self *gtkDropDown) selected() uint {
	return uint(gtkDropDownGetSelected(self))
}

func (self *gtkDropDown) setListFactory(factory *gtkListItemFactory) {
	gtkDropDownSetListFactory(self, factory)
}

func (self *gtkDropDown) setModel(model *gListModel) {
	gtkDropDownSetModel(self, model)
}

func (self *gtkDropDown) setSelected(position uint) {
	gtkDropDownSetSelected(self, cUint(position))
}

func (editable *gtkEditable) isSelectionBounds(start_pos *cInt, end_pos *cInt) bool {
	return gtkEditableGetSelectionBounds(editable, start_pos, end_pos) != 0
}

func (editable *gtkEditable) position() int {
	return int(gtkEditableGetPosition(editable))
}

func (editable *gtkEditable) selectRegion(start_pos int, end_pos int) {
	gtkEditableSelectRegion(editable, cInt(start_pos), cInt(end_pos))
}

func (editable *gtkEditable) setAlignment(xalign float32) {
	gtkEditableSetAlignment(editable, cFloat(xalign))
}

func (editable *gtkEditable) setEditable(is_editable bool) {
	gtkEditableSetEditable(editable, nativeBool(is_editable))
}

func (editable *gtkEditable) setText(text string) {
	gtkEditableSetText(editable, stringPointer(text))
}

func (editable *gtkEditable) text() string {
	return goString(gtkEditableGetText(editable))
}

func (entry *gtkEntry) placeholderText() string {
	return goString(gtkEntryGetPlaceholderText(entry))
}

func (entry *gtkEntry) setInputHints(hints gtkInputHints) {
	gtkEntrySetInputHints(entry, hints)
}

func (entry *gtkEntry) setInputPurpose(purpose gtkInputPurpose) {
	gtkEntrySetInputPurpose(entry, purpose)
}

func (entry *gtkEntry) setMaxLength(max int) {
	gtkEntrySetMaxLength(entry, cInt(max))
}

func (entry *gtkEntry) setPlaceholderText(text string) {
	gtkEntrySetPlaceholderText(entry, stringPointer(text))
}

func (controller *gtkEventController) currentEventState() gdkModifierType {
	return gtkEventControllerGetCurrentEventState(controller)
}

func (controller *gtkEventController) setPropagationPhase(phase gtkPropagationPhase) {
	gtkEventControllerSetPropagationPhase(controller, phase)
}

func (expander *gtkExpander) setChild(child *gtkWidget) {
	gtkExpanderSetChild(expander, child)
}

func (dialog *gtkFileDialog) openFinish(result *gAsyncResult, err **gError) *gFile {
	return gtkFileDialogOpenFinish(dialog, result, err)
}

func (dialog *gtkFileDialog) openMultipleFinish(result *gAsyncResult, err **gError) *gListModel {
	return gtkFileDialogOpenMultipleFinish(dialog, result, err)
}

func (dialog *gtkFileDialog) saveFinish(result *gAsyncResult, err **gError) *gFile {
	return gtkFileDialogSaveFinish(dialog, result, err)
}

func (dialog *gtkFileDialog) selectFolderFinish(result *gAsyncResult, err **gError) *gFile {
	return gtkFileDialogSelectFolderFinish(dialog, result, err)
}

func (dialog *gtkFileDialog) setDefaultFilter(filter *gtkFileFilter) {
	gtkFileDialogSetDefaultFilter(dialog, filter)
}

func (dialog *gtkFileDialog) setFilters(filters *gListModel) {
	gtkFileDialogSetFilters(dialog, filters)
}

func (dialog *gtkFileDialog) setInitialFolder(folder *gFile) {
	gtkFileDialogSetInitialFolder(dialog, folder)
}

func (dialog *gtkFileDialog) setInitialName(name string) {
	gtkFileDialogSetInitialName(dialog, stringPointer(name))
}

func (dialog *gtkFileDialog) setModal(modal bool) {
	gtkFileDialogSetModal(dialog, nativeBool(modal))
}

func (dialog *gtkFileDialog) setTitle(title string) {
	gtkFileDialogSetTitle(dialog, stringPointer(title))
}

func (filter *gtkFileFilter) addSuffix(suffix string) {
	gtkFileFilterAddSuffix(filter, stringPointer(suffix))
}

func (filter *gtkFileFilter) setName(name string) {
	gtkFileFilterSetName(filter, stringPointer(name))
}

func (launcher *gtkFileLauncher) launchFinish(result *gAsyncResult, err **gError) bool {
	return gtkFileLauncherLaunchFinish(launcher, result, err) != 0
}

func (launcher *gtkFileLauncher) setAlwaysAsk(ask bool) {
	gtkFileLauncherSetAlwaysAsk(launcher, nativeBool(ask))
}

func (self *gtkFlowBoxChild) setChild(child *gtkWidget) {
	gtkFlowBoxChildSetChild(self, child)
}

func (dialog *gtkFontDialog) buttonNew() *gtkWidget {
	return gtkFontDialogButtonNew(dialog)
}

func (self *gtkFontDialogButton) fontDesc() *pangoFontDescription {
	return gtkFontDialogButtonGetFontDesc(self)
}

func (self *gtkFontDialogButton) setFontDesc(font_desc *pangoFontDescription) {
	gtkFontDialogButtonSetFontDesc(self, font_desc)
}

func (self *gtkFontDialogButton) setLevel(level gtkFontLevel) {
	gtkFontDialogButtonSetLevel(self, level)
}

func (frame *gtkFrame) setChild(child *gtkWidget) {
	gtkFrameSetChild(frame, child)
}

func (frame *gtkFrame) setLabelWidget(label_widget *gtkWidget) {
	gtkFrameSetLabelWidget(frame, label_widget)
}

func (gesture *gtkGesture) setState(state gtkEventSequenceState) bool {
	return gtkGestureSetState(gesture, state) != 0
}

func (gesture *gtkGestureSingle) currentButton() uint {
	return uint(gtkGestureSingleGetCurrentButton(gesture))
}

func (gesture *gtkGestureSingle) setButton(button uint) {
	gtkGestureSingleSetButton(gesture, cUint(button))
}

func (grid *gtkGrid) remove(child *gtkWidget) {
	gtkGridRemove(grid, child)
}

func (self *gtkGridView) setMaxColumns(max_columns uint) {
	gtkGridViewSetMaxColumns(self, cUint(max_columns))
}

func (context *gtkIMContext) filterKeypress(event *gdkEvent) bool {
	return gtkIMContextFilterKeypress(context, event) != 0
}

func (context *gtkIMContext) focusIn() {
	gtkIMContextFocusIn(context)
}

func (context *gtkIMContext) focusOut() {
	gtkIMContextFocusOut(context)
}

func (context *gtkIMContext) preeditString(str **cChar, attrs **pangoAttrList, cursor_pos *cInt) {
	gtkIMContextGetPreeditString(context, str, attrs, cursor_pos)
}

func (context *gtkIMContext) setClientWidget(widget *gtkWidget) {
	gtkIMContextSetClientWidget(context, widget)
}

func (self *gtkIconPaintable) iconName() string {
	return goString(gtkIconPaintableGetIconName(self))
}

func (theme *gtkIconTheme) hasIcon(name string) bool {
	return gtkIconThemeHasIcon(theme, stringPointer(name)) != 0
}

func (theme *gtkIconTheme) lookupIcon(name string, fallbacks **cChar, size int, scale int, direction gtkTextDirection, flags gtkIconLookupFlags) *gtkIconPaintable {
	return gtkIconThemeLookupIcon(theme, stringPointer(name), fallbacks, cInt(size), cInt(scale), direction, flags)
}

func (image *gtkImage) setFromIconName(icon_name string) {
	gtkImageSetFromIconName(image, stringPointer(icon_name))
}

func (image *gtkImage) setFromPaintable(paintable *gdkPaintable) {
	gtkImageSetFromPaintable(image, paintable)
}

func (image *gtkImage) setPixelSize(size int) {
	gtkImageSetPixelSize(image, cInt(size))
}

func (self *gtkLabel) isWrap() bool {
	return gtkLabelGetWrap(self) != 0
}

func (self *gtkLabel) setEllipsize(mode pangoEllipsizeMode) {
	gtkLabelSetEllipsize(self, mode)
}

func (label *gtkLabel) setJustify(justify gtkJustification) {
	gtkLabelSetJustify(label, justify)
}

func (self *gtkLabel) setLines(lines int) {
	gtkLabelSetLines(self, cInt(lines))
}

func (self *gtkLabel) setMarkup(str string) {
	gtkLabelSetMarkup(self, stringPointer(str))
}

func (label *gtkLabel) setMaxWidthChars(width int) {
	gtkLabelSetMaxWidthChars(label, cInt(width))
}

func (label *gtkLabel) setSelectable(selectable bool) {
	gtkLabelSetSelectable(label, nativeBool(selectable))
}

func (self *gtkLabel) setSingleLineMode(single_line_mode bool) {
	gtkLabelSetSingleLineMode(self, nativeBool(single_line_mode))
}

func (self *gtkLabel) setText(str string) {
	gtkLabelSetText(self, stringPointer(str))
}

func (label *gtkLabel) setWrap(wrap bool) {
	gtkLabelSetWrap(label, nativeBool(wrap))
}

func (self *gtkLabel) setWrapMode(wrap_mode pangoWrapMode) {
	gtkLabelSetWrapMode(self, wrap_mode)
}

func (label *gtkLabel) setXalign(align float32) {
	gtkLabelSetXalign(label, cFloat(align))
}

func (label *gtkLabel) text() string {
	return goString(gtkLabelGetText(label))
}

func (self *gtkLevelBar) setValue(value float64) {
	gtkLevelBarSetValue(self, cDouble(value))
}

func (link_button *gtkLinkButton) setURI(uri string) {
	gtkLinkButtonSetURI(link_button, stringPointer(uri))
}

func (link_button *gtkLinkButton) setVisited(visited bool) {
	gtkLinkButtonSetVisited(link_button, nativeBool(visited))
}

func (box *gtkListBox) append(child *gtkWidget) {
	gtkListBoxAppend(box, child)
}

func (box *gtkListBox) removeAll() {
	gtkListBoxRemoveAll(box)
}

func (row *gtkListBoxRow) child() *gtkWidget {
	return gtkListBoxRowGetChild(row)
}

func (self *gtkListItem) child() *gtkWidget {
	return gtkListItemGetChild(self)
}

func (self *gtkListItem) item() unsafe.Pointer {
	return gtkListItemGetItem(self)
}

func (self *gtkListItem) position() uint {
	return uint(gtkListItemGetPosition(self))
}

func (self *gtkListItem) setActivatable(activatable bool) {
	gtkListItemSetActivatable(self, nativeBool(activatable))
}

func (self *gtkListItem) setChild(child *gtkWidget) {
	gtkListItemSetChild(self, child)
}

func (self *gtkListItem) setSelectable(selectable bool) {
	gtkListItemSetSelectable(self, nativeBool(selectable))
}

func (self *gtkListView) scrollTo(pos uint, flags gtkListScrollFlags, scroll *gtkScrollInfo) {
	gtkListViewScrollTo(self, cUint(pos), flags, scroll)
}

func (self *gtkListView) setSingleClickActivate(single_click_activate bool) {
	gtkListViewSetSingleClickActivate(self, nativeBool(single_click_activate))
}

func (self *gtkMediaStream) duration() int64 {
	return int64(gtkMediaStreamGetDuration(self))
}

func (self *gtkMediaStream) isPlaying() bool {
	return gtkMediaStreamGetPlaying(self) != 0
}

func (self *gtkMediaStream) isSeekable() bool {
	return gtkMediaStreamIsSeekable(self) != 0
}

func (self *gtkMediaStream) pause() {
	gtkMediaStreamPause(self)
}

func (self *gtkMediaStream) play() {
	gtkMediaStreamPlay(self)
}

func (self *gtkMediaStream) seek(timestamp int64) {
	gtkMediaStreamSeek(self, cInt64(timestamp))
}

func (self *gtkMediaStream) setMuted(muted bool) {
	gtkMediaStreamSetMuted(self, nativeBool(muted))
}

func (self *gtkMediaStream) timestamp() int64 {
	return int64(gtkMediaStreamGetTimestamp(self))
}

func (menu_button *gtkMenuButton) popdown() {
	gtkMenuButtonPopdown(menu_button)
}

func (menu_button *gtkMenuButton) setIconName(icon_name string) {
	gtkMenuButtonSetIconName(menu_button, stringPointer(icon_name))
}

func (menu_button *gtkMenuButton) setLabel(label string) {
	gtkMenuButtonSetLabel(menu_button, stringPointer(label))
}

func (menu_button *gtkMenuButton) setPopover(popover *gtkWidget) {
	gtkMenuButtonSetPopover(menu_button, popover)
}

func (self *gtkNative) surface() *gdkSurface {
	return gtkNativeGetSurface(self)
}

func (self *gtkNative) surfaceTransform(x *cDouble, y *cDouble) {
	gtkNativeGetSurfaceTransform(self, x, y)
}

func (notebook *gtkNotebook) appendPage(child *gtkWidget, tab_label *gtkWidget) int {
	return int(gtkNotebookAppendPage(notebook, child, tab_label))
}

func (notebook *gtkNotebook) currentPage() int {
	return int(gtkNotebookGetCurrentPage(notebook))
}

func (notebook *gtkNotebook) nPages() int {
	return int(gtkNotebookGetNPages(notebook))
}

func (notebook *gtkNotebook) nthPage(page_num int) *gtkWidget {
	return gtkNotebookGetNthPage(notebook, cInt(page_num))
}

func (notebook *gtkNotebook) popupDisable() {
	gtkNotebookPopupDisable(notebook)
}

func (notebook *gtkNotebook) popupEnable() {
	gtkNotebookPopupEnable(notebook)
}

func (notebook *gtkNotebook) setCurrentPage(page_num int) {
	gtkNotebookSetCurrentPage(notebook, cInt(page_num))
}

func (notebook *gtkNotebook) setScrollable(scrollable bool) {
	gtkNotebookSetScrollable(notebook, nativeBool(scrollable))
}

func (notebook *gtkNotebook) setTabPos(pos gtkPositionType) {
	gtkNotebookSetTabPos(notebook, pos)
}

func (notebook *gtkNotebook) tabPos() gtkPositionType {
	return gtkNotebookGetTabPos(notebook)
}

func (orientable *gtkOrientable) setOrientation(orientation gtkOrientation) {
	gtkOrientableSetOrientation(orientable, orientation)
}

func (overlay *gtkOverlay) addOverlay(widget *gtkWidget) {
	gtkOverlayAddOverlay(overlay, widget)
}

func (overlay *gtkOverlay) child() *gtkWidget {
	return gtkOverlayGetChild(overlay)
}

func (overlay *gtkOverlay) removeOverlay(widget *gtkWidget) {
	gtkOverlayRemoveOverlay(overlay, widget)
}

func (overlay *gtkOverlay) setChild(child *gtkWidget) {
	gtkOverlaySetChild(overlay, child)
}

func (paned *gtkPaned) position() int {
	return int(gtkPanedGetPosition(paned))
}

func (paned *gtkPaned) setEndChild(child *gtkWidget) {
	gtkPanedSetEndChild(paned, child)
}

func (paned *gtkPaned) setPosition(position int) {
	gtkPanedSetPosition(paned, cInt(position))
}

func (paned *gtkPaned) setResizeStartChild(resize bool) {
	gtkPanedSetResizeStartChild(paned, nativeBool(resize))
}

func (paned *gtkPaned) setShrinkEndChild(resize bool) {
	gtkPanedSetShrinkEndChild(paned, nativeBool(resize))
}

func (paned *gtkPaned) setShrinkStartChild(resize bool) {
	gtkPanedSetShrinkStartChild(paned, nativeBool(resize))
}

func (paned *gtkPaned) setStartChild(child *gtkWidget) {
	gtkPanedSetStartChild(paned, child)
}

func (paned *gtkPaned) startChild() *gtkWidget {
	return gtkPanedGetStartChild(paned)
}

func (entry *gtkPasswordEntry) setShowPeekIcon(show_peek_icon bool) {
	gtkPasswordEntrySetShowPeekIcon(entry, nativeBool(show_peek_icon))
}

func (self *gtkPicture) setContentFit(content_fit gtkContentFit) {
	gtkPictureSetContentFit(self, content_fit)
}

func (self *gtkPicture) setPaintable(paintable *gdkPaintable) {
	gtkPictureSetPaintable(self, paintable)
}

func (popover *gtkPopover) popdown() {
	gtkPopoverPopdown(popover)
}

func (popover *gtkPopover) popup() {
	gtkPopoverPopup(popover)
}

func (popover *gtkPopover) setAutohide(autohide bool) {
	gtkPopoverSetAutohide(popover, nativeBool(autohide))
}

func (popover *gtkPopover) setChild(child *gtkWidget) {
	gtkPopoverSetChild(popover, child)
}

func (popover *gtkPopover) setHasArrow(has_arrow bool) {
	gtkPopoverSetHasArrow(popover, nativeBool(has_arrow))
}

func (popover *gtkPopover) setPointingTo(rect *gdkRectangle) {
	gtkPopoverSetPointingTo(popover, rect)
}

func (popover *gtkPopover) setPosition(position gtkPositionType) {
	gtkPopoverSetPosition(popover, position)
}

func (context *gtkPrintContext) cairoContext() *cairoContext {
	return gtkPrintContextGetCairoContext(context)
}

func (context *gtkPrintContext) height() float64 {
	return float64(gtkPrintContextGetHeight(context))
}

func (context *gtkPrintContext) width() float64 {
	return float64(gtkPrintContextGetWidth(context))
}

func (operation *gtkPrintOperation) cancel() {
	gtkPrintOperationCancel(operation)
}

func (operation *gtkPrintOperation) run(action gtkPrintOperationAction, parent *gtkWindow, err **gError) gtkPrintOperationResult {
	return gtkPrintOperationRun(operation, action, parent, err)
}

func (operation *gtkPrintOperation) setExportFilename(filename string) {
	gtkPrintOperationSetExportFilename(operation, stringPointer(filename))
}

func (operation *gtkPrintOperation) setJobName(name string) {
	gtkPrintOperationSetJobName(operation, stringPointer(name))
}

func (operation *gtkPrintOperation) setNPages(pages int) {
	gtkPrintOperationSetNPages(operation, cInt(pages))
}

func (operation *gtkPrintOperation) setUnit(unit gtkUnit) {
	gtkPrintOperationSetUnit(operation, unit)
}

func (operation *gtkPrintOperation) setUseFullPage(fullPage bool) {
	gtkPrintOperationSetUseFullPage(operation, nativeBool(fullPage))
}

func (pbar *gtkProgressBar) pulse() {
	gtkProgressBarPulse(pbar)
}

func (pbar *gtkProgressBar) setFraction(fraction float64) {
	gtkProgressBarSetFraction(pbar, cDouble(fraction))
}

func (pbar *gtkProgressBar) setInverted(inverted bool) {
	gtkProgressBarSetInverted(pbar, nativeBool(inverted))
}

func (pbar *gtkProgressBar) setPulseStep(fraction float64) {
	gtkProgressBarSetPulseStep(pbar, cDouble(fraction))
}

func (pbar *gtkProgressBar) setShowText(show_text bool) {
	gtkProgressBarSetShowText(pbar, nativeBool(show_text))
}

func (pbar *gtkProgressBar) setText(text string) {
	gtkProgressBarSetText(pbar, stringPointer(text))
}

func (arg0 *gtkRange) setInverted(setting bool) {
	gtkRangeSetInverted(arg0, nativeBool(setting))
}

func (arg0 *gtkRange) setValue(value float64) {
	gtkRangeSetValue(arg0, cDouble(value))
}

func (arg0 *gtkRange) value() float64 {
	return float64(gtkRangeGetValue(arg0))
}

func (info *gtkRecentInfo) hasApplication(application string) bool {
	return gtkRecentInfoHasApplication(info, stringPointer(application)) != 0
}

func (info *gtkRecentInfo) unref() {
	gtkRecentInfoUnref(info)
}

func (info *gtkRecentInfo) uri() string {
	return goString(gtkRecentInfoGetURI(info))
}

func (manager *gtkRecentManager) addItem(uri string) bool {
	return gtkRecentManagerAddItem(manager, stringPointer(uri)) != 0
}

func (manager *gtkRecentManager) items() *gList {
	return gtkRecentManagerGetItems(manager)
}

func (manager *gtkRecentManager) removeItem(uri string, err **gError) bool {
	return gtkRecentManagerRemoveItem(manager, stringPointer(uri), err) != 0
}

func (revealer *gtkRevealer) setChild(child *gtkWidget) {
	gtkRevealerSetChild(revealer, child)
}

func (revealer *gtkRevealer) setRevealChild(reveal_child bool) {
	gtkRevealerSetRevealChild(revealer, nativeBool(reveal_child))
}

func (revealer *gtkRevealer) setTransitionDuration(duration uint) {
	gtkRevealerSetTransitionDuration(revealer, cUint(duration))
}

func (revealer *gtkRevealer) setTransitionType(transition gtkRevealerTransitionType) {
	gtkRevealerSetTransitionType(revealer, transition)
}

func (self *gtkRoot) focus() *gtkWidget {
	return gtkRootGetFocus(self)
}

func (scale *gtkScale) addMark(value float64, position gtkPositionType, markup string) {
	gtkScaleAddMark(scale, cDouble(value), position, stringPointer(markup))
}

func (scale *gtkScale) clearMarks() {
	gtkScaleClearMarks(scale)
}

func (scale *gtkScale) setDrawValue(draw_value bool) {
	gtkScaleSetDrawValue(scale, nativeBool(draw_value))
}

func (scrolled_window *gtkScrolledWindow) child() *gtkWidget {
	return gtkScrolledWindowGetChild(scrolled_window)
}

func (scrolled_window *gtkScrolledWindow) hadjustment() *gtkAdjustment {
	return gtkScrolledWindowGetHadjustment(scrolled_window)
}

func (scrolled_window *gtkScrolledWindow) setChild(child *gtkWidget) {
	gtkScrolledWindowSetChild(scrolled_window, child)
}

func (scrolled_window *gtkScrolledWindow) setHasFrame(has_frame bool) {
	gtkScrolledWindowSetHasFrame(scrolled_window, nativeBool(has_frame))
}

func (scrolled_window *gtkScrolledWindow) setKineticScrolling(kinetic_scrolling bool) {
	gtkScrolledWindowSetKineticScrolling(scrolled_window, nativeBool(kinetic_scrolling))
}

func (scrolled_window *gtkScrolledWindow) setMaxContentHeight(height int) {
	gtkScrolledWindowSetMaxContentHeight(scrolled_window, cInt(height))
}

func (scrolled_window *gtkScrolledWindow) setOverlayScrolling(overlay_scrolling bool) {
	gtkScrolledWindowSetOverlayScrolling(scrolled_window, nativeBool(overlay_scrolling))
}

func (scrolled_window *gtkScrolledWindow) setPolicy(hscrollbar_policy gtkPolicyType, vscrollbar_policy gtkPolicyType) {
	gtkScrolledWindowSetPolicy(scrolled_window, hscrollbar_policy, vscrollbar_policy)
}

func (scrolled_window *gtkScrolledWindow) setPropagateNaturalHeight(propagate bool) {
	gtkScrolledWindowSetPropagateNaturalHeight(scrolled_window, nativeBool(propagate))
}

func (scrolled_window *gtkScrolledWindow) vadjustment() *gtkAdjustment {
	return gtkScrolledWindowGetVadjustment(scrolled_window)
}

func (entry *gtkSearchEntry) placeholderText() string {
	return goString(gtkSearchEntryGetPlaceholderText(entry))
}

func (entry *gtkSearchEntry) setPlaceholderText(text string) {
	gtkSearchEntrySetPlaceholderText(entry, stringPointer(text))
}

func (model *gtkSelectionModel) isSelected(position uint) bool {
	return gtkSelectionModelIsSelected(model, cUint(position)) != 0
}

func (model *gtkSelectionModel) setSelection(selected *gtkBitset, mask *gtkBitset) bool {
	return gtkSelectionModelSetSelection(model, selected, mask) != 0
}

func (controller *gtkShortcutController) addShortcut(shortcut *gtkShortcut) {
	gtkShortcutControllerAddShortcut(controller, shortcut)
}

func (controller *gtkShortcutController) setScope(scope gtkShortcutScope) {
	gtkShortcutControllerSetScope(controller, scope)
}

func (self *gtkSingleSelection) setAutoselect(autoselect bool) {
	gtkSingleSelectionSetAutoselect(self, nativeBool(autoselect))
}

func (self *gtkSingleSelection) setCanUnselect(can_unselect bool) {
	gtkSingleSelectionSetCanUnselect(self, nativeBool(can_unselect))
}

func (self *gtkSingleSelection) setSelected(position uint) {
	gtkSingleSelectionSetSelected(self, cUint(position))
}

func (snapshot *gtkSnapshot) appendScaledTexture(texture *gdkTexture, filter gskScalingFilter, bounds *grapheneRect) {
	gtkSnapshotAppendScaledTexture(snapshot, texture, filter, bounds)
}

func (snapshot *gtkSnapshot) pop() {
	gtkSnapshotPop(snapshot)
}

func (snapshot *gtkSnapshot) pushClip(bounds *grapheneRect) {
	gtkSnapshotPushClip(snapshot, bounds)
}

func (spin_button *gtkSpinButton) setDigits(digits uint) {
	gtkSpinButtonSetDigits(spin_button, cUint(digits))
}

func (spin_button *gtkSpinButton) setNumeric(numeric bool) {
	gtkSpinButtonSetNumeric(spin_button, nativeBool(numeric))
}

func (spin_button *gtkSpinButton) setValue(value float64) {
	gtkSpinButtonSetValue(spin_button, cDouble(value))
}

func (spin_button *gtkSpinButton) setWrap(wrap bool) {
	gtkSpinButtonSetWrap(spin_button, nativeBool(wrap))
}

func (spin_button *gtkSpinButton) value() float64 {
	return float64(gtkSpinButtonGetValue(spin_button))
}

func (spin_button *gtkSpinButton) valueAsInt() int {
	return int(gtkSpinButtonGetValueAsInt(spin_button))
}

func (spinner *gtkSpinner) setSpinning(spinning bool) {
	gtkSpinnerSetSpinning(spinner, nativeBool(spinning))
}

func (stack *gtkStack) remove(child *gtkWidget) {
	gtkStackRemove(stack, child)
}

func (self *gtkStringList) append(string string) {
	gtkStringListAppend(self, stringPointer(string))
}

func (self *gtkStringObject) string() string {
	return goString(gtkStringObjectGetString(self))
}

func (self *gtkSwitch) isActive() bool {
	return gtkSwitchGetActive(self) != 0
}

func (self *gtkSwitch) setActive(is_active bool) {
	gtkSwitchSetActive(self, nativeBool(is_active))
}

func (self *gtkText) isVisibility() bool {
	return gtkTextGetVisibility(self) != 0
}

func (self *gtkText) setVisibility(visible bool) {
	gtkTextSetVisibility(self, nativeBool(visible))
}

func (buffer *gtkTextBuffer) applyTag(tag *gtkTextTag, start *gtkTextIter, end *gtkTextIter) {
	gtkTextBufferApplyTag(buffer, tag, start, end)
}

func (buffer *gtkTextBuffer) bounds(start *gtkTextIter, end *gtkTextIter) {
	gtkTextBufferGetBounds(buffer, start, end)
}

func (buffer *gtkTextBuffer) charCount() int {
	return int(gtkTextBufferGetCharCount(buffer))
}

func (buffer *gtkTextBuffer) endIter(iter *gtkTextIter) {
	gtkTextBufferGetEndIter(buffer, iter)
}

func (buffer *gtkTextBuffer) insert(iter *gtkTextIter, text string, len int) {
	gtkTextBufferInsert(buffer, iter, stringPointer(text), cInt(len))
}

func (buffer *gtkTextBuffer) isSelectionBounds(start *gtkTextIter, end *gtkTextIter) bool {
	return gtkTextBufferGetSelectionBounds(buffer, start, end) != 0
}

func (buffer *gtkTextBuffer) iterAtOffset(iter *gtkTextIter, char_offset int) {
	gtkTextBufferGetIterAtOffset(buffer, iter, cInt(char_offset))
}

func (buffer *gtkTextBuffer) removeAllTags(start *gtkTextIter, end *gtkTextIter) {
	gtkTextBufferRemoveAllTags(buffer, start, end)
}

func (buffer *gtkTextBuffer) selectRange(ins *gtkTextIter, bound *gtkTextIter) {
	gtkTextBufferSelectRange(buffer, ins, bound)
}

func (buffer *gtkTextBuffer) setText(text string, len int) {
	gtkTextBufferSetText(buffer, stringPointer(text), cInt(len))
}

func (buffer *gtkTextBuffer) tagTable() *gtkTextTagTable {
	return gtkTextBufferGetTagTable(buffer)
}

func (buffer *gtkTextBuffer) text(start *gtkTextIter, end *gtkTextIter, include_hidden_chars bool) string {
	return takeString(gtkTextBufferGetText(buffer, start, end, nativeBool(include_hidden_chars)))
}

func (table *gtkTextTagTable) add(tag *gtkTextTag) bool {
	return gtkTextTagTableAdd(table, tag) != 0
}

func (text_view *gtkTextView) buffer() *gtkTextBuffer {
	return gtkTextViewGetBuffer(text_view)
}

func (text_view *gtkTextView) isEditable() bool {
	return gtkTextViewGetEditable(text_view) != 0
}

func (text_view *gtkTextView) isIterAtLocation(iter *gtkTextIter, x int, y int) bool {
	return gtkTextViewGetIterAtLocation(text_view, iter, cInt(x), cInt(y)) != 0
}

func (text_view *gtkTextView) setAcceptsTab(accepts_tab bool) {
	gtkTextViewSetAcceptsTab(text_view, nativeBool(accepts_tab))
}

func (text_view *gtkTextView) setBottomMargin(bottom_margin int) {
	gtkTextViewSetBottomMargin(text_view, cInt(bottom_margin))
}

func (text_view *gtkTextView) setCursorVisible(setting bool) {
	gtkTextViewSetCursorVisible(text_view, nativeBool(setting))
}

func (text_view *gtkTextView) setEditable(setting bool) {
	gtkTextViewSetEditable(text_view, nativeBool(setting))
}

func (text_view *gtkTextView) setInputHints(hints gtkInputHints) {
	gtkTextViewSetInputHints(text_view, hints)
}

func (text_view *gtkTextView) setLeftMargin(left_margin int) {
	gtkTextViewSetLeftMargin(text_view, cInt(left_margin))
}

func (text_view *gtkTextView) setRightMargin(right_margin int) {
	gtkTextViewSetRightMargin(text_view, cInt(right_margin))
}

func (text_view *gtkTextView) setTopMargin(top_margin int) {
	gtkTextViewSetTopMargin(text_view, cInt(top_margin))
}

func (text_view *gtkTextView) setWrapMode(wrap_mode gtkWrapMode) {
	gtkTextViewSetWrapMode(text_view, wrap_mode)
}

func (text_view *gtkTextView) windowToBufferCoords(win gtkTextWindowType, window_x int, window_y int, buffer_x *cInt, buffer_y *cInt) {
	gtkTextViewWindowToBufferCoords(text_view, win, cInt(window_x), cInt(window_y), buffer_x, buffer_y)
}

func (toggle_button *gtkToggleButton) isActive() bool {
	return gtkToggleButtonGetActive(toggle_button) != 0
}

func (toggle_button *gtkToggleButton) setActive(is_active bool) {
	gtkToggleButtonSetActive(toggle_button, nativeBool(is_active))
}

func (toggle_button *gtkToggleButton) setGroup(group *gtkToggleButton) {
	gtkToggleButtonSetGroup(toggle_button, group)
}

func (self *gtkTreeExpander) child() *gtkWidget {
	return gtkTreeExpanderGetChild(self)
}

func (self *gtkTreeExpander) setChild(child *gtkWidget) {
	gtkTreeExpanderSetChild(self, child)
}

func (self *gtkTreeExpander) setHideExpander(hide_expander bool) {
	gtkTreeExpanderSetHideExpander(self, nativeBool(hide_expander))
}

func (self *gtkTreeExpander) setListRow(list_row *gtkTreeListRow) {
	gtkTreeExpanderSetListRow(self, list_row)
}

func (self *gtkTreeListModel) row(position uint) *gtkTreeListRow {
	return gtkTreeListModelGetRow(self, cUint(position))
}

func (self *gtkTreeListRow) isExpanded() bool {
	return gtkTreeListRowGetExpanded(self) != 0
}

func (self *gtkTreeListRow) item() unsafe.Pointer {
	return gtkTreeListRowGetItem(self)
}

func (self *gtkTreeListRow) setExpanded(expanded bool) {
	gtkTreeListRowSetExpanded(self, nativeBool(expanded))
}

func (launcher *gtkUriLauncher) launchFinish(result *gAsyncResult, err **gError) bool {
	return gtkUriLauncherLaunchFinish(launcher, result, err) != 0
}

func (self *gtkVideo) setMediaStream(stream *gtkMediaStream) {
	gtkVideoSetMediaStream(self, stream)
}

func (viewport *gtkViewport) setChild(child *gtkWidget) {
	gtkViewportSetChild(viewport, child)
}

func (widget *gtkWidget) activate() bool {
	return gtkWidgetActivate(widget) != 0
}

func (widget *gtkWidget) addCSSClass(name string) {
	gtkWidgetAddCSSClass(widget, stringPointer(name))
}

func (widget *gtkWidget) addController(controller *gtkEventController) {
	gtkWidgetAddController(widget, controller)
}

func (widget *gtkWidget) allocate(width int, height int, baseline int, transform *gskTransform) {
	gtkWidgetAllocate(widget, cInt(width), cInt(height), cInt(baseline), transform)
}

func (widget *gtkWidget) allocation(allocation *gtkAllocation) {
	gtkWidgetGetAllocation(widget, allocation)
}

func (widget *gtkWidget) canFocus() bool {
	return gtkWidgetGetCanFocus(widget) != 0
}

func (widget *gtkWidget) color(color *gdkRGBA) {
	gtkWidgetGetColor(widget, color)
}

func (widget *gtkWidget) computeBounds(target *gtkWidget, out_bounds *grapheneRect) bool {
	return gtkWidgetComputeBounds(widget, target, out_bounds) != 0
}

func (widget *gtkWidget) computePoint(target *gtkWidget, point *graphenePoint, out_point *graphenePoint) bool {
	return gtkWidgetComputePoint(widget, target, point, out_point) != 0
}

func (widget *gtkWidget) direction() gtkTextDirection {
	return gtkWidgetGetDirection(widget)
}

func (widget *gtkWidget) firstChild() *gtkWidget {
	return gtkWidgetGetFirstChild(widget)
}

func (widget *gtkWidget) frameClock() *gdkFrameClock {
	return gtkWidgetGetFrameClock(widget)
}

func (widget *gtkWidget) grabFocus() bool {
	return gtkWidgetGrabFocus(widget) != 0
}

func (widget *gtkWidget) hasFocus() bool {
	return gtkWidgetHasFocus(widget) != 0
}

func (widget *gtkWidget) height() int {
	return int(gtkWidgetGetHeight(widget))
}

func (widget *gtkWidget) insertActionGroup(name string, group *gActionGroup) {
	gtkWidgetInsertActionGroup(widget, stringPointer(name), group)
}

func (widget *gtkWidget) insertBefore(parent *gtkWidget, next_sibling *gtkWidget) {
	gtkWidgetInsertBefore(widget, parent, next_sibling)
}

func (widget *gtkWidget) isAncestor(ancestor *gtkWidget) bool {
	return gtkWidgetIsAncestor(widget, ancestor) != 0
}

func (widget *gtkWidget) isChildVisible() bool {
	return gtkWidgetGetChildVisible(widget) != 0
}

func (widget *gtkWidget) isFocusable() bool {
	return gtkWidgetGetFocusable(widget) != 0
}

func (widget *gtkWidget) isMapped() bool {
	return gtkWidgetGetMapped(widget) != 0
}

func (widget *gtkWidget) isSensitive() bool {
	return gtkWidgetIsSensitive(widget) != 0
}

func (widget *gtkWidget) isVisible() bool {
	return gtkWidgetGetVisible(widget) != 0
}

func (widget *gtkWidget) lastChild() *gtkWidget {
	return gtkWidgetGetLastChild(widget)
}

func (widget *gtkWidget) measure(orientation gtkOrientation, for_size int, minimum *cInt, natural *cInt, minimum_baseline *cInt, natural_baseline *cInt) {
	gtkWidgetMeasure(widget, orientation, cInt(for_size), minimum, natural, minimum_baseline, natural_baseline)
}

func (widget *gtkWidget) name() string {
	return goString(gtkWidgetGetName(widget))
}

func (widget *gtkWidget) native() *gtkNative {
	return gtkWidgetGetNative(widget)
}

func (widget *gtkWidget) nextSibling() *gtkWidget {
	return gtkWidgetGetNextSibling(widget)
}

func (widget *gtkWidget) paintableNew() *gdkPaintable {
	return gtkWidgetPaintableNew(widget)
}

func (widget *gtkWidget) parent() *gtkWidget {
	return gtkWidgetGetParent(widget)
}

func (widget *gtkWidget) queueAllocate() {
	gtkWidgetQueueAllocate(widget)
}

func (widget *gtkWidget) queueDraw() {
	gtkWidgetQueueDraw(widget)
}

func (widget *gtkWidget) queueResize() {
	gtkWidgetQueueResize(widget)
}

func (widget *gtkWidget) realize() {
	gtkWidgetRealize(widget)
}

func (widget *gtkWidget) removeCSSClass(css_class string) {
	gtkWidgetRemoveCSSClass(widget, stringPointer(css_class))
}

func (widget *gtkWidget) removeController(controller *gtkEventController) {
	gtkWidgetRemoveController(widget, controller)
}

func (widget *gtkWidget) removeTickCallback(id uint) {
	gtkWidgetRemoveTickCallback(widget, cUint(id))
}

func (widget *gtkWidget) root() *gtkRoot {
	return gtkWidgetGetRoot(widget)
}

func (widget *gtkWidget) scaleFactor() int {
	return int(gtkWidgetGetScaleFactor(widget))
}

func (widget *gtkWidget) setCanFocus(can_focus bool) {
	gtkWidgetSetCanFocus(widget, nativeBool(can_focus))
}

func (widget *gtkWidget) setCanTarget(can_target bool) {
	gtkWidgetSetCanTarget(widget, nativeBool(can_target))
}

func (widget *gtkWidget) setChildVisible(child_visible bool) {
	gtkWidgetSetChildVisible(widget, nativeBool(child_visible))
}

func (widget *gtkWidget) setCursorFromName(name string) {
	gtkWidgetSetCursorFromName(widget, stringPointer(name))
}

func (widget *gtkWidget) setDirection(dir gtkTextDirection) {
	gtkWidgetSetDirection(widget, dir)
}

func (widget *gtkWidget) setFocusable(focusable bool) {
	gtkWidgetSetFocusable(widget, nativeBool(focusable))
}

func (widget *gtkWidget) setHalign(align gtkAlign) {
	gtkWidgetSetHalign(widget, align)
}

func (widget *gtkWidget) setHexpand(expand bool) {
	gtkWidgetSetHexpand(widget, nativeBool(expand))
}

func (widget *gtkWidget) setLayoutManager(layout_manager *gtkLayoutManager) {
	gtkWidgetSetLayoutManager(widget, layout_manager)
}

func (widget *gtkWidget) setMarginBottom(margin int) {
	gtkWidgetSetMarginBottom(widget, cInt(margin))
}

func (widget *gtkWidget) setMarginEnd(margin int) {
	gtkWidgetSetMarginEnd(widget, cInt(margin))
}

func (widget *gtkWidget) setMarginStart(margin int) {
	gtkWidgetSetMarginStart(widget, cInt(margin))
}

func (widget *gtkWidget) setMarginTop(margin int) {
	gtkWidgetSetMarginTop(widget, cInt(margin))
}

func (widget *gtkWidget) setOpacity(opacity float64) {
	gtkWidgetSetOpacity(widget, cDouble(opacity))
}

func (widget *gtkWidget) setOverflow(overflow gtkOverflow) {
	gtkWidgetSetOverflow(widget, overflow)
}

func (widget *gtkWidget) setParent(parent *gtkWidget) {
	gtkWidgetSetParent(widget, parent)
}

func (widget *gtkWidget) setSensitive(sensitive bool) {
	gtkWidgetSetSensitive(widget, nativeBool(sensitive))
}

func (widget *gtkWidget) setSizeRequest(width int, height int) {
	gtkWidgetSetSizeRequest(widget, cInt(width), cInt(height))
}

func (widget *gtkWidget) setTooltipText(text string) {
	gtkWidgetSetTooltipText(widget, stringPointer(text))
}

func (widget *gtkWidget) setValign(align gtkAlign) {
	gtkWidgetSetValign(widget, align)
}

func (widget *gtkWidget) setVexpand(expand bool) {
	gtkWidgetSetVexpand(widget, nativeBool(expand))
}

func (widget *gtkWidget) setVisible(visible bool) {
	gtkWidgetSetVisible(widget, nativeBool(visible))
}

func (widget *gtkWidget) shouldLayout() bool {
	return gtkWidgetShouldLayout(widget) != 0
}

func (widget *gtkWidget) snapshotChild(child *gtkWidget, snapshot *gtkSnapshot) {
	gtkWidgetSnapshotChild(widget, child, snapshot)
}

func (widget *gtkWidget) unparent() {
	gtkWidgetUnparent(widget)
}

func (widget *gtkWidget) width() int {
	return int(gtkWidgetGetWidth(widget))
}

func (widget_class *gtkWidgetClass) setAccessibleRole(accessible_role gtkAccessibleRole) {
	gtkWidgetClassSetAccessibleRole(widget_class, accessible_role)
}

func (window *gtkWindow) child() *gtkWidget {
	return gtkWindowGetChild(window)
}

func (window *gtkWindow) close() {
	gtkWindowClose(window)
}

func (window *gtkWindow) destroy() {
	gtkWindowDestroy(window)
}

func (window *gtkWindow) fullscreen() {
	gtkWindowFullscreen(window)
}

func (window *gtkWindow) isActive() bool {
	return gtkWindowIsActive(window) != 0
}

func (window *gtkWindow) isMaximized() bool {
	return gtkWindowIsMaximized(window) != 0
}

func (window *gtkWindow) maximize() {
	gtkWindowMaximize(window)
}

func (window *gtkWindow) minimize() {
	gtkWindowMinimize(window)
}

func (window *gtkWindow) present() {
	gtkWindowPresent(window)
}

func (window *gtkWindow) setChild(child *gtkWidget) {
	gtkWindowSetChild(window, child)
}

func (window *gtkWindow) setDecorated(setting bool) {
	gtkWindowSetDecorated(window, nativeBool(setting))
}

func (window *gtkWindow) setDefaultSize(width int, height int) {
	gtkWindowSetDefaultSize(window, cInt(width), cInt(height))
}

func (window *gtkWindow) setDefaultWidget(widget *gtkWidget) {
	gtkWindowSetDefaultWidget(window, widget)
}

func (window *gtkWindow) setDeletable(setting bool) {
	gtkWindowSetDeletable(window, nativeBool(setting))
}

func (window *gtkWindow) setHideOnClose(hide bool) {
	gtkWindowSetHideOnClose(window, nativeBool(hide))
}

func (window *gtkWindow) setModal(modal bool) {
	gtkWindowSetModal(window, nativeBool(modal))
}

func (window *gtkWindow) setResizable(resizable bool) {
	gtkWindowSetResizable(window, nativeBool(resizable))
}

func (window *gtkWindow) setTitle(title string) {
	gtkWindowSetTitle(window, stringPointer(title))
}

func (window *gtkWindow) setTransientFor(parent *gtkWindow) {
	gtkWindowSetTransientFor(window, parent)
}

func (window *gtkWindow) title() string {
	return goString(gtkWindowGetTitle(window))
}

func (window *gtkWindow) unfullscreen() {
	gtkWindowUnfullscreen(window)
}

func (window *gtkWindow) unmaximize() {
	gtkWindowUnmaximize(window)
}

func (window *gtkWindow) unminimize() {
	gtkWindowUnminimize(window)
}

func (desc *pangoFontDescription) family() string {
	return goString(pangoFontDescriptionGetFamily(desc))
}

func (description *pangoFontDescription) free() {
	pangoFontDescriptionFree(description)
}

func (description *pangoFontDescription) setFamily(family string) {
	pangoFontDescriptionSetFamily(description, stringPointer(family))
}

func (description *pangoFontDescription) setSize(size int) {
	pangoFontDescriptionSetSize(description, cInt(size))
}

func (description *pangoFontDescription) setStyle(style pangoStyle) {
	pangoFontDescriptionSetStyle(description, style)
}

func (description *pangoFontDescription) setWeight(weight pangoWeight) {
	pangoFontDescriptionSetWeight(description, weight)
}

func (desc *pangoFontDescription) size() int {
	return int(pangoFontDescriptionGetSize(desc))
}

func (desc *pangoFontDescription) style() pangoStyle {
	return pangoFontDescriptionGetStyle(desc)
}

func (desc *pangoFontDescription) weight() pangoWeight {
	return pangoFontDescriptionGetWeight(desc)
}

func (family *pangoFontFamily) name() string {
	return goString(pangoFontFamilyGetName(family))
}

func (fontMap *pangoFontMap) listFamilies(families ***pangoFontFamily, count *cInt) {
	pangoFontMapListFamilies(fontMap, families, count)
}

func (layout *pangoLayout) setFontDescription(description *pangoFontDescription) {
	pangoLayoutSetFontDescription(layout, description)
}

func (layout *pangoLayout) setText(text string, length int) {
	pangoLayoutSetText(layout, stringPointer(text), cInt(length))
}

func (settings *webkitSettings) setEnableJavaScript(enabled bool) {
	webkitSettingsSetEnableJavaScript(settings, nativeBool(enabled))
}

func (view *webkitWebView) loadHTML(html string, base string) {
	webkitWebViewLoadHTML(view, stringPointer(html), stringPointer(base))
}

func (view *webkitWebView) loadURI(uri string) {
	webkitWebViewLoadURI(view, stringPointer(uri))
}

func (view *webkitWebView) settings() *webkitSettings {
	return webkitWebViewGetSettings(view)
}

func (view *webkitWebView) stopLoading() {
	webkitWebViewStopLoading(view)
}

func (view *webkitWebView) uri() string {
	return goString(webkitWebViewGetURI(view))
}
