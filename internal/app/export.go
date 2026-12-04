package app

import (
	"io"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// New returns the Wails service used by the desktop shell. The callback, when
// non-nil, applies window and menu-bar preferences after settings are saved.
func New(notifier *notifications.NotificationService, onSettingsChanged func(Settings)) *App {
	return &App{notifier: notifier, onSettingsChanged: onSettingsChanged}
}

// LoadSettings exposes the saved preferences to the desktop shell.
func LoadSettings() Settings {
	return loadSettings()
}

// RunCLI runs the headless command-line commands.
func RunCLI(args []string, stdout, stderr io.Writer) (bool, int) {
	return runCLI(args, stdout, stderr)
}

// Notify posts a desktop notification.
func (a *App) Notify(title, body string) {
	a.notify(title, body)
}

// HandleDeepLink processes a cure:// URL.
func (a *App) HandleDeepLink(raw string) error {
	return a.handleDeepLink(raw)
}

// Plural returns the English plural suffix for count.
func Plural(count int) string {
	return plural(count)
}
