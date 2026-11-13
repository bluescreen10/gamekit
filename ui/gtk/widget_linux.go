//go:build linux && cgo

package gtk

import (
	"math"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Lifetime and placement ----

// Destroy removes the view from its parent and releases its widgets.
func (view *nativeView) Destroy() {
	if view == nil {
		return
	}
	if state, ok := componentStateOf(view.outer).(interface{ disposeNative() }); ok {
		state.disposeNative()
	}
	if view.canvas != nil {
		view.canvas.close()
	}
	releaseNativeCapture(view.outer)
	removeNativeWidget(view.outer)
	objectUnref(view.outer)
}

// ClearAction stops the events of the canvas of the view.
func (view *nativeView) ClearAction() {
	if view == nil || view.canvas == nil {
		return
	}
	view.canvas.owner = nil
	view.canvas.wantsFrames = false
	releaseNativeCapture(view.outer)
}

// AttachToWindow puts a view that has no parent into the layout of the window.
func (win *nativeWindow) AttachToWindow(viewValue component.NativeView) {
	view, _ := viewValue.(*nativeView)
	if win != nil && view != nil {
		putNativeLayout(win.root, view.outer)
	}
}

// SetParent moves the view into the layout of a container.
func (view *nativeView) SetParent(parentValue component.NativeView) {
	parent, _ := parentValue.(*nativeView)
	if view == nil || parent == nil {
		return
	}
	if target := parent.container(); layoutState(target) != nil {
		putNativeLayout(target, view.outer)
	}
}

// BringToFront draws the view above the other views of its parent.
func (view *nativeView) BringToFront() {
	if view == nil {
		return
	}
	if parent := view.outer.parent(); parent != nil {
		view.outer.insertBefore(parent, nil)
	}
}

// SetFrame sets the position and the size of the view in its parent layout.
func (view *nativeView) SetFrame(x, y, width, height int) {
	if view == nil {
		return
	}
	view.x, view.y, view.width, view.height = x, y, max(0, width), max(0, height)
	moveNativeWidget(view.outer, view.x, view.y, view.width, view.height)
	if view.canvas != nil {
		view.canvas.syncSurface()
		view.canvas.reportSurface(ui.SurfaceResized)
	}
}

func (view *nativeView) SetVisible(visible bool) {
	if view == nil {
		return
	}
	view.visible = visible
	view.outer.setVisible(visible)
	if view.canvas != nil {
		view.canvas.syncSurface()
	}
}

func (view *nativeView) SetEnabled(enabled bool) {
	if view != nil {
		view.outer.setSensitive(enabled)
	}
}

// PreferredSize returns the size that the view needs for its content.
func (view *nativeView) PreferredSize() (width, height int) {
	if state, ok := componentStateOf(view.outer).(interface{ preferredNative() (int, int) }); ok {
		return state.preferredNative()
	}

	width = measureWidget(view.outer, gtkOrientationHorizontal, -1)
	if view.kind == kindLabel && view.preferredWidth > 0 && view.outer.asLabel().isWrap() {
		var minimum cInt
		view.outer.measure(gtkOrientationHorizontal, -1, &minimum, nil, nil, nil)
		width = max(int(minimum), min(width, view.preferredWidth))
	}
	height = measureWidget(view.outer, gtkOrientationVertical, width)

	switch view.kind {
	case kindTextArea:
		return 200, 96
	case kindRadioGroup:
		return max(120, width), max(24, height)
	case kindTabs, kindScroll:
		return 320, 240
	}
	return width, height
}

// FramebufferSize returns the size of the view in device pixels.
func (view *nativeView) FramebufferSize() (width, height int) {
	scale := view.outer.scaleFactor()
	return view.width * scale, view.height * scale
}

// ---- Layouts ----

func (win *nativeWindow) NewLayoutView() component.NativeView {
	widget := createNativeLayout(gtkAccessibleRoleGroup)
	view := newView(win, widget, nil, kindLayout)
	view.body = widget
	return componentView(view)
}

// ---- Text ----

func (win *nativeWindow) NewLabel(text string) component.NativeView {
	widget := newGTKLabel(text)
	widget.asLabel().setXalign(0)
	return componentView(newView(win, widget, nil, kindLabel))
}

// CurrentText returns the text that the view shows.
func (view *nativeView) CurrentText() string {
	switch view.kind {
	case kindLabel:
		return view.outer.asLabel().text()
	case kindButton, kindLink, kindToggle, kindCheckBox:
		if view.hasText {
			return view.text
		}
		if view.kind == kindCheckBox {
			return view.control.asCheckButton().label()
		}
		return view.control.asButton().label()
	case kindTextArea:
		buffer := view.control.asTextView().buffer()
		var start, end gtkTextIter
		buffer.bounds(&start, &end)
		return buffer.text(&start, &end, false)
	case kindSection:
		return view.section.title.asLabel().text()
	}

	if isInstance(view.control, gtkLabelGetType()) {
		return view.control.asLabel().text()
	}
	if isInstance(view.control, gtkEditableGetType()) {
		return view.control.asEditable().text()
	}
	return ""
}

// SetText changes the text of the view. It sends no event.
func (view *nativeView) SetText(text string) {
	view.suppress++
	defer func() {
		view.suppress--
	}()

	switch view.kind {
	case kindLabel:
		view.outer.asLabel().setText(text)
	case kindButton, kindLink, kindToggle:
		if view.button != nil {
			view.setButtonText(text)
		} else {
			view.control.asButton().setLabel(text)
		}
	case kindCheckBox:
		view.setCheckText(text)
	case kindTextArea:
		view.control.asTextView().buffer().setText(text, -1)
	case kindSection:
		view.section.title.asLabel().setText(text)
	default:
		if isInstance(view.control, gtkLabelGetType()) {
			view.control.asLabel().setText(text)
		} else if isInstance(view.control, gtkEditableGetType()) {
			view.control.asEditable().setText(text)
		}
	}
}

// ---- Buttons and links ----

func (win *nativeWindow) NewButton(text string) component.NativeView {
	widget := newGTKButtonWithLabel(text)
	view := newView(win, widget, nil, kindButton)
	connectNativeSignal(widget, "clicked", func() {
		view.send(component.ClickEvent{})
	})
	return componentView(view)
}

// linkAddress returns the address that a GtkLinkButton accepts for a URL. GTK
// does not accept an empty address.
func linkAddress(url string) string {
	if url == "" {
		return "about:blank"
	}
	return url
}

func (win *nativeWindow) NewLink(text, url string) component.NativeView {
	widget := newGTKLinkButtonWithLabel(linkAddress(url), text)
	widget.setHalign(gtkAlignStart)
	view := newView(win, widget, nil, kindLink)
	view.url = url

	// The handler returns true so that GTK does not open the link itself.
	connectNativeArgument(widget, "activate-link", gtkCloseRequestCallback(), func() bool {
		view.send(component.ClickEvent{})
		return true
	})
	return componentView(view)
}

func (view *nativeView) LinkURL() string {
	return view.url
}

func (view *nativeView) SetLinkURL(url string) {
	view.url = url
	view.control.asLinkButton().setURI(linkAddress(url))
}

// ---- Text fields ----

// createNativeAffixBox puts an entry between two labels that show a prefix and
// a suffix.
func createNativeAffixBox(entry *gtkWidget) (box, prefix, suffix *gtkWidget) {
	box = newGTKBox(gtkOrientationHorizontal, 4)
	prefix, suffix = newGTKLabel(""), newGTKLabel("")
	for _, label := range []*gtkWidget{prefix, suffix} {
		label.addCSSClass("dim-label")
		label.setVisible(false)
	}

	entry.setHexpand(true)
	entry.setValign(gtkAlignCenter)
	for _, child := range []*gtkWidget{prefix, entry, suffix} {
		box.asBox().append(child)
	}
	return box, prefix, suffix
}

func (win *nativeWindow) NewTextField() component.NativeView {
	entry := newGTKEntry()
	box, prefix, suffix := createNativeAffixBox(entry)
	view := newView(win, box, entry, kindTextField)
	view.prefix, view.suffix = prefix, suffix

	connectNativeSignal(entry, "changed", func() {
		view.send(component.TextChangeEvent{})
	})
	connectNativeSignal(entry, "activate", func() {
		view.send(component.SubmitEvent{})
	})
	return componentView(view)
}

// updatePlaceholder shows the placeholder of a text area while the area is
// empty. GtkTextView has no placeholder, so a label over the area shows it.
func (view *nativeView) updatePlaceholder() {
	if view.label == nil {
		return
	}
	buffer := view.control.asTextView().buffer()
	view.label.asLabel().setText(view.placeholder)
	view.label.setVisible(view.placeholder != "" && buffer.charCount() == 0)
}

func (win *nativeWindow) NewTextArea(text, placeholder string, readOnly, wrap bool) component.NativeView {
	outer, scroll, editor := newGTKOverlay(), newGTKScrolledWindow(), newGTKTextView()

	horizontalPolicy, wrapMode := gtkPolicyAutomatic, gtkWrapNone
	if wrap {
		horizontalPolicy, wrapMode = gtkPolicyNever, gtkWrapWordChar
	}
	scroll.asScrolledWindow().setHasFrame(true)
	scroll.asScrolledWindow().setPolicy(horizontalPolicy, gtkPolicyAutomatic)

	textView := editor.asTextView()
	textView.setWrapMode(wrapMode)
	textView.setEditable(!readOnly)
	textView.setCursorVisible(!readOnly)
	textView.setLeftMargin(4)
	textView.setTopMargin(4)
	scroll.asScrolledWindow().setChild(editor)
	outer.asOverlay().setChild(scroll)

	hint := newGTKLabel("")
	hint.addCSSClass("dim-label")
	hint.setHalign(gtkAlignStart)
	hint.setValign(gtkAlignStart)
	hint.setMarginStart(6)
	hint.setMarginTop(5)
	hint.setCanTarget(false)
	outer.asOverlay().addOverlay(hint)

	view := newView(win, outer, editor, kindTextArea)
	view.label, view.scroll, view.placeholder = hint, scroll, placeholder
	buffer := textView.buffer()
	buffer.setText(text, -1)
	connectNativeSignal(buffer, "changed", func() {
		view.updatePlaceholder()
		view.send(component.TextChangeEvent{})
	})
	view.updatePlaceholder()
	return componentView(view)
}

func (view *nativeView) PlaceholderText() string {
	switch {
	case view.kind == kindTextArea:
		return view.placeholder
	case isInstance(view.control, gtkEntryGetType()):
		return view.control.asEntry().placeholderText()
	case isInstance(view.control, gtkSearchEntryGetType()):
		return view.control.asSearchEntry().placeholderText()
	}
	return getNativeStringProperty(unsafe.Pointer(view.control), "placeholder-text")
}

func (view *nativeView) SetPlaceholder(text string) {
	switch {
	case view.kind == kindTextArea:
		view.placeholder = text
		view.updatePlaceholder()
	case isInstance(view.control, gtkEntryGetType()):
		view.control.asEntry().setPlaceholderText(text)
	case isInstance(view.control, gtkSearchEntryGetType()):
		view.control.asSearchEntry().setPlaceholderText(text)
	default:
		setNativeProperty(unsafe.Pointer(view.control), "placeholder-text", text)
	}
}

func (view *nativeView) IsReadOnly() bool {
	return view.kind == kindTextArea && !view.control.asTextView().isEditable()
}

func (view *nativeView) SetReadOnly(readOnly bool) {
	if view.kind == kindTextArea {
		view.control.asTextView().setEditable(!readOnly)
		view.control.asTextView().setCursorVisible(!readOnly)
	}
}

// ---- Check boxes ----

func (win *nativeWindow) NewCheckBox(text string, checked bool) component.NativeView {
	widget := newGTKCheckButtonWithLabel(text)
	button := widget.asCheckButton()
	button.setActive(checked)
	view := newView(win, widget, nil, kindCheckBox)

	connectNativeSignal(widget, "toggled", func() {
		// A click of the user ends the mixed state.
		if view.suppress == 0 {
			button.setInconsistent(false)
		}
		view.send(component.ChangeEvent{})
	})
	return componentView(view)
}

// IsChecked reports whether a check box, a toggle button or a switch is on.
func (view *nativeView) IsChecked() bool {
	switch {
	case isInstance(view.control, gtkCheckButtonGetType()):
		return view.control.asCheckButton().isActive()
	case isInstance(view.control, gtkToggleButtonGetType()):
		return view.control.asToggleButton().isActive()
	case isInstance(view.control, gtkSwitchGetType()):
		return view.control.asSwitch().isActive()
	}
	return false
}

// SetChecked turns a check box, a toggle button or a switch on or off. It
// sends no event.
func (view *nativeView) SetChecked(checked bool) {
	view.suppress++
	defer func() {
		view.suppress--
	}()

	switch {
	case isInstance(view.control, gtkCheckButtonGetType()):
		view.control.asCheckButton().setInconsistent(false)
		view.control.asCheckButton().setActive(checked)
	case isInstance(view.control, gtkToggleButtonGetType()):
		view.control.asToggleButton().setActive(checked)
	case isInstance(view.control, gtkSwitchGetType()):
		view.control.asSwitch().setActive(checked)
	}
}

// ---- Radio groups and selects ----

// addRadio adds a radio button to a radio group.
func (view *nativeView) addRadio(title string, enabled bool) {
	widget := newGTKCheckButtonWithLabel(title)
	button := widget.asCheckButton()
	if len(view.buttons) > 0 {
		button.setGroup(view.buttons[0].asCheckButton())
	}
	widget.setSensitive(enabled)

	index := len(view.buttons)
	view.buttons = append(view.buttons, widget)
	view.control.asBox().append(widget)
	connectNativeSignal(widget, "toggled", func() {
		if view.suppress == 0 && button.isActive() {
			view.selected = index
			view.send(component.ChangeEvent{})
		}
	})
}

// selectRadio selects the radio button at index. It sends no event.
func (view *nativeView) selectRadio(index int) {
	view.suppress++
	defer func() {
		view.suppress--
	}()

	view.selected = index
	for i, widget := range view.buttons {
		widget.asCheckButton().setActive(i == index)
	}
}

func (win *nativeWindow) NewRadioGroup() component.NativeView {
	outer := boxWithRole(gtkOrientationVertical, 4, gtkAccessibleRoleRadioGroup)
	title, buttons := newGTKLabel(""), newGTKBox(gtkOrientationVertical, 2)
	title.asLabel().setXalign(0)
	title.setVisible(false)
	outer.asBox().append(title)
	outer.asBox().append(buttons)

	view := newView(win, outer, buttons, kindRadioGroup)
	view.label = title
	return componentView(view)
}

func (win *nativeWindow) NewSelect() component.NativeView {
	model := newGTKStringList(nil)
	widget := newGTKDropDown(model.asListModel(), nil)
	dropdown := widget.asDropDown()
	dropdown.setSelected(gtkInvalidListPosition)
	view := newView(win, widget, nil, kindSelect)

	factory := gtkSignalListItemFactoryNew()
	connectNativeArgument(factory, "setup", gtkListItemCallback(), func(item *gtkListItem) {
		label := newGTKLabel("")
		label.asLabel().setXalign(0)
		item.setChild(label)
	})
	connectNativeArgument(factory, "bind", gtkListItemCallback(), func(item *gtkListItem) {
		text := ""
		if object := (*gtkStringObject)(item.item()); object != nil {
			text = object.string()
		}
		label := item.child()
		label.asLabel().setText(text)

		position := int(item.position())
		enabled := position >= len(view.enabled) || view.enabled[position]
		label.setSensitive(enabled)
		item.setSelectable(enabled)
		item.setActivatable(enabled)
	})
	dropdown.setListFactory(factory)
	objectUnref(factory)

	connectNativeArgument(widget, "notify::selected", gtkNotifyCallback(), func() {
		view.send(component.ChangeEvent{})
	})
	return componentView(view)
}

// AddSelectionItem adds an item to a radio group or a select.
func (view *nativeView) AddSelectionItem(text string) {
	switch view.kind {
	case kindRadioGroup:
		view.addRadio(text, true)
	case kindSelect:
		// GTK selects the first item that a list gets. The selection stays
		// as it was.
		dropdown := view.control.asDropDown()
		view.suppress++
		selected := dropdown.selected()
		dropdown.model().asStringList().append(text)
		dropdown.setSelected(selected)
		view.suppress--
	}
}

// SelectionIndex returns the index of the selected item, or -1.
func (view *nativeView) SelectionIndex() int {
	switch view.kind {
	case kindRadioGroup:
		return view.selected
	case kindSelect:
		if selected := view.control.asDropDown().selected(); selected != gtkInvalidListPosition {
			return int(selected)
		}
	}
	return -1
}

// SetSelectionIndex selects the item at index. An index of -1 selects no item.
// It sends no event.
func (view *nativeView) SetSelectionIndex(index int) {
	switch view.kind {
	case kindRadioGroup:
		view.selectRadio(index)
	case kindSelect:
		position := uint(gtkInvalidListPosition)
		if index >= 0 {
			position = uint(index)
		}
		view.suppress++
		view.control.asDropDown().setSelected(position)
		view.suppress--
	}
}

// ---- Sliders, progress bars and activity indicators ----

func (win *nativeWindow) NewSlider(minimum, maximum, value, step float64) component.NativeView {
	increment := step
	if increment <= 0 {
		increment = (maximum - minimum) / 100
	}
	adjustment := newGTKAdjustment(value, minimum, maximum, increment, 0, 0)
	widget := newGTKScale(gtkOrientationHorizontal, adjustment)
	widget.asScale().setDrawValue(false)
	widget.setSizeRequest(96, -1)

	view := newView(win, widget, nil, kindSlider)
	view.value = step
	connectNativeSignal(widget, "value-changed", func() {
		view.send(component.ChangeEvent{})
	})
	// GtkScale has no step for the pointer, so the handler rounds the value
	// that the user drags to.
	connectNativeArgument(widget, "change-value", gtkRangeValueCallback(), func(value float64) bool {
		if view.value <= 0 {
			return false
		}
		low, high := adjustment.lower(), adjustment.upper()
		snapped := low + math.Round((value-low)/view.value)*view.value
		widget.asRange().setValue(max(low, min(high, snapped)))
		return true
	})
	return componentView(view)
}

func (view *nativeView) SliderValue() float64 {
	return view.control.asRange().value()
}

// SetSliderValue moves the slider. It sends no event.
func (view *nativeView) SetSliderValue(value float64) {
	view.suppress++
	view.control.asRange().setValue(value)
	view.suppress--
}

func (win *nativeWindow) NewProgressBar(value float64) component.NativeView {
	widget := newGTKProgressBar()
	value = max(0, min(1, value))
	widget.asProgressBar().setFraction(value)
	widget.setValign(gtkAlignCenter)

	view := newView(win, widget, nil, kindProgress)
	view.value = value
	return componentView(view)
}

func (view *nativeView) ProgressFraction() float64 {
	return view.value
}

func (view *nativeView) SetProgressValue(value float64) {
	view.value = max(0, min(1, value))
	if isInstance(view.control, gtkProgressBarGetType()) {
		view.control.asProgressBar().setFraction(view.value)
	} else if isInstance(view.control, gtkLevelBarGetType()) {
		view.control.asLevelBar().setValue(view.value)
	}
}

func (win *nativeWindow) NewActivityIndicator(running bool) component.NativeView {
	widget := newGTKSpinner()
	widget.asSpinner().setSpinning(running)
	widget.setSizeRequest(16, 16)

	view := newView(win, widget, nil, kindActivity)
	view.running = running
	return componentView(view)
}

func (view *nativeView) IsActivityRunning() bool {
	return view.running
}

func (view *nativeView) SetActivityRunning(running bool) {
	view.running = running
	view.control.asSpinner().setSpinning(running)
}

// ---- Separators ----

// NewSeparator makes a separator. A direction of 1 is a vertical separator.
func (win *nativeWindow) NewSeparator(direction int) component.NativeView {
	orientation := gtkOrientationHorizontal
	if direction == 1 {
		orientation = gtkOrientationVertical
	}
	widget := boxWithRole(orientation, 6, gtkAccessibleRoleSeparator)

	// A separator with a label is a line, the label, and a second line.
	view := newView(win, widget, gtkSeparatorNew(orientation), kindSeparator)
	view.label, view.end = newGTKLabel(""), gtkSeparatorNew(orientation)
	view.label.addCSSClass("dim-label")
	view.label.addCSSClass("caption")
	view.label.setVisible(false)
	view.end.setVisible(false)
	for _, child := range []*gtkWidget{view.control, view.label, view.end} {
		widget.asBox().append(child)
	}
	view.ConfigureSeparator(direction == 1, "", false, 1)
	return componentView(view)
}

// ---- Images ----

var nativeImageType gType

// measureNativeImage is the measure function of the image class. An image has
// no minimum size, and its natural size is the size of its texture.
func measureNativeImage(widget *gtkWidget, orientation gtkOrientation) (minimum, natural int) {
	view := viewState(unsafe.Pointer(widget))
	if view == nil || view.texture == nil {
		return 0, 0
	}
	size := view.texture.width()
	if orientation == gtkOrientationVertical {
		size = view.texture.height()
	}
	return 0, int(math.Ceil(float64(size) / view.sourceScale))
}

// snapshotNativeImage is the snapshot function of the image class. It draws
// the texture with the scaling and the alignment of the view.
func snapshotNativeImage(widget *gtkWidget, snapshot *gtkSnapshot) {
	view := viewState(unsafe.Pointer(widget))
	if view == nil || view.texture == nil {
		return
	}
	width, height := float64(widget.width()), float64(widget.height())
	sourceWidth, sourceHeight := float64(view.texture.width()), float64(view.texture.height())

	// Scaling 2 stretches the texture over the widget. Scaling 0 fits the
	// texture inside the widget, and scaling 1 fills the widget.
	destination := nativeRect(0, 0, width, height)
	if view.scaling != 2 && sourceWidth > 0 && sourceHeight > 0 {
		scale := math.Min(width/sourceWidth, height/sourceHeight)
		if view.scaling == 1 {
			scale = math.Max(width/sourceWidth, height/sourceHeight)
		}
		scaledWidth, scaledHeight := sourceWidth*scale, sourceHeight*scale

		// The tables give the position of each ui.Alignment value.
		horizontal := [...]float64{0.5, 0, 0.5, 1, 0, 1, 0, 0.5, 1}
		vertical := [...]float64{0.5, 0, 0, 0, 0.5, 0.5, 1, 1, 1}
		anchor := view.alignment
		if anchor < 0 || anchor >= len(horizontal) {
			anchor = 0
		}
		destination = nativeRect((width-scaledWidth)*horizontal[anchor], (height-scaledHeight)*vertical[anchor],
			scaledWidth, scaledHeight)
	}

	clip := nativeRect(0, 0, width, height)
	snapshot.pushClip(&clip)
	filter := gskScalingFilterTrilinear
	if view.nearest {
		filter = gskScalingFilterNearest
	}
	snapshot.appendScaledTexture(view.texture, filter, &destination)
	snapshot.pop()
}

func (win *nativeWindow) NewImageView(scaling int) component.NativeView {
	if nativeImageType == 0 {
		nativeImageType = registerNativeImageType()
	}
	view := newView(win, widgetWithRole(nativeImageType, gtkAccessibleRoleImg), nil, kindImage)
	view.scaling = scaling
	return componentView(view)
}

// SetImagePixels shows RGBA pixels. A stride of 0 means four bytes for each
// pixel. Empty pixels remove the image.
func (view *nativeView) SetImagePixels(pixels []byte, width, height, stride int) {
	if view.texture != nil {
		objectUnref(view.texture)
		view.texture = nil
	}
	if len(pixels) > 0 && width > 0 && height > 0 {
		if stride <= 0 {
			stride = width * 4
		}
		bytes := gBytesNew(unsafe.Pointer(unsafe.SliceData(pixels)), gSize(stride*height))
		view.texture = gdkMemoryTextureNew(cInt(width), cInt(height), gdkMemoryR8G8B8A8, bytes, gSize(stride))
		bytes.unref()
	}
	view.outer.queueResize()
	view.outer.queueDraw()
}

func (view *nativeView) SetImageScaling(scaling int) {
	view.scaling = scaling
	view.outer.queueDraw()
}

// ---- Tabs ----

func (win *nativeWindow) NewTabs() component.NativeView {
	widget := newGTKNotebook()
	view := newView(win, widget, nil, kindTabs)

	// The handler runs after the default handler, so that the notebook
	// already shows the new page.
	data := newNativeCallback(func() {
		view.send(component.ChangeEvent{})
	})
	gSignalConnectData(unsafe.Pointer(widget), stringPointer("switch-page"), gtkTabSwitchCallback(), data,
		gtkCallbackFree(), gConnectAfter)
	return componentView(view)
}

// AddTab adds a page with a title. It reports whether GTK added the page.
func (view *nativeView) AddTab(title string, contentValue component.NativeView) bool {
	content, _ := contentValue.(*nativeView)
	if content == nil {
		return false
	}
	page := createNativeLayout(gtkAccessibleRoleGroup)
	putNativeLayout(page, content.outer)

	view.suppress++
	index := view.outer.asNotebook().appendPage(page, newGTKLabel(title))
	view.suppress--
	return index >= 0
}

func (view *nativeView) SelectedTab() int {
	return view.outer.asNotebook().currentPage()
}

// SelectTab shows the page at index. It sends no event.
func (view *nativeView) SelectTab(index int) {
	notebook := view.outer.asNotebook()
	if index >= 0 && index < notebook.nPages() {
		view.suppress++
		notebook.setCurrentPage(index)
		view.suppress--
	}
}

// nativeChromeSize returns the minimum size of a widget, which is the size of
// its own parts when it has no content.
func nativeChromeSize(widget *gtkWidget) (width, height int) {
	var minimumWidth, minimumHeight cInt
	widget.measure(gtkOrientationHorizontal, -1, &minimumWidth, nil, nil, nil)
	widget.measure(gtkOrientationVertical, -1, &minimumHeight, nil, nil, nil)
	return int(minimumWidth), int(minimumHeight)
}

// TabContentSize returns the size that the notebook gives to a page.
func (view *nativeView) TabContentSize() (width, height int) {
	notebook := view.outer.asNotebook()
	var page *gtkWidget
	if index := notebook.currentPage(); index >= 0 {
		page = notebook.nthPage(index)
	}

	// After GTK allocated the notebook at its frame, the page has the size.
	isAllocated := view.outer.width() == view.width && view.outer.height() == view.height
	if page != nil && isAllocated && page.width() > 0 {
		return page.width(), page.height()
	}

	// Before that, the size is the frame without the tab bar. The tab bar
	// takes one axis, and the border takes 2 pixels of the other axis.
	chromeWidth, chromeHeight := nativeChromeSize(view.outer)
	if position := notebook.tabPos(); position == gtkPosTop || position == gtkPosBottom {
		chromeWidth = 2
	} else {
		chromeHeight = 2
	}
	return max(0, view.width-chromeWidth), max(0, view.height-chromeHeight)
}

// BeginBatch starts a group of frame changes. GTK draws once per tick of the
// frame clock, so it needs no group.
func (platform) BeginBatch() {
}

// EndBatch ends a group of frame changes.
func (platform) EndBatch() {
}

// SetReceiver sets the receiver of the events of the view. A nil receiver
// stops the events.
func (view *nativeView) SetReceiver(receiver component.EventReceiver) {
	view.receiver = receiver
}

// HasReceiver reports whether the view reports its events to a receiver.
func (view *nativeView) HasReceiver() bool {
	return view.receiver != nil
}
