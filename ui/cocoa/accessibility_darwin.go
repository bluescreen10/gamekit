//go:build darwin && cgo

package cocoa

import "github.com/bluescreen10/gamekit/ui"

// axRoles maps AppKit accessibility roles to ui roles.
var axRoles = map[string]ui.AccessibilityRole{
	"AXWindow":             ui.RoleWindow,
	"AXSheet":              ui.RoleDialog,
	"AXDialog":             ui.RoleDialog,
	"AXGroup":              ui.RoleGroup,
	"AXSplitGroup":         ui.RoleSplitView,
	"AXStaticText":         ui.RoleLabel,
	"AXButton":             ui.RoleButton,
	"AXMenuButton":         ui.RoleButton,
	"AXPopUpButton":        ui.RoleComboBox,
	"AXComboBox":           ui.RoleComboBox,
	"AXTextField":          ui.RoleTextField,
	"AXTextArea":           ui.RoleTextArea,
	"AXCheckBox":           ui.RoleCheckBox,
	"AXRadioGroup":         ui.RoleRadioGroup,
	"AXRadioButton":        ui.RoleRadioButton,
	"AXSlider":             ui.RoleSlider,
	"AXIncrementor":        ui.RoleSpinButton,
	"AXProgressIndicator":  ui.RoleProgressBar,
	"AXBusyIndicator":      ui.RoleBusyIndicator,
	"AXSplitter":           ui.RoleSeparator,
	"AXImage":              ui.RoleImage,
	"AXLink":               ui.RoleLink,
	"AXTabGroup":           ui.RoleTabList,
	"AXScrollArea":         ui.RoleScrollView,
	"AXDisclosureTriangle": ui.RoleDisclosure,
	"AXList":               ui.RoleList,
	"AXTable":              ui.RoleTable,
	"AXRow":                ui.RoleListItem,
	"AXOutline":            ui.RoleTree,
	"AXGrid":               ui.RoleGrid,
	"AXMenu":               ui.RoleMenu,
	"AXMenuBar":            ui.RoleMenuBar,
	"AXMenuItem":           ui.RoleMenuItem,
	"AXToolbar":            ui.RoleToolbar,
	"AXDateField":          ui.RoleDatePicker,
	"AXColorWell":          ui.RoleColorPicker,
	"AXWebArea":            ui.RoleWebView,
	"AXLayoutArea":         ui.RoleCanvas,
	"AXHelpTag":            ui.RoleTooltip,
}

// axSubroles maps AppKit accessibility subroles to ui roles. A subrole is
// more specific than its role.
var axSubroles = map[string]ui.AccessibilityRole{
	"AXSecureTextField": ui.RolePasswordField,
	"AXSearchField":     ui.RoleSearchField,
	"AXSwitch":          ui.RoleSwitch,
	"AXToggle":          ui.RoleToggleButton,
	"AXTabButton":       ui.RoleTab,
	"AXOutlineRow":      ui.RoleListItem,
}

// AccessibilityRole returns the ui role of a native role and subrole.
func (platform) AccessibilityRole(role, subrole string) ui.AccessibilityRole {
	if mapped, ok := axSubroles[subrole]; ok {
		return mapped
	}
	return axRoles[role]
}
