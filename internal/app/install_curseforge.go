package app

import (
	"context"
	"fmt"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// InstallCurseForge downloads and installs the newest file for a project
// within the given release channel. An explicit version (display name) is
// installed as-is. An empty channel means stable.
func (a *App) InstallCurseForge(slug, version, channel string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	if channel != "" && !catalog.ValidChannel(channel) {
		return InstallResult{}, fmt.Errorf("unknown release channel %q", channel)
	}
	ctx := a.currentContext()

	project, err := catalog.GetCurseForgeMod(ctx, slug)
	if err != nil {
		return InstallResult{}, err
	}

	var file *catalog.CFFile
	if version == "" {
		file = catalog.LatestFileForVersion(project.Files, catalog.GameVersion(install.Interface), channel)
	} else {
		file = catalog.ResolveCurseForgeFile(project, version)
		if file != nil && !catalog.FileSupportsVersion(*file, catalog.GameVersion(install.Interface)) {
			return InstallResult{}, fmt.Errorf("%s has no file for %s: %w",
				project.Title, install.FlavorName, catalog.ErrNoCompatibleFile)
		}
	}
	if file == nil {
		if version == "" {
			return InstallResult{}, fmt.Errorf("%s has no file for %s: %w",
				project.Title, install.FlavorName, catalog.ErrNoCompatibleFile)
		}
		return InstallResult{}, catalog.ErrNotFound
	}
	if channel == "" {
		channel = catalog.FileChannel(file.ReleaseType)
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        "curseforge",
			Slug:        slug,
			FileID:      file.ID,
			Version:     file.Display,
			Channel:     channel,
			Description: fmt.Sprintf("Install %s (%s) from CurseForge", project.Title, file.Display),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: file.Display,
			Source:  "curseforge:" + slug,
			Queued:  true,
		}, nil
	}
	return a.installCurseForgeFile(ctx, slug, project, file, channel)
}

// InstallCurseForgeFile installs one specific file of a project, identified by
// its CurseForge file ID.
func (a *App) InstallCurseForgeFile(slug string, fileID int, channel string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	if channel != "" && !catalog.ValidChannel(channel) {
		return InstallResult{}, fmt.Errorf("unknown release channel %q", channel)
	}
	ctx := a.currentContext()

	project, err := catalog.GetCurseForgeMod(ctx, slug)
	if err != nil {
		return InstallResult{}, err
	}
	file := catalog.ResolveCurseForgeFileID(project, fileID)
	if file == nil {
		return InstallResult{}, catalog.ErrNotFound
	}
	if !catalog.FileSupportsVersion(*file, catalog.GameVersion(install.Interface)) {
		return InstallResult{}, fmt.Errorf("%s has no file for %s: %w",
			project.Title, install.FlavorName, catalog.ErrNoCompatibleFile)
	}
	if channel == "" {
		channel = catalog.FileChannel(file.ReleaseType)
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        "curseforge",
			Slug:        slug,
			FileID:      file.ID,
			Version:     file.Display,
			Channel:     channel,
			Description: fmt.Sprintf("Install %s (%s) from CurseForge", project.Title, file.Display),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: file.Display,
			Source:  "curseforge:" + slug,
			Queued:  true,
		}, nil
	}
	return a.installCurseForgeFile(ctx, slug, project, file, channel)
}

func (a *App) installCurseForgeFile(ctx context.Context, slug string, project *catalog.CFProject, file *catalog.CFFile, channel string) (InstallResult, error) {
	result, err := a.installArchive(ctx, file.DownloadURL, project.Title, catalog.Manifest{
		Source:    "curseforge",
		Slug:      slug,
		ProjectID: project.ID,
		FileID:    file.ID,
		Version:   file.Display,
		Channel:   channel,
		IconURL:   project.Thumbnail,
	})
	if err != nil {
		return result, err
	}
	result.Dependencies, result.MissingDependencies = a.installRequiredDependencies(ctx, project.ID, file, channel)
	return result, nil
}
