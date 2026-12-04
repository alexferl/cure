package app

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// launchAtLoginEnabled and setLaunchAtLogin are seams over Wails' Autostart
// manager so the setting can be tested without a running application.
var launchAtLoginEnabled = func() (bool, error) {
	app := application.Get()
	if app == nil || app.Autostart == nil {
		return false, fmt.Errorf("launch at login is not available")
	}
	return app.Autostart.IsEnabled()
}

var setLaunchAtLogin = func(enabled bool) error {
	app := application.Get()
	if app == nil || app.Autostart == nil {
		return fmt.Errorf("launch at login is not available")
	}
	if !enabled {
		return app.Autostart.Disable()
	}
	return app.Autostart.EnableWithOptions(application.AutostartOptions{
		Identifier: "com.alexferl.cure",
		Arguments:  []string{"--hidden"},
	})
}

// GetLaunchAtLogin reports whether Cure is registered to launch at login.
func (a *App) GetLaunchAtLogin() (bool, error) {
	return launchAtLoginEnabled()
}

// SetLaunchAtLogin registers or removes Cure from the user's login items.
// Login launches start hidden in the menu bar.
func (a *App) SetLaunchAtLogin(enabled bool) error {
	return setLaunchAtLogin(enabled)
}
