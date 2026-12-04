package app

import (
	"errors"
	"testing"
)

func TestLaunchAtLoginSetting(t *testing.T) {
	oldGet := launchAtLoginEnabled
	oldSet := setLaunchAtLogin
	t.Cleanup(func() {
		launchAtLoginEnabled = oldGet
		setLaunchAtLogin = oldSet
	})

	launchAtLoginEnabled = func() (bool, error) { return true, nil }
	var enabled *bool
	setLaunchAtLogin = func(value bool) error {
		enabled = &value
		return nil
	}

	app := &App{}
	if got, err := app.GetLaunchAtLogin(); err != nil || !got {
		t.Errorf("GetLaunchAtLogin = %v, %v", got, err)
	}
	if err := app.SetLaunchAtLogin(true); err != nil {
		t.Fatal(err)
	}
	if enabled == nil || !*enabled {
		t.Errorf("SetLaunchAtLogin did not enable: %v", enabled)
	}

	launchAtLoginEnabled = func() (bool, error) { return false, errors.New("unsupported") }
	if _, err := app.GetLaunchAtLogin(); err == nil {
		t.Error("unsupported platform reported no error")
	}
}
