package app

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// notify shows a desktop notification when the notification service is
// available. Authorization is requested lazily on the first notification so
// Cure does not prompt on startup.
func (a *App) notify(title, body string) {
	if a == nil || a.notifier == nil || body == "" {
		return
	}
	go func() {
		if authorized, err := a.notifier.CheckNotificationAuthorization(); err == nil && !authorized {
			allowed, err := a.notifier.RequestNotificationAuthorization()
			if err != nil || !allowed {
				return
			}
		}
		_ = a.notifier.SendNotification(notifications.NotificationOptions{
			ID:    fmt.Sprintf("cure-%d", time.Now().UnixNano()),
			Title: title,
			Body:  body,
		})
	}()
}
