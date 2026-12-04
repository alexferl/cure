package app

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexferl/cure/internal/backup"
	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// RestoreCheckpoint puts the recorded addon versions and WTF state back on
// disk. Addons installed after the checkpoint are reported but not removed.
func (a *App) RestoreCheckpoint(id string) (CheckpointRestoreResult, error) {
	install := a.currentInstall()
	if install == nil {
		return CheckpointRestoreResult{}, wow.ErrNoInstall
	}
	if isGameRunning() {
		return CheckpointRestoreResult{}, errGameRunning
	}

	checkpoint, err := loadCheckpoint(id)
	if err != nil {
		return CheckpointRestoreResult{}, err
	}
	if filepath.Clean(checkpoint.Install.Path) != filepath.Clean(install.Path) {
		return CheckpointRestoreResult{}, fmt.Errorf(
			"this checkpoint belongs to %s, not %s",
			checkpointFlavorLabel(checkpoint),
			install.FlavorName,
		)
	}

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return CheckpointRestoreResult{}, err
	}
	currentByFolder := make(map[string]wow.Addon, len(addons))
	for _, addon := range addons {
		currentByFolder[strings.ToLower(addon.Folder)] = addon
	}

	entries := append([]checkpointAddon(nil), checkpoint.Addons...)
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Folder) < strings.ToLower(entries[j].Folder)
	})

	result := CheckpointRestoreResult{
		Unrestorable: []string{},
		Failed:       []string{},
		Extra:        []string{},
	}
	seen := make(map[string]bool, len(entries))
	ctx := a.currentContext()
	for _, entry := range entries {
		recorded := entry.Manifest
		if !recorded.Valid() {
			result.Unrestorable = append(result.Unrestorable, entry.Folder)
			continue
		}

		if current, ok := currentByFolder[strings.ToLower(entry.Folder)]; ok {
			if manifest, err := catalog.ReadManifest(current.Path); err == nil &&
				sameCheckpointVersion(manifest, recorded) {
				result.AlreadyCurrent++
				continue
			}
		}

		// Multi-folder addons share one archive, so reinstall its set once.
		group := recorded.Source + "|" + recorded.Slug
		if seen[group] {
			result.Reinstalled++
			continue
		}
		if err := a.restoreCheckpointAddon(ctx, recorded); err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", entry.Folder, err))
			continue
		}
		seen[group] = true
		result.Reinstalled++
	}

	checkpointFolders := make(map[string]bool, len(checkpoint.Addons))
	for _, entry := range checkpoint.Addons {
		checkpointFolders[strings.ToLower(entry.Folder)] = true
	}
	for _, addon := range addons {
		if !checkpointFolders[strings.ToLower(addon.Folder)] {
			result.Extra = append(result.Extra, addon.Folder)
		}
	}
	sort.Strings(result.Extra)

	if checkpoint.HasWTF {
		if err := backup.Restore(checkpointZipPath(checkpoint.ID), install.Path); err != nil {
			result.Failed = append(result.Failed, "WTF: "+err.Error())
		} else {
			result.WTF = true
		}
	}
	return result, nil
}

func (a *App) restoreCheckpointAddon(ctx context.Context, recorded catalog.Manifest) error {
	switch recorded.Source {
	case catalog.SourceCurseForge:
		project, err := catalog.GetCurseForgeMod(ctx, recorded.Slug)
		if err != nil {
			return err
		}
		file := catalog.ResolveCurseForgeFileID(project, recorded.FileID)
		if file == nil {
			return catalog.ErrNotFound
		}
		_, err = a.installArchive(ctx, file.DownloadURL, project.Title, catalog.Manifest{
			Source:    catalog.SourceCurseForge,
			Slug:      recorded.Slug,
			ProjectID: project.ID,
			FileID:    file.ID,
			Version:   file.Display,
			Channel:   recorded.UpdateChannel(),
			IconURL:   project.Thumbnail,
			Policy:    recorded.Policy,
		})
		return err
	case catalog.SourceGitHub:
		release, err := catalog.GetGitHubReleaseByTag(ctx, recorded.Slug, recorded.Tag)
		if err != nil {
			return err
		}
		_, err = a.installArchive(ctx, release.URL, recorded.Slug, catalog.Manifest{
			Source:  catalog.SourceGitHub,
			Slug:    recorded.Slug,
			Tag:     release.Tag,
			Version: release.Version,
			IconURL: recorded.IconURL,
			Policy:  recorded.Policy,
		})
		return err
	case catalog.SourceWago:
		project, release, err := catalog.WagoReleaseByID(ctx, recorded.Slug, recorded.ReleaseID)
		if err != nil {
			return err
		}
		_, err = a.installWagoRelease(ctx, project, release, recorded.UpdateChannel(), recorded.Policy)
		return err
	case catalog.SourceWoWInterface:
		install := a.currentInstall()
		if install == nil {
			return wow.ErrNoInstall
		}
		_, err := a.installWoWInterface(ctx, install, recorded.Slug, recorded.Policy)
		return err
	}
	return errUntrackedAddon
}

func sameCheckpointVersion(current, recorded catalog.Manifest) bool {
	if current.Source != recorded.Source || current.Slug != recorded.Slug {
		return false
	}
	switch recorded.Source {
	case catalog.SourceCurseForge:
		return recorded.FileID != 0 && current.FileID == recorded.FileID
	case catalog.SourceGitHub:
		return recorded.Tag != "" && current.Tag == recorded.Tag
	case catalog.SourceWago:
		return recorded.ReleaseID != "" && current.ReleaseID == recorded.ReleaseID
	case catalog.SourceWoWInterface:
		recordedVersion, currentVersion := recorded.ReleaseID, current.ReleaseID
		if recordedVersion == "" {
			recordedVersion = recorded.Version
		}
		if currentVersion == "" {
			currentVersion = current.Version
		}
		return recordedVersion != "" && !catalog.VersionDiffers(currentVersion, recordedVersion)
	}
	return false
}
