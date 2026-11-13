//go:build linux && cgo

package gtk

import "unsafe"

var componentStateKey = gQuarkFromString(stringPointer("gamekit-component"))

// componentStateOf returns the state that a component stored for its widget,
// or nil.
func componentStateOf(widget *gtkWidget) any {
	if view := viewState(unsafe.Pointer(widget)); view != nil && view.state != nil {
		return view.state
	}
	data := gObjectGetQdata(widget.asObject(), componentStateKey)
	if data == nil {
		return nil
	}
	return nativeCallback(data)
}

func widgetWithRole(kind gType, role gtkAccessibleRole) *gtkWidget {
	var value gValue
	gValueInit(&value, gtkAccessibleRoleGetType())
	gValueSetEnum(&value, cInt(role))
	names, free := nativeStringVector([]string{"accessible-role"})
	object := newGObjectWithProperties(kind, 1, names, &value)
	free()
	gValueUnset(&value)
	return object.asWidget()
}

func boxWithRole(orientation gtkOrientation, spacing int, role gtkAccessibleRole) *gtkWidget {
	box := widgetWithRole(gtkBoxGetType(), role)
	box.asOrientable().setOrientation(orientation)
	box.asBox().setSpacing(spacing)
	return box
}

func setAccessibleText(widget *gtkWidget, property gtkAccessibleProperty, text string) {
	var value gValue
	gValueInit(&value, gTypeString)
	gValueSetString(&value, stringPointer(text))
	widget.asAccessible().updatePropertyValue(1, &property, &value)
	gValueUnset(&value)
}

func measureWidget(widget *gtkWidget, orientation gtkOrientation, forSize int) int {
	var natural cInt
	widget.measure(orientation, forSize, nil, &natural, nil, nil)
	return int(natural)
}

func preferredWidgetSize(widget *gtkWidget) (int, int) {
	return measureWidget(widget, gtkOrientationHorizontal, -1), measureWidget(widget, gtkOrientationVertical, -1)
}

func positionForEdge(edge int) gtkPositionType {
	switch edge {
	case 0:
		return gtkPosTop
	case 2:
		return gtkPosLeft
	case 3:
		return gtkPosRight
	default:
		return gtkPosBottom
	}
}

func anchorPopover(popover, anchor *gtkWidget, edge int) bool {
	root := anchor.root()
	if root == nil || !root.asWidget().isVisible() || !anchor.isMapped() {
		return false
	}
	if popover.parent() != anchor {
		if popover.parent() != nil {
			popover.unparent()
		}
		popover.setParent(anchor)
	}
	popover.asPopover().setPosition(positionForEdge(edge))
	return true
}

func closeNativePopover(widget *gtkWidget) {
	widget.asPopover().popdown()
	if widget.parent() != nil {
		widget.unparent()
	}
	objectUnref(widget)
}

func setAccessibleBoolState(widget *gtkWidget, state gtkAccessibleState, value bool) {
	var native gValue
	gtkAccessibleStateInitValue(state, &native)
	switch gTypeFundamental(native.g_type) {
	case gTypeBoolean:
		gValueSetBoolean(&native, nativeBool(value))
	case gTypeEnum:
		gValueSetEnum(&native, cInt(nativeBool(value)))
	default:
		gValueSetInt(&native, cInt(nativeBool(value)))
	}
	widget.asAccessible().updateStateValue(1, &state, &native)
	gValueUnset(&native)
}

func setNativeProperty(object unsafe.Pointer, name string, value any) {
	var native gValue
	switch value := value.(type) {
	case int:
		gValueInit(&native, gTypeInt)
		gValueSetInt(&native, cInt(value))
	case float64:
		gValueInit(&native, gTypeDouble)
		gValueSetDouble(&native, cDouble(value))
	case gdkRGBA:
		gValueInit(&native, gdkRgbaGetType())
		gValueSetBoxed(&native, unsafe.Pointer(&value))
	case string:
		gValueInit(&native, gTypeString)
		gValueSetString(&native, stringPointer(value))
	case bool:
		gValueInit(&native, gTypeBoolean)
		gValueSetBoolean(&native, nativeBool(value))
	}
	(*gObject)(object).setProperty(name, &native)
	gValueUnset(&native)
}

func getNativeStringProperty(object unsafe.Pointer, name string) string {
	var value gValue
	gValueInit(&value, gTypeString)
	(*gObject)(object).property(name, &value)
	defer gValueUnset(&value)
	return goString(gValueGetString(&value))
}

func nativeDescendant(widget *gtkWidget, kind gType) *gtkWidget {
	for child := widget.firstChild(); child != nil; child = child.nextSibling() {
		if gTypeCheckInstanceIsA(child.asTypeInstance(), kind) != 0 {
			return child
		}
		if found := nativeDescendant(child, kind); found != nil {
			return found
		}
	}
	return nil
}

func setAccessibleNumber(widget *gtkWidget, property gtkAccessibleProperty, number float64) {
	var value gValue
	gValueInit(&value, gTypeDouble)
	gValueSetDouble(&value, cDouble(number))
	widget.asAccessible().updatePropertyValue(1, &property, &value)
	gValueUnset(&value)
}

func semanticCSSColor(color int) string {
	colors := [...]string{
		"",
		"@theme_fg_color",
		"alpha(@theme_fg_color, 0.7)",
		"alpha(@theme_fg_color, 0.5)",
		"@theme_base_color",
		"@theme_selected_bg_color",
		"@success_color",
		"@warning_color",
		"@error_color",
		"@accent_color",
	}
	if color < 0 || color >= len(colors) {
		return ""
	}
	return colors[color]
}
