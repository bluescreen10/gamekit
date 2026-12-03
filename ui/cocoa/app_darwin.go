//go:build darwin && cgo

package cocoa

import (
	"sync"

	"github.com/bluescreen10/gamekit/internal/objc"
	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// appReceiver gets the events of the application.
var appReceiver component.EventReceiver

// appObserver is the GKAppObserver of the application, or 0.
var appObserver id

// appObserverClass is GKAppObserver, the delegate of the application. It
// reports reopen and quit requests. It also observes the activation, the
// preferences and the devices. An application that embeds the package can have
// its own delegate. The observer keeps that delegate and forwards to it every
// message of a delegate, such as application:openURLs:.
var appObserverClass = sync.OnceValue(func() id {
	previous := func(self id) nsObject {
		object, _ := objc.Bound(self).(id)
		return nsObject{object}
	}
	return objc.DefineClass("GKAppObserver", "NSObject", []string{"NSApplicationDelegate"},
		objc.Method{Selector: "respondsToSelector:", Shape: "b:o", Function: func(self id, name uintptr) bool {
			return objc.SuperSendBO(self, classNSObject, selRespondsToSelector, name) ||
				previous(self).respondsToSelector(sel(name))
		}},
		objc.Method{Selector: "forwardingTargetForSelector:", Shape: "o:o", Function: func(self id, name uintptr) uintptr {
			if delegate := previous(self); delegate.respondsToSelector(sel(name)) {
				return uintptr(delegate.id)
			}
			return objc.SuperSendOO(self, classNSObject, selForwardingTargetForSelector, name)
		}},
		objc.Method{Selector: "active:", Shape: "v:o", Function: func(id, uintptr) {
			component.Send(appReceiver, component.AppActivationEvent{Active: true})
		}},
		objc.Method{Selector: "inactive:", Shape: "v:o", Function: func(id, uintptr) {
			component.Send(appReceiver, component.AppActivationEvent{Active: false})
		}},
		objc.Method{Selector: "preferences:", Shape: "v:o", Function: func(id, uintptr) {
			component.Send(appReceiver, component.PreferencesEvent{})
		}},
		objc.Method{Selector: "device:", Shape: "v:o", Function: func(_ id, notification uintptr) {
			name := nsString{nsObject{id(objc.SendO(id(notification), selName))}}
			device := id(objc.SendO(id(notification), selObject))
			event := ui.DeviceChangeEvent{Kind: ui.DeviceGamepad, DeviceID: int(objc.SendO(device, selHash) & 0x7fffffff)}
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
			event.Name = nsString{nsObject{id(objc.SendO(device, selVendorName))}}.goString()
			if event.Name == "" {
				event.Name = fallback
			}
			component.Send(appReceiver, event)
		}},
		objc.Method{Selector: "applicationShouldHandleReopen:hasVisibleWindows:", Shape: "b:oo", Function: func(self id, app, flag uintptr) bool {
			component.Send(appReceiver, component.ReopenEvent{})
			name := selApplicationShouldHandleReopenHasVisibleWindows
			if delegate := previous(self); delegate.respondsToSelector(name) {
				return objc.SendBOO(delegate.id, name, app, flag&0xff)
			}
			return true
		}},
		objc.Method{Selector: "applicationShouldTerminate:", Shape: "o:o", Function: func(self id, app uintptr) uintptr {
			const (
				nsTerminateCancel = 0
				nsTerminateNow    = 1
			)
			if appReceiver != nil && !component.Ask(appReceiver, component.QuitRequest{}) {
				return nsTerminateCancel
			}
			name := selApplicationShouldTerminate
			if delegate := previous(self); delegate.respondsToSelector(name) {
				return objc.SendOO(delegate.id, name, app)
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
	defer objc.AutoreleasePool()()
	appObserver = newObject(appObserverClass())
	observe := func(center id, handler string, names ...string) {
		for _, name := range names {
			objc.SendVOOOO(center, selAddObserverSelectorNameObject, uintptr(appObserver),
				uintptr(objc.Selector(handler)), uintptr(constantString(name).id), 0)
		}
	}
	center := defaultNotificationCenter()
	observe(center, "active:", "NSApplicationDidBecomeActiveNotification")
	observe(center, "inactive:", "NSApplicationDidResignActiveNotification")
	observe(center, "preferences:", "NSSystemColorsDidChangeNotification", "NSCurrentLocaleDidChangeNotification",
		"NSApplicationDidChangeScreenParametersNotification")
	workspace := id(objc.SendO(classNSWorkspace, selSharedWorkspace))
	observe(id(objc.SendO(workspace, selNotificationCenter)), "preferences:",
		"NSWorkspaceAccessibilityDisplayOptionsDidChangeNotification")
	objc.SendVOOOO(id(objc.SendO(classNSDistributedNotificationCenter, selDefaultCenter)),
		selAddObserverSelectorNameObject, uintptr(appObserver), uintptr(selPreferences),
		uintptr(newString("AppleInterfaceThemeChangedNotification").id), 0)
	observe(center, "device:", "GCKeyboardDidConnectNotification", "GCKeyboardDidDisconnectNotification",
		"GCMouseDidConnectNotification", "GCMouseDidDisconnectNotification", "GCControllerDidConnectNotification",
		"GCControllerDidDisconnectNotification")
	app := sharedApplication()
	if delegate := id(objc.SendO(app.id, selDelegate)); delegate != appObserver {
		(nsObject{delegate}).retain()
		objc.Bind(appObserver, delegate)
		// The application asks the delegate which messages it handles when
		// the delegate is set, so the observer keeps the previous delegate
		// first.
		objc.SendVO(app.id, selSetDelegate, uintptr(appObserver))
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
