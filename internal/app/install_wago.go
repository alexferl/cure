package app

import (
	"context"
	"fmt"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// InstallWago installs the latest stable Wago release for the selected flavor.
func (a *App) InstallWago(slug string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	ctx := a.currentContext()
	channel := "stable"
	project, release, err := catalog.WagoLatestRelease(ctx, slug, catalog.WagoFlavor(string(install.Flavor)), channel)
	if err != nil {
		return InstallResult{}, err
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        catalog.SourceWago,
			Slug:        slug,
			ReleaseID:   release.ID,
			Version:     release.Label,
			Channel:     channel,
			Description: fmt.Sprintf("Install %s from Wago", project.Name),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: release.Label,
			Source:  catalog.SourceWago + ":" + slug,
			Queued:  true,
		}, nil
	}
	return a.installWagoRelease(ctx, project, release, channel, "")
}

// InstallWagoRelease installs one Wago release chosen from the version picker.
func (a *App) InstallWagoRelease(slug, releaseID, channel string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	if channel != "" && !catalog.ValidChannel(channel) {
		return InstallResult{}, fmt.Errorf("unknown release channel %q", channel)
	}
	ctx := a.currentContext()
	project, release, err := catalog.WagoReleaseByID(ctx, slug, releaseID)
	if err != nil {
		return InstallResult{}, err
	}
	flavor := catalog.WagoFlavor(string(install.Flavor))
	if !release.SupportsFlavor(flavor) {
		return InstallResult{}, fmt.Errorf("%s has no release for %s: %w",
			project.Name, install.FlavorName, catalog.ErrNoCompatibleFile)
	}
	if channel == "" {
		channel = release.Stability
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        catalog.SourceWago,
			Slug:        slug,
			ReleaseID:   release.ID,
			Version:     release.Label,
			Channel:     channel,
			Description: fmt.Sprintf("Install %s (%s) from Wago", project.Name, release.Label),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: release.Label,
			Source:  catalog.SourceWago + ":" + slug,
			Queued:  true,
		}, nil
	}
	return a.installWagoRelease(ctx, project, release, channel, "")
}

func (a *App) installWagoRelease(ctx context.Context, project *catalog.WagoProject, release *catalog.WagoRelease, channel, policy string) (InstallResult, error) {
	if channel == "" {
		channel = "stable"
	}
	return a.installArchive(ctx, release.DownloadURL, project.Name, catalog.Manifest{
		Source:    catalog.SourceWago,
		Slug:      project.Slug,
		ReleaseID: release.ID,
		Version:   release.Label,
		Channel:   channel,
		IconURL:   project.Thumbnail,
		Policy:    policy,
	})
}
