//go:build linux && cgo

package gtk

import (
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

type nativeSection struct {
	header, revealer, arrow, title, subtitle, badge, icon *gtkWidget
	expanded, animated                                    bool
}

func (section *nativeSection) update() {
	icon := "pan-end-symbolic"
	if section.expanded {
		icon = "pan-down-symbolic"
	}
	section.arrow.asImage().setFromIconName(icon)
	duration := cUint(0)
	if section.animated {
		duration = 200
	}
	section.revealer.asRevealer().setTransitionDuration(uint(duration))
	section.revealer.asRevealer().setRevealChild(section.expanded)
	setAccessibleBoolState(section.header, gtkAccessibleStateExpanded, section.expanded)
}

func (win *nativeWindow) NewSection(title string, expanded bool) component.NativeView {
	outer := createNativeLayout(gtkAccessibleRoleGroup)
	state := &nativeSection{
		header:   newGTKButton(),
		arrow:    newGTKImage(),
		icon:     newGTKImage(),
		title:    newGTKLabel(title),
		subtitle: newGTKLabel(""),
		badge:    newGTKLabel(""),
		revealer: newGTKRevealer(),
		expanded: expanded,
	}

	state.header.addCSSClass("flat")
	row := newGTKBox(gtkOrientationHorizontal, 6)
	for _, widget := range []*gtkWidget{state.arrow, state.icon, state.title, state.subtitle, state.badge} {
		row.asBox().append(widget)
	}
	for _, widget := range []*gtkWidget{state.icon, state.subtitle, state.badge} {
		widget.setVisible(false)
	}
	state.title.asLabel().setXalign(0)
	state.subtitle.asLabel().setXalign(0)
	state.subtitle.setHexpand(true)
	state.subtitle.addCSSClass("dim-label")
	state.badge.addCSSClass("dim-label")
	state.header.asButton().setChild(row)
	putNativeLayout(outer, state.header)
	moveNativeWidget(state.header, 0, 0, 160, component.SectionHeaderHeight)

	body := createNativeLayout(gtkAccessibleRoleGroup)
	state.revealer.asRevealer().setTransitionType(gtkRevealerTransitionTypeSlideDown)
	state.revealer.asRevealer().setChild(body)
	putNativeLayout(outer, state.revealer)

	view := newView(win, outer, state.header, kindSection)
	view.body, view.section = body, state
	layoutState(outer).allocate = func(width, height int) {
		moveNativeWidget(state.header, 0, 0, width, component.SectionHeaderHeight)
		moveNativeWidget(state.revealer, 0, component.SectionHeaderHeight, width, max(0, height-component.SectionHeaderHeight))
	}
	connectNativeSignal(state.header, "clicked", func() {
		state.expanded = !state.expanded
		state.update()
		view.send(component.ChangeEvent{})
	})
	state.update()
	return componentView(view)
}

func (view *nativeView) IsSectionExpanded() bool {
	return view.section != nil && view.section.expanded
}

func (view *nativeView) SetSectionExpanded(expanded bool) {
	if view.section != nil {
		view.section.expanded = expanded
		view.section.update()
	}
}

func (view *nativeView) SetSectionAnimated(isAnimated bool) {
	if view.section != nil {
		view.section.animated = isAnimated
		view.section.update()
	}
}

// ConfigureSection sets the subtitle, the icon and the badge of the header of
// a section.
func (view *nativeView) ConfigureSection(subtitle string, source ui.IconSource, badge string) {
	icon := nativeIcon(source, 13)
	defer releaseIcon(icon)
	state := view.section
	if state == nil {
		return
	}
	state.subtitle.asLabel().setText(subtitle)
	state.badge.asLabel().setText(badge)
	state.icon.asImage().setFromPaintable(icon)
	state.subtitle.setVisible(subtitle != "")
	state.badge.setVisible(badge != "")
	state.icon.setVisible(icon != nil)
}
