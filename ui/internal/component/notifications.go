package component

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"sync"

	"github.com/bluescreen10/gamekit/ui"
)

// notifications delivers user notifications with the notification service
// of the system. When the system cannot deliver them, the calls report
// ErrNotSupported after they validate their arguments.
type notifications struct {
	window *Window
}

// notificationCenter receives activations for every window.
type notificationCenter struct{}

var notificationsOnce sync.Once

func attachNotifications() {
	notificationsOnce.Do(func() {
		platform.SetNotificationReceiver(&notificationCenter{})
	})
}

func (*notificationCenter) ReceiveEvent(event any) {
	notification, ok := event.(NotificationEvent)
	if !ok {
		return
	}
	activation := notification.Activation
	for _, window := range liveWindows() {
		each(&window.events.notifications, func(handler ui.NotificationActivationHandler) {
			handler(activation)
		})
	}
}

// Notifications returns the notification service.
func (w *Window) Notifications() ui.Notifications {
	attachNotifications()
	return notifications{window: w}
}

// available returns the error of ctx, or an error when the system cannot
// deliver the notifications of the application.
func available(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return platform.CheckNotifications()
}

func (notifications) Authorization(ctx context.Context) (ui.NotificationAuthorization, error) {
	if err := available(ctx); err != nil {
		return ui.NotificationNotDetermined, err
	}
	return platform.NotificationAuthorization(ctx)
}

func (notifications) RequestAuthorization(ctx context.Context) (ui.NotificationAuthorization, error) {
	if err := available(ctx); err != nil {
		return ui.NotificationNotDetermined, err
	}
	return platform.RequestNotificationAuthorization(ctx)
}

func (notifications) Send(ctx context.Context, notification ui.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := notification.Validate(); err != nil {
		return err
	}
	attachment := ""
	if notification.Icon.Image != nil && !notification.Icon.Image.Bounds().Empty() {
		path, err := writeNotificationImage(notification)
		if err != nil {
			return err
		}
		attachment = path
	}
	if err := available(ctx); err != nil {
		return err
	}
	return platform.SendNotification(ctx, notification, attachment)
}

// writeNotificationImage stores the icon where the notification center can
// copy it as an attachment.
func writeNotificationImage(notification ui.Notification) (string, error) {
	dir := filepath.Join(os.TempDir(), "gamekit-notifications")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "icon-*.png")
	if err != nil {
		return "", err
	}
	defer file.Close()
	if err := png.Encode(file, notification.Icon.Image); err != nil {
		return "", err
	}
	return file.Name(), nil
}

func (notifications) Pending(ctx context.Context) ([]string, error) {
	if err := available(ctx); err != nil {
		return nil, err
	}
	return platform.PendingNotifications(ctx)
}

func (notifications) Delivered(ctx context.Context) ([]string, error) {
	if err := available(ctx); err != nil {
		return nil, err
	}
	return platform.DeliveredNotifications(ctx)
}

func (notifications) Withdraw(ids ...string) error {
	if err := platform.CheckNotifications(); err != nil {
		return err
	}
	platform.WithdrawNotifications(ids)
	return nil
}

// SetBadge shows badge on the icon of the application. An empty badge
// removes it.
func (notifications) SetBadge(badge string) error {
	platform.SetBadge(badge)
	return nil
}

func (n notifications) OnActivate(handler ui.NotificationActivationHandler) ui.Unsubscribe {
	return subscribe(&n.window.events.notifications, handler, handler == nil)
}
