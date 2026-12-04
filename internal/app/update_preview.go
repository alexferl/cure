package app

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// maxUpdatePreviewRunes keeps release notes readable in the detail panel.
const maxUpdatePreviewRunes = 20000

// UpdatePreviewDependency is one dependency added or removed by an update.
type UpdatePreviewDependency struct {
	// Name is the project title, or "Project <id>" when metadata is missing.
	Name string `json:"name"`
	// Slug is the catalog slug, when known.
	Slug string `json:"slug,omitempty"`
	// Installed reports whether the dependency is already installed.
	Installed bool `json:"installed"`
}

// UpdatePreview describes what applying an update would change.
type UpdatePreview struct {
	Folder         string `json:"folder"`
	Title          string `json:"title"`
	Source         string `json:"source"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	Available      bool   `json:"available"`
	// DownloadSize is the new archive size in bytes, when the source reports it.
	DownloadSize int64 `json:"downloadSize"`
	// PublishedAt is the source's upload or release timestamp.
	PublishedAt string `json:"publishedAt"`
	// Channel is the CurseForge release channel followed by the addon.
	Channel string `json:"channel"`
	// Changelog is plain-text release notes for the new version.
	Changelog string `json:"changelog"`
	// DependencyChangesKnown is false when the installed file's dependencies
	// cannot be read from the catalog (for example, GitHub releases).
	DependencyChangesKnown bool                      `json:"dependencyChangesKnown"`
	AddedDependencies      []UpdatePreviewDependency `json:"addedDependencies"`
	RemovedDependencies    []UpdatePreviewDependency `json:"removedDependencies"`
}

// PreviewUpdate collects the version, download size, changelog, and dependency
// changes for an available update without downloading or installing anything.
func (a *App) PreviewUpdate(folder string) (UpdatePreview, error) {
	install := a.currentInstall()
	if install == nil {
		return UpdatePreview{}, wow.ErrNoInstall
	}
	manifest, err := catalog.ReadManifest(filepath.Join(install.AddOnsPath, folder))
	if err != nil {
		if catalog.IsNoManifest(err) {
			return UpdatePreview{}, errUntrackedAddon
		}
		return UpdatePreview{}, err
	}
	if !manifest.Valid() {
		return UpdatePreview{}, errUntrackedAddon
	}
	ctx := a.currentContext()

	preview := UpdatePreview{
		Folder:              folder,
		Title:               folder,
		Source:              manifest.Source,
		CurrentVersion:      manifest.Version,
		AddedDependencies:   []UpdatePreviewDependency{},
		RemovedDependencies: []UpdatePreviewDependency{},
	}

	switch manifest.Source {
	case catalog.SourceCurseForge:
		project, err := catalog.GetCurseForgeMod(ctx, manifest.Slug)
		if err != nil {
			return UpdatePreview{}, err
		}
		file := catalog.LatestFileForVersion(project.Files, catalog.GameVersion(install.Interface), manifest.UpdateChannel())
		if file == nil {
			return UpdatePreview{}, fmt.Errorf("%s has no file for %s: %w",
				project.Title, install.FlavorName, catalog.ErrNoCompatibleFile)
		}
		preview.Title = project.Title
		preview.LatestVersion = file.Display
		preview.Available = file.ID != manifest.FileID
		preview.DownloadSize = file.FileSize
		preview.PublishedAt = file.UploadedAt
		preview.Channel = manifest.UpdateChannel()
		if changelog, err := catalog.GetCurseForgeFileChangelog(ctx, project.ID, file.ID); err == nil {
			preview.Changelog = truncateUpdatePreview(changelog)
		}

		current := catalog.ResolveCurseForgeFileID(project, manifest.FileID)
		if current != nil {
			preview.DependencyChangesKnown = true
			currentIDs := requiredDependencyIDs(current)
			latestIDs := requiredDependencyIDs(file)
			installedIDs := a.installedProjectIDs(install)
			preview.AddedDependencies = a.previewDependencies(ctx, dependencyIDDifference(latestIDs, currentIDs), installedIDs)
			preview.RemovedDependencies = a.previewDependencies(ctx, dependencyIDDifference(currentIDs, latestIDs), installedIDs)
		}
	case catalog.SourceGitHub:
		release, err := catalog.HighestGitHubRelease(ctx, manifest.Slug)
		if err != nil {
			return UpdatePreview{}, err
		}
		preview.Title = manifest.Slug
		preview.LatestVersion = release.Version
		preview.Available = release.Tag != manifest.Tag
		preview.DownloadSize = release.Size
		preview.PublishedAt = release.PublishedAt
		preview.Changelog = truncateUpdatePreview(release.Body)
	case catalog.SourceWago:
		project, release, err := catalog.WagoLatestRelease(ctx, manifest.Slug,
			catalog.WagoFlavor(string(install.Flavor)), manifest.UpdateChannel())
		if err != nil {
			return UpdatePreview{}, err
		}
		preview.Title = project.Name
		preview.LatestVersion = release.Label
		preview.Available = release.ID != manifest.ReleaseID
		preview.DownloadSize = release.Size
		preview.PublishedAt = release.CreatedAt
		preview.Channel = manifest.UpdateChannel()
		preview.Changelog = truncateUpdatePreview(release.Changelog)
	case catalog.SourceWoWInterface:
		project, err := catalog.GetWoWInterfaceProject(ctx, manifest.Slug)
		if err != nil {
			return UpdatePreview{}, err
		}
		preview.Title = project.Name
		preview.LatestVersion = project.Version
		recorded := manifest.ReleaseID
		if recorded == "" {
			recorded = manifest.Version
		} else {
			preview.CurrentVersion = recorded
		}
		preview.Available = project.Version != "" && catalog.VersionDiffers(project.Version, recorded)
		preview.DownloadSize = project.Size
		preview.PublishedAt = project.Updated
		preview.Changelog = truncateUpdatePreview(project.Changelog)
	default:
		return UpdatePreview{}, fmt.Errorf("unknown source %q", manifest.Source)
	}
	return preview, nil
}

func requiredDependencyIDs(file *catalog.CFFile) map[int]bool {
	ids := make(map[int]bool, len(file.Dependencies))
	for _, dependency := range file.Dependencies {
		if dependency.RelationType == catalog.RelationRequired {
			ids[dependency.ModID] = true
		}
	}
	return ids
}

func dependencyIDDifference(left, right map[int]bool) map[int]bool {
	difference := make(map[int]bool)
	for id := range left {
		if !right[id] {
			difference[id] = true
		}
	}
	return difference
}

func (a *App) previewDependencies(ctx context.Context, ids, installedIDs map[int]bool) []UpdatePreviewDependency {
	dependencies := make([]UpdatePreviewDependency, 0, len(ids))
	for id := range ids {
		dependency := UpdatePreviewDependency{
			Name:      fmt.Sprintf("Project %d", id),
			Installed: installedIDs[id],
		}
		if project, err := catalog.GetCurseForgeModByID(ctx, id); err == nil {
			dependency.Name = project.Title
			dependency.Slug = project.Slug
		}
		dependencies = append(dependencies, dependency)
	}
	sort.Slice(dependencies, func(i, j int) bool {
		left := strings.ToLower(dependencies[i].Name)
		right := strings.ToLower(dependencies[j].Name)
		if left != right {
			return left < right
		}
		return dependencies[i].Slug < dependencies[j].Slug
	})
	return dependencies
}

func truncateUpdatePreview(text string) string {
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > maxUpdatePreviewRunes {
		text = string(runes[:maxUpdatePreviewRunes]) + "..."
	}
	return text
}
