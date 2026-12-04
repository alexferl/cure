package app

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

func validateCloudBackup(payload cloudBackupPayload) error {
	if payload.Format != cloudBackupFormat {
		return fmt.Errorf("not a Cure cloud backup")
	}
	if payload.Version < 1 || payload.Version > cloudBackupVersion {
		return fmt.Errorf("unsupported cloud backup version %d", payload.Version)
	}
	return nil
}

func validateCloudProfiles(items []cloudBackupFile) ([]profileFile, error) {
	profiles := make([]profileFile, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if !validProfileName(item.Name) {
			return nil, fmt.Errorf("cloud backup contains an invalid profile name")
		}
		if seen[strings.ToLower(item.Name)] {
			continue
		}
		var profile profileFile
		if err := json.Unmarshal(item.Data, &profile); err != nil {
			return nil, fmt.Errorf("parse profile %s: %w", item.Name, err)
		}
		profile.Name = item.Name
		if profile.Addons == nil {
			profile.Addons = map[string]bool{}
		}
		seen[strings.ToLower(item.Name)] = true
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

func validateCloudCheckpoints(items []cloudBackupFile) ([]checkpointFile, error) {
	checkpoints := make([]checkpointFile, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if !validCheckpointID(item.Name) {
			return nil, fmt.Errorf("cloud backup contains an invalid checkpoint id")
		}
		if seen[item.Name] {
			continue
		}
		var checkpoint checkpointFile
		if err := json.Unmarshal(item.Data, &checkpoint); err != nil {
			return nil, fmt.Errorf("parse checkpoint %s: %w", item.Name, err)
		}
		if checkpoint.Install.Path == "" {
			return nil, fmt.Errorf("checkpoint %s has no install path", item.Name)
		}
		checkpoint.ID = item.Name
		checkpoint.HasWTF = false
		seen[item.Name] = true
		checkpoints = append(checkpoints, checkpoint)
	}
	return checkpoints, nil
}

func validCheckpointID(id string) bool {
	return strings.HasPrefix(id, "checkpoint-") && id != "." && id != ".." &&
		filepath.Base(id) == id && !strings.ContainsAny(id, `/\`)
}

func parseCloudSettings(data json.RawMessage) (Settings, bool, error) {
	if len(data) == 0 {
		return Settings{}, false, nil
	}
	settings, err := decodeSettings(data)
	if err != nil {
		return Settings{}, false, fmt.Errorf("parse cloud settings: %w", err)
	}
	if !validCheckInterval(settings.CheckIntervalMinutes) {
		settings.CheckIntervalMinutes = defaultCheckIntervalMinutes
		if settings.PeriodicChecks {
			settings.PeriodicChecks = false
		}
	}
	if !settings.ShowDockIcon && !settings.ShowMenuBarIcon {
		settings.ShowMenuBarIcon = true
	}
	return settings, true, nil
}

func formatCloudBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit && exp < 3; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
