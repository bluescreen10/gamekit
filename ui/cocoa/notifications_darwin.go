//go:build darwin && cgo

package cocoa

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// errNotBundled wraps ErrNotSupported for unbundled processes.
var errNotBundled = errors.Join(ui.ErrNotSupported,
	errors.New("ui/cocoa: notifications require an application bundle with a bundle identifier"))

// The values of UNAuthorizationStatus, UNAuthorizationOptions,
// UNNotificationPresentationOptions and UNNotificationActionOptions.
const (
	unAuthorizationStatusDenied      = 1
	unAuthorizationStatusAuthorized  = 2
	unAuthorizationStatusProvisional = 3

	unAuthorizationOptionBadge = 1 << 0
	unAuthorizationOptionSound = 1 << 1
	unAuthorizationOptionAlert = 1 << 2

	unNotificationPresentationOptionSound  = 1 << 1
	unNotificationPresentationOptionList   = 1 << 3
	unNotificationPresentationOptionBanner = 1 << 4

	unNotificationActionOptionDestructive = 1 << 1
	unNotificationActionOptionForeground  = 1 << 2
)

// notifications holds the state of the notification center: the receiver of
// activations, the delegate, and the categories that notifications made.
var notifications struct {
	sync.Mutex
	receiver   component.EventReceiver
	delegate   id
	categories map[string]id
}

// notificationDelegate is the state of GKNotificationDelegate. An
// application that embeds GameKit can have its own delegate: this delegate
// keeps it as previous, lets it decide how to present notifications, gives
// it every response, and forwards every other message to it.
type notificationDelegate struct {
	previous id
}

// notificationDelegateClass is GKNotificationDelegate.
var notificationDelegateClass = sync.OnceValue(func() id {
	var class id
	class = defineClass("GKNotificationDelegate", "NSObject", []string{"UNUserNotificationCenterDelegate"},
		method{"respondsToSelector:", "b:o", func(self id, query uintptr) bool {
			previous := boundObject(self).(*notificationDelegate).previous
			return superSendBO(self, superclassOf(class), selectorRespondsToSelector, query) ||
				previous != 0 && (nsObject{previous}).respondsToSelector(sel(query))
		}},
		method{"forwardingTargetForSelector:", "o:o", func(self id, query uintptr) uintptr {
			previous := boundObject(self).(*notificationDelegate).previous
			if previous != 0 && (nsObject{previous}).respondsToSelector(sel(query)) {
				return uintptr(previous)
			}
			return superSendOO(self, superclassOf(class), selector("forwardingTargetForSelector:"), query)
		}},
		method{"userNotificationCenter:willPresentNotification:withCompletionHandler:", "v:ooo",
			func(self id, center, notification, completion uintptr) {
				name := selector("userNotificationCenter:willPresentNotification:withCompletionHandler:")
				previous := boundObject(self).(*notificationDelegate).previous
				if previous != 0 && (nsObject{previous}).respondsToSelector(name) {
					sendVOOO(previous, name, center, notification, completion)
					return
				}
				invokeBlock(id(completion), unNotificationPresentationOptionBanner|
					unNotificationPresentationOptionList|unNotificationPresentationOptionSound)
			}},
		method{"userNotificationCenter:didReceiveNotificationResponse:withCompletionHandler:", "v:ooo",
			func(self id, center, response, completion uintptr) {
				reportNotificationResponse(id(response))
				name := selector("userNotificationCenter:didReceiveNotificationResponse:withCompletionHandler:")
				previous := boundObject(self).(*notificationDelegate).previous
				if previous != 0 && (nsObject{previous}).respondsToSelector(name) {
					sendVOOO(previous, name, center, response, completion)
					return
				}
				invokeBlock(id(completion), 0)
			}},
	)
	return class
})

// reportNotificationResponse sends the activation of a response to the
// receiver, on the main thread. A dismissal is not an activation.
func reportNotificationResponse(response id) {
	request := id(sendO(id(sendO(response, selector("notification"))), selector("request")))
	identifier := nsString{nsObject{id(sendO(request, selector("identifier")))}}.goString()
	action := nsString{nsObject{id(sendO(response, selector("actionIdentifier")))}}
	if action.isEqualToString(constantString("UNNotificationDismissActionIdentifier")) {
		return
	}
	activation := ui.NotificationActivation{NotificationID: identifier}
	if !action.isEqualToString(constantString("UNNotificationDefaultActionIdentifier")) {
		activation.ActionID = action.goString()
	}
	if (nsObject{response}).isKindOfClass(classNamed("UNTextInputNotificationResponse")) {
		activation.ReplyText = nsString{nsObject{id(sendO(response, selector("userText")))}}.goString()
	}
	dispatchMain(func() {
		notifications.Lock()
		receiver := notifications.receiver
		notifications.Unlock()
		component.Send(receiver, component.NotificationEvent{Activation: activation})
	})
}

// notificationCenter returns the current notification center. The first
// call makes GKNotificationDelegate its delegate.
func notificationCenter() id {
	center := id(sendO(classNamed("UNUserNotificationCenter"), selector("currentNotificationCenter")))
	notifications.Lock()
	defer notifications.Unlock()
	if notifications.delegate == 0 {
		delegate := newObject(notificationDelegateClass())
		previous := id(sendO(center, selector("delegate")))
		if previous != 0 {
			(nsObject{previous}).retain()
		}
		bindObject(delegate, &notificationDelegate{previous: previous})
		sendVO(center, selector("setDelegate:"), uintptr(delegate))
		notifications.delegate = delegate
		notifications.categories = map[string]id{}
	}
	return center
}

// SetNotificationReceiver sets the receiver of the activations of
// notifications.
func (platform) SetNotificationReceiver(receiver component.EventReceiver) {
	notifications.Lock()
	notifications.receiver = receiver
	notifications.Unlock()
	if (platform{}).CheckNotifications() == nil {
		notificationCenter()
	}
}

// CheckNotifications returns errNotBundled when the process is not an
// application bundle with an identifier. UNUserNotificationCenter needs one.
func (platform) CheckNotifications() error {
	defer autoreleasePool()()
	bundle := id(sendO(classNamed("NSBundle"), selector("mainBundle")))
	identifier := nsString{nsObject{id(sendO(bundle, selector("bundleIdentifier")))}}
	path := nsString{nsObject{id(sendO(bundle, selector("bundlePath")))}}
	if identifier.isNil() || identifier.length() == 0 || !sendBO(path.id, selector("hasSuffix:"),
		uintptr(newString(".app").id)) {
		return errNotBundled
	}
	return nil
}

// notificationResult is the completion of an asynchronous notification call.
type notificationResult struct {
	status int
	ids    []string
	err    error
}

// await starts an asynchronous call and waits for its result or ctx. The call
// gives its result to done, on any thread.
func await(ctx context.Context, start func(done func(notificationResult))) (notificationResult, error) {
	// The buffer keeps a result that comes after ctx ends from blocking.
	results := make(chan notificationResult, 1)
	start(func(result notificationResult) {
		results <- result
	})
	select {
	case result := <-results:
		return result, result.err
	case <-ctx.Done():
		return notificationResult{}, ctx.Err()
	}
}

// errorResult returns the result of an NSError, or an empty result for nil.
func errorResult(err id) notificationResult {
	if err == 0 {
		return notificationResult{}
	}
	description := nsString{nsObject{id(sendO(err, selector("localizedDescription")))}}.goString()
	return notificationResult{status: -1, err: errors.New("ui/cocoa: " + description)}
}

// authorizationOf returns the authorization of UNNotificationSettings.
func authorizationOf(settings id) ui.NotificationAuthorization {
	switch sendO(settings, selector("authorizationStatus")) {
	case unAuthorizationStatusDenied:
		return ui.NotificationDenied
	case unAuthorizationStatusAuthorized:
		return ui.NotificationAuthorized
	case unAuthorizationStatusProvisional:
		return ui.NotificationProvisional
	}
	return ui.NotificationNotDetermined
}

// getNotificationSettings gives the authorization of the application to
// done.
func getNotificationSettings(center id, done func(notificationResult)) {
	block := newBlock(true, func(settings, _, _ uintptr) {
		done(notificationResult{status: int(authorizationOf(id(settings)))})
	})
	sendVO(center, selector("getNotificationSettingsWithCompletionHandler:"), uintptr(block))
	releaseBlock(block)
}

// NotificationAuthorization returns the authorization of the notifications
// of the application.
func (platform) NotificationAuthorization(ctx context.Context) (ui.NotificationAuthorization, error) {
	center := notificationCenter()
	result, err := await(ctx, func(done func(notificationResult)) {
		getNotificationSettings(center, done)
	})
	return ui.NotificationAuthorization(result.status), err
}

// RequestNotificationAuthorization asks the user to allow notifications the
// first time, and returns the authorization.
func (platform) RequestNotificationAuthorization(ctx context.Context) (ui.NotificationAuthorization, error) {
	center := notificationCenter()
	result, err := await(ctx, func(done func(notificationResult)) {
		block := newBlock(true, func(_, err, _ uintptr) {
			if err != 0 {
				done(errorResult(id(err)))
				return
			}
			getNotificationSettings(center, done)
		})
		sendVOO(center, selector("requestAuthorizationWithOptions:completionHandler:"),
			unAuthorizationOptionAlert|unAuthorizationOptionSound|unAuthorizationOptionBadge, uintptr(block))
		releaseBlock(block)
	})
	return ui.NotificationAuthorization(result.status), err
}

// SendNotification sends a notification, or schedules it for its delivery
// time. A notification with actions and no category gets a category of its
// own. attachment is the path of the image of the notification.
func (platform) SendNotification(ctx context.Context, n ui.Notification, attachment string) error {
	defer autoreleasePool()()
	center := notificationCenter()
	content := newObject(classNamed("UNMutableNotificationContent"))
	(nsObject{content}).autorelease()
	sendVO(content, selector("setTitle:"), uintptr(newString(n.Title).id))
	sendVO(content, selector("setSubtitle:"), uintptr(newString(n.Subtitle).id))
	sendVO(content, selector("setBody:"), uintptr(newString(n.Body).id))
	sendVO(content, selector("setThreadIdentifier:"), uintptr(newString(n.ThreadID).id))
	if n.Sound {
		sendVO(content, selector("setSound:"), sendO(classNamed("UNNotificationSound"), selector("defaultSound")))
	}
	if attachment != "" {
		file := sendOOOOO(classNamed("UNNotificationAttachment"),
			selector("attachmentWithIdentifier:URL:options:error:"), uintptr(newString("icon").id),
			uintptr(fileURLWithPath(attachment).id), 0, 0)
		if file != 0 {
			sendVO(content, selector("setAttachments:"), uintptr(newArray(id(file)).id))
		}
	}
	category := n.Category
	if category == "" && len(n.Actions) > 0 {
		category = "gamekit." + n.ID
	}
	if len(n.Actions) > 0 {
		setNotificationCategory(center, category, n.Actions)
	}
	if category != "" {
		sendVO(content, selector("setCategoryIdentifier:"), uintptr(newString(category).id))
	}
	var trigger uintptr
	if !n.Delivery.IsZero() {
		if delay := time.Until(n.Delivery).Seconds(); delay > 0 {
			trigger = sendODO(classNamed("UNTimeIntervalNotificationTrigger"),
				selector("triggerWithTimeInterval:repeats:"), max(1, delay), 0)
		}
	}
	request := sendOOOO(classNamed("UNNotificationRequest"), selector("requestWithIdentifier:content:trigger:"),
		uintptr(newString(n.ID).id), uintptr(content), trigger)
	_, err := await(ctx, func(done func(notificationResult)) {
		block := newBlock(true, func(err, _, _ uintptr) {
			done(errorResult(id(err)))
		})
		sendVOO(center, selector("addNotificationRequest:withCompletionHandler:"), request, uintptr(block))
		releaseBlock(block)
	})
	return err
}

// setNotificationCategory makes the category of the actions of a
// notification, and gives the notification center every category.
func setNotificationCategory(center id, category string, actions []ui.NotificationAction) {
	objects := make([]id, len(actions))
	for i, action := range actions {
		options := uintptr(unNotificationActionOptionForeground)
		if action.Destructive {
			options |= unNotificationActionOptionDestructive
		}
		identifier, title := uintptr(newString(action.ID).id), uintptr(newString(action.Text).id)
		if action.TextInput {
			objects[i] = id(sendOOOOOO(classNamed("UNTextInputNotificationAction"),
				selector("actionWithIdentifier:title:options:textInputButtonTitle:textInputPlaceholder:"),
				identifier, title, options, title, uintptr(newString("").id)))
		} else {
			objects[i] = id(sendOOOO(classNamed("UNNotificationAction"),
				selector("actionWithIdentifier:title:options:"), identifier, title, options))
		}
	}
	value := id(sendOOOOO(classNamed("UNNotificationCategory"),
		selector("categoryWithIdentifier:actions:intentIdentifiers:options:"), uintptr(newString(category).id),
		uintptr(newArray(objects...).id), uintptr(newArray().id), 0))
	notifications.Lock()
	if old, ok := notifications.categories[category]; ok {
		(nsObject{old}).release()
	}
	(nsObject{value}).retain()
	notifications.categories[category] = value
	all := make([]id, 0, len(notifications.categories))
	for _, each := range notifications.categories {
		all = append(all, each)
	}
	notifications.Unlock()
	set := sendOO(classNamed("NSSet"), selector("setWithArray:"), uintptr(newArray(all...).id))
	sendVO(center, selector("setNotificationCategories:"), set)
}

// requestIdentifiers gives done the identifiers of an array of requests, or
// of notifications when isDelivered is true.
func requestIdentifiers(array id, isDelivered bool, done func(notificationResult)) {
	var ids []string
	for _, object := range (nsArray{nsObject{array}}).objects() {
		request := object
		if isDelivered {
			request = id(sendO(object, selector("request")))
		}
		ids = append(ids, nsString{nsObject{id(sendO(request, selector("identifier")))}}.goString())
	}
	done(notificationResult{ids: ids})
}

// PendingNotifications returns the notifications that wait for their
// delivery time.
func (platform) PendingNotifications(ctx context.Context) ([]string, error) {
	center := notificationCenter()
	result, err := await(ctx, func(done func(notificationResult)) {
		block := newBlock(true, func(requests, _, _ uintptr) {
			requestIdentifiers(id(requests), false, done)
		})
		sendVO(center, selector("getPendingNotificationRequestsWithCompletionHandler:"), uintptr(block))
		releaseBlock(block)
	})
	return result.ids, err
}

// DeliveredNotifications returns the notifications in the notification
// center.
func (platform) DeliveredNotifications(ctx context.Context) ([]string, error) {
	center := notificationCenter()
	result, err := await(ctx, func(done func(notificationResult)) {
		block := newBlock(true, func(delivered, _, _ uintptr) {
			requestIdentifiers(id(delivered), true, done)
		})
		sendVO(center, selector("getDeliveredNotificationsWithCompletionHandler:"), uintptr(block))
		releaseBlock(block)
	})
	return result.ids, err
}

// WithdrawNotifications removes notifications from the notification center
// and cancels the ones that wait for their delivery time.
func (platform) WithdrawNotifications(ids []string) {
	defer autoreleasePool()()
	center := notificationCenter()
	identifiers := newStringArray(ids)
	sendVO(center, selector("removePendingNotificationRequestsWithIdentifiers:"), uintptr(identifiers.id))
	sendVO(center, selector("removeDeliveredNotificationsWithIdentifiers:"), uintptr(identifiers.id))
}

// SetBadge sets the badge of the Dock icon. An empty badge removes it. The
// badge does not need the permission of the user.
func (platform) SetBadge(badge string) {
	defer autoreleasePool()()
	dockTile := id(sendO(sharedApplication().id, selector("dockTile")))
	var label uintptr
	if badge != "" {
		label = uintptr(newString(badge).id)
	}
	sendVO(dockTile, selector("setBadgeLabel:"), label)
}
