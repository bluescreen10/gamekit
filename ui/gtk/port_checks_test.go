//go:build linux && cgo

package gtk

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// CheckNativePort runs on GTK's main thread from the external TestMain.
// It checks native state and callbacks that Go-facing getter tests cannot see.
func CheckNativePort() error {
	if err := checkNativeDocuments(); err != nil {
		return err
	}
	if err := checkNativeLayoutAndActions(); err != nil {
		return err
	}
	return checkNativeTrayProtocol()
}

func checkNativeDocuments() error {
	document := (*nativeWindow)(nil).NewDocument(true, false).(*nativeView)
	defer document.Destroy()
	document.SetAccessibility("document", "Rich text", "", "", false, false, true, nil, nil)
	source := []byte(`{\rtf1\ansi\ansicpg1252{\fonttbl{\f0 Sans;}{\f1 Monospace;}}{\colortbl;\red255\green0\blue0;}\f0 plain {\b bold} {\i italic} {\cf1 red} {\f1 mono} \u-10179?\u-8704?}`)
	if !document.SetDocumentRTF(source) {
		return fmt.Errorf("RTF rejected")
	}
	want := "plain bold italic red mono 😀"
	if text := document.DocumentText(); text != want {
		return fmt.Errorf("RTF text = %q, want %q", text, want)
	}
	state := document.state.(*nativeDocument)
	for _, check := range []struct {
		text  string
		valid func(nativeTextStyle) bool
	}{{"bold", func(style nativeTextStyle) bool {
		return style.bold && !style.italic
	}}, {"italic", func(style nativeTextStyle) bool {
		return style.italic && !style.bold
	}}, {"red", func(style nativeTextStyle) bool {
		return style.hasColor && style.color[0] == 1 && style.color[1] == 0
	}}, {"mono", func(style nativeTextStyle) bool {
		return style.family == "Monospace"
	}}} {
		var iter gtkTextIter
		offset := utf8.RuneCountInString(want[:strings.Index(want, check.text)])
		state.buffer.iterAtOffset(&iter, offset)
		if style := state.styleAt(&iter); !check.valid(style) {
			return fmt.Errorf("RTF style for %s = %+v", check.text, style)
		}
	}
	if !document.SetDocumentRTF(document.DocumentRTF()) || document.DocumentText() != want {
		return fmt.Errorf("RTF native tag round trip changed the text")
	}
	markdown := "# Heading\n\n**bold** and [site](https://example.com)\n\n```\ncode\n```"
	if !document.SetMarkdown(markdown) {
		return fmt.Errorf("Markdown rejected")
	}
	text := document.DocumentText()
	if !strings.Contains(text, "Heading") || !strings.Contains(text, "bold and site") || !strings.Contains(text, "code") {
		return fmt.Errorf("Markdown rendered %q", text)
	}
	var iter gtkTextIter
	state.buffer.iterAtOffset(&iter, utf8.RuneCountInString(text[:strings.Index(text, "site")]))
	tags := gtkTextIterGetTags(&iter)
	defer gSListFree(tags)
	found := false
	for item := tags; item != nil; item = item.next {
		found = found || state.tags[(*gtkTextTag)(item.data)].url == "https://example.com"
	}
	if !found {
		return fmt.Errorf("Markdown lost native link tag")
	}
	entryView := (*nativeWindow)(nil).NewTextField().(*nativeView)
	defer entryView.Destroy()
	entryView.SetText("a😀z")
	entryView.SetTextSelection(1, 2)
	start, length := entryView.TextSelection()
	if start != 1 || length != 2 {
		return fmt.Errorf("UTF-16 selection = %d,%d", start, length)
	}
	return nil
}

type nativePortReceiver struct{ events []any }

func (receiver *nativePortReceiver) ReceiveEvent(event any) {
	receiver.events = append(receiver.events, event)
}

func checkNativeLayoutAndActions() error {
	receiver := &nativePortReceiver{}
	layout := createNativeLayout(gtkAccessibleRoleGroup)
	objectRefSink(layout)
	defer objectUnref(layout)
	buttonView := (*nativeWindow)(nil).NewButton("Native button").(*nativeView)
	buttonView.receiver = receiver
	defer buttonView.Destroy()
	button := unsafe.Pointer(buttonView.outer)
	buttonView.ConfigureButton(ui.IconSource{}, 0, 0, ui.Shortcut{})
	putNativeLayout(layout, (*gtkWidget)(button))
	moveNativeWidget((*gtkWidget)(button), 12, 18, 160, 42)
	allocated := false
	layoutState(layout).allocate = func(width, height int) {
		allocated = width == 240 && height == 120
	}
	window := newGTKWindow()
	objectRefSink(window)
	defer func() {
		window.asWindow().destroy()
		objectUnref(window)
	}()
	window.asWindow().setChild(layout)
	window.asWindow().present()
	pumpNativeUntil(func() bool {
		return (*gtkWidget)(button).isMapped()
	}, time.Second)
	layout.allocate(240, 120, -1, nil)
	var allocation gtkAllocation
	(*gtkWidget)(button).allocation(&allocation)
	if !allocated || allocation.width < 160 {
		return fmt.Errorf("native layout callback = %v, child allocation = %+v", allocated, allocation)
	}
	// Activating GtkWidget is deferred; use its native idle/main-context delivery.
	(*gtkWidget)(button).activate()
	pumpNativeUntil(func() bool {
		return len(receiver.events) > 0
	}, time.Second)
	if _, isClick := receiver.events[0].(component.ClickEvent); len(receiver.events) != 1 || !isClick {
		return fmt.Errorf("native button events = %v", receiver.events)
	}
	buttonView.ClearAction()
	return nil
}

func checkNativeTrayProtocol() error {
	receiver := &nativePortReceiver{}
	item, err := platform{}.NewTray(receiver)
	if err != nil {
		return err
	}
	tray := item.(*nativeTray)
	defer tray.Destroy()
	tray.Configure(ui.IconSource{}, "Port tray", "Native protocol")
	menu := platform{}.NewNativeMenu(nil, "").(*nativeMenu)
	defer objectUnref(menu.model)
	action := ui.Action{ID: "checked", Text: "Checked action", Enabled: true, Checked: true}
	menu.AddItem(action.ID, action.Text, action.Enabled, action.Checked, ui.Shortcut{}, ui.IconSource{}, "")
	tray.SetMenu(menu)
	tray.SetMenu(menu) // Reattaching the same model must retain it safely.
	destination := tray.bus.uniqueName()
	type result struct {
		reply *gVariant
		err   error
	}
	call := func(path, iface, method string, parameters *gVariant) (*gVariant, error) {
		done := make(chan result, 1)
		go func() {
			reply, err := callNativeBus(sessionBus(), destination, path, iface, method, parameters, "", 1500)
			done <- result{reply, err}
		}()
		var outcome result
		received := false
		pumpNativeUntil(func() bool {
			select {
			case outcome = <-done:
				received = true
				return true
			default:
				return false
			}
		}, 2*time.Second)
		if !received {
			outcome = <-done
		}
		return outcome.reply, outcome.err
	}
	reply, err := call(tray.itemPath, "org.freedesktop.DBus.Properties", "Get", variantTuple(variantString("org.kde.StatusNotifierItem"), variantString("Title")))
	if err != nil {
		return err
	}
	boxed := reply.childValue(0)
	value := boxed.variant()
	title := variantStringValue(value)
	value.unref()
	boxed.unref()
	reply.unref()
	if title != "Port tray" {
		return fmt.Errorf("D-Bus tray title = %q", title)
	}
	reply, err = call(tray.menuPath, "com.canonical.dbusmenu", "GetLayout", variantTuple(newGVariantInt32(0), newGVariantInt32(-1), variantStrings(nil)))
	if err != nil {
		return err
	}
	root := reply.childValue(1)
	children := root.childValue(2)
	count := gSize(children.nChildren())
	children.unref()
	root.unref()
	reply.unref()
	if count != 1 {
		return fmt.Errorf("D-Bus menu children = %d", count)
	}
	reply, err = call(tray.itemPath, "org.kde.StatusNotifierItem", "Activate", variantTuple(newGVariantInt32(0), newGVariantInt32(0)))
	if err != nil {
		return err
	}
	reply.unref()
	if activated := len(receiver.events); activated != 1 {
		return fmt.Errorf("D-Bus tray activation count = %d", activated)
	}
	reply, err = call(tray.menuPath, "com.canonical.dbusmenu", "Event", variantTuple(newGVariantInt32(1), variantString("clicked"), newGVariantInt32(0).newVariant(), newGVariantUint32(0)))
	if err != nil {
		return err
	}
	reply.unref()
	native := menu.actions.asActionMap().lookupAction(menu.names[action.ID])
	checked := native.state()
	defer checked.unref()
	if checked.isBoolean() {
		return fmt.Errorf("D-Bus menu click did not toggle native action")
	}
	return nil
}
