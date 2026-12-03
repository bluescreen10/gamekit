package window

import "github.com/bluescreen10/gamekit/ui"

// SetContent returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) SetContent(content ui.Widget) error {
	return ui.ErrNotSupported
}

// CreateLayout returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateLayout(spec ui.LayoutSpec) (ui.Layout, error) {
	return nil, ui.ErrNotSupported
}

// CreateLabel returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateLabel(text string) (ui.Label, error) {
	return nil, ui.ErrNotSupported
}

// CreateButton returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateButton(text string) (ui.Button, error) {
	return nil, ui.ErrNotSupported
}

// CreateTextField returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateTextField() (ui.TextField, error) {
	return nil, ui.ErrNotSupported
}

// CreateTextArea returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateTextArea(ui.TextAreaOptions) (ui.TextArea, error) {
	return nil, ui.ErrNotSupported
}

// CreateCheckBox returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateCheckBox(string, bool) (ui.CheckBox, error) {
	return nil, ui.ErrNotSupported
}

// CreateRadioGroup returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateRadioGroup(ui.RadioGroupOptions) (ui.RadioGroup, error) {
	return nil, ui.ErrNotSupported
}

// CreateSelect returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateSelect(ui.SelectOptions) (ui.Select, error) {
	return nil, ui.ErrNotSupported
}

// CreateSlider returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateSlider(options ui.SliderOptions) (ui.Slider, error) {
	return nil, ui.ErrNotSupported
}

// CreateProgressBar returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateProgressBar(float64) (ui.ProgressBar, error) {
	return nil, ui.ErrNotSupported
}

// CreateActivityIndicator returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateActivityIndicator(bool) (ui.ActivityIndicator, error) {
	return nil, ui.ErrNotSupported
}

// CreateSeparator returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateSeparator(ui.LayoutDirection) (ui.Separator, error) {
	return nil, ui.ErrNotSupported
}

// CreateImage returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateImage(ui.ImageOptions) (ui.ImageView, error) {
	return nil, ui.ErrNotSupported
}

// CreateLink returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateLink(string, string) (ui.Link, error) {
	return nil, ui.ErrNotSupported
}

// CreateTabs returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateTabs(ui.TabsOptions) (ui.Tabs, error) {
	return nil, ui.ErrNotSupported
}

// CreateScrollView returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateScrollView(ui.ScrollViewOptions) (ui.ScrollView, error) {
	return nil, ui.ErrNotSupported
}

// CreateCanvas returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateCanvas() (ui.Canvas, error) {
	return nil, ui.ErrNotSupported
}

// CreateSection returns ErrNotSupported: the X11 backend has no native widgets.
func (w *Window) CreateSection(options ui.SectionOptions) (ui.Section, error) {
	return nil, ui.ErrNotSupported
}
