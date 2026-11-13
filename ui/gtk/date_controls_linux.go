//go:build linux && cgo

package gtk

import (
	"fmt"
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"math"
	"slices"
	"strings"
	"time"
)

const secondsPerDay = 24 * 60 * 60

// selectedCalendarDay returns the day that a GtkCalendar shows as selected, at
// midnight UTC.
func selectedCalendarDay(calendar *gtkWidget) time.Time {
	date := calendar.asCalendar().date()
	defer date.unref()
	return time.Date(date.year(), time.Month(date.month()), date.dayOfMonth(), 0, 0, 0, 0, time.UTC)
}

// selectCalendarDay makes a GtkCalendar show and select a day. Noon keeps the
// day the same in each time zone.
func selectCalendarDay(calendar *gtkWidget, day time.Time) {
	date := newGDateTimeLocal(day.Year(), int(day.Month()), day.Day(), 12, 0, 0)
	calendar.asCalendar().selectDay(date)
	date.unref()
}

// ---- Date and time pickers ----

// dateState is the state of a date picker or a time picker. A date picker is a
// GtkCalendar, alone or in the popover of a button. A time picker is a row of
// spin buttons.
type dateState struct {
	view *nativeView

	calendar, button               *gtkWidget
	hour, minute, second, meridiem *gtkWidget

	// value is a date in seconds since 1970 UTC, or a time in seconds since
	// midnight. A minimum or a maximum of 0 is no limit.
	value, minimum, maximum float64
}

// showDate shows the value in the calendar and on the button.
func (state *dateState) showDate() {
	state.view.withoutEvents(func() {
		selectCalendarDay(state.calendar, time.Unix(int64(state.value), 0).UTC())
	})
	if state.button == nil {
		return
	}
	date := newGDateTimeFromUnixUtc(int64(state.value))
	text := date.format("%x")
	date.unref()
	state.button.asMenuButton().setLabel(text)
	setAccessibleText(state.button, gtkAccessiblePropertyValueText, text)
}

// showTime shows the value in the spin buttons.
func (state *dateState) showTime() {
	seconds := int(math.Mod(math.Mod(math.Floor(state.value), secondsPerDay)+secondsPerDay, secondsPerDay))
	hour := seconds / 3600

	state.view.withoutEvents(func() {
		if state.meridiem == nil {
			state.hour.asSpinButton().setValue(float64(hour))
		} else {
			hourOfHalfDay := hour % 12
			if hourOfHalfDay == 0 {
				hourOfHalfDay = 12
			}
			state.hour.asSpinButton().setValue(float64(hourOfHalfDay))
			state.meridiem.asDropDown().setSelected(uint(hour / 12))
		}
		state.minute.asSpinButton().setValue(float64(seconds / 60 % 60))
		if state.second != nil {
			state.second.asSpinButton().setValue(float64(seconds % 60))
		}
	})
}

// readTime sets the value from the spin buttons.
func (state *dateState) readTime() {
	hour := state.hour.asSpinButton().valueAsInt()
	if state.meridiem != nil {
		hour %= 12
		if state.meridiem.asDropDown().selected() == 1 {
			hour += 12
		}
	}
	seconds := hour*3600 + state.minute.asSpinButton().valueAsInt()*60
	if state.second != nil {
		seconds += state.second.asSpinButton().valueAsInt()
	}
	state.value = float64(seconds)
}

// newTimeSpin makes a spin button for a part of a time. It shows two digits.
func newTimeSpin(minimum, maximum int, label string) *gtkWidget {
	widget := newGTKSpinButtonWithRange(float64(minimum), float64(maximum), 1)
	spin := widget.asSpinButton()
	spin.setWrap(true)
	spin.setNumeric(true)
	widget.asOrientable().setOrientation(gtkOrientationVertical)
	setAccessibleText(widget, gtkAccessiblePropertyLabel, label)

	// The handler returns true so that GTK keeps the text.
	connectNativeArgument(widget, "output", gtkCloseRequestCallback(), func() bool {
		widget.asEditable().setText(fmt.Sprintf("%02d", spin.valueAsInt()))
		return true
	})
	return widget
}

// localeUses12Hour reports whether the locale of the user writes 1 PM without
// the number 13.
func localeUses12Hour() bool {
	date := newGDateTimeUtc(2000, 1, 1, 13, 0, 0)
	defer date.unref()
	return !strings.Contains(date.format("%X"), "13")
}

// The elements of a date picker, as the date-picker element flags of the
// component layer.
const (
	datePickerDateElements   = 0x00e0
	datePickerSecondsElement = 0x0002
)

// NewDatePicker makes a date picker when elements has a date element, and a
// time picker if not. Style 1 shows the calendar in the window. Clock 1 is a
// 12-hour clock, 2 a 24-hour clock, and 0 the clock of the locale.
func (win *nativeWindow) NewDatePicker(style, elements int, value, minimum, maximum float64,
	rangeMode int, interval float64, clock int) component.NativeView {
	state := &dateState{value: value, minimum: minimum, maximum: maximum}
	if elements&datePickerDateElements != 0 {
		return componentView(state.buildDatePicker(win, style == 1))
	}
	uses12Hour := clock == 1 || clock == 0 && localeUses12Hour()
	return componentView(state.buildTimePicker(win, elements&datePickerSecondsElement != 0, uses12Hour))
}

func (state *dateState) buildDatePicker(win *nativeWindow, isInline bool) *nativeView {
	state.calendar = newGTKCalendar()
	outer := state.calendar
	if !isInline {
		state.button = newGTKMenuButton()
		popover := newGTKPopover()
		popover.asPopover().setChild(state.calendar)
		state.button.asMenuButton().setPopover(popover)
		outer = state.button
	}
	state.view = newView(win, outer, state.calendar, kindDate)
	state.view.state = state
	state.showDate()

	connectNativeSignal(state.calendar, "day-selected", func() {
		if state.view.suppress != 0 {
			return
		}
		value := float64(selectedCalendarDay(state.calendar).Unix())
		if state.minimum != 0 {
			value = max(state.minimum, value)
		}
		if state.maximum != 0 {
			value = min(state.maximum, value)
		}
		state.value = value
		state.showDate()
		state.view.send(component.ChangeEvent{})
	})
	return state.view
}

func (state *dateState) buildTimePicker(win *nativeWindow, hasSeconds, uses12Hour bool) *nativeView {
	box := boxWithRole(gtkOrientationHorizontal, 2, gtkAccessibleRoleGroup)
	minimumHour, maximumHour := 0, 23
	if uses12Hour {
		minimumHour, maximumHour = 1, 12
	}
	state.hour, state.minute = newTimeSpin(minimumHour, maximumHour, "Hour"), newTimeSpin(0, 59, "Minute")
	box.asBox().append(state.hour)
	box.asBox().append(newGTKLabel(":"))
	box.asBox().append(state.minute)
	if hasSeconds {
		state.second = newTimeSpin(0, 59, "Second")
		box.asBox().append(newGTKLabel(":"))
		box.asBox().append(state.second)
	}
	if uses12Hour {
		names, free := nativeStringVector([]string{"AM", "PM"})
		state.meridiem = newGTKDropDownFromStrings(names)
		free()
		state.meridiem.setValign(gtkAlignCenter)
		box.asBox().append(state.meridiem)
	}

	state.view = newView(win, box, state.hour, kindDate)
	state.view.state = state
	state.showTime()

	changed := func() {
		if state.view.suppress != 0 {
			return
		}
		state.readTime()
		state.view.send(component.ChangeEvent{})
	}
	for _, spin := range []*gtkWidget{state.hour, state.minute, state.second} {
		if spin != nil {
			connectNativeSignal(spin, "value-changed", changed)
		}
	}
	if state.meridiem != nil {
		connectNativeNotify(state.meridiem, "notify::selected", changed)
	}
	return state.view
}

// PickedDate returns the value of a date picker or a time picker. GTK has no
// date range picker, so the interval is 0.
func (view *nativeView) PickedDate() (value, interval float64) {
	return view.state.(*dateState).value, 0
}

// SetPickedDate sets the value. It sends no event.
func (view *nativeView) SetPickedDate(value, interval float64) {
	state := view.state.(*dateState)
	state.value = value
	if state.calendar != nil {
		state.showDate()
	} else {
		state.showTime()
	}
}

// ---- Calendars ----

// calendarState is the state of a calendar. GtkCalendar selects one day, so a
// set or a range of dates shows as marked days.
type calendarState struct {
	view *nativeView
	// selection is 0 for one date, 1 for a set of dates, and 2 for a range.
	selection int
	// dates are the selected dates in seconds since 1970 UTC, in order. A
	// range is its first and its last date.
	dates []float64
	// startsRange is true when the next click starts a new range.
	startsRange bool
}

func isSameDay(a, b float64) bool {
	return math.Floor(a/secondsPerDay) == math.Floor(b/secondsPerDay)
}

// isSelected reports whether a day is one of the dates or in the range.
func (state *calendarState) isSelected(seconds float64) bool {
	switch state.selection {
	case 1:
		return slices.ContainsFunc(state.dates, func(date float64) bool {
			return isSameDay(date, seconds)
		})
	case 2:
		return len(state.dates) > 0 && seconds >= state.dates[0] && seconds <= state.dates[len(state.dates)-1]
	}
	return false
}

// markDays marks the selected days of the month that the calendar shows.
func (state *calendarState) markDays() {
	calendar := state.view.outer.asCalendar()
	calendar.clearMarks()
	shown := selectedCalendarDay(state.view.outer)
	for day := 1; day <= 31; day++ {
		date := time.Date(shown.Year(), shown.Month(), day, 0, 0, 0, 0, time.UTC)
		if date.Month() != shown.Month() {
			break
		}
		if state.isSelected(float64(date.Unix())) {
			calendar.markDay(uint(day))
		}
	}
}

// showDay makes the calendar show the month of a day.
func (state *calendarState) showDay(day time.Time) {
	state.view.withoutEvents(func() {
		selectCalendarDay(state.view.outer, day)
	})
	state.markDays()
}

// selectDay changes the dates for a day that the user clicked.
func (state *calendarState) selectDay(seconds float64) {
	switch state.selection {
	case 0:
		state.dates = []float64{seconds}
	case 2:
		if state.startsRange || len(state.dates) == 0 {
			state.dates = []float64{seconds}
			state.startsRange = false
		} else {
			state.dates = []float64{state.dates[0], seconds}
			slices.Sort(state.dates)
			state.startsRange = true
		}
	default:
		index := slices.IndexFunc(state.dates, func(date float64) bool {
			return isSameDay(date, seconds)
		})
		if index >= 0 {
			state.dates = slices.Delete(state.dates, index, index+1)
		} else {
			state.dates = append(state.dates, seconds)
			slices.Sort(state.dates)
		}
	}
}

// NewCalendar makes a calendar. A visibleMonth of 0 shows the month of the
// first date.
func (win *nativeWindow) NewCalendar(selection int, dates []float64, visibleMonth float64) (component.NativeView, error) {
	widget := newGTKCalendar()
	state := &calendarState{selection: selection, startsRange: true}
	state.view = newView(win, widget, nil, kindCalendar)
	state.view.state = state
	widget.asCalendar().setShowDayNames(true)

	state.view.SetCalendarDates(dates)
	if visibleMonth != 0 {
		state.view.SetVisibleMonth(visibleMonth)
	}

	connectNativeSignal(widget, "day-selected", func() {
		if state.view.suppress != 0 {
			return
		}
		state.selectDay(float64(selectedCalendarDay(widget).Unix()))
		state.markDays()
		state.view.send(component.ChangeEvent{})
	})
	for _, signal := range []string{"notify::month", "notify::year"} {
		connectNativeNotify(widget, signal, state.markDays)
	}
	return componentView(state.view), nil
}

func (view *nativeView) CalendarDates() []float64 {
	return slices.Clone(view.state.(*calendarState).dates)
}

// SetCalendarDates sets the selected dates and shows the month of the first
// one. It sends no event.
func (view *nativeView) SetCalendarDates(dates []float64) {
	state := view.state.(*calendarState)
	state.dates = slices.Clone(dates)
	slices.Sort(state.dates)
	state.startsRange = true
	if len(state.dates) > 0 {
		state.showDay(time.Unix(int64(state.dates[0]), 0).UTC())
	} else {
		state.markDays()
	}
}

// VisibleMonth returns the first day of the month that the calendar shows.
func (view *nativeView) VisibleMonth() float64 {
	date := selectedCalendarDay(view.outer)
	return float64(time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC).Unix())
}

// SetVisibleMonth shows a month. GtkCalendar always has a selected day, so the
// calendar selects a date of the month, or its first day.
func (view *nativeView) SetVisibleMonth(month float64) {
	state := view.state.(*calendarState)
	target := time.Unix(int64(month), 0).UTC()
	day := 1
	for _, value := range state.dates {
		date := time.Unix(int64(value), 0).UTC()
		if date.Year() == target.Year() && date.Month() == target.Month() {
			day = date.Day()
		}
	}
	state.showDay(time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, time.UTC))
}
