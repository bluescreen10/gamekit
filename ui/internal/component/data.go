package component

import "github.com/bluescreen10/gamekit/ui"

// SectionHeaderHeight is the height of the button that expands a section.
const SectionHeaderHeight = 28

// The types below carry values between the components and the native layer.

// ScreenInfo describes the screen of a window in points.
type ScreenInfo struct {
	X, Y, Width, Height                 float64
	WorkX, WorkY, WorkWidth, WorkHeight float64
	Scale, Dpi, Refresh                 float64
	Name                                string
}

// SystemPreferenceValues are the preferences of the system that a window
// reads.
type SystemPreferenceValues struct {
	Theme              int
	TextScale          float64
	HighContrast       bool
	ReduceMotion       bool
	ReduceTransparency bool
	Accent             ThemeColor
	RightToLeft        bool
	Locale             string
}

// BarMenu is a menu of a menu bar and its title.
type BarMenu struct {
	Title string
	Menu  NativeMenu
}

// TableRow is a row of a table or an item of a list. A row has the text of each
// column. An item has its text, detail and icon.
type TableRow struct {
	ID     string
	Cells  []string
	Detail string
	Icon   ui.IconSource
}

// ThemeColor is a color with components from 0 to 1.
type ThemeColor struct {
	R, G, B, A float32
}
