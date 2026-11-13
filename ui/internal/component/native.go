package component

import (
	"context"
	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/pointer"
	"github.com/bluescreen10/gamekit/ui"
	"unsafe"
)

// The interfaces below are the native layer that each backend implements. The
// components call them and receive events through EventReceiver.

// NativeAccessory is a view in the title bar of a window.
type NativeAccessory interface {
	// Remove removes the accessory from the title bar.
	Remove()
}

// NativeMenu is a menu of the native layer, for a menu bar, a context menu, or
// a system tray item.
type NativeMenu interface {
	// AddItem adds an item for an action. A menu that shows no icons does not
	// use source.
	AddItem(actionID string, title string, enabled bool, checked bool, shortcut ui.Shortcut,
		source ui.IconSource, tooltip string)

	// AddSeparator ends a section of the menu. A line shows between sections.
	AddSeparator()

	// AddSubmenu adds a submenu, which the parent menu owns.
	AddSubmenu(title string) NativeMenu

	// Clear removes the items of a top menu.
	Clear()

	// Popup opens the menu at a point of a view.
	Popup(view NativeView, x float64, y float64)

	// Release detaches the menu from its receiver and releases its system
	// objects.
	Release()

	// SetActionState sets the state of an action; -1 keeps a value.
	SetActionState(actionID string, enabled int, checked int)
}

// NativeMenuBar is the menu bar of a window or of the application.
type NativeMenuBar interface {
	// Destroy removes the menu bar and releases its system objects.
	Destroy()

	// Install makes the bar the main menu.
	Install()
}

// NativePopover is a transient panel that opens next to a view.
type NativePopover interface {
	// Body returns the view that holds the content of the popover.
	Body() NativeView

	// Destroy closes the popover and releases its system objects.
	Destroy()

	// Hide closes the popover. The popover can show again.
	Hide()

	// IsShown reports whether the popover shows.
	IsShown() bool

	// Show opens the popover at an edge of the anchor. It reports false when
	// the anchor is not in a visible window.
	Show(anchor NativeView, edge int, width int, height int) bool
}

// NativeProgressDialog is a dialog that shows the progress of an operation.
type NativeProgressDialog interface {
	// Release closes the dialog and releases its system objects.
	Release()

	// Set sets the message of a progress dialog and its progress from 0 to 1,
	// or keeps the progress for a negative value.
	Set(message string, value float64)

	// Show shows the progress dialog over a window, or over no window for nil.
	Show(window NativeWindow)
}

// NativeToast is a short message that shows over a window and goes away.
type NativeToast interface {
	// Dismiss hides the toast.
	Dismiss()

	// IsShown reports whether the toast shows.
	IsShown() bool

	// Release closes the toast and releases its system objects.
	Release()

	// Show puts the toast over the content of a window. It reports false when
	// the window cannot show it.
	Show(window NativeWindow) bool
}

// NativeToolbar is the toolbar of a window.
type NativeToolbar interface {
	// Destroy removes the toolbar from its window.
	Destroy()

	// SetEnabled enables or disables the item of an action.
	SetEnabled(identifier string, enabled bool)
}

// NativeTooltip is a tooltip that the application shows.
type NativeTooltip interface {
	// Destroy closes the tooltip and releases its system objects.
	Destroy()

	// Hide closes the tooltip.
	Hide()

	// IsShown reports whether the tooltip shows.
	IsShown() bool

	// SetText sets the text of the tooltip.
	SetText(text string)

	// Show opens the tooltip at an edge of the anchor after a delay in seconds.
	// It reports false when the anchor is not in a visible window.
	Show(anchor NativeView, edge int, delay float64) bool
}

// NativeTray is an icon of the application in the notification area or the menu
// bar of the system.
type NativeTray interface {
	// Bounds returns the frame of the item in the notification area, in points.
	Bounds() (ui.Rect, error)

	// Configure sets the icon, the title and the tooltip of the item. A
	// template icon follows the appearance of the menu bar.
	Configure(source ui.IconSource, title string, tooltip string)

	// Destroy removes the item from the system and releases its objects.
	Destroy()

	// SetAttention asks the tray host to draw attention to the item.
	SetAttention(attention bool)

	// SetMenu sets the menu that opens from the item. A nil menu removes it.
	SetMenu(menu NativeMenu)

	// SetVisible shows or hides the item.
	SetVisible(visible bool)
}

// NativeView is a view of the native layer: a control, a container, or a canvas
// of the system.
type NativeView interface {
	// AddChild moves a child into the view.
	AddChild(view NativeView)

	// AddSelectionItem adds an item to a radio group or a select.
	AddSelectionItem(text string)

	// AddTab adds a page with a title. It reports whether the tab view added
	// the page.
	AddTab(title string, page NativeView) bool

	// Announce asks assistive technologies to read a text for the view, with
	// the priority of a live region. A system with one priority does not use
	// priority.
	Announce(text string, priority int)

	// BringToFront draws the view above the other views of its parent.
	BringToFront()

	// CalendarDates returns the selected date of a calendar, or the first and
	// last dates of its range.
	CalendarDates() []float64

	// CanvasPointerPosition returns the position of the pointer in the view.
	CanvasPointerPosition() (float64, float64)

	// CaptureCanvasPointer gives the canvas the pointer events outside it, or
	// stops that. It reports false for a canvas that is not in a window.
	CaptureCanvasPointer(capture bool) bool

	// CheckBoxState returns 0 for off, 1 for on, and 2 for mixed.
	CheckBoxState() int

	// ClearAction stops the events of the canvas of the view.
	ClearAction()

	// ClickedSegment returns the index of the segment that the user clicked
	// last, or -1.
	ClickedSegment() int

	// ColorWellColor returns the red, green, blue and alpha of the color, from
	// 0 to 1.
	ColorWellColor() [4]float64

	// ConfigureActivity sets the size and the accessible label of an activity
	// indicator.
	ConfigureActivity(size int, label string)

	// ConfigureButton sets the icon, the role and the shortcut of a button.
	// Placements 1 and 3 put the icon after the label, 2 and 3 stack them, and
	// 4 shows only the icon. Role 1 is the default button, 2 the cancel button,
	// and 3 a destructive button. The accelerator already has its modifiers.
	ConfigureButton(source ui.IconSource, placement int, role int, shortcut ui.Shortcut)

	// ConfigureCheckBox sets the state, the text and the description of a check
	// box. State 1 is checked, and state 2 is mixed. It sends no event.
	ConfigureCheckBox(allowsMixed bool, state int, labelBefore bool, text string, description string)

	// ConfigureImage sets how an image draws. An image without an alternative
	// text is hidden from assistive technologies. A scale of 2 means that the
	// pixels are for a display of twice the density.
	ConfigureImage(alignment int, nearest bool, alternative string, scale float64)

	// ConfigureLabel sets how a label shows its text. Wrap 0 keeps one line, 1
	// wraps at words, and 2 wraps at characters.
	ConfigureLabel(alignment int, wrapMode int, truncation int, selectable bool, style int, maximumLines int)

	// ConfigureLink sets the visited state and the icon of a link. A link that
	// shows no icon does not use source.
	ConfigureLink(visited bool, source ui.IconSource)

	// ConfigurePane sets the minimum length of a pane, and whether the user can
	// make the pane smaller than that.
	ConfigurePane(index int, minimum float64, collapsible bool)

	// ConfigureProgress sets the mode, the direction, the text and the state of
	// a progress bar.
	ConfigureProgress(indeterminate bool, vertical bool, text string, state int)

	// ConfigureRadioGroup sets the direction and the label of a radio group.
	ConfigureRadioGroup(horizontal bool, label string)

	// ConfigureScroll sets the scroll bars and the insets of a scroll view.
	// Axes 0 scrolls vertically, 1 horizontally, and 2 on the two axes. Policy
	// 0 shows the scroll bars over the content when needed, 1 always, and 2
	// never.
	ConfigureScroll(axes int, policy int, top int, right int, bottom int, left int, overscroll bool)

	// ConfigureSection sets the subtitle, the icon and the badge of the header
	// of a section.
	ConfigureSection(subtitle string, source ui.IconSource, badge string)

	// ConfigureSelect sets the placeholder and the width of the popup of a
	// select. A select that shows no placeholder shows it as the tooltip.
	ConfigureSelect(placeholder string, popupWidth int)

	// ConfigureSeparator sets the direction, the label and the thickness of a
	// separator. An inset separator has a margin of 16 pixels at its two ends.
	ConfigureSeparator(vertical bool, label string, inset bool, thickness int)

	// ConfigureSlider sets the direction and the tick marks of a slider. With
	// snap, the slider moves in steps of the tick frequency.
	ConfigureSlider(vertical bool, minimum float64, maximum float64, frequency float64, snap bool)

	// ConfigureSwitch sets the label and the state of a switch. It sends no
	// event.
	ConfigureSwitch(text string, checked bool)

	// ConfigureTabs sets the edge of a tab view where the tabs show.
	ConfigureTabs(placement int)

	// ConfigureTextArea sets how a text area wraps and what it accepts. Wrap 0
	// keeps long lines, 1 wraps at words, and 2 wraps at characters. A maximum
	// length of 0 is no limit.
	ConfigureTextArea(wrapMode int, maximumLength int, tabMovesFocus bool, spellCheck bool)

	// ConfigureTextField sets the editing, the length limit, the purpose, the
	// alignment, the decorations and the spell checking of a text field.
	ConfigureTextField(readOnly bool, maximumLength int, purpose int, alignment int, prefix string,
		suffix string, spellCheck bool)

	// ControlValue returns the value of a dial or a stepper.
	ControlValue() float64

	// CurrentText returns the text that the view shows.
	CurrentText() string

	// Destroy frees the view and its windows. The views inside it stay; see
	// below.
	Destroy()

	// DividerPosition returns the position of a divider of a split view, as a
	// fraction of its length.
	DividerPosition(index int) float64

	// DocumentRTF returns the text and its styles as an RTF document.
	DocumentRTF() []byte

	// DocumentText returns the text of a document view.
	DocumentText() string

	// Focus gives the keyboard focus to the view. It reports false when the
	// view cannot take the focus.
	Focus() bool

	// FramebufferSize returns the size of the view in device pixels.
	FramebufferSize() (int, int)

	// GroupBoxBody returns the size of the area inside the box, and the
	// distance from its top to the content.
	GroupBoxBody() (width int, height int, top int)

	// GroupBoxChrome returns the size that the box and its title add to the
	// content.
	GroupBoxChrome() (int, int)

	// GroupBoxSubtitleHeight returns the height that the subtitle takes at a
	// width, or 0 without a subtitle.
	GroupBoxSubtitleHeight(width int) int

	// HasCapture reports whether a canvas captures the pointer.
	HasCapture() bool

	// HasReceiver reports whether the view reports its events to a receiver.
	HasReceiver() bool

	// IsActivityRunning reports whether an activity indicator animates.
	IsActivityRunning() bool

	// IsAnimationPlaying reports whether an animated image plays.
	IsAnimationPlaying() bool

	// IsChecked reports whether a check box or a toggle button is on.
	IsChecked() bool

	// IsDocumentEditable reports whether the user can edit a document view.
	IsDocumentEditable() bool

	// IsFocused reports whether the view or a widget inside it has the focus.
	IsFocused() bool

	// IsOutlineItemExpanded reports whether an item of an outline shows its
	// children.
	IsOutlineItemExpanded(identifier string) bool

	// IsReadOnly reports whether the user cannot edit the text of the view.
	IsReadOnly() bool

	// IsSectionExpanded reports whether a section shows its content.
	IsSectionExpanded() bool

	// IsSegmentSelected reports whether a segment of a segmented control is
	// selected.
	IsSegmentSelected(index int) bool

	// IsSwitchOn reports whether a switch is on.
	IsSwitchOn() bool

	// IsVideoPlaying reports whether a video view plays.
	IsVideoPlaying() bool

	// LabelPreferredWidth sets the width that a label that wraps prefers.
	LabelPreferredWidth(width int)

	// LinkURL returns the target of a link.
	LinkURL() string

	// LoadHTML shows HTML text in a web view.
	LoadHTML(html string)

	// LoadURL loads an address. It reports false for an address that is not a
	// URL.
	LoadURL(url string) bool

	// NativeSurface describes the window of the view to a GPU backend.
	NativeSurface() gpu.NativeSurface

	// NumberFieldValue returns the value of a number field.
	NumberFieldValue() float64

	// PaneFrame returns the frame of the pane at index in the split view.
	PaneFrame(index int) (x int, y int, width int, height int)

	// PaneView returns the view that holds the content of the pane at index.
	// The split view owns the pane.
	PaneView(index int) NativeView

	// PasswordText returns the text of a password field.
	PasswordText() string

	// PickedDate returns the date of a date picker and the interval of a range.
	PickedDate() (value float64, interval float64)

	// PickedFont returns the font of a font picker: its family, "System" for
	// the system font, and its size, weight, and slant.
	PickedFont() (family string, size float64, weight int, italic bool)

	// PlaceholderText returns the text that an empty field shows.
	PlaceholderText() string

	// PlayAnimation starts or stops the animation. An animation that ended
	// starts again from its first frame.
	PlayAnimation(play bool)

	// PlayVideo starts or pauses a video view.
	PlayVideo(play bool)

	// PreferredSize returns the size that the view needs for its content.
	PreferredSize() (int, int)

	// ProgressFraction returns the value of a progress bar, from 0 to 1.
	ProgressFraction() float64

	// RangeValues returns the lower and the upper value of a range slider.
	RangeValues() (float64, float64)

	// ReleaseVideo stops a video view and releases its media.
	ReleaseVideo()

	// ReleaseWebView stops the page that loads before the view goes away.
	ReleaseWebView()

	// ScrollOffset returns the position of the content of a scroll view, or of
	// the text of a text view.
	ScrollOffset() (int, int)

	// ScrollToRow makes a row visible. It reports false for an unknown row.
	ScrollToRow(identifier string) bool

	// ScrollToView makes a view inside the scroll view visible. It reports
	// false when target is not inside the view.
	ScrollToView(target NativeView, animated bool) bool

	// ScrollViewport returns the size of the area that shows the content after
	// layout. Before layout, it is ScrollViewportSize.
	ScrollViewport() (int, int)

	// ScrollViewportSize returns the size of the area that shows the content.
	ScrollViewportSize() (int, int)

	// SeekVideo moves a video view to a time in seconds.
	SeekVideo(seconds float64)

	// SelectCollectionItems selects the items of a collection view with the
	// identifiers.
	SelectCollectionItems(ids []string)

	// SelectOutlineItems selects the items of an outline with the identifiers.
	SelectOutlineItems(ids []string)

	// SelectRows selects the rows of a table or a list with the identifiers.
	SelectRows(ids []string)

	// SelectTab shows the page at index. It sends no event.
	SelectTab(index int)

	// SelectedCollectionItems returns the identifiers of the selected items of
	// a collection view.
	SelectedCollectionItems() []string

	// SelectedOutlineItems returns the identifiers of the selected items of an
	// outline.
	SelectedOutlineItems() []string

	// SelectedRows returns the identifiers of the selected rows of a table or a
	// list.
	SelectedRows() []string

	// SelectedTab returns the index of the selected tab, or -1.
	SelectedTab() int

	// SelectionIndex returns the index of the selected item, or -1.
	SelectionIndex() int

	// SetAccessibility sets what assistive technologies read for the view. A
	// system that names a control by its own label does not use labeledBy, and
	// a system that takes one label uses the first view. It returns an error
	// that wraps ui.ErrNotSupported for a state that the system does not have.
	SetAccessibility(identifier string, name string, description string, value string, required bool,
		hidden bool, invalid bool, labeledBy []NativeView, describedBy []NativeView) error

	// SetActivityRunning starts or stops the animation of an activity
	// indicator.
	SetActivityRunning(running bool)

	// SetBadgeValue sets the text and the severity of a badge. Assistive
	// technologies read accessibleValue, or the text when it is empty.
	SetBadgeValue(text string, severity int, accessible string)

	// SetBreadcrumbs shows one button for each title, with an arrow between
	// them. The last one is the current place.
	SetBreadcrumbs(titles []string)

	// SetButtonBadge sets the badge of a button. An empty text removes it.
	SetButtonBadge(text string)

	// SetButtonBusy shows a spinner in place of the content of a button.
	SetButtonBusy(busy bool)

	// SetCalendarDates selects sorted dates: one date, or the range from the
	// first to the last.
	SetCalendarDates(dates []float64)

	// SetCanvasFrames starts or stops the frame events of a canvas.
	SetCanvasFrames(start bool)

	// SetChecked turns a check box, a toggle button or a switch on or off. It
	// sends no event.
	SetChecked(checked bool)

	// SetChoices replaces the items of a radio group or a select.
	SetChoices(choices []ui.Choice)

	// SetCollectionItems replaces the items of a collection view.
	SetCollectionItems(items []ui.CollectionItem)

	// SetColorWellColor sets the color. It sends no event.
	SetColorWellColor(red float64, green float64, blue float64, alpha float64)

	// SetComboItems replaces the items of the list of a combo box.
	SetComboItems(items []string)

	// SetCommandBarActions replaces the actions of a command bar.
	SetCommandBarActions(actions []ui.Action, compact bool)

	// SetControlValue sets the value of a stepper or a dial. It sends no event.
	SetControlValue(value float64)

	// SetCursor sets the cursor that the pointer has over the view.
	SetCursor(cursor int)

	// SetDividerPosition moves a divider. The position stays between the
	// dividers beside it, and leaves each pane its minimum length.
	SetDividerPosition(index int, position float64)

	// SetDocumentEditable lets the user edit a document view, or not.
	SetDocumentEditable(editable bool)

	// SetDocumentRTF replaces the text with an RTF document. It reports false
	// for data that is not RTF. It sends no event.
	SetDocumentRTF(rtf []byte) bool

	// SetDocumentText replaces the text with plain text. It sends no event.
	SetDocumentText(text string)

	// SetDragSource makes a view the source of a drag. A source without data
	// stops it.
	SetDragSource(source ui.DragSource)

	// SetDropTarget lets the user drop data of the formats of target on the
	// view.
	SetDropTarget(target ui.DropTarget)

	// SetEmptyState sets the title and the detail of an empty state.
	SetEmptyState(title string, detail string)

	// SetEnabled enables or disables the view.
	SetEnabled(enabled bool)

	// SetFrame sets the position and the size of the view in its parent.
	SetFrame(x int, y int, width int, height int)

	// SetGroupBoxTitle sets the title and the subtitle of a group box.
	SetGroupBoxTitle(title string, subtitle string)

	// SetIcon shows an image at a size, with a semantic color and a name for
	// assistive technologies.
	SetIcon(source ui.IconSource, width int, height int, tint int, name string)

	// SetImagePixels shows RGBA pixels. Empty pixels remove the image.
	SetImagePixels(pixels []byte, width int, height int, stride int)

	// SetImageScaling sets how an image view scales its image.
	SetImageScaling(scaling int)

	// SetInfoBar shows a severity, a title in bold, and a detail after it.
	SetInfoBar(severity int, title string, detail string)

	// SetLinkURL sets the target of a link.
	SetLinkURL(url string)

	// SetMarkdown replaces the text with rendered Markdown. It reports false
	// for a source that is not valid UTF-8. It sends no event.
	SetMarkdown(source string) bool

	// SetMenu makes a menu the context menu of the view. A nil menu removes it.
	SetMenu(menu NativeMenu)

	// SetNumberFieldValue sets the value. It sends no event.
	SetNumberFieldValue(value float64)

	// SetOutlineItemExpanded expands or collapses a row. It reports false for
	// an unknown row.
	SetOutlineItemExpanded(identifier string, expanded bool) bool

	// SetOutlineNodes replaces the children of a node, or the roots for parent
	// nil, with nodes in depth-first order. Flag 1 marks a node with children,
	// flag 2 a group.
	SetOutlineNodes(parent *string, nodes []OutlineNode)

	// SetPagination sets the number of pages and the selected page. It sends no
	// event.
	SetPagination(count int, selected int)

	// SetParent moves the view into a container.
	SetParent(container NativeView)

	// SetPassword sets the text, the placeholder, and whether the password
	// shows. It sends no event.
	SetPassword(text string, placeholder string, revealed bool)

	// SetPickedDate sets the value. It sends no event.
	SetPickedDate(value float64, interval float64)

	// SetPickedFont shows a font. It does nothing for a family that is not
	// installed, and sends no event.
	SetPickedFont(family string, size float64, weight int, italic bool)

	// SetPlaceholder sets the text that an empty field shows.
	SetPlaceholder(text string)

	// SetProgressValue sets the value of a progress bar, from 0 to 1.
	SetProgressValue(value float64)

	// SetRange sets the two values of a range slider. It sends no event.
	SetRange(lower float64, upper float64)

	// SetReadOnly lets the user edit the text of the view, or not.
	SetReadOnly(readOnly bool)

	// SetReceiver sets the receiver of the events of the view. A nil receiver
	// stops the events.
	SetReceiver(receiver EventReceiver)

	// SetRecordedKey shows the text of a shortcut.
	SetRecordedKey(display string)

	// SetRows replaces the rows of a table or a list.
	SetRows(rows []TableRow)

	// SetScrollContentSize sets the size of the content that the view scrolls.
	SetScrollContentSize(width int, height int)

	// SetScrollPosition scrolls the content to a position. A smooth scroll
	// takes 200 milliseconds.
	SetScrollPosition(x int, y int, animated bool)

	// SetSectionAnimated makes a section animate when it expands and collapses,
	// or not.
	SetSectionAnimated(animated bool)

	// SetSectionExpanded shows or hides the content of a section.
	SetSectionExpanded(expanded bool)

	// SetSegmentSelected selects or deselects a segment. It sends no event.
	SetSegmentSelected(index int, selected bool)

	// SetSelectionIndex selects the item at index. An index of -1 selects no
	// item. It sends no event.
	SetSelectionIndex(index int)

	// SetSliderInverted reverses the direction in which the value increases.
	// The value stays the same, so the knob moves to the other side.
	SetSliderInverted(inverted bool)

	// SetSliderValue moves the slider. It sends no event.
	SetSliderValue(value float64)

	// SetStatus sets the text of a status bar.
	SetStatus(text string)

	// SetStyle sets the style of a view. A nil color uses the semantic color of
	// its role. It reports false for a font family that is not installed.
	SetStyle(family string, size float64, weight int, italic bool, foreground int, background int,
		foregroundRGBA *[4]float64, backgroundRGBA *[4]float64, cornerRadius float64) bool

	// SetSuggestions sets the suggestions that a search field shows.
	SetSuggestions(items []string)

	// SetTabOverflow sets how a tab view shows the tabs that do not fit. A
	// system that cannot scroll the tabs panics with ErrNotSupported for
	// TabOverflowScroll.
	SetTabOverflow(policy int)

	// SetText changes the text of the view. It sends no event.
	SetText(text string)

	// SetTextSelection selects a range in UTF-16 code units.
	SetTextSelection(start int, length int)

	// SetTooltip sets the tooltip of the view. An empty text removes it.
	SetTooltip(text string)

	// SetValidation shows a message. A warning or an error has the color of its
	// severity, and a lower severity is dim.
	SetValidation(severity int, text string)

	// SetVectorImage sets an SVG or raster image and returns its size, or false
	// when the data is not an image.
	SetVectorImage(data []byte, label string) (width float64, height float64, ok bool)

	// SetVisible shows or hides the view.
	SetVisible(visible bool)

	// SetVisibleMonth shows the month of a date in a calendar. A calendar that
	// shows only the month of its selection panics with ErrNotSupported for
	// another month.
	SetVisibleMonth(month float64)

	// SetVisibleRows limits the rows that a pop-up list shows before it
	// scrolls. Zero lets the system choose. A system that cannot limit the rows
	// panics with ErrNotSupported for a positive count.
	SetVisibleRows(rows int)

	// SetZoom sets the magnification of a scroll view.
	SetZoom(zoom float64)

	// Share shows the share picker of the system for the window of the view,
	// and returns the name of the service that the user chooses. The paths of
	// the files must be absolute. Closing the picker without a choice returns
	// ui.ErrCancelled.
	Share(ctx context.Context, items []ui.ShareItem) (string, error)

	// SliderValue returns the value of a slider.
	SliderValue() float64

	// TabContentSize returns the size that the tab view gives to a page.
	TabContentSize() (int, int)

	// TextSelection returns the selection of a text view in the code units of
	// the Go layer.
	TextSelection() (start int, length int)

	// VideoDuration returns the length of the media of a video view in seconds.
	VideoDuration() float64

	// VideoPosition returns the position in seconds.
	VideoPosition() float64

	// ViewColorSpace returns the ui.ColorSpace value of the screen of the view.
	ViewColorSpace() int

	// VisibleMonth returns the first day of the month that the calendar shows,
	// which is the month of the selected date.
	VisibleMonth() float64

	// WebViewURL returns the address that a web view shows.
	WebViewURL() string

	// ZoomFactor returns the magnification of a scroll view.
	ZoomFactor() float64
}

// NativeWindow is a top-level window of the native layer.
type NativeWindow interface {
	// AccessibilityTree returns the accessibility tree of a window: records
	// separated by 0x1e of fields separated by 0x1f.
	AccessibilityTree() string

	// AddTitleAccessory adds a view to the accessory bar of a window and
	// returns the controller that removes it.
	AddTitleAccessory(view NativeView, alignment int, width int, height int) NativeAccessory

	// AttachToWindow puts a view that has no parent into the content of the
	// window.
	AttachToWindow(view NativeView)

	// BringToFront puts the window in front of the other windows.
	BringToFront()

	// CanBecomeKey reports whether the system lets the window take keyboard
	// focus.
	CanBecomeKey() bool

	// Close destroys the window. The native layer stops its events first, so
	// that an event that is on its way finds no window.
	Close()

	// CursorMode returns how the cursor behaves over the window.
	CursorMode() pointer.Mode

	// CursorPosition returns the position of the pointer in the content of the
	// window.
	CursorPosition() (float64, float64)

	// ForgetFocus makes the window forget its focused view when receiver gets
	// its events, so that a later change of focus reports nothing to it.
	ForgetFocus(receiver EventReceiver)

	// FramebufferSize returns the size of the content in device pixels.
	FramebufferSize() (int, int)

	// IsFullscreen reports whether the window is in fullscreen.
	IsFullscreen() bool

	// IsMaximized reports whether the window is maximized.
	IsMaximized() bool

	// IsMinimized reports whether the window is minimized.
	IsMinimized() bool

	// Maximize makes the window fill the work area. It reports false for a
	// fullscreen window.
	Maximize() bool

	// Minimize hides the window in the task bar, and waits up to one second for
	// the window manager. It reports whether the window is minimized. A
	// fullscreen window cannot minimize.
	Minimize() bool

	// NativeDisplay returns what surface APIs take with the window, as
	// Window.GetNativeDisplay documents.
	NativeDisplay() unsafe.Pointer

	// NativeHandle returns the handle of the window, as Window.GetNativeHandle
	// documents.
	NativeHandle() uintptr

	// NativeSurface describes the window to a GPU backend.
	NativeSurface() gpu.NativeSurface

	// NewActivityIndicator makes an activity indicator in the window. It
	// returns nil when the system cannot make it.
	NewActivityIndicator(running bool) NativeView

	// NewAnimatedImage creates an animated image. Frames without an image are
	// left out.
	NewAnimatedImage(frames []ui.AnimationFrame, repeats bool) NativeView

	// NewBadge makes a badge in the window. It returns nil when the system
	// cannot make it.
	NewBadge() NativeView

	// NewBreadcrumbs makes a breadcrumb bar in the window. It returns nil when
	// the system cannot make it.
	NewBreadcrumbs() NativeView

	// NewButton makes a push button in the window. It returns nil when the
	// system cannot make it.
	NewButton(text string) NativeView

	// NewCalendar makes a calendar. A visibleMonth of 0 shows the month of the
	// first date.
	NewCalendar(selection int, dates []float64, visible float64) (NativeView, error)

	// NewCanvas makes a view that a GPU backend can present to. The owner gets
	// the input of the view.
	NewCanvas(owner EventReceiver) NativeView

	// NewCheckBox makes a check box in the window. It returns nil when the
	// system cannot make it.
	NewCheckBox(text string, checked bool) NativeView

	// NewClipView makes a view that holds the children of a container.
	NewClipView() NativeView

	// NewCollection makes a grid of items that have a picture and a text. A
	// size of 0 is 96 pixels.
	NewCollection(width int, height int, selection ui.SelectionMode) NativeView

	// NewColorWell makes a color picker with a color in the window. It returns
	// nil when the system cannot make it.
	NewColorWell(red float64, green float64, blue float64, alpha float64, allowsAlpha bool) NativeView

	// NewComboBox makes a combo box in the window. It returns nil when the
	// system cannot make it.
	NewComboBox(text string, items []string) NativeView

	// NewCommandBar makes a command bar in the window. It returns nil when the
	// system cannot make it.
	NewCommandBar() NativeView

	// NewDatePicker makes a date picker when elements has a date element, and a
	// time picker if not. Style 1 shows the calendar in the window. Clock 1 is
	// a 12-hour clock, 2 a 24-hour clock, and 0 the clock of the locale.
	NewDatePicker(style int, elements int, value float64, minimum float64, maximum float64,
		rangeMode int, interval float64, clock int) NativeView

	// NewDial makes a circular slider. The component wraps the values that it
	// sets, and a dial that stops at its ends when the user drags it does not
	// use wraps.
	NewDial(minimum float64, maximum float64, value float64, step float64, wraps bool) NativeView

	// NewDocument makes a text view for rich text, or for Markdown that the
	// user cannot edit.
	NewDocument(editable bool, markdown bool) NativeView

	// NewEmptyState makes an empty state in the window. It returns nil when the
	// system cannot make it.
	NewEmptyState(source ui.IconSource, actions []ui.Action) NativeView

	// NewFontPicker makes a font picker with a font in the window. It returns
	// nil when the system cannot make it.
	NewFontPicker(family string, size float64, weight int, italic bool) NativeView

	// NewGroupBox makes a group box in the window. It returns nil when the
	// system cannot make it.
	NewGroupBox(title string, subtitle string) NativeView

	// NewIconView makes an icon view in the window. It returns nil when the
	// system cannot make it.
	NewIconView() NativeView

	// NewImageView makes an image view in the window. It returns nil when the
	// system cannot make it.
	NewImageView(scaling int) NativeView

	// NewInfoBar makes an info bar in the window. It returns nil when the
	// system cannot make it.
	NewInfoBar(closable bool, actions []ui.Action) NativeView

	// NewInlineValidation makes an inline validation message in the window. It
	// returns nil when the system cannot make it.
	NewInlineValidation() NativeView

	// NewKeyRecorder makes a key recorder in the window. It returns nil when
	// the system cannot make it.
	NewKeyRecorder() NativeView

	// NewLabel makes a label in the window. It returns nil when the system
	// cannot make it.
	NewLabel(text string) NativeView

	// NewLayoutView makes an empty view for child views in the window. It
	// returns nil when the system cannot make it.
	NewLayoutView() NativeView

	// NewLink makes a link in the window. It returns nil when the system cannot
	// make it.
	NewLink(text string, url string) NativeView

	// NewMenuBar creates the menu bar of a window, or returns nil when a menu
	// is in another menu bar.
	NewMenuBar(menus []BarMenu) NativeMenuBar

	// NewNumberField makes a number field in the window. It returns nil when
	// the system cannot make it.
	NewNumberField(minimum float64, maximum float64, value float64, step float64, decimals int) NativeView

	// NewOutline makes a tree of rows. A navigation outline is a sidebar whose
	// rows start expanded.
	NewOutline(navigation bool, multiple bool) NativeView

	// NewPagination makes a pagination control in the window. It returns nil
	// when the system cannot make it.
	NewPagination(count int, selected int, compact bool) NativeView

	// NewPasswordField makes a password field in the window. It returns nil
	// when the system cannot make it.
	NewPasswordField(placeholder string, reveal bool) NativeView

	// NewProgressBar makes a progress bar in the window. It returns nil when
	// the system cannot make it.
	NewProgressBar(value float64) NativeView

	// NewRadioGroup makes an empty radio group in the window. It returns nil
	// when the system cannot make it.
	NewRadioGroup() NativeView

	// NewRangeSlider makes a slider with two values in the window. It returns
	// nil when the system cannot make it.
	NewRangeSlider(minimum float64, maximum float64, lower float64, upper float64, step float64) NativeView

	// NewScrollView makes a scroll view. Axes 0 scrolls vertically, 1
	// horizontally, and 2 on the two axes.
	NewScrollView(axes int) NativeView

	// NewSearchField makes a search field in the window. It returns nil when
	// the system cannot make it.
	NewSearchField(text string, placeholder string) NativeView

	// NewSection makes a collapsible section in the window. It returns nil when
	// the system cannot make it.
	NewSection(title string, expanded bool) NativeView

	// NewSegmentedControl makes a segmented control in the window. It returns
	// nil when the system cannot make it.
	NewSegmentedControl(items []ui.Segment, mode ui.SelectionMode) NativeView

	// NewSelect makes a pop-up list in the window. It returns nil when the
	// system cannot make it.
	NewSelect() NativeView

	// NewSeparator makes a separator. A direction of 1 is a vertical separator.
	NewSeparator(direction int) NativeView

	// NewSlider makes a slider in the window. It returns nil when the system
	// cannot make it.
	NewSlider(minimum float64, maximum float64, value float64, step float64) NativeView

	// NewSplitView makes a split view with panes in the window. It returns nil
	// when the system cannot make it.
	NewSplitView(vertical bool, panes int) NativeView

	// NewStatusBar makes a status bar in the window. It returns nil when the
	// system cannot make it.
	NewStatusBar(text string) NativeView

	// NewStepper makes a stepper in the window. It returns nil when the system
	// cannot make it.
	NewStepper(minimum float64, maximum float64, value float64, step float64, wraps bool) NativeView

	// NewSwitch makes a switch with a label before it. Sizes 1 and 2 are the
	// small sizes.
	NewSwitch(text string, onLabel string, offLabel string, checked bool, size int) NativeView

	// NewTable creates a table with columns, or a list, which shows the text
	// and the detail of its items.
	NewTable(list bool, columns []ui.TableColumn, selection ui.SelectionMode) NativeView

	// NewTabs makes an empty tab view in the window. It returns nil when the
	// system cannot make it.
	NewTabs() NativeView

	// NewTextArea makes a text area in the window. It returns nil when the
	// system cannot make it.
	NewTextArea(text string, placeholder string, readOnly bool, wrap bool) NativeView

	// NewTextField makes a text field in the window. It returns nil when the
	// system cannot make it.
	NewTextField() NativeView

	// NewToggleButton makes a toggle button in the window. It returns nil when
	// the system cannot make it.
	NewToggleButton(text string, source ui.IconSource, checked bool, toolbar bool) NativeView

	// NewVectorImage makes a view for a vector image in the window. It returns
	// nil when the system cannot make it.
	NewVectorImage() NativeView

	// NewVideo makes a video player for a file path or a URL. Without controls
	// it is a picture of the video.
	NewVideo(source string, controls bool, autoplay bool, muted bool) NativeView

	// NewWebView makes a web view. scripts lets the pages run JavaScript.
	NewWebView(scripts bool) NativeView

	// Poll runs the pending events of the window.
	Poll()

	// Position returns the position of the window frame in logical units,
	// relative to the content of the owner for an owned window.
	Position() (int, int)

	// Restore ends the fullscreen, minimized and maximized states. It reports
	// whether the window is not minimized after that.
	Restore() bool

	// RunAlert shows a modal alert over the window, destroys it when it closes,
	// and returns the zero-based index of the chosen button and the text that a
	// prompt holds. A context that ends while the alert is visible closes it.
	RunAlert(ctx context.Context, spec AlertSpec) (index int, answer string, err error)

	// Screen describes the screen that shows the window.
	Screen() ScreenInfo

	// ScrollTotal returns the sum of all scrolling since the window opened.
	ScrollTotal() (float64, float64)

	// SetAcceptFiles lets the user drop files on the window, or not.
	SetAcceptFiles(accept bool)

	// SetAlwaysOnTop keeps the window above the other windows, or not.
	SetAlwaysOnTop(alwaysOnTop bool)

	// SetCursorMode shows, hides or disables the pointer. A disabled pointer is
	// hidden and grabbed, and the backend moves it back to the center of the
	// window after each motion.
	SetCursorMode(mode pointer.Mode)

	// SetFullscreen asks the window manager to enter or leave fullscreen. The
	// change completes later, and the window reports it then. It returns false
	// while the screen is locked, because the window manager drops the request.
	SetFullscreen(fullscreen bool) bool

	// SetPosition moves the window, and waits up to one second for the window
	// manager to apply the move.
	SetPosition(x int, y int)

	// SetReceiver sets the receiver of the events of the window. A nil receiver
	// stops the events.
	SetReceiver(receiver EventReceiver)

	// SetShouldClose sets or clears the request to close the window.
	SetShouldClose(shouldClose bool)

	// SetSize sets the size of the content, and waits up to one second for the
	// window manager to apply it.
	SetSize(width int, height int)

	// SetSizeLimits sets the least and the greatest size of the content. A
	// limit of 0 is no limit.
	SetSizeLimits(minWidth int, minHeight int, maxWidth int, maxHeight int)

	// SetStyle sets whether the user can resize the window and whether it has a
	// frame.
	SetStyle(resizable bool, borderless bool)

	// SetTheme sets the theme of the window. A theme of 0 follows the system.
	SetTheme(theme int)

	// SetTitle sets the title of the window.
	SetTitle(title string)

	// SetVisible shows or hides the window, and waits for the window manager to
	// map or unmap it.
	SetVisible(visible bool)

	// ShouldClose reports whether the user asked to close the window.
	ShouldClose() bool

	// ShowFilePanel shows the open panel of the system and returns the chosen
	// paths, or none when the user cancels. A system without packages ignores
	// SelectPackages. The panel is modal.
	ShowFilePanel(ctx context.Context, options ui.OpenFileOptions, multiple bool,
		directories bool) ([]string, error)

	// ShowSaveFilePanel shows the save panel of the system and returns the
	// chosen path, or none when the user cancels.
	ShowSaveFilePanel(ctx context.Context, options ui.SaveFileOptions) ([]string, error)

	// Size returns the size of the content in points.
	Size() (int, int)

	// TrackFocus reports a change of the focused view since the last check.
	TrackFocus()

	// IsVisible reports whether the window shows.
	IsVisible() bool
}

// Platform is what a backend provides besides its views and windows: the
// services of the system and the constructors of the native objects.
type Platform interface {
	// AccessibilityRole returns the ui role of a native role and subrole.
	AccessibilityRole(controlType string, component string) ui.AccessibilityRole

	// AddRecentDocument adds path to the recently-used file of the user.
	AddRecentDocument(path string)

	// BeginBatch starts a group of frame changes. The views draw once when the
	// outermost group ends. A system that draws once per display cycle needs no
	// group.
	BeginBatch()

	// CheckNotifications returns an error that wraps ui.ErrNotSupported when
	// the system cannot deliver the notifications of the application.
	CheckNotifications() error

	// ClearClipboard removes the content of the clipboard.
	ClearClipboard()

	// ClearRecentDocuments removes the paths of the application from the
	// recently-used file of the user.
	ClearRecentDocuments()

	// ClipboardChangeCount returns a number that changes each time an
	// application changes the pasteboard.
	ClipboardChangeCount() int

	// ClipboardFormats returns the types of the data on the pasteboard.
	ClipboardFormats() []string

	// DefaultApplication returns the path of the application bundle that Launch
	// Services opens files of an extension with, or an empty string.
	DefaultApplication(extension string) string

	// DeliveredNotifications returns the notifications in the notification
	// center. Every notification in the history of the application ID is one
	// that the application sent.
	DeliveredNotifications(ctx context.Context) ([]string, error)

	// EndBatch ends a group of frame changes.
	EndBatch()

	// NewNativeMenu makes an empty top menu. The receiver gets an actionEvent
	// when the user chooses an item.
	NewNativeMenu(receiver EventReceiver, title string) NativeMenu

	// NewNativeWindow creates a window with a content size. The position of a
	// utility window is relative to the content of its owner.
	NewNativeWindow(title string, width int, height int, options WindowOptions,
		owner NativeWindow) (NativeWindow, error)

	// NewPopover makes a popover that reports to receiver when the user closes
	// it. A transient popover closes when the user clicks outside it.
	NewPopover(receiver EventReceiver, transient bool) NativePopover

	// NewProgressDialog makes a progress dialog. A cancellable dialog has a
	// Cancel button that sends a closeEvent to receiver.
	NewProgressDialog(receiver EventReceiver, title string, cancellable bool) NativeProgressDialog

	// NewToast makes a toast that reports to receiver the action that the user
	// chooses. A timeout of 0 seconds keeps the toast until it is dismissed.
	NewToast(receiver EventReceiver, message string, actions []ui.Action, timeout float64) NativeToast

	// NewToolbar creates the toolbar of a window. It returns an error for an
	// item that names an unknown action.
	NewToolbar(receiver EventReceiver, window NativeWindow, items []ui.ToolbarItem, actions []ui.Action,
		showsLabels bool) (NativeToolbar, error)

	// NewTooltip makes a tooltip that the application shows. It returns nil
	// when the system cannot make it.
	NewTooltip() NativeTooltip

	// NewTray adds a status item to the menu bar. The receiver gets an
	// activateEvent when the user clicks it. It returns nil when the menu bar
	// cannot make the item.
	NewTray(receiver EventReceiver) (NativeTray, error)

	// NotificationAuthorization returns the authorization of the notifications
	// of the application.
	NotificationAuthorization(ctx context.Context) (ui.NotificationAuthorization, error)

	// OpenURL opens a URL with the default program.
	OpenURL(target string, background bool) bool

	// PendingNotifications returns the notifications that wait for their
	// delivery time.
	PendingNotifications(ctx context.Context) ([]string, error)

	// PrintImage draws RGBA pixels on the current page.
	PrintImage(pixels []byte, pixelWidth int, pixelHeight int, x float64, y float64, width float64,
		height float64)

	// PrintPages prints the pages that page draws and returns how many it
	// printed, or -1 when the user cancels or printing fails. pageCount returns
	// the number of pages, and page draws one in a size in points and reports
	// whether it succeeded.
	PrintPages(title string, showDialog bool, window NativeWindow, pageCount func() int,
		page func(index int, width float64, height float64) bool) int

	// PrintText draws text on the page and returns false when its font family
	// is not installed.
	PrintText(text string, x float64, y float64, family string, size float64, weight int, italic bool) bool

	// ReadClipboard returns the content of the clipboard. An image is the PNG
	// or, without one, the DIB on the clipboard. Data in other formats is there
	// by the MIME type that names the format.
	ReadClipboard() ui.ClipboardContent

	// ReadRecentDocuments returns the paths that the application added to the
	// recently-used file of the user.
	ReadRecentDocuments() []string

	// RemoveRecentDocument removes path from the recently-used file of the
	// user.
	RemoveRecentDocument(path string)

	// ReportsQuitRequests reports whether the system asks the application
	// before it quits.
	ReportsQuitRequests() bool

	// ReportsReopen reports whether the system tells the running application
	// when the user opens it again. A system that starts a new process for it
	// reports false.
	ReportsReopen() bool

	// RequestNotificationAuthorization asks the user to allow notifications,
	// when the system asks, and returns the authorization.
	RequestNotificationAuthorization(ctx context.Context) (ui.NotificationAuthorization, error)

	// RevealFile shows a file in the file manager of the system. When
	// selectFile is false, it opens the folder of the file. It reports whether
	// the file manager showed it.
	RevealFile(path string, selectFile bool) bool

	// SendNotification sends a notification, or schedules it for its delivery
	// time. attachment is the path of the image of the notification, or empty.
	SendNotification(ctx context.Context, notification ui.Notification, attachment string) error

	// SetAppReceiver sets the receiver of the events of the application.
	SetAppReceiver(receiver EventReceiver)

	// SetBadge sets the count of the launcher entry of the application with the
	// Unity launcher API. A badge that is not a number shows as zero.
	SetBadge(badge string)

	// SetNotificationReceiver sets the receiver of the activations of
	// notifications.
	SetNotificationReceiver(receiver EventReceiver)

	// ShortcutText formats a shortcut the way the menus of the system show it.
	ShortcutText(shortcut ui.Shortcut) string

	// ShowAbout shows the about box of the application. It returns once the box
	// is visible; the box is not modal.
	ShowAbout(options ui.AboutOptions)

	// systemPreferences returns the preferences of the system, with the theme
	// of a window, or of the system for nil.
	SystemPreferenceValuesOf(window NativeWindow) SystemPreferenceValues

	// WithdrawNotifications removes notifications from the notification center
	// and cancels the ones that wait for their delivery time.
	WithdrawNotifications(ids []string)

	// WriteClipboard replaces the content of the clipboard. It reports false
	// when another program holds the clipboard.
	WriteClipboard(content ui.ClipboardContent) bool
}
