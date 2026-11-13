//go:build darwin && cgo

package cocoa

import (
	"sync"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// appReceiver gets the events of the application.
var appReceiver component.EventReceiver

// appObserver is the GKAppObserver of the application, or 0.
var appObserver id

// appObserverClass is GKAppObserver, the delegate of the application, which
// reports reopen and quit requests and observes the activation, the
// preferences and the devices. An application that embeds the package can
// have its own delegate: the observer keeps it, and forwards to it every
// message of a delegate, such as application:openURLs:.
var appObserverClass = sync.OnceValue(func() id {
	previous := func(self id) nsObject {
		object, _ := boundObject(self).(id)
		return nsObject{object}
	}
	return defineClass("GKAppObserver", "NSObject", []string{"NSApplicationDelegate"},
		method{"respondsToSelector:", "b:o", func(self id, name uintptr) bool {
			return superSendBO(self, classNamed("NSObject"), selector("respondsToSelector:"), name) ||
				previous(self).respondsToSelector(sel(name))
		}},
		method{"forwardingTargetForSelector:", "o:o", func(self id, name uintptr) uintptr {
			if delegate := previous(self); delegate.respondsToSelector(sel(name)) {
				return uintptr(delegate.id)
			}
			return superSendOO(self, classNamed("NSObject"), selector("forwardingTargetForSelector:"), name)
		}},
		method{"active:", "v:o", func(id, uintptr) {
			component.Send(appReceiver, component.AppActivationEvent{Active: true})
		}},
		method{"inactive:", "v:o", func(id, uintptr) {
			component.Send(appReceiver, component.AppActivationEvent{Active: false})
		}},
		method{"preferences:", "v:o", func(id, uintptr) {
			component.Send(appReceiver, component.PreferencesEvent{})
		}},
		method{"device:", "v:o", func(_ id, notification uintptr) {
			name := nsString{nsObject{id(sendO(id(notification), selector("name")))}}
			device := id(sendO(id(notification), selector("object")))
			event := ui.DeviceChangeEvent{Kind: ui.DeviceGamepad, DeviceID: int(sendO(device, selector("hash")) & 0x7fffffff)}
			fallback := "Controller"
			switch {
			case name.isEqualToString(constantString("GCKeyboardDidConnectNotification")):
				event.Kind, event.Connected, fallback = ui.DeviceKeyboard, true, "Keyboard"
			case name.isEqualToString(constantString("GCKeyboardDidDisconnectNotification")):
				event.Kind, fallback = ui.DeviceKeyboard, "Keyboard"
			case name.isEqualToString(constantString("GCMouseDidConnectNotification")):
				event.Kind, event.Connected, fallback = ui.DevicePointer, true, "Mouse"
			case name.isEqualToString(constantString("GCMouseDidDisconnectNotification")):
				event.Kind, fallback = ui.DevicePointer, "Mouse"
			default:
				event.Connected = name.isEqualToString(constantString("GCControllerDidConnectNotification"))
			}
			event.Name = nsString{nsObject{id(sendO(device, selector("vendorName")))}}.goString()
			if event.Name == "" {
				event.Name = fallback
			}
			component.Send(appReceiver, event)
		}},
		method{"applicationShouldHandleReopen:hasVisibleWindows:", "b:oo", func(self id, app, flag uintptr) bool {
			component.Send(appReceiver, component.ReopenEvent{})
			name := selector("applicationShouldHandleReopen:hasVisibleWindows:")
			if delegate := previous(self); delegate.respondsToSelector(name) {
				return sendBOO(delegate.id, name, app, flag&0xff)
			}
			return true
		}},
		method{"applicationShouldTerminate:", "o:o", func(self id, app uintptr) uintptr {
			const (
				nsTerminateCancel = 0
				nsTerminateNow    = 1
			)
			if appReceiver != nil && !component.Ask(appReceiver, component.QuitRequest{}) {
				return nsTerminateCancel
			}
			name := selector("applicationShouldTerminate:")
			if delegate := previous(self); delegate.respondsToSelector(name) {
				return sendOO(delegate.id, name, app)
			}
			return nsTerminateNow
		}},
	)
})

// SetAppReceiver gives the events of the application to a receiver.
func (platform) SetAppReceiver(receiver component.EventReceiver) {
	appReceiver = receiver
	if appObserver != 0 {
		return
	}
	defer autoreleasePool()()
	appObserver = newObject(appObserverClass())
	observe := func(center id, handler string, names ...string) {
		for _, name := range names {
			sendVOOOO(center, selector("addObserver:selector:name:object:"), uintptr(appObserver),
				uintptr(selector(handler)), uintptr(constantString(name).id), 0)
		}
	}
	center := defaultNotificationCenter()
	observe(center, "active:", "NSApplicationDidBecomeActiveNotification")
	observe(center, "inactive:", "NSApplicationDidResignActiveNotification")
	observe(center, "preferences:", "NSSystemColorsDidChangeNotification", "NSCurrentLocaleDidChangeNotification",
		"NSApplicationDidChangeScreenParametersNotification")
	workspace := id(sendO(classNamed("NSWorkspace"), selector("sharedWorkspace")))
	observe(id(sendO(workspace, selector("notificationCenter"))), "preferences:",
		"NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification")
	sendVOOOO(id(sendO(classNamed("NSDistributedNotificationCenter"), selector("defaultCenter"))),
		selector("addObserver:selector:name:object:"), uintptr(appObserver), uintptr(selector("preferences:")),
		uintptr(newString("AppleInterfaceThemeChangedNotification").id), 0)
	observe(center, "device:", "GCKeyboardDidConnectNotification", "GCKeyboardDidDisconnectNotification",
		"GCMouseDidConnectNotification", "GCMouseDidDisconnectNotification", "GCControllerDidConnectNotification",
		"GCControllerDidDisconnectNotification")
	app := sharedApplication()
	if delegate := id(sendO(app.id, selector("delegate"))); delegate != appObserver {
		(nsObject{delegate}).retain()
		bindObject(appObserver, delegate)
		// The application asks the delegate which messages it handles when
		// the delegate is set, so the observer keeps the previous delegate
		// first.
		sendVO(app.id, selector("setDelegate:"), uintptr(appObserver))
	}
}

// ReportsReopen returns true. AppKit reports a reopen when the user clicks
// the Dock icon of the running application.
func (platform) ReportsReopen() bool {
	return true
}

// ReportsQuitRequests returns true. AppKit asks the application before it
// quits.
func (platform) ReportsQuitRequests() bool {
	return true
}
