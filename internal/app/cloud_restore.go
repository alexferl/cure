package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/cloud"
	"github.com/alexferl/cure/internal/wow"
)

// RestoreCloudBackup downloads the latest backup and merges it into the local
// profiles, checkpoint metadata, and preferences. Other local data is kept.
func (a *App) RestoreCloudBackup() (CloudRestoreResult, error) {
	config := readCloudConfig()
	if config.Repo == "" {
		return CloudRestoreResult{}, fmt.Errorf("choose a backup repository first")
	}
	ctx := a.currentContext()
	return cloudWithClient(a, ctx, func(client *cloud.Client) (CloudRestoreResult, error) {
		repo, payload, err := fetchCloudBackup(ctx, client, config.Repo, "")
		if err != nil {
			return CloudRestoreResult{}, err
		}
		return a.applyCloudBackupPayload(repo, payload)
	})
}

// RestoreCloudBackupRevision restores one historical backup commit. It merges
// that snapshot into the local profiles, checkpoint metadata, and preferences.
func (a *App) RestoreCloudBackupRevision(revision string) (CloudRestoreResult, error) {
	revision, err := normalizeCloudRevision(revision)
	if err != nil {
		return CloudRestoreResult{}, err
	}
	config := readCloudConfig()
	if config.Repo == "" {
		return CloudRestoreResult{}, fmt.Errorf("choose a backup repository first")
	}
	ctx := a.currentContext()
	return cloudWithClient(a, ctx, func(client *cloud.Client) (CloudRestoreResult, error) {
		repo, payload, err := fetchCloudBackup(ctx, client, config.Repo, revision)
		if err != nil {
			return CloudRestoreResult{}, err
		}
		return a.applyCloudBackupPayload(repo, payload)
	})
}

func (a *App) applyCloudBackupPayload(repo cloud.Repo, payload cloudBackupPayload) (CloudRestoreResult, error) {
	packAddons := 0
	if payload.Pack != nil && len(payload.Pack.Addons) > 0 {
		if err := validatePack(*payload.Pack); err != nil {
			return CloudRestoreResult{}, fmt.Errorf("invalid addon pack: %w", err)
		}
		packAddons = len(payload.Pack.Addons)
	}

	profiles, err := validateCloudProfiles(payload.Profiles)
	if err != nil {
		return CloudRestoreResult{}, err
	}
	checkpoints, err := validateCloudCheckpoints(payload.Checkpoints)
	if err != nil {
		return CloudRestoreResult{}, err
	}
	settings, hasSettings, err := parseCloudSettings(payload.Settings)
	if err != nil {
		return CloudRestoreResult{}, err
	}

	result := CloudRestoreResult{
		Repo:        repo.FullName,
		CreatedAt:   payload.CreatedAt.Format(time.RFC3339),
		Profiles:    len(profiles),
		Checkpoints: len(checkpoints),
		PackAddons:  packAddons,
		Settings:    hasSettings,
	}
	for _, profile := range profiles {
		if err := writeProfile(profile); err != nil {
			return result, fmt.Errorf("restore profile %s: %w", profile.Name, err)
		}
	}
	for _, checkpoint := range checkpoints {
		if err := writeCheckpoint(checkpoint); err != nil {
			return result, fmt.Errorf("restore checkpoint %s: %w", checkpoint.ID, err)
		}
	}
	if hasSettings {
		if err := writeSettings(settings); err != nil {
			return result, fmt.Errorf("restore settings: %w", err)
		}
		if apply := a.onSettingsChangedLocked(); apply != nil {
			apply(settings)
		}
	}
	return result, nil
}

// normalizeCloudRevision accepts only a full Git commit object ID. Restricting
// history restores to an exact object ID keeps a crafted value from addressing
// arbitrary refs.
func normalizeCloudRevision(revision string) (string, error) {
	revision = strings.ToLower(strings.TrimSpace(revision))
	if len(revision) != 40 && len(revision) != 64 {
		return "", fmt.Errorf("invalid backup revision")
	}
	for _, r := range revision {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
		default:
			return "", fmt.Errorf("invalid backup revision")
		}
	}
	return revision, nil
}

// RestoreCloudAddons installs missing addons from the latest cloud backup
// pack at the recorded versions and applies the recorded enabled state to
// characterPath.
func (a *App) RestoreCloudAddons(characterPath string) (PackImportResult, error) {
	return a.restoreCloudAddons(characterPath, "")
}

// RestoreCloudAddonsRevision installs missing addons from one historical
// backup commit.
func (a *App) RestoreCloudAddonsRevision(characterPath, revision string) (PackImportResult, error) {
	revision, err := normalizeCloudRevision(revision)
	if err != nil {
		return PackImportResult{}, err
	}
	return a.restoreCloudAddons(characterPath, revision)
}

func (a *App) restoreCloudAddons(characterPath, revision string) (PackImportResult, error) {
	install := a.currentInstall()
	if install == nil {
		return PackImportResult{}, wow.ErrNoInstall
	}
	if strings.TrimSpace(characterPath) == "" {
		return PackImportResult{}, errNoCharacter
	}
	if isGameRunning() {
		return PackImportResult{}, errGameRunning
	}
	config := readCloudConfig()
	if config.Repo == "" {
		return PackImportResult{}, fmt.Errorf("choose a backup repository first")
	}

	ctx := a.currentContext()
	return cloudWithClient(a, ctx, func(client *cloud.Client) (PackImportResult, error) {
		_, payload, err := fetchCloudBackup(ctx, client, config.Repo, revision)
		if err != nil {
			return PackImportResult{}, err
		}
		if payload.Pack == nil || len(payload.Pack.Addons) == 0 {
			return PackImportResult{}, fmt.Errorf(
				"the cloud backup has no addon pack; select a character and back up again")
		}
		if err := validatePack(*payload.Pack); err != nil {
			return PackImportResult{}, err
		}
		if payload.Pack.Flavor != "" && payload.Pack.Flavor != string(install.Flavor) {
			return PackImportResult{}, fmt.Errorf(
				"the cloud addon pack is for %s, but %s is selected",
				payload.Pack.FlavorName, install.FlavorName)
		}
		result, err := a.applyPackInternal(*payload.Pack, characterPath, false)
		if err != nil {
			return result, err
		}
		// Keep the automatic Default profile in sync with the state that was
		// just applied, without creating another "Cloud backup" profile on
		// every restore.
		if _, err := a.SaveProfile("Default", characterPath); err != nil {
			result.Failed = append(result.Failed, "save default profile: "+err.Error())
		}
		return result, nil
	})
}
