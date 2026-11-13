//go:build linux && cgo

package gtk

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

const notificationBusName = "org.freedesktop.Notifications"
const notificationObjectPath = "/org/freedesktop/Notifications"

type deliveredNotification struct {
	server      uint32
	replyAction string
}

type pendingNotification struct {
	notification ui.Notification
	attachment   string
	timer        cUint
}

var nativeNotifications = struct {
	sync.Mutex
	once            sync.Once
	delivered       map[string]deliveredNotification
	pending         map[string]*pendingNotification
	replyCapability int
}{
	delivered:       make(map[string]deliveredNotification),
	pending:         make(map[string]*pendingNotification),
	replyCapability: -1,
}

// errNotBundled wraps ErrNotSupported when no notification service runs.
var errNotBundled = errors.Join(ui.ErrNotSupported,
	errors.New("ui/gtk: notifications require the freedesktop notification service"))

// notificationReceiver gets the activations of notifications.
var notificationReceiver component.EventReceiver

// SetNotificationReceiver sets the receiver of the activations of
// notifications, and subscribes to the signals of the notification service.
func (platform) SetNotificationReceiver(receiver component.EventReceiver) {
	notificationReceiver = receiver
	nativeNotifications.once.Do(func() {
		bus := sessionBus()
		if bus == nil {
			return
		}
		for _, signal := range []string{"ActionInvoked", "NotificationClosed", "NotificationReplied"} {
			gDBusConnectionSignalSubscribe(bus, stringPointer(notificationBusName), stringPointer(notificationBusName),
				stringPointer(signal), stringPointer(notificationObjectPath), nil, 0, gtkDBusSignalCallback(),
				newNativeCallback(func(signal string, parameters *gVariant) {
					handleNotificationSignal(signal, parameters)
				}), gtkDestroyCallback())
		}
	})
}

// CheckNotifications returns errNotBundled when no notification service owns
// its name on the session bus.
func (platform) CheckNotifications() error {
	bus := sessionBus()
	if bus == nil {
		return errNotBundled
	}
	reply, err := callNativeBus(bus, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "NameHasOwner",
		variantTuple(variantString(notificationBusName)), "(b)", 2000)
	if err != nil {
		return errNotBundled
	}
	defer reply.unref()
	owned := reply.childValue(0)
	defer owned.unref()
	if !owned.isBoolean() {
		return errNotBundled
	}
	return nil
}

// NotificationAuthorization returns NotificationAuthorized. The
// notification service has no permission of its own.
func (platform) NotificationAuthorization(ctx context.Context) (ui.NotificationAuthorization, error) {
	return ui.NotificationAuthorized, nil
}

// RequestNotificationAuthorization returns NotificationAuthorized. The
// notification service has no request for the user.
func (platform) RequestNotificationAuthorization(ctx context.Context) (ui.NotificationAuthorization, error) {
	return ui.NotificationAuthorized, nil
}

func notificationSupportsReply() bool {
	nativeNotifications.Lock()
	cached := nativeNotifications.replyCapability
	nativeNotifications.Unlock()
	if cached >= 0 {
		return cached != 0
	}
	supported := 0
	reply, err := callNativeBus(sessionBus(), notificationBusName, notificationObjectPath, notificationBusName, "GetCapabilities", nil, "(as)", 2000)
	if err == nil {
		capabilities := reply.childValue(0)
		for i := gSize(0); i < gSize(capabilities.nChildren()); i++ {
			if variantChildString(capabilities, int(i)) == "inline-reply" {
				supported = 1
				break
			}
		}
		capabilities.unref()
		reply.unref()
	}
	nativeNotifications.Lock()
	nativeNotifications.replyCapability = supported
	nativeNotifications.Unlock()
	return supported != 0
}

func handleNotificationSignal(signal string, parameters *gVariant) {
	server := variantChildUint32(parameters, 0)
	var identifier string
	var delivered deliveredNotification
	nativeNotifications.Lock()
	for id, notification := range nativeNotifications.delivered {
		if notification.server == server {
			identifier, delivered = id, notification
			if signal == "NotificationClosed" {
				delete(nativeNotifications.delivered, id)
			}
			break
		}
	}
	nativeNotifications.Unlock()
	if identifier == "" || signal == "NotificationClosed" {
		return
	}
	activation := ui.NotificationActivation{NotificationID: identifier}
	value := variantChildString(parameters, 1)
	if signal == "NotificationReplied" {
		activation.ActionID = delivered.replyAction
		activation.ReplyText = value
	} else if value != "default" {
		activation.ActionID = value
	}
	component.Send(notificationReceiver, component.NotificationEvent{Activation: activation})
}

func deliverNotification(notification ui.Notification, attachment string) error {
	bus := sessionBus()
	if bus == nil {
		return errors.New("ui/gtk: there is no session bus")
	}
	actions := []string{"default", ""}
	replyAction := ""
	for _, action := range notification.Actions {
		if action.TextInput && replyAction == "" && notificationSupportsReply() {
			replyAction = action.ID
			actions = append(actions, "inline-reply", action.Text)
		} else {
			actions = append(actions, action.ID, action.Text)
		}
	}
	category := notification.Category
	if category == "" && len(notification.Actions) > 0 {
		category = "gamekit." + notification.ID
	}
	hints := make(map[string]*gVariant)
	if category != "" {
		hints["category"] = variantString(category)
	}
	if notification.Sound {
		hints["sound-name"] = variantString("message-new-instant")
	} else {
		hints["suppress-sound"] = newGVariantBoolean(true)
	}
	if attachment != "" {
		hints["image-path"] = variantString(attachment)
	}
	if name := goString(gGetPrgname()); name != "" {
		hints["desktop-entry"] = variantString(name)
	}
	application := goString(gGetApplicationName())
	if application == "" {
		application = "GameKit"
	}
	body := notification.Body
	if notification.Subtitle != "" {
		body = notification.Subtitle + "\n" + body
	}
	nativeNotifications.Lock()
	replaces := nativeNotifications.delivered[notification.ID].server
	nativeNotifications.Unlock()
	reply, err := callNativeBus(bus, notificationBusName, notificationObjectPath, notificationBusName, "Notify",
		variantTuple(variantString(application), newGVariantUint32(cUint32(replaces)), variantString(""), variantString(notification.Title),
			variantString(body), variantStrings(actions), variantDictionary(hints), newGVariantInt32(-1)), "(u)", 5000)
	if err != nil {
		return err
	}
	server := variantChildUint32(reply, 0)
	reply.unref()
	nativeNotifications.Lock()
	nativeNotifications.delivered[notification.ID] = deliveredNotification{server: server, replyAction: replyAction}
	nativeNotifications.Unlock()
	return nil
}

// SendNotification sends a notification, or schedules it for its delivery
// time. attachment is the path of the image of the notification.
func (platform) SendNotification(ctx context.Context, notification ui.Notification, attachment string) error {
	cancelPendingNotification(notification.ID)
	delay := time.Until(notification.Delivery)
	if notification.Delivery.IsZero() || delay <= 0 {
		return deliverNotification(notification, attachment)
	}
	// Scheduled work owns a snapshot of the actions, not the caller's slice.
	notification.Actions = slices.Clone(notification.Actions)
	pending := &pendingNotification{notification: notification, attachment: attachment}
	nativeNotifications.Lock()
	pending.timer = gTimeoutAddFull(0, cUint(max(1, delay.Milliseconds())), gtkSourceCallback(), newNativeCallback(func() bool {
		nativeNotifications.Lock()
		pending.timer = 0
		delete(nativeNotifications.pending, notification.ID)
		nativeNotifications.Unlock()
		deliverNotification(pending.notification, pending.attachment)
		return false
	}), gtkDestroyCallback())
	nativeNotifications.pending[notification.ID] = pending
	nativeNotifications.Unlock()
	return nil
}

func cancelPendingNotification(identifier string) {
	nativeNotifications.Lock()
	pending := nativeNotifications.pending[identifier]
	delete(nativeNotifications.pending, identifier)
	if pending != nil && pending.timer != 0 {
		gSourceRemove(pending.timer)
	}
	nativeNotifications.Unlock()
}

// PendingNotifications returns the notifications that wait for their
// delivery time.
func (platform) PendingNotifications(ctx context.Context) ([]string, error) {
	nativeNotifications.Lock()
	defer nativeNotifications.Unlock()
	return slices.Collect(maps.Keys(nativeNotifications.pending)), nil
}

// DeliveredNotifications returns the notifications that the service shows.
func (platform) DeliveredNotifications(ctx context.Context) ([]string, error) {
	nativeNotifications.Lock()
	defer nativeNotifications.Unlock()
	return slices.Collect(maps.Keys(nativeNotifications.delivered)), nil
}

// WithdrawNotifications closes notifications and cancels the ones that wait
// for their delivery time.
func (platform) WithdrawNotifications(ids []string) {
	for _, id := range ids {
		cancelPendingNotification(id)
		nativeNotifications.Lock()
		server := nativeNotifications.delivered[id].server
		delete(nativeNotifications.delivered, id)
		nativeNotifications.Unlock()
		if server != 0 {
			reply, _ := callNativeBus(sessionBus(), notificationBusName, notificationObjectPath, notificationBusName, "CloseNotification",
				variantTuple(newGVariantUint32(cUint32(server))), "", 2000)
			if reply != nil {
				reply.unref()
			}
		}
	}
}

// SetBadge sets the count of the launcher entry of the application with the
// Unity launcher API. A badge that is not a number shows as zero.
func (platform) SetBadge(badge string) {
	bus := sessionBus()
	if bus == nil {
		return
	}
	count, err := strconv.ParseInt(badge, 10, 64)
	if err != nil {
		count = 0
	}
	name := goString(gGetPrgname())
	if name == "" {
		name = "gamekit"
	}
	visible := gBoolean(0)
	if badge != "" {
		visible = 1
	}
	parameters := variantTuple(variantString("application://"+name+".desktop"), variantDictionary(map[string]*gVariant{
		"count": newGVariantInt64(count), "count-visible": newGVariantBoolean(visible != 0),
	}))
	gDBusConnectionEmitSignal(bus, nil, stringPointer("/com/canonical/unity/launcherentry/gamekit"),
		stringPointer("com.canonical.Unity.LauncherEntry"), stringPointer("Update"), parameters, nil)
	bus.flushSync(nil, nil)
}
