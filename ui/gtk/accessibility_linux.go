//go:build linux && cgo

package gtk

import "github.com/bluescreen10/gamekit/ui"

// gtkRoles maps the nicks of GtkAccessibleRole values to ui roles.
var gtkRoles = map[string]ui.AccessibilityRole{
	"window":             ui.RoleWindow,
	"application":        ui.RoleCanvas,
	"dialog":             ui.RoleDialog,
	"alert-dialog":       ui.RoleDialog,
	"alert":              ui.RoleAlert,
	"group":              ui.RoleGroup,
	"generic":            ui.RoleGroup,
	"label":              ui.RoleLabel,
	"button":             ui.RoleButton,
	"toggle-button":      ui.RoleToggleButton,
	"switch":             ui.RoleSwitch,
	"text-box":           ui.RoleTextField,
	"search-box":         ui.RoleSearchField,
	"checkbox":           ui.RoleCheckBox,
	"radio-group":        ui.RoleRadioGroup,
	"radio":              ui.RoleRadioButton,
	"combo-box":          ui.RoleComboBox,
	"slider":             ui.RoleSlider,
	"spin-button":        ui.RoleSpinButton,
	"progress-bar":       ui.RoleProgressBar,
	"meter":              ui.RoleProgressBar,
	"separator":          ui.RoleSeparator,
	"img":                ui.RoleImage,
	"link":               ui.RoleLink,
	"tab-list":           ui.RoleTabList,
	"tab":                ui.RoleTab,
	"list":               ui.RoleList,
	"list-box":           ui.RoleList,
	"list-item":          ui.RoleListItem,
	"row":                ui.RoleListItem,
	"tree-item":          ui.RoleListItem,
	"table":              ui.RoleTable,
	"tree":               ui.RoleTree,
	"tree-grid":          ui.RoleTree,
	"grid":               ui.RoleGrid,
	"menu":               ui.RoleMenu,
	"menu-bar":           ui.RoleMenuBar,
	"menu-item":          ui.RoleMenuItem,
	"menu-item-checkbox": ui.RoleMenuItem,
	"menu-item-radio":    ui.RoleMenuItem,
	"toolbar":            ui.RoleToolbar,
	"status":             ui.RoleStatus,
	"navigation":         ui.RoleNavigation,
	"tooltip":            ui.RoleTooltip,
	"document":           ui.RoleDocument,
}

// gtkSubroles maps the component names that the GTK layer reports for
// widgets whose GTK role is too general.
var gtkSubroles = map[string]ui.AccessibilityRole{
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
}

// AccessibilityRole returns the ui role of a native role and subrole.
func (platform) AccessibilityRole(role, subrole string) ui.AccessibilityRole {
	if mapped, ok := gtkSubroles[subrole]; ok {
		return mapped
	}
	return gtkRoles[role]
}
