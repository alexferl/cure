package app

import (
	"fmt"
	"strconv"

	"github.com/alexferl/cure/internal/catalog"
)

// InstallResult describes a completed install.
type InstallResult struct {
	Folder  string `json:"folder"`
	Version string `json:"version"`
	Source  string `json:"source"`
	Files   int    `json:"files"`
	// Queued means the game was running, so the install was queued for later.
	Queued bool `json:"queued"`
	// Dependencies are required projects installed alongside the addon.
	Dependencies []InstalledDependency `json:"dependencies,omitempty"`
	// MissingDependencies are required dependencies that could not be installed.
	MissingDependencies []string `json:"missingDependencies,omitempty"`
}

// InstallRelease installs a release returned by GetAddonReleases.
func (a *App) InstallRelease(source, slug, releaseID, channel string) (InstallResult, error) {
	switch source {
	case "", catalog.SourceCurseForge:
		fileID, err := strconv.Atoi(releaseID)
		if err != nil {
			return InstallResult{}, fmt.Errorf("invalid CurseForge file ID %q", releaseID)
		}
		return a.InstallCurseForgeFile(slug, fileID, channel)
	case catalog.SourceWago:
		return a.InstallWagoRelease(slug, releaseID, channel)
	case catalog.SourceGitHub:
		return a.InstallGitHubTag(slug, releaseID)
	case catalog.SourceWoWInterface:
		return a.InstallWoWInterface(slug)
	default:
		return InstallResult{}, fmt.Errorf("unknown source %q", source)
	}
}
