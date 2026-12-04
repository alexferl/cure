package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/alexferl/cure/internal/backup"
	"github.com/alexferl/cure/internal/wow"
)

const (
	defaultAutoBackupIntervalHours = 24
	minAutoBackupIntervalHours     = 1
	maxAutoBackupIntervalHours     = 24 * 30

	defaultCloudHistoryLimit = 10
	minCloudHistoryLimit     = 5
	maxCloudHistoryLimit     = 100

	defaultAutoLocalRetention = 10
	minAutoLocalRetention     = 1
	maxAutoLocalRetention     = 100
)

// AutoBackupSettings are machine-local rules for automatic backups. They are
// deliberately separate from Settings so restoring cloud settings never turns
// on automatic backups on another machine.
type AutoBackupSettings struct {
	// Cloud backs up profiles, settings, checkpoint metadata, and the selected
	// character's pack at most once per interval.
	Cloud bool `json:"cloud"`
	// Local zips the WTF folder at most once per interval.
	Local bool `json:"local"`
	// IntervalHours is how long a manual or automatic backup satisfies the
	// schedule before another automatic backup is due.
	IntervalHours int `json:"intervalHours"`
	// LocalRetention is how many automatic WTF archives to keep. Manual
	// backups use a different prefix and are never pruned.
	LocalRetention int `json:"localRetention"`
	// HistoryLimit caps how many cloud revisions Backup history loads.
	HistoryLimit int `json:"historyLimit"`
}

// AutoBackupResult reports what the launch check ran. The fields are empty when
// a rule was disabled, skipped, or not yet due.
type AutoBackupResult struct {
	LocalRan   bool   `json:"localRan"`
	LocalName  string `json:"localName"`
	LocalError string `json:"localError"`
	CloudRan   bool   `json:"cloudRan"`
	CloudError string `json:"cloudError"`
}

func defaultAutoBackupSettings() AutoBackupSettings {
	return AutoBackupSettings{
		IntervalHours:  defaultAutoBackupIntervalHours,
		LocalRetention: defaultAutoLocalRetention,
		HistoryLimit:   defaultCloudHistoryLimit,
	}
}

func autoBackupSettingsPath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "auto-backup.json")
}

func loadAutoBackupSettings() AutoBackupSettings {
	settings := defaultAutoBackupSettings()
	path := autoBackupSettingsPath()
	if path == "" {
		return settings
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return settings
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return defaultAutoBackupSettings()
	}
	return normalizeAutoBackupSettings(settings)
}

func normalizeAutoBackupSettings(settings AutoBackupSettings) AutoBackupSettings {
	if settings.IntervalHours < minAutoBackupIntervalHours || settings.IntervalHours > maxAutoBackupIntervalHours {
		settings.IntervalHours = defaultAutoBackupIntervalHours
	}
	if settings.LocalRetention < minAutoLocalRetention || settings.LocalRetention > maxAutoLocalRetention {
		settings.LocalRetention = defaultAutoLocalRetention
	}
	if settings.HistoryLimit < minCloudHistoryLimit || settings.HistoryLimit > maxCloudHistoryLimit {
		settings.HistoryLimit = defaultCloudHistoryLimit
	}
	return settings
}

// GetAutoBackupSettings returns the machine's automatic backup rules.
func (a *App) GetAutoBackupSettings() AutoBackupSettings {
	return loadAutoBackupSettings()
}

// SaveAutoBackupSettings validates and stores the automatic backup rules.
func (a *App) SaveAutoBackupSettings(settings AutoBackupSettings) (AutoBackupSettings, error) {
	if settings.IntervalHours < minAutoBackupIntervalHours || settings.IntervalHours > maxAutoBackupIntervalHours {
		return AutoBackupSettings{}, fmt.Errorf("automatic backup interval must be between %d and %d hours",
			minAutoBackupIntervalHours, maxAutoBackupIntervalHours)
	}
	if settings.LocalRetention < minAutoLocalRetention || settings.LocalRetention > maxAutoLocalRetention {
		return AutoBackupSettings{}, fmt.Errorf("automatic WTF retention must be between %d and %d backups",
			minAutoLocalRetention, maxAutoLocalRetention)
	}
	if settings.HistoryLimit < minCloudHistoryLimit || settings.HistoryLimit > maxCloudHistoryLimit {
		return AutoBackupSettings{}, fmt.Errorf("backup history limit must be between %d and %d revisions",
			minCloudHistoryLimit, maxCloudHistoryLimit)
	}
	if err := writeAutoBackupSettings(settings); err != nil {
		return AutoBackupSettings{}, err
	}
	// Apply a reduced retention immediately rather than waiting for the next
	// automatic backup.
	_ = a.pruneAutoLocalBackups(settings.LocalRetention)
	return settings, nil
}

func writeAutoBackupSettings(settings AutoBackupSettings) error {
	path := autoBackupSettingsPath()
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

	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-auto-backup-*")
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

// RunAutoBackups runs due automatic backups once. It is called after the
// frontend has loaded and knows which character is selected. Manual backups
// count toward the interval because they update the same timestamps.
func (a *App) RunAutoBackups(characterPath string) (AutoBackupResult, error) {
	a.autoMu.Lock()
	defer a.autoMu.Unlock()

	settings := loadAutoBackupSettings()
	result := AutoBackupResult{}
	now := time.Now().UTC()
	interval := time.Duration(settings.IntervalHours) * time.Hour

	if settings.Local && a.currentInstall() != nil && !isGameRunning() {
		if a.localAutoBackupDue(interval, now) {
			info, err := a.createBackup(true)
			switch {
			case err == nil:
				result.LocalRan = true
				result.LocalName = info.Name
				if pruneErr := a.pruneAutoLocalBackups(settings.LocalRetention); pruneErr != nil {
					result.LocalError = "automatic backup created, but cleanup failed: " + pruneErr.Error()
				}
			case errors.Is(err, backup.ErrNoWTF), errors.Is(err, wow.ErrNoInstall):
				// Nothing useful to back up yet.
			default:
				result.LocalError = err.Error()
			}
		}
	}

	config := readCloudConfig()
	if settings.Cloud && cloudAutoBackupDue(config, interval, now) {
		if _, err := a.CreateCloudBackup(characterPath); err != nil {
			if !errors.Is(err, errCloudSignInRequired) {
				result.CloudError = err.Error()
			}
		} else {
			result.CloudRan = true
		}
	}
	return result, nil
}

func (a *App) localAutoBackupDue(interval time.Duration, now time.Time) bool {
	backups, err := a.ListBackups()
	if err != nil || len(backups) == 0 {
		return true
	}
	return !now.Before(backups[0].CreatedAt.Add(interval))
}

func cloudAutoBackupDue(config cloudConfig, interval time.Duration, now time.Time) bool {
	if config.Repo == "" {
		return false
	}
	if config.LastBackup == "" {
		return true
	}
	last, err := time.Parse(time.RFC3339, config.LastBackup)
	if err != nil {
		return true
	}
	return !now.Before(last.Add(interval))
}
