package app

import (
	"context"
	"fmt"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// InstallWoWInterface installs the current file of a WoWInterface addon.
func (a *App) InstallWoWInterface(slug string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	ctx := a.currentContext()
	return a.installWoWInterface(ctx, install, slug, "")
}

func (a *App) installWoWInterface(ctx context.Context, install *wow.Install, slug, policy string) (InstallResult, error) {
	project, err := catalog.GetWoWInterfaceProject(ctx, slug)
	if err != nil {
		return InstallResult{}, err
	}
	if !project.SupportsGameVersion(catalog.GameVersion(install.Interface)) {
		return InstallResult{}, fmt.Errorf("%s has no file for %s: %w",
			project.Name, install.FlavorName, catalog.ErrNoCompatibleFile)
	}
	downloadURL, err := catalog.WoWInterfaceDownloadURL(ctx, slug)
	if err != nil {
		return InstallResult{}, err
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        catalog.SourceWoWInterface,
			Slug:        slug,
			Version:     project.Version,
			Description: fmt.Sprintf("Install %s from WoWInterface", project.Name),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: project.Version,
			Source:  catalog.SourceWoWInterface + ":" + slug,
			Queued:  true,
		}, nil
	}
	return a.installArchive(ctx, downloadURL, project.Name, catalog.Manifest{
		Source:    catalog.SourceWoWInterface,
		Slug:      slug,
		ReleaseID: project.Version,
		Version:   project.Version,
		IconURL:   project.Thumbnail,
		Policy:    policy,
	})
}
