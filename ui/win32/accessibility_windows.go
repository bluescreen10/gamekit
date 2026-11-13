//go:build windows

package win32

import "github.com/bluescreen10/gamekit/ui"

// controlTypes maps the names of UI Automation control types to ui roles.
var controlTypes = map[string]ui.AccessibilityRole{
	"Window":      ui.RoleWindow,
	"Pane":        ui.RoleGroup,
	"Group":       ui.RoleGroup,
	"Custom":      ui.RoleGroup,
	"Text":        ui.RoleLabel,
	"Button":      ui.RoleButton,
	"SplitButton": ui.RoleButton,
	"Edit":        ui.RoleTextField,
	"CheckBox":    ui.RoleCheckBox,
	"RadioButton": ui.RoleRadioButton,
	"ComboBox":    ui.RoleComboBox,
	"Slider":      ui.RoleSlider,
	"Spinner":     ui.RoleSpinButton,
	"ProgressBar": ui.RoleProgressBar,
	"Separator":   ui.RoleSeparator,
	"Image":       ui.RoleImage,
	"Hyperlink":   ui.RoleLink,
	"Tab":         ui.RoleTabList,
	"TabItem":     ui.RoleTab,
	"List":        ui.RoleList,
	"ListItem":    ui.RoleListItem,
	"DataItem":    ui.RoleListItem,
	"TreeItem":    ui.RoleListItem,
	"Table":       ui.RoleTable,
	"DataGrid":    ui.RoleGrid,
	"Tree":        ui.RoleTree,
	"Menu":        ui.RoleMenu,
	"MenuBar":     ui.RoleMenuBar,
	"MenuItem":    ui.RoleMenuItem,
	"ToolBar":     ui.RoleToolbar,
	"AppBar":      ui.RoleToolbar,
	"StatusBar":   ui.RoleStatus,
	"ToolTip":     ui.RoleTooltip,
	"Document":    ui.RoleDocument,
	"Calendar":    ui.RoleCalendar,
	"ScrollBar":   ui.RoleScrollView,
}

// componentRoles maps the component names that the native layer reports for
// elements whose control type is too general.
var componentRoles = map[string]ui.AccessibilityRole{
	"password":   ui.RolePasswordField,
	"textarea":   ui.RoleTextArea,
	"busy":       ui.RoleBusyIndicator,
	"disclosure": ui.RoleDisclosure,
	"scroll":     ui.RoleScrollView,
	"canvas":     ui.RoleCanvas,
	"date":       ui.RoleDatePicker,
	"calendar":   ui.RoleCalendar,
	"color":      ui.RoleColorPicker,
	"font":       ui.RoleFontPicker,
	"split":      ui.RoleSplitView,
	"web":        ui.RoleWebView,
	"video":      ui.RoleVideo,
	"document":   ui.RoleDocument,
	"status":     ui.RoleStatus,
	"switch":     ui.RoleSwitch,
	"toggle":     ui.RoleToggleButton,
	"search":     ui.RoleSearchField,
	"spin":       ui.RoleSpinButton,
	"radiogroup": ui.RoleRadioGroup,
	"slider":     ui.RoleSlider,
	"separator":  ui.RoleSeparator,
	"tablist":    ui.RoleTabList,
	"navigation": ui.RoleNavigation,
	"alert":      ui.RoleAlert,
	"group":      ui.RoleGroup,
}

// AccessibilityRole returns the ui role of a native role and subrole.
func (platform) AccessibilityRole(controlType, component string) ui.AccessibilityRole {
	if mapped, ok := componentRoles[component]; ok {
		return mapped
	}
	return controlTypes[controlType]
}
