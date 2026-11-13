package component

import (
	"context"
	"strings"

	"github.com/bluescreen10/gamekit/ui"
)

// OpenFile displays a native open-file panel parented to the window.
func (w *Window) OpenFile(ctx context.Context, options ui.OpenFileOptions) (string, error) {
	paths, err := w.openPanel(ctx, options, false, false)
	if err != nil {
		return "", err
	}
	return paths[0], nil
}

// OpenFiles displays a native multiple-file panel parented to the window.
func (w *Window) OpenFiles(ctx context.Context, options ui.OpenFileOptions) ([]string, error) {
	return w.openPanel(ctx, options, true, false)
}

// SaveFile displays a native save-file panel parented to the window.
func (w *Window) SaveFile(ctx context.Context, options ui.SaveFileOptions) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	window := w.nativeWindow()
	if window == nil {
		return "", ui.ErrClosed
	}
	paths, err := dialogPaths(window.ShowSaveFilePanel(ctx, options))
	if err != nil {
		return "", err
	}
	return paths[0], nil
}

// SelectDirectory displays a native directory panel parented to the window.
func (w *Window) SelectDirectory(ctx context.Context, options ui.DirectoryDialogOptions) (string, error) {
	paths, err := w.openPanel(ctx, ui.OpenFileOptions{
		Title:     options.Title,
		Directory: options.Directory,
	}, false, true)
	if err != nil {
		return "", err
	}
	return paths[0], nil
}

func (w *Window) openPanel(ctx context.Context, options ui.OpenFileOptions, multiple, directories bool) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	window := w.nativeWindow()
	if window == nil {
		return nil, ui.ErrClosed
	}
	return dialogPaths(window.ShowFilePanel(ctx, options, multiple, directories))
}

// dialogPaths returns the paths that a panel chose without empty ones. A
// panel that chose nothing was cancelled.
func dialogPaths(result []string, err error) ([]string, error) {
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(result))
	for _, path := range result {
		if path != "" {
			paths = append(paths, path)
		}
	}
	if len(paths) == 0 {
		return nil, ui.ErrCancelled
	}
	return paths, nil
}

// FileExtensions returns the extensions of the patterns of the filters,
// separated by commas.
func FileExtensions(filters []ui.FileFilter) string {
	extensions := make([]string, 0)
	for _, filter := range filters {
		for _, pattern := range filter.Patterns {
			extension := strings.TrimPrefix(strings.TrimSpace(pattern), "*.")
			if extension != "" && extension != "*" {
				extensions = append(extensions, extension)
			}
		}
	}
	return strings.Join(extensions, ",")
}

// AlertSpec describes a modal alert, a confirmation or a prompt for the native
// layer.
type AlertSpec struct {
	Severity                ui.Severity
	Title, Message, Details string
	Buttons                 []string
	// Cancel is the index of the button that Escape chooses.
	Cancel int
	// Destructive marks the buttons of destructive actions.
	Destructive []bool
	// Prompt is set for a prompt, which has a text field.
	Prompt *ui.PromptOptions
}

// ShowAlert shows a modal message and returns the acknowledgement action ID.
func (w *Window) ShowAlert(ctx context.Context, options ui.AlertOptions) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := options.Validate(); err != nil {
		return "", err
	}
	acknowledge := options.Acknowledge
	if acknowledge.Text == "" {
		acknowledge.Text = "OK"
	}
	if acknowledge.ID == "" {
		acknowledge.ID = "ok"
	}
	window := w.nativeWindow()
	if window == nil {
		return "", ui.ErrClosed
	}
	spec := AlertSpec{
		Severity: options.Severity,
		Title:    options.Title,
		Message:  options.Message,
		Details:  options.Details,
		Buttons:  []string{acknowledge.Text},
	}
	if _, _, err := window.RunAlert(ctx, spec); err != nil {
		return "", err
	}
	return acknowledge.ID, nil
}

// ShowConfirmation asks a question and returns the chosen action ID.
func (w *Window) ShowConfirmation(ctx context.Context, options ui.ConfirmationOptions) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := options.Validate(); err != nil {
		return "", err
	}
	window := w.nativeWindow()
	if window == nil {
		return "", ui.ErrClosed
	}
	// The default action comes first so that Return chooses it.
	actions := make([]ui.DialogAction, 0, len(options.Actions)+1)
	for _, action := range options.Actions {
		if action.ID == options.DefaultAction {
			actions = append(actions, action)
		}
	}
	for _, action := range options.Actions {
		if action.ID != options.DefaultAction {
			actions = append(actions, action)
		}
	}
	cancel := -1
	for i, action := range actions {
		if action.ID == options.CancelAction {
			cancel = i
		}
	}
	if cancel < 0 {
		actions = append(actions, ui.DialogAction{ID: options.CancelAction, Text: "Cancel"})
		cancel = len(actions) - 1
	}
	spec := AlertSpec{
		Severity:    options.Severity,
		Title:       options.Title,
		Message:     options.Message,
		Details:     options.Details,
		Buttons:     make([]string, len(actions)),
		Cancel:      cancel,
		Destructive: make([]bool, len(actions)),
	}
	for i, action := range actions {
		spec.Buttons[i], spec.Destructive[i] = action.Text, action.Destructive
	}
	index, _, err := window.RunAlert(ctx, spec)
	if err != nil {
		return "", err
	}
	if index < 0 || index >= len(actions) {
		return options.CancelAction, nil
	}
	return actions[index].ID, nil
}

// ShowPrompt asks for one line of text.
func (w *Window) ShowPrompt(ctx context.Context, options ui.PromptOptions) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	window := w.nativeWindow()
	if window == nil {
		return "", ui.ErrClosed
	}
	spec := AlertSpec{
		Severity: ui.SeverityInformation,
		Title:    options.Title,
		Message:  options.Message,
		Buttons:  []string{"OK", "Cancel"},
		Cancel:   1,
		Prompt:   &options,
	}
	index, answer, err := window.RunAlert(ctx, spec)
	if err != nil {
		return "", err
	}
	if index != 0 {
		return "", ui.ErrCancelled
	}
	return answer, nil
}

// ShowAbout shows the standard About panel. It returns once the panel is
// visible; the panel is not modal.
func (w *Window) ShowAbout(ctx context.Context, options ui.AboutOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	platform.ShowAbout(options)
	return nil
}
