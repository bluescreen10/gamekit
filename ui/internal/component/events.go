package component

import (
	"time"

	"github.com/bluescreen10/gamekit/ui"
)

// The native layer reports events to the Go layer as values of the types below,
// and the receiver selects them with a type switch. Events that the ui package
// defines, such as ui.PointerMoveEvent, ui.KeyEvent, and ui.SurfaceEvent, go as
// they are.

// EventReceiver receives the events of a native object.
type EventReceiver interface {
	ReceiveEvent(event any)
}

// queryReceiver answers the questions of a native object, such as whether a
// window can close. A native object without a queryReceiver takes yes as the
// answer.
type queryReceiver interface {
	AnswerQuery(query any) bool
}

// Events of views.
type (
	// FocusEvent reports that a view or a window got the keyboard focus.
	FocusEvent struct{}
	// BlurEvent reports that a view or a window lost the keyboard focus.
	BlurEvent struct{}
	// ClickEvent reports that the user clicked a button or a link.
	ClickEvent struct{}
	// ChangeEvent reports that the user changed the state of a control: its
	// value, its selection, its checked state, its selected tab, or its
	// expansion. The receiver reads the new state from the view.
	ChangeEvent struct{}
	// TextChangeEvent reports that the user changed the text of a control.
	// An empty text tells the receiver to read the text from the view.
	TextChangeEvent struct {
		Text string
	}
	// SubmitEvent reports that the user committed the text of a control.
	SubmitEvent struct{}
	// ActionEvent reports that the user chose an action.
	ActionEvent struct {
		ID string
	}
	// ActivateEvent reports that the user activated an item, by its
	// identifier or by its index.
	ActivateEvent struct {
		ID    string
		Index int
	}
	// SortEvent reports that the user sorted a table by a column.
	SortEvent struct {
		Column    string
		Ascending bool
	}
	// ExpandEvent reports that the user expanded or collapsed an item, or
	// revealed or hid a password.
	ExpandEvent struct {
		ID       string
		Expanded bool
	}
	// CloseEvent reports that the user closed a view, a popover, or a dialog.
	CloseEvent struct{}
	// LayoutChangeEvent reports that the user moved a divider.
	LayoutChangeEvent struct{}
	// RangeChangeEvent reports the new range of a range slider.
	RangeChangeEvent struct {
		Lower, Upper float64
	}
	// PageChangeEvent reports the page that the user selected.
	PageChangeEvent struct {
		Page int
	}
	// KeyRecordEvent reports the key that a key recorder recorded: the
	// modifier bits, the key code, and the text of the key.
	KeyRecordEvent struct {
		Modifiers int
		Key       int
		Label     string
	}
	// CharEvent reports a character that the keyboard layout produced.
	CharEvent struct {
		Char rune
	}
	// FrameEvent asks a canvas for a frame.
	FrameEvent struct {
		// delay is the time until the display shows the frame.
		Delay    time.Duration
		Interval time.Duration
	}
)

// Input of a window. The window updates its polling state and calls the
// callbacks of its input. A canvas takes the pointer buttons and the
// scrolling that it receives.
type (
	// KeyInputEvent reports a key of the keyboard: the portable key code,
	// the scancode of the platform, the keyboard.KeyAction and the modifier
	// bits.
	KeyInputEvent struct {
		Key, Scancode, Action, Modifiers int
	}
	// ButtonInputEvent reports a button of the pointer: the pointer.Button,
	// the pointer.ButtonAction and the modifier bits.
	ButtonInputEvent struct {
		Button, Action, Modifiers int
	}
	// ScrollInputEvent reports scrolling.
	ScrollInputEvent struct {
		X, Y float64
	}
	// WindowMoveEvent reports a new position of the window on the screen.
	WindowMoveEvent struct {
		Position ui.Point
	}
)

// Events of windows and the application.
type (
	WindowResizeEvent struct {
		Size ui.Size
	}
	FullscreenEvent struct {
		Fullscreen bool
	}
	ThemeEvent struct {
		Theme ui.Theme
	}
	FileDropEvent struct {
		Paths []string
	}
	PointerEnterEvent struct {
		Crossing ui.PointerCrossingEvent
	}
	PointerLeaveEvent struct {
		Crossing ui.PointerCrossingEvent
	}
	OcclusionEvent struct {
		Occluded bool
	}
	// AppActivationEvent reports that the application became active or
	// inactive.
	AppActivationEvent struct {
		Active bool
	}
	// PreferencesEvent reports that a preference of the system changed.
	PreferencesEvent struct{}
	// ReopenEvent reports that the user opened the running application again,
	// for example with a click on its Dock icon.
	ReopenEvent       struct{}
	NotificationEvent struct {
		Activation ui.NotificationActivation
	}
)

// Queries.
type (
	CloseRequest struct{}
	QuitRequest  struct{}
	// LinkRequest asks whether the application opens a link itself. For no,
	// the backend opens it with the default program.
	LinkRequest struct {
		URL string
	}
)

// Send reports an event to a receiver, if there is one.
func Send(receiver EventReceiver, event any) {
	if receiver != nil {
		receiver.ReceiveEvent(event)
	}
}

// Ask asks a receiver a question. Without a receiver that answers queries, the
// answer is yes.
func Ask(receiver EventReceiver, query any) bool {
	if answerer, ok := receiver.(queryReceiver); ok {
		return answerer.AnswerQuery(query)
	}
	return true
}
