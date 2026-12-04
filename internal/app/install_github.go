package app

import (
	"context"
	"fmt"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// InstallGitHub downloads and installs the latest GitHub release of a repo.
func (a *App) InstallGitHub(repo string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	ctx := a.currentContext()

	release, err := catalog.LatestGitHubRelease(ctx, repo)
	if err != nil {
		// Repos that publish only prereleases have no /releases/latest.
		release, err = catalog.HighestGitHubRelease(ctx, repo)
	}
	if err != nil {
		return InstallResult{}, err
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        "github",
			Repo:        repo,
			Version:     release.Version,
			Description: fmt.Sprintf("Install %s from GitHub", repo),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: release.Version,
			Source:  catalog.SourceGitHub + ":" + repo,
			Queued:  true,
		}, nil
	}
	return a.installGitHubRelease(ctx, *release, "")
}

// InstallGitHubTag installs a specific GitHub release, including prereleases
// and pinned tags.
func (a *App) InstallGitHubTag(repo, tag string) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}
	ctx := a.currentContext()

	release, err := catalog.GetGitHubReleaseByTag(ctx, repo, tag)
	if err != nil {
		return InstallResult{}, err
	}
	if isGameRunning() {
		if err := a.enqueueChange(QueuedChange{
			Kind:        "github",
			Repo:        repo,
			Tag:         release.Tag,
			Version:     release.Version,
			Description: fmt.Sprintf("Install %s (%s) from GitHub", repo, release.Tag),
		}); err != nil {
			return InstallResult{}, err
		}
		return InstallResult{
			Version: release.Version,
			Source:  catalog.SourceGitHub + ":" + repo,
			Queued:  true,
		}, nil
	}
	return a.installGitHubRelease(ctx, *release, "")
}

func (a *App) installGitHubRelease(ctx context.Context, release catalog.GitHubRelease, policy string) (InstallResult, error) {
	return a.installArchive(ctx, release.URL, release.Repo, catalog.Manifest{
		Source:  catalog.SourceGitHub,
		Slug:    release.Repo,
		Tag:     release.Tag,
		Version: release.Version,
		IconURL: catalog.GitHubAvatarURL(release.Repo),
		Policy:  policy,
	})
}
