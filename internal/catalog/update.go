package catalog

import (
	"context"
	"fmt"
	"strings"
)

// UpdateInfo describes whether an installed addon has a newer version.
type UpdateInfo struct {
	// Folder is the addon folder name.
	Folder string `json:"folder"`
	// CurrentVersion is the locally installed version.
	CurrentVersion string `json:"currentVersion"`
	// LatestVersion is the newest available version.
	LatestVersion string `json:"latestVersion"`
	// Available reports whether a newer version exists.
	Available bool `json:"available"`
	// Source is the provenance source (curseforge, github, wago, or
	// wowinterface).
	Source string `json:"source"`
	// Slug is the project slug or "owner/repo".
	Slug string `json:"slug"`
	// URL is a human-facing page for the project.
	URL string `json:"url"`
	// IconURL is the project icon, when the source provides one.
	IconURL string `json:"iconUrl"`
	// Manifest is the recorded provenance (used when updating).
	Manifest Manifest `json:"-"`
}

// CheckForUpdate compares the recorded provenance against the latest release
// of its source. gameVersion (e.g. "1.60.1") limits CurseForge files to the
// selected game flavor; pass "" when there is no flavor. Addons without a
// manifest are reported as untracked.
func CheckForUpdate(ctx context.Context, folder, addonDir, gameVersion string) (UpdateInfo, error) {
	return CheckForUpdateForFlavor(ctx, folder, addonDir, gameVersion, WagoFlavorForGameVersion(gameVersion))
}

// CheckForUpdateForFlavor is CheckForUpdate with an explicit Wago flavor, used
// for installs whose on-disk flavor is more precise than their game version.
func CheckForUpdateForFlavor(ctx context.Context, folder, addonDir, gameVersion, wagoFlavor string) (UpdateInfo, error) {
	manifest, err := ReadManifest(addonDir)
	if err != nil {
		if IsNoManifest(err) {
			return UpdateInfo{Folder: folder, CurrentVersion: "", Available: false}, nil
		}
		return UpdateInfo{}, err
	}

	info := UpdateInfo{
		Folder:         folder,
		CurrentVersion: manifest.Version,
		Source:         manifest.Source,
		Slug:           manifest.Slug,
		Manifest:       manifest,
	}

	switch manifest.Source {
	case SourceCurseForge:
		project, err := GetCurseForgeMod(ctx, manifest.Slug)
		if err != nil {
			return info, err
		}
		info.URL = project.URLs.Curseforge
		info.IconURL = project.Thumbnail
		latest := LatestFileForVersion(project.Files, gameVersion, manifest.UpdateChannel())
		if latest == nil {
			return info, nil
		}
		info.LatestVersion = latest.Display
		// CurseForge file IDs increase with upload time. A newer installed
		// file may no longer be listed (for example after a release was
		// pulled), in which case the newest available file is older and must
		// not be offered as a downgrade.
		info.Available = latest.ID > manifest.FileID || manifest.FileID == 0
	case SourceGitHub:
		release, err := HighestGitHubRelease(ctx, manifest.Slug)
		if err != nil {
			return info, err
		}
		info.URL = "https://github.com/" + manifest.Slug
		info.IconURL = GitHubAvatarURL(manifest.Slug)
		info.LatestVersion = release.Version
		info.Available = release.Tag != manifest.Tag
	case SourceWago:
		project, latest, err := WagoLatestRelease(ctx, manifest.Slug, wagoFlavor, manifest.UpdateChannel())
		if err != nil {
			return info, err
		}
		info.URL = project.URL
		info.IconURL = project.Thumbnail
		info.LatestVersion = latest.Label
		info.Available = latest.ID != manifest.ReleaseID
	case SourceWoWInterface:
		project, err := GetWoWInterfaceProject(ctx, manifest.Slug)
		if err != nil {
			return info, err
		}
		info.URL = project.URL
		info.IconURL = project.Thumbnail
		info.LatestVersion = project.Version
		recorded := manifest.ReleaseID
		if recorded == "" {
			recorded = manifest.Version
		} else {
			info.CurrentVersion = recorded
		}
		info.Available = project.Version != "" && VersionDiffers(project.Version, recorded)
	default:
		return info, fmt.Errorf("unknown source %q", manifest.Source)
	}

	// Held and pinned addons still report the latest version, but are never
	// offered as updates.
	switch manifest.UpdatePolicy() {
	case "hold", "pin":
		info.Available = false
	}
	return info, nil
}

// HighestGitHubRelease returns the newest non-draft release of a repo. Unlike
// /releases/latest it works for repos that publish only prereleases or betas.
func HighestGitHubRelease(ctx context.Context, repo string) (*GitHubRelease, error) {
	releases, err := AllGitHubReleases(ctx, repo, 10)
	if err != nil {
		return nil, err
	}
	if len(releases) == 0 {
		return nil, ErrNotFound
	}
	return &releases[0], nil
}

// AllGitHubReleases returns up to limit downloadable releases, newest first.
func AllGitHubReleases(ctx context.Context, repo string, limit int) ([]GitHubRelease, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases?per_page=%d", GitHubEndpoint, repo, limit)
	var releases []ghRelease
	if err := getJSON(ctx, endpoint, &releases, nil); err != nil {
		return nil, err
	}

	result := make([]GitHubRelease, 0, len(releases))
	for _, release := range releases {
		if release.Draft {
			continue
		}
		candidate, err := releaseFromGitHub(repo, release)
		if err != nil {
			continue
		}
		result = append(result, *candidate)
	}
	return result, nil
}

// VersionDiffers reports whether two version strings differ, ignoring a
// leading "v" and surrounding space.
func VersionDiffers(a, b string) bool {
	return normalizeVersion(a) != normalizeVersion(b)
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	return v
}
