package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// CheckUpdates looks for newer versions of Cure-installed addons. Only addons
// with a recorded manifest can be checked; others are returned as untracked.
func (a *App) CheckUpdates() ([]catalog.UpdateInfo, error) {
	install := a.currentInstall()
	if install == nil {
		return nil, wow.ErrNoInstall
	}
	ctx := a.currentContext()

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return nil, err
	}
	wagoFlavor := catalog.WagoFlavor(string(install.Flavor))

	results := make([]catalog.UpdateInfo, 0, len(addons))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // be gentle with the source APIs

	for _, addon := range addons {
		wg.Add(1)
		go func(folder, dir string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			info, err := catalog.CheckForUpdateForFlavor(ctx, folder, dir, catalog.GameVersion(install.Interface), wagoFlavor)
			if err != nil || !info.Manifest.Valid() {
				return
			}
			mu.Lock()
			results = append(results, info)
			mu.Unlock()
		}(addon.Folder, addon.Path)
	}
	wg.Wait()

	// Folders from one multi-folder addon share a manifest source and slug.
	// Report the package once so the UI does not offer the same update for
	// every folder it installs.
	sort.Slice(results, func(i, j int) bool {
		return strings.ToLower(results[i].Folder) < strings.ToLower(results[j].Folder)
	})
	deduped := make([]catalog.UpdateInfo, 0, len(results))
	at := make(map[string]int, len(results))
	for _, info := range results {
		key := info.Manifest.GroupKey()
		if key == "" {
			deduped = append(deduped, info)
			continue
		}
		if i, ok := at[key]; ok {
			// Prefer an entry that actually offers the update.
			if !deduped[i].Available && info.Available {
				deduped[i] = info
			}
			continue
		}
		at[key] = len(deduped)
		deduped = append(deduped, info)
	}
	return deduped, nil
}

// UpdateAddon installs the latest version of a Cure-installed addon using its
// recorded provenance. The returned result lists every folder the archive
// contained, since multi-folder addons are updated together.
func (a *App) UpdateAddon(folder string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	ctx := a.currentContext()

	manifest, err := catalog.ReadManifest(filepath.Join(install.AddOnsPath, folder))
	if err != nil {
		return InstallResult{}, err
	}
	if !manifest.Valid() {
		return InstallResult{}, errUntrackedAddon
	}
	if policy := manifest.UpdatePolicy(); policy == "hold" || policy == "pin" {
		return InstallResult{}, fmt.Errorf("updates are on hold for %s (policy %q)", folder, policy)
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        "update",
			Folder:      folder,
			Description: "Update " + folder,
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Folder:  folder,
			Version: manifest.Version,
			Source:  manifest.Source + ":" + manifest.Slug,
			Queued:  true,
		}, nil
	}
	// Snapshot the current set before changing anything, so the update can be
	// rolled back. A recent automatic checkpoint is reused for batch updates.
	if err := a.ensureAutoCheckpoint(); err != nil {
		return InstallResult{}, fmt.Errorf("create checkpoint: %w", err)
	}

	switch manifest.Source {
	case catalog.SourceCurseForge:
		project, err := catalog.GetCurseForgeMod(ctx, manifest.Slug)
		if err != nil {
			return InstallResult{}, err
		}
		file := catalog.LatestFileForVersion(project.Files, catalog.GameVersion(install.Interface), manifest.UpdateChannel())
		if file == nil {
			return InstallResult{}, fmt.Errorf("%s has no file for %s: %w",
				project.Title, install.FlavorName, catalog.ErrNoCompatibleFile)
		}
		result, err := a.installArchive(ctx, file.DownloadURL, project.Title, catalog.Manifest{
			Source:    catalog.SourceCurseForge,
			Slug:      manifest.Slug,
			ProjectID: project.ID,
			FileID:    file.ID,
			Version:   file.Display,
			Channel:   manifest.UpdateChannel(),
			IconURL:   project.Thumbnail,
			Policy:    manifest.Policy,
		})
		if err != nil {
			return result, err
		}
		result.Dependencies, result.MissingDependencies = a.installRequiredDependencies(ctx, manifest.ProjectID, file, manifest.UpdateChannel())
		return result, nil
	case catalog.SourceGitHub:
		release, err := catalog.HighestGitHubRelease(ctx, manifest.Slug)
		if err != nil {
			return InstallResult{}, err
		}
		return a.installGitHubRelease(ctx, *release, manifest.Policy)
	case catalog.SourceWago:
		project, release, err := catalog.WagoLatestRelease(ctx, manifest.Slug,
			catalog.WagoFlavor(string(install.Flavor)), manifest.UpdateChannel())
		if err != nil {
			return InstallResult{}, err
		}
		return a.installWagoRelease(ctx, project, release, manifest.UpdateChannel(), manifest.Policy)
	case catalog.SourceWoWInterface:
		return a.installWoWInterface(ctx, install, manifest.Slug, manifest.Policy)
	}
	return InstallResult{}, errUntrackedAddon
}
