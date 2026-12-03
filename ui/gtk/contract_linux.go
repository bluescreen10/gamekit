//go:build linux && cgo

package gtk

import (
	"fmt"
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"math"
	"strings"
	"unsafe"
)

func setOptionalAccessibleText(widget *gtkWidget, property gtkAccessibleProperty, text string) {
	if text == "" {
		widget.asAccessible().resetProperty(property)
	} else {
		setAccessibleText(widget, property, text)
	}
}

func setAccessibleRelation(widget *gtkWidget, relation gtkAccessibleRelation, widgets []*gtkWidget) {
	element := widget.asAccessible()
	if len(widgets) == 0 {
		element.resetRelation(relation)
		return
	}
	var list *gList
	for i := len(widgets) - 1; i >= 0; i-- {
		list = gListPrepend(list, unsafe.Pointer(widgets[i]))
	}
	var value gValue
	gtkAccessibleRelationInitValue(relation, &value)
	gValueSetPointer(&value, unsafe.Pointer(list))
	element.updateRelationValue(1, &relation, &value)
	gValueUnset(&value)
}

// SetAccessibility sets what assistive technologies read for the view.
func (view *nativeView) SetAccessibility(identifier, name, description, value string,
	isRequired, isHidden, isInvalid bool, labeledBy, describedBy []component.NativeView) error {
	view.accessibleID, view.accessibleName, view.accessibleValue = identifier, name, value
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyLabel, name)
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyDescription, description)
	setOptionalAccessibleText(view.control, gtkAccessiblePropertyValueText, value)

	var propertyValue gValue
	gValueInit(&propertyValue, gTypeBoolean)
	gValueSetBoolean(&propertyValue, nativeBool(isRequired))
	property := gtkAccessiblePropertyRequired
	view.control.asAccessible().updatePropertyValue(1, &property, &propertyValue)
	gValueUnset(&propertyValue)

	setAccessibleBoolState(view.control, gtkAccessibleStateHidden, isHidden)

	// The value API reads the values of the invalid state as integers.
	state := gtkAccessibleStateInvalid
	invalid := cInt(gtkAccessibleInvalidFalse)
	if isInvalid {
		invalid = gtkAccessibleInvalidTrue
	}
	gValueInit(&propertyValue, gTypeInt)
	gValueSetInt(&propertyValue, invalid)
	view.control.asAccessible().updateStateValue(1, &state, &propertyValue)
	gValueUnset(&propertyValue)

	var labels, descriptions []*gtkWidget
	for _, other := range labeledBy {
		if related, ok := other.(*nativeView); ok {
			labels = append(labels, related.control)
		}
	}
	for _, other := range describedBy {
		if related, ok := other.(*nativeView); ok {
			descriptions = append(descriptions, related.control)
		}
	}
	setAccessibleRelation(view.control, gtkAccessibleRelationLabelledBy, labels)
	setAccessibleRelation(view.control, gtkAccessibleRelationDescribedBy, descriptions)
	return nil
}

// announceText asks assistive technologies to read a text. A priority of 2 or
// more interrupts what they read now.
func announceText(widget *gtkWidget, text string, priority int) {
	if widget == nil || text == "" {
		return
	}
	level := gtkAccessibleAnnouncementPriorityMedium
	if priority >= 2 {
		level = gtkAccessibleAnnouncementPriorityHigh
	}
	widget.asAccessible().announce(text, level)
}

// Announce asks assistive technologies to read a text for the view.
func (view *nativeView) Announce(text string, priority int) {
	announceText(view.control, text, priority)
}

func accessibleView(widget *gtkWidget) *nativeView {
	if view := viewState(unsafe.Pointer(widget)); view != nil {
		return view
	}
	if parent := widget.parent(); parent != nil {
		if view := viewState(unsafe.Pointer(parent)); view != nil && view.control == widget {
			return view
		}
	}
	return nil
}

func nativeSubrole(widget *gtkWidget) string {
	view := accessibleView(widget)
	if view == nil {
		return ""
	}
	return map[int]string{
		kindPassword:  "password",
		kindTextArea:  "textarea",
		kindActivity:  "busy",
		kindSection:   "disclosure",
		kindScroll:    "scroll",
		kindCanvas:    "canvas",
		kindDate:      "date",
		kindCalendar:  "calendar",
		kindColor:     "color",
		kindFont:      "font",
		kindSplit:     "split",
		kindWeb:       "web",
		kindVideo:     "video",
		kindDocument:  "document",
		kindStatusBar: "status",
	}[view.kind]
}

func nativeAccessibleName(widget *gtkWidget) string {
	if view := accessibleView(widget); view != nil {
		if view.accessibleName != "" {
			return view.accessibleName
		}
		if view.section != nil {
			return view.section.title.asLabel().text()
		}
	}
	pointer := unsafe.Pointer(widget)
	switch {
	case isInstance(widget, gtkLabelGetType()):
		return (*gtkLabel)(pointer).text()
	case isInstance(widget, gtkButtonGetType()):
		return (*gtkButton)(pointer).label()
	case isInstance(widget, gtkCheckButtonGetType()):
		return (*gtkCheckButton)(pointer).label()
	case isInstance(widget, gtkWindowGetType()):
		return (*gtkWindow)(pointer).title()
	}
	return ""
}

func nativeAccessibleValue(widget *gtkWidget) string {
	if view := viewState(unsafe.Pointer(widget)); view != nil && view.accessibleValue != "" {
		return view.accessibleValue
	}
	pointer := unsafe.Pointer(widget)
	switch {
	case isInstance(widget, gtkEditableGetType()) && !isInstance(widget, gtkPasswordEntryGetType()):
		return (*gtkEditable)(pointer).text()
	case isInstance(widget, gtkRangeGetType()):
		return fmt.Sprintf("%g", cDouble((*gtkRange)(pointer).value()))
	case isInstance(widget, gtkCheckButtonGetType()):
		if (*gtkCheckButton)(pointer).isActive() {
			return "1"
		}
		return "0"
	}
	return ""
}

// AccessibilityTree returns the accessibility tree of the window as records in
// depth-first order. U+001E ends a record, and U+001F separates its fields. The
// fields are the depth, the role, the subrole, the identifier, the name, the
// value, and the bounds in the content of the window.
func (win *nativeWindow) AccessibilityTree() string {
	var output strings.Builder
	count := 0
	clean := strings.NewReplacer("\x1e", " ", "\x1f", " ")
	roles := (*gEnumClass)(gTypeClassRef(gtkAccessibleRoleGetType()))
	defer gTypeClassUnref(unsafe.Pointer(roles))
	var appendNode func(*gtkAccessible, int)
	appendNode = func(element *gtkAccessible, depth int) {
		if element == nil || depth > 64 || count > 20000 {
			return
		}
		var widget *gtkWidget
		if isInstance(element, gtkWidgetGetType()) {
			widget = element.asWidget()
			if depth > 0 && (!widget.isVisible() || !widget.isChildVisible()) {
				return
			}
		}
		count++
		identifier, name, value, subrole := "", "", "", ""
		bounds := nativeRect(0, 0, 0, 0)
		if widget != nil {
			if view := viewState(unsafe.Pointer(widget)); view != nil {
				identifier = view.accessibleID
			}
			name, value, subrole = nativeAccessibleName(widget), nativeAccessibleValue(widget), nativeSubrole(widget)
			if widget == win.root {
				bounds = nativeRect(0, 0, float64(widget.width()), float64(widget.height()))
			} else {
				widget.computeBounds(win.root, &bounds)
			}
		}
		role := ""
		if enum := gEnumGetValue(roles, cInt(element.accessibleRole())); enum != nil {
			role = goString(enum.value_nick)
		}
		fmt.Fprintf(&output, "%d\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%.0f\x1f%.0f\x1f%.0f\x1f%.0f\x1e", depth, clean.Replace(role), clean.Replace(subrole), clean.Replace(identifier), clean.Replace(name), clean.Replace(value), bounds.origin.x, bounds.origin.y, bounds.size.width, bounds.size.height)
		for child := element.firstAccessibleChild(); child != nil; {
			appendNode(child, depth+1)
			next := child.nextAccessibleSibling()
			objectUnref(child)
			child = next
		}
	}
	appendNode(win.widget.asAccessible(), 0)
	return output.String()
}

// Focus gives the keyboard focus to the view. It reports false when the view
// is not in a window or cannot take the focus.
func (view *nativeView) Focus() bool {
	if view.outer.root() == nil {
		return false
	}
	target := view.control
	isInput := isInstance(target, gtkEditableGetType()) || isInstance(target, gtkButtonGetType()) ||
		isInstance(target, gtkCheckButtonGetType())
	if !target.isFocusable() && !isInput {
		if !view.outer.isFocusable() {
			return false
		}
		target = view.outer
	}
	target.setCanFocus(true)
	return target.grabFocus()
}

// IsFocused reports whether the view or a widget inside it has the focus.
func (view *nativeView) IsFocused() bool {
	root := view.outer.root()
	if root == nil {
		return false
	}
	focus := root.focus()
	return focus != nil && (focus == view.outer || focus.isAncestor(view.outer))
}

func (view *nativeView) SetTooltip(text string) {
	view.outer.setTooltipText(text)
}

// cursorNames are the CSS names of the ui.Cursor values. The first value is
// the default cursor.
var cursorNames = [...]string{
	"", "pointer", "text", "crosshair", "move", "ew-resize", "ns-resize", "not-allowed", "wait", "grab", "grabbing",
}

// SetCursor sets the cursor that the pointer has over the view.
func (view *nativeView) SetCursor(cursor int) {
	// A nil name gives the default cursor back.
	var name *cChar
	if cursor >= 0 && cursor < len(cursorNames) && cursorNames[cursor] != "" {
		name = stringPointer(cursorNames[cursor])
	}
	gtkWidgetSetCursorFromName(view.outer, name)
	if view.control != view.outer {
		gtkWidgetSetCursorFromName(view.control, name)
	}
}

// nativeColorCSS returns a CSS declaration for a color. An RGBA color wins over
// a semantic color. Without a color, the result is empty.
func nativeColorCSS(property string, semantic int, rgba *[4]float64) string {
	if rgba != nil {
		return fmt.Sprintf("%s: rgba(%d, %d, %d, %g); ", property, int(math.Round(rgba[0]*255)),
			int(math.Round(rgba[1]*255)), int(math.Round(rgba[2]*255)), rgba[3])
	}
	if color := semanticCSSColor(semantic); color != "" {
		return property + ": " + color + "; "
	}
	return ""
}

// SetStyle gives the view a font, colors and a corner radius through CSS rules
// for a class of its own. It reports false when the font family is not
// installed.
func (view *nativeView) SetStyle(family string, size float64, weight int, isItalic bool,
	foreground, background int, foregroundRGBA, backgroundRGBA *[4]float64, cornerRadius float64) bool {
	if !nativeFontFamilyInstalled(family) {
		return false
	}

	var css strings.Builder
	if family != "" && family != "System" {
		if family == "Monospace" {
			css.WriteString("font-family: monospace; ")
		} else {
			fmt.Fprintf(&css, "font-family: %q; ", family)
		}
	}
	if size > 0 {
		fmt.Fprintf(&css, "font-size: %gpx; ", size)
	}
	if weight > 0 {
		fmt.Fprintf(&css, "font-weight: %d; ", weight)
	}
	if isItalic {
		css.WriteString("font-style: italic; ")
	}
	color := nativeColorCSS("color", foreground, foregroundRGBA)
	css.WriteString(color)

	hasBackground := backgroundRGBA != nil || semanticCSSColor(background) != ""
	isButton := isInstance(view.control, gtkButtonGetType())
	if hasBackground {
		css.WriteString(nativeColorCSS("background-color", background, backgroundRGBA))
		css.WriteString("background-image: none; ")
		if isButton {
			css.WriteString("border: none; box-shadow: none; ")
		}
	}
	if cornerRadius > 0 {
		fmt.Fprintf(&css, "border-radius: %gpx; ", cornerRadius)
	}
	selector := "." + nativeWidgetCSSClass(view)
	setNativeCSS(selector, css.String())

	// A button with its own background has no pressed look, so the rule
	// makes it brighter while the user presses it.
	active := ""
	if hasBackground && isButton {
		active = "filter: brightness(1.3);"
	}
	setNativeCSS(selector+":active", active)

	// The text of a text view is a node of its own.
	if hasBackground && isInstance(view.control, gtkTextViewGetType()) {
		color += nativeColorCSS("background-color", background, backgroundRGBA)
	}
	setNativeCSS(selector+" text", color)
	return true
}
