package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	defaultCheckIntervalMinutes = 180
	minCheckIntervalMinutes     = 5
	maxCheckIntervalMinutes     = 24 * 60
)

// Settings are Cure's user preferences, stored in the config directory so they
// survive cache clears.
type Settings struct {
	// AutoUpdate installs available updates when Cure starts.
	AutoUpdate bool `json:"autoUpdate"`
	// PeriodicChecks re-checks tracked addons while Cure is open.
	PeriodicChecks bool `json:"periodicChecks"`
	// CheckIntervalMinutes is how often periodic checks run.
	CheckIntervalMinutes int `json:"checkIntervalMinutes"`
	// ShowDockIcon keeps the app in the Dock after its window closes. It is
	// macOS-only: Windows has no Dock, and its tray icon is the only way back.
	ShowDockIcon bool `json:"showDockIcon"`
	// ShowMenuBarIcon shows the system tray icon.
	ShowMenuBarIcon bool `json:"showMenuBarIcon"`
	// Platform is the OS the settings came from (runtime.GOOS), so the UI can
	// offer only the options this platform has.
	Platform string `json:"platform"`
}

// settingsFile distinguishes missing keys from zero values, so existing
// settings files pick up defaults for fields added later.
type settingsFile struct {
	AutoUpdate           bool  `json:"autoUpdate"`
	PeriodicChecks       *bool `json:"periodicChecks"`
	CheckIntervalMinutes *int  `json:"checkIntervalMinutes"`
	ShowDockIcon         *bool `json:"showDockIcon"`
	ShowMenuBarIcon      *bool `json:"showMenuBarIcon"`
}

func defaultSettings() Settings {
	return Settings{
		PeriodicChecks:       false,
		CheckIntervalMinutes: defaultCheckIntervalMinutes,
		ShowDockIcon:         false,
		ShowMenuBarIcon:      true,
	}
}

func settingsPath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "settings.json")
}

// GetSettings returns the saved preferences. A missing or corrupt file yields
// defaults instead of an error, so it can never block startup.
func (a *App) GetSettings() Settings {
	return loadSettings()
}

func loadSettings() Settings {
	settings := defaultSettings()
	settings.Platform = runtime.GOOS
	// Windows has no Dock, so the Dock preference is meaningless there and must
	// not stand in for the tray icon when validating.
	if settings.Platform != "darwin" {
		settings.ShowDockIcon = false
	}
	path := settingsPath()
	if path == "" {
		return settings
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return settings
	}
	var file settingsFile
	if err := json.Unmarshal(data, &file); err != nil {
		return settings
	}
	settings = applySettingsFile(settings, file)
	if settings.Platform != "darwin" {
		settings.ShowDockIcon = false
	}
	return settings
}

// decodeSettings parses settings data, using defaults for missing fields. It
// is used by cloud restore as well as the normal load path.
func decodeSettings(data []byte) (Settings, error) {
	var file settingsFile
	if err := json.Unmarshal(data, &file); err != nil {
		return Settings{}, err
	}
	return applySettingsFile(defaultSettings(), file), nil
}

func applySettingsFile(settings Settings, file settingsFile) Settings {
	settings.AutoUpdate = file.AutoUpdate
	if file.PeriodicChecks != nil {
		settings.PeriodicChecks = *file.PeriodicChecks
	}
	if file.CheckIntervalMinutes != nil && validCheckInterval(*file.CheckIntervalMinutes) {
		settings.CheckIntervalMinutes = *file.CheckIntervalMinutes
	}
	if file.ShowDockIcon != nil {
		settings.ShowDockIcon = *file.ShowDockIcon
	}
	if file.ShowMenuBarIcon != nil {
		settings.ShowMenuBarIcon = *file.ShowMenuBarIcon
	}
	return settings
}

// SaveSettings validates and persists the preferences.
func (a *App) SaveSettings(settings Settings) error {
	if !validCheckInterval(settings.CheckIntervalMinutes) {
		if settings.PeriodicChecks {
			return fmt.Errorf("check interval must be between %d and %d minutes",
				minCheckIntervalMinutes, maxCheckIntervalMinutes)
		}
		settings.CheckIntervalMinutes = defaultCheckIntervalMinutes
	}
	if !hasReopenPath(settings) {
		return fmt.Errorf("keep the Dock icon or menu bar icon enabled so Cure can be reopened")
	}
	if err := writeSettings(settings); err != nil {
		return err
	}
	a.mu.RLock()
	apply := a.onSettingsChanged
	a.mu.RUnlock()
	if apply != nil {
		apply(settings)
	}
	return nil
}

func validCheckInterval(minutes int) bool {
	return minutes >= minCheckIntervalMinutes && minutes <= maxCheckIntervalMinutes
}

// hasReopenPath reports whether some icon survives closing the window. The
// Dock only exists on macOS; everywhere else the tray icon is the way back.
func hasReopenPath(settings Settings) bool {
	if runtime.GOOS == "darwin" && settings.ShowDockIcon {
		return true
	}
	return settings.ShowMenuBarIcon
}

func writeSettings(settings Settings) error {
	path := settingsPath()
	if path == "" {
		return fmt.Errorf("no config directory available")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
