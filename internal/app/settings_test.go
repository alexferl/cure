package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSettingsDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	settings := (&App{}).GetSettings()
	if settings.AutoUpdate {
		t.Error("auto-update should default to off")
	}
	if settings.PeriodicChecks {
		t.Error("periodic checks should default to off")
	}
	if settings.CheckIntervalMinutes != defaultCheckIntervalMinutes {
		t.Errorf("interval = %d, want %d", settings.CheckIntervalMinutes, defaultCheckIntervalMinutes)
	}
	if settings.ShowDockIcon {
		t.Error("the Dock icon should be hidden after close by default")
	}
	if !settings.ShowMenuBarIcon {
		t.Error("the menu bar icon should default to on")
	}
}

func TestSettingsRequiresReachableIcon(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	app := &App{}
	err := app.SaveSettings(Settings{
		PeriodicChecks:       true,
		CheckIntervalMinutes: defaultCheckIntervalMinutes,
		ShowDockIcon:         false,
		ShowMenuBarIcon:      false,
	})
	if err == nil {
		t.Error("expected an error when both the Dock and menu bar icons are hidden")
	}
}

func TestSaveSettingsAppliesUI(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	var applied Settings
	app := &App{onSettingsChanged: func(settings Settings) { applied = settings }}
	want := Settings{
		PeriodicChecks:       true,
		CheckIntervalMinutes: defaultCheckIntervalMinutes,
		ShowDockIcon:         false,
		ShowMenuBarIcon:      true,
	}
	if err := app.SaveSettings(want); err != nil {
		t.Fatal(err)
	}
	if applied != want {
		t.Errorf("applied = %+v, want %+v", applied, want)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	app := &App{}
	// The Dock only counts as a way back on macOS; elsewhere the tray icon
	// must stay on, so the fixtures differ per platform.
	want := Settings{
		AutoUpdate:           true,
		PeriodicChecks:       false,
		CheckIntervalMinutes: 60,
		ShowMenuBarIcon:      runtime.GOOS != "darwin",
	}
	want.ShowDockIcon = runtime.GOOS == "darwin"
	if err := app.SaveSettings(want); err != nil {
		t.Fatal(err)
	}
	// GetSettings reports the running platform alongside the stored choices.
	want.Platform = runtime.GOOS
	if got := app.GetSettings(); got != want {
		t.Errorf("settings = %+v, want %+v", got, want)
	}

	data, err := os.ReadFile(settingsPath())
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Error("settings file is empty")
	}
}

func TestSettingsRejectsInvalidInterval(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	app := &App{}
	if err := app.SaveSettings(Settings{PeriodicChecks: true, CheckIntervalMinutes: 1, ShowMenuBarIcon: true}); err == nil {
		t.Error("expected an error for an out-of-range interval")
	}

	// A disabled periodic check does not need a usable interval.
	if err := app.SaveSettings(Settings{PeriodicChecks: false, CheckIntervalMinutes: 0, ShowMenuBarIcon: true}); err != nil {
		t.Fatal(err)
	}
	if got := app.GetSettings().CheckIntervalMinutes; got != defaultCheckIntervalMinutes {
		t.Errorf("interval = %d, want the default", got)
	}
}

func TestSettingsMissingFieldsUseDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	path := settingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	// An older settings file without the periodic-check fields.
	if err := os.WriteFile(path, []byte(`{"autoUpdate": true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	settings := (&App{}).GetSettings()
	if !settings.AutoUpdate {
		t.Error("auto-update should be loaded")
	}
	if settings.PeriodicChecks {
		t.Error("periodic checks should default to off")
	}
	if settings.CheckIntervalMinutes != defaultCheckIntervalMinutes {
		t.Errorf("interval = %d, want the default", settings.CheckIntervalMinutes)
	}
	if settings.ShowDockIcon {
		t.Error("the Dock icon should default to hidden after close")
	}
	if !settings.ShowMenuBarIcon {
		t.Error("the menu bar icon should default to on")
	}
}

func TestSettingsCorruptFileFallsBackToDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	path := settingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	settings := (&App{}).GetSettings()
	if settings.AutoUpdate || settings.PeriodicChecks || settings.CheckIntervalMinutes != defaultCheckIntervalMinutes {
		t.Errorf("corrupt settings should fall back to defaults: %+v", settings)
	}
}
