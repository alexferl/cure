package app

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Search looks up addons in the catalog. CurseForge results are restricted to
// the selected install's game flavor and, when categoryID is non-zero, to one
// category. GitHub, Wago, and WoWInterface are searched by name (Wago also by
// flavor). A CurseForge slug or URL in the query adds the matching CF project
// directly. An empty query is allowed when browsing a category, so users can
// browse without typing a search term.
func (a *App) Search(query string, categoryID int) ([]catalog.SearchResult, error) {
	gameVersion := ""
	wagoFlavor := ""
	if install := a.currentInstall(); install != nil {
		gameVersion = catalog.GameVersion(install.Interface)
		wagoFlavor = catalog.WagoFlavor(string(install.Flavor))
	}
	return a.searchWithContext(a.currentContext(), query, gameVersion, categoryID, wagoFlavor)
}

// GetCurseForgeCategories lists the catalog categories for the Browse filter.
func (a *App) GetCurseForgeCategories() ([]catalog.CFCategory, error) {
	return catalog.GetCurseForgeCategories(a.currentContext())
}

// GetCurseForgeProject fetches a CurseForge project by slug.
func (a *App) GetCurseForgeProject(slug string) (*catalog.CFProject, error) {
	return catalog.GetCurseForgeMod(a.currentContext(), slug)
}

// GetProjectDetails returns a catalog project's description, screenshots, and
// latest changelog for the Browse details panel. source selects the catalog;
// an empty source means CurseForge for compatibility with older callers.
func (a *App) GetProjectDetails(source, slug string) (*catalog.ProjectDetails, error) {
	install := a.currentInstall()
	gameVersion := ""
	if install != nil {
		gameVersion = catalog.GameVersion(install.Interface)
	}
	ctx := a.currentContext()
	switch source {
	case "", catalog.SourceCurseForge:
		return catalog.GetCurseForgeDetails(ctx, slug, gameVersion)
	case catalog.SourceWago:
		project, err := catalog.GetWagoProject(ctx, slug)
		if err != nil {
			return nil, err
		}
		details := project.Details()
		if install != nil {
			if release, ok := project.Releases[catalog.WagoFlavor(string(install.Flavor))]; ok {
				details.ChangelogVersion = release.Label
				details.Changelog = catalog.HTMLToText(release.Changelog)
			}
		}
		return details, nil
	case catalog.SourceWoWInterface:
		project, err := catalog.GetWoWInterfaceProject(ctx, slug)
		if err != nil {
			return nil, err
		}
		return project.Details(), nil
	default:
		return nil, fmt.Errorf("details are not available for source %q", source)
	}
}

// GetAddonReleases lists installable versions for a project. CurseForge and
// Wago are filtered to the selected game flavor; GitHub lists releases newest
// first, including prereleases.
func (a *App) GetAddonReleases(source, slug string) ([]catalog.Release, error) {
	install := a.currentInstall()
	ctx := a.currentContext()

	switch source {
	case "", catalog.SourceCurseForge:
		if install == nil {
			return nil, wow.ErrNoInstall
		}
		project, err := catalog.GetCurseForgeMod(ctx, slug)
		if err != nil {
			return nil, err
		}
		files := catalog.FilesForVersion(project.Files, catalog.GameVersion(install.Interface))
		releases := make([]catalog.Release, 0, len(files))
		for _, file := range files {
			releases = append(releases, catalog.Release{
				ID:          strconv.Itoa(file.ID),
				Display:     file.Display,
				Name:        file.Name,
				Version:     file.Version,
				Channel:     file.Channel,
				Size:        file.FileSize,
				PublishedAt: file.UploadedAt,
			})
		}
		return releases, nil
	case catalog.SourceWago:
		if install == nil {
			return nil, wow.ErrNoInstall
		}
		return catalog.WagoReleases(ctx, slug, catalog.WagoFlavor(string(install.Flavor)))
	case catalog.SourceGitHub:
		releases, err := catalog.AllGitHubReleases(ctx, slug, 30)
		if err != nil {
			return nil, err
		}
		result := make([]catalog.Release, 0, len(releases))
		for _, release := range releases {
			channel := "stable"
			if release.Prerelease {
				channel = "prerelease"
			}
			result = append(result, catalog.Release{
				ID:          release.Tag,
				Display:     release.Tag,
				Name:        release.Name,
				Version:     release.Version,
				Channel:     channel,
				Size:        release.Size,
				PublishedAt: release.PublishedAt,
				Prerelease:  release.Prerelease,
			})
		}
		return result, nil
	case catalog.SourceWoWInterface:
		project, err := catalog.GetWoWInterfaceProject(ctx, slug)
		if err != nil {
			return nil, err
		}
		return []catalog.Release{{
			ID:          project.Slug,
			Display:     project.Version,
			Name:        project.Name,
			Version:     project.Version,
			Channel:     "stable",
			Size:        project.Size,
			PublishedAt: project.Updated,
		}}, nil
	default:
		return nil, fmt.Errorf("unknown source %q", source)
	}
}

// CatalogStatus reports whether each catalog source is reachable.
type CatalogStatus struct {
	CurseForge   bool `json:"curseforge"`
	GitHub       bool `json:"github"`
	Wago         bool `json:"wago"`
	WoWInterface bool `json:"wowinterface"`
}

// GetCatalogStatus probes all sources.
func (a *App) GetCatalogStatus() CatalogStatus {
	ctx := a.currentContext()
	status := CatalogStatus{}
	if _, err := catalog.SearchCurseForge(ctx, "weakauras", "", 0); err == nil {
		status.CurseForge = true
	}
	if _, err := catalog.SearchGitHub(ctx, "weakauras"); err == nil {
		status.GitHub = true
	}
	if _, err := catalog.SearchWago(ctx, "weakauras", ""); err == nil {
		status.Wago = true
	}
	if _, err := catalog.SearchWoWInterface(ctx, "weakauras"); err == nil {
		status.WoWInterface = true
	}
	return status
}

// OpenProject opens a project page in the system browser.
func (a *App) OpenProject(url string) error {
	return application.Get().Browser.OpenURL(url)
}

// RevealAddon opens an addon's folder in the file manager.
func (a *App) RevealAddon(folder string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	return application.Get().Browser.OpenFile(filepath.Join(install.AddOnsPath, folder))
}
