package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// InstalledDependency describes a required project installed with an addon.
type InstalledDependency struct {
	Folder  string `json:"folder"`
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Version string `json:"version"`
}

// installRequiredDependencies installs the required projects referenced by an
// installed file, recursively, following the same release channel. Projects
// that are already installed (by project ID) are skipped.
func (a *App) installRequiredDependencies(ctx context.Context, parentID int, file *catalog.CFFile, channel string) ([]InstalledDependency, []string) {
	install := a.currentInstall()
	if install == nil {
		return nil, nil
	}
	seen := map[int]bool{parentID: true}
	installedIDs := a.installedProjectIDs(install)
	return a.installDependencies(ctx, install, file, channel, seen, installedIDs)
}

func (a *App) installDependencies(ctx context.Context, install *wow.Install, file *catalog.CFFile, channel string, seen, installedIDs map[int]bool) ([]InstalledDependency, []string) {
	gameVersion := catalog.GameVersion(install.Interface)
	var installed []InstalledDependency
	var missing []string

	for _, dependency := range file.Dependencies {
		if dependency.RelationType != catalog.RelationRequired || seen[dependency.ModID] {
			continue
		}
		seen[dependency.ModID] = true

		project, err := catalog.GetCurseForgeModByID(ctx, dependency.ModID)
		if err != nil {
			missing = append(missing, fmt.Sprintf("project %d", dependency.ModID))
			continue
		}
		if installedIDs[project.ID] {
			continue
		}

		files, err := catalog.GetCurseForgeModFiles(ctx, project.ID)
		if err != nil {
			missing = append(missing, project.Title)
			continue
		}
		depFile := catalog.LatestFileForVersion(files, gameVersion, channel)
		if depFile == nil {
			missing = append(missing, project.Title)
			continue
		}

		result, err := a.installArchive(ctx, depFile.DownloadURL, project.Title, catalog.Manifest{
			Source:    "curseforge",
			Slug:      project.Slug,
			ProjectID: project.ID,
			FileID:    depFile.ID,
			Version:   depFile.Display,
			Channel:   channel,
			IconURL:   project.Thumbnail,
		})
		if err != nil {
			missing = append(missing, project.Title)
			continue
		}

		installedIDs[project.ID] = true
		installed = append(installed, InstalledDependency{
			Folder:  result.Folder,
			Title:   project.Title,
			Slug:    project.Slug,
			Version: depFile.Display,
		})

		nested, nestedMissing := a.installDependencies(ctx, install, depFile, channel, seen, installedIDs)
		installed = append(installed, nested...)
		missing = append(missing, nestedMissing...)
	}
	return installed, missing
}

// installedProjectIDs lists the CurseForge project IDs recorded in manifests.
func (a *App) installedProjectIDs(install *wow.Install) map[int]bool {
	ids := map[int]bool{}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return ids
	}
	for _, addon := range addons {
		manifest, err := catalog.ReadManifest(addon.Path)
		if err == nil && manifest.Valid() && manifest.Source == "curseforge" && manifest.ProjectID != 0 {
			ids[manifest.ProjectID] = true
		}
	}
	return ids
}

// missingDependencies returns the TOC dependencies that no installed addon
// folder or embedded library provides.
func missingDependencies(deps []string, folders, libs map[string]bool) []string {
	var missing []string
	for _, dep := range deps {
		name := strings.ToLower(dep)
		if folders[name] || libs[name] {
			continue
		}
		missing = append(missing, dep)
	}
	return missing
}

// embeddedLibraries returns the folder names inside addons' Libs directories,
// so bundled libraries don't get reported as missing TOC dependencies.
func embeddedLibraries(addons []wow.Addon) map[string]bool {
	libs := map[string]bool{}
	for _, addon := range addons {
		entries, err := os.ReadDir(filepath.Join(addon.Path, "Libs"))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				libs[strings.ToLower(entry.Name())] = true
			}
		}
	}
	return libs
}
