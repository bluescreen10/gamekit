//go:build darwin && cgo

package cocoa

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/internal/objc"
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

// notificationDelegate is the state of GKNotificationDelegate. An application
// that embeds GameKit can have its own delegate. This delegate keeps it as
// previous and lets it decide how to present notifications. It also gives it
// every response and forwards every other message to it.
type notificationDelegate struct {
	previous id
}

// notificationDelegateClass is GKNotificationDelegate.
var notificationDelegateClass = sync.OnceValue(func() id {
	var class id
	class = objc.DefineClass("GKNotificationDelegate", "NSObject", []string{"UNUserNotificationCenterDelegate"},
		objc.Method{Selector: "respondsToSelector:", Shape: "b:o", Function: func(self id, query uintptr) bool {
			previous := objc.Bound(self).(*notificationDelegate).previous
			return objc.SuperSendBO(self, objc.SuperclassOf(class), selectorRespondsToSelector, query) ||
				previous != 0 && (nsObject{previous}).respondsToSelector(sel(query))
		}},
		objc.Method{Selector: "forwardingTargetForSelector:", Shape: "o:o", Function: func(self id, query uintptr) uintptr {
			previous := objc.Bound(self).(*notificationDelegate).previous
			if previous != 0 && (nsObject{previous}).respondsToSelector(sel(query)) {
				return uintptr(previous)
			}
			return objc.SuperSendOO(self, objc.SuperclassOf(class), selForwardingTargetForSelector, query)
		}},
		objc.Method{Selector: "userNotificationCenter:willPresentNotification:withCompletionHandler:", Shape: "v:ooo", Function: func(self id, center, notification, completion uintptr) {
			name := selUserNotificationCenterWillPresentNotificationWithCompletionHandler
			previous := objc.Bound(self).(*notificationDelegate).previous
			if previous != 0 && (nsObject{previous}).respondsToSelector(name) {
				objc.SendVOOO(previous, name, center, notification, completion)
				return
			}
			objc.InvokeBlock(id(completion), unNotificationPresentationOptionBanner|
				unNotificationPresentationOptionList|unNotificationPresentationOptionSound)
		}},
		objc.Method{Selector: "userNotificationCenter:didReceiveNotificationResponse:withCompletionHandler:", Shape: "v:ooo", Function: func(self id, center, response, completion uintptr) {
			reportNotificationResponse(id(response))
			name := selUserNotificationCenterDidReceiveNotificationResponseWithCompletionHandler
			previous := objc.Bound(self).(*notificationDelegate).previous
			if previous != 0 && (nsObject{previous}).respondsToSelector(name) {
				objc.SendVOOO(previous, name, center, response, completion)
				return
			}
			objc.InvokeBlock(id(completion), 0)
		}},
	)
	return class
})

// reportNotificationResponse sends the activation of a response to the
// receiver, on the main thread. A dismissal is not an activation.
func reportNotificationResponse(response id) {
	request := id(objc.SendO(id(objc.SendO(response, selNotification)), selRequest))
	identifier := nsString{nsObject{id(objc.SendO(request, selIdentifier))}}.goString()
	action := nsString{nsObject{id(objc.SendO(response, selActionIdentifier))}}
	if action.isEqualToString(constantString("UNNotificationDismissActionIdentifier")) {
		return
	}
	activation := ui.NotificationActivation{NotificationID: identifier}
	if !action.isEqualToString(constantString("UNNotificationDefaultActionIdentifier")) {
		activation.ActionID = action.goString()
	}
	if (nsObject{response}).isKindOfClass(classUNTextInputNotificationResponse) {
		activation.ReplyText = nsString{nsObject{id(objc.SendO(response, selUserText))}}.goString()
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
	center := id(objc.SendO(classUNUserNotificationCenter, selCurrentNotificationCenter))
	notifications.Lock()
	defer notifications.Unlock()
	if notifications.delegate == 0 {
		delegate := newObject(notificationDelegateClass())
		previous := id(objc.SendO(center, selDelegate))
		if previous != 0 {
			(nsObject{previous}).retain()
		}
		objc.Bind(delegate, &notificationDelegate{previous: previous})
		objc.SendVO(center, selSetDelegate, uintptr(delegate))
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
	defer objc.AutoreleasePool()()
	bundle := id(objc.SendO(classNSBundle, selMainBundle))
	identifier := nsString{nsObject{id(objc.SendO(bundle, selBundleIdentifier))}}
	path := nsString{nsObject{id(objc.SendO(bundle, selBundlePath))}}
	if identifier.isNil() || identifier.length() == 0 || !objc.SendBO(path.id, selHasSuffix,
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
	description := nsString{nsObject{id(objc.SendO(err, selLocalizedDescription))}}.goString()
	return notificationResult{status: -1, err: errors.New("ui/cocoa: " + description)}
}

// authorizationOf returns the authorization of UNNotificationSettings.
func authorizationOf(settings id) ui.NotificationAuthorization {
	switch objc.SendO(settings, selAuthorizationStatus) {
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
	block := objc.NewBlock(true, func(settings, _, _ uintptr) {
		done(notificationResult{status: int(authorizationOf(id(settings)))})
	})
	objc.SendVO(center, selGetNotificationSettingsWithCompletionHandler, uintptr(block))
	objc.ReleaseBlock(block)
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
		block := objc.NewBlock(true, func(_, err, _ uintptr) {
			if err != 0 {
				done(errorResult(id(err)))
				return
			}
			getNotificationSettings(center, done)
		})
		objc.SendVOO(center, selRequestAuthorizationWithOptionsCompletionHandler,
			unAuthorizationOptionAlert|unAuthorizationOptionSound|unAuthorizationOptionBadge, uintptr(block))
		objc.ReleaseBlock(block)
	})
	return ui.NotificationAuthorization(result.status), err
}

// SendNotification sends a notification, or schedules it for its delivery
// time. A notification with actions and no category gets a category of its
// own. attachment is the path of the image of the notification.
func (platform) SendNotification(ctx context.Context, n ui.Notification, attachment string) error {
	defer objc.AutoreleasePool()()
	center := notificationCenter()
	content := newObject(classUNMutableNotificationContent)
	(nsObject{content}).autorelease()
	objc.SendVO(content, selSetTitle, uintptr(newString(n.Title).id))
	objc.SendVO(content, selSetSubtitle, uintptr(newString(n.Subtitle).id))
	objc.SendVO(content, selSetBody, uintptr(newString(n.Body).id))
	objc.SendVO(content, selSetThreadIdentifier, uintptr(newString(n.ThreadID).id))
	if n.Sound {
		objc.SendVO(content, selSetSound, objc.SendO(classUNNotificationSound, selDefaultSound))
	}
	if attachment != "" {
		file := objc.SendOOOOO(classUNNotificationAttachment,
			selAttachmentWithIdentifierURLOptionsError, uintptr(newString("icon").id),
			uintptr(fileURLWithPath(attachment).id), 0, 0)
		if file != 0 {
			objc.SendVO(content, selSetAttachments, uintptr(newArray(id(file)).id))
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
		objc.SendVO(content, selSetCategoryIdentifier, uintptr(newString(category).id))
	}
	var trigger uintptr
	if !n.Delivery.IsZero() {
		if delay := time.Until(n.Delivery).Seconds(); delay > 0 {
			trigger = objc.SendODO(classUNTimeIntervalNotificationTrigger,
				selTriggerWithTimeIntervalRepeats, max(1, delay), 0)
		}
	}
	request := objc.SendOOOO(classUNNotificationRequest, selRequestWithIdentifierContentTrigger,
		uintptr(newString(n.ID).id), uintptr(content), trigger)
	_, err := await(ctx, func(done func(notificationResult)) {
		block := objc.NewBlock(true, func(err, _, _ uintptr) {
			done(errorResult(id(err)))
		})
		objc.SendVOO(center, selAddNotificationRequestWithCompletionHandler, request, uintptr(block))
		objc.ReleaseBlock(block)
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
			objects[i] = id(objc.SendOOOOOO(classUNTextInputNotificationAction,
				selActionWithIdentifierTitleOptionsTextInputButtonTitleTextInputPlaceholder,
				identifier, title, options, title, uintptr(newString("").id)))
		} else {
			objects[i] = id(objc.SendOOOO(classUNNotificationAction,
				selActionWithIdentifierTitleOptions, identifier, title, options))
		}
	}
	value := id(objc.SendOOOOO(classUNNotificationCategory,
		selCategoryWithIdentifierActionsIntentIdentifiersOptions, uintptr(newString(category).id),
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
	set := objc.SendOO(classNSSet, selSetWithArray, uintptr(newArray(all...).id))
	objc.SendVO(center, selSetNotificationCategories, set)
}

// requestIdentifiers gives done the identifiers of an array of requests, or
// of notifications when isDelivered is true.
func requestIdentifiers(array id, isDelivered bool, done func(notificationResult)) {
	var ids []string
	for _, object := range (nsArray{nsObject{array}}).objects() {
		request := object
		if isDelivered {
			request = id(objc.SendO(object, selRequest))
		}
		ids = append(ids, nsString{nsObject{id(objc.SendO(request, selIdentifier))}}.goString())
	}
	done(notificationResult{ids: ids})
}

// PendingNotifications returns the notifications that wait for their
// delivery time.
func (platform) PendingNotifications(ctx context.Context) ([]string, error) {
	center := notificationCenter()
	result, err := await(ctx, func(done func(notificationResult)) {
		block := objc.NewBlock(true, func(requests, _, _ uintptr) {
			requestIdentifiers(id(requests), false, done)
		})
		objc.SendVO(center, selGetPendingNotificationRequestsWithCompletionHandler, uintptr(block))
		objc.ReleaseBlock(block)
	})
	return result.ids, err
}

// DeliveredNotifications returns the notifications in the notification
// center.
func (platform) DeliveredNotifications(ctx context.Context) ([]string, error) {
	center := notificationCenter()
	result, err := await(ctx, func(done func(notificationResult)) {
		block := objc.NewBlock(true, func(delivered, _, _ uintptr) {
			requestIdentifiers(id(delivered), true, done)
		})
		objc.SendVO(center, selGetDeliveredNotificationsWithCompletionHandler, uintptr(block))
		objc.ReleaseBlock(block)
	})
	return result.ids, err
}

// WithdrawNotifications removes notifications from the notification center
// and cancels the ones that wait for their delivery time.
func (platform) WithdrawNotifications(ids []string) {
	defer objc.AutoreleasePool()()
	center := notificationCenter()
	identifiers := newStringArray(ids)
	objc.SendVO(center, selRemovePendingNotificationRequestsWithIdentifiers, uintptr(identifiers.id))
	objc.SendVO(center, selRemoveDeliveredNotificationsWithIdentifiers, uintptr(identifiers.id))
}

// SetBadge sets the badge of the Dock icon. An empty badge removes it. The
// badge does not need the permission of the user.
func (platform) SetBadge(badge string) {
	defer objc.AutoreleasePool()()
	dockTile := id(objc.SendO(sharedApplication().id, selDockTile))
	var label uintptr
	if badge != "" {
		label = uintptr(newString(badge).id)
	}
	objc.SendVO(dockTile, selSetBadgeLabel, label)
}
