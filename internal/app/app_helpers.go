package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// errNoCharacter is returned when a character must be selected for an action.
var errNoCharacter = errors.New("choose a character first")

// errUntrackedAddon is returned when an addon has no recorded provenance.
var errUntrackedAddon = errors.New("this addon wasn't installed by Cure, so it can't be updated automatically")

// errGameRunning is returned when a write would race with a running client.
var errGameRunning = errors.New("World of Warcraft is running; close the game to change addon state")

// isGameRunning is a seam over wow.RunningGame so tests can simulate a live
// client.
var isGameRunning = wow.RunningGame

// currentContext returns the app context, or a background context in tests.
func (a *App) currentContext() context.Context {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

// currentInstall returns the selected install, or nil.
func (a *App) currentInstall() *wow.Install {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.install
}

// installInfo converts an install to the frontend view.
func installInfo(install *wow.Install) InstallInfo {
	if install == nil {
		return InstallInfo{}
	}
	return InstallInfo{
		Detected:    true,
		Root:        install.Root,
		Flavor:      string(install.Flavor),
		Name:        install.FlavorName,
		Path:        install.Path,
		AddOns:      install.AddOnsPath,
		Version:     install.Interface,
		GameRunning: isGameRunning(),
	}
}

// describeInstall turns a user-chosen directory into an Install. The directory
// may be the WoW root or a flavor folder such as _forever_.
func describeInstall(dir string) (wow.Install, bool) {
	base := filepath.Base(dir)
	if strings.HasPrefix(base, "_") {
		installs, err := wow.Detect(filepath.Dir(dir))
		if err != nil {
			return wow.Install{}, false
		}
		for _, install := range installs {
			if filepath.Clean(install.Path) == filepath.Clean(dir) {
				return install, true
			}
		}
		return wow.Install{}, false
	}
	installs, err := wow.Detect(dir)
	if err != nil || len(installs) == 0 {
		return wow.Install{}, false
	}
	return installs[0], true
}

// installArchive downloads a URL, inspects the archive for addon folders,
// extracts them into the selected install, and records provenance for every
// extracted folder so future updates can be detected.
func (a *App) installArchive(ctx context.Context, rawURL, displayName string, manifest catalog.Manifest) (InstallResult, error) {
	install := a.currentInstall()
	if install == nil {
		return InstallResult{}, wow.ErrNoInstall
	}

	archive, err := catalog.Download(ctx, rawURL)
	if err != nil {
		return InstallResult{}, fmt.Errorf("download %s: %w", displayName, err)
	}
	defer archive.Close()

	dirs, err := catalog.Inspect(archive.Path)
	if err != nil {
		return InstallResult{}, fmt.Errorf("inspect %s: %w", displayName, err)
	}

	folders := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		folders = append(folders, dir.Folder)
	}
	if err := catalog.Extract(archive.Path, install.AddOnsPath, folders); err != nil {
		return InstallResult{}, fmt.Errorf("extract %s: %w", displayName, err)
	}

	primary := dirs[0].Folder
	for _, dir := range dirs {
		if dir.TOC.Interface != "" {
			primary = dir.Folder
			break
		}
	}

	// Record provenance in every extracted folder. Multi-folder addons (e.g.
	// WeakAuras ships WeakAuras, WeakAurasOptions, ...) share one manifest.
	manifest.Interface = install.Interface
	manifest.InstalledAt = time.Now().UTC()
	resultVersion := manifest.Version
	for _, dir := range dirs {
		folderManifest := manifest
		folderManifest.Version = dir.TOC.Version
		// Version installs and updates keep the addon's existing policy
		// unless the caller set one explicitly (checkpoint restore does).
		if folderManifest.Policy == "" {
			if existing, err := catalog.ReadManifest(filepath.Join(install.AddOnsPath, dir.Folder)); err == nil {
				folderManifest.Policy = existing.Policy
			}
		}
		if err := catalog.WriteManifest(filepath.Join(install.AddOnsPath, dir.Folder), folderManifest); err != nil {
			return InstallResult{}, fmt.Errorf("record provenance for %s: %w", dir.Folder, err)
		}
		resultVersion = folderManifest.Version
	}

	return InstallResult{
		Folder:  primary,
		Version: resultVersion,
		Source:  manifest.Source + ":" + manifest.Slug,
		Files:   len(dirs),
	}, nil
}

// searchWithContext searches CurseForge, GitHub, Wago, and WoWInterface
// together. CurseForge is the primary source (it hosts most addons) and is
// restricted to gameVersion when one is given; Wago is restricted to the
// selected flavor. A CurseForge URL or slug in the query is also resolved
// directly, so pasting a link always lands on the right project.
func (a *App) searchWithContext(ctx context.Context, query, gameVersion string, categoryID int, wagoFlavor string) ([]catalog.SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" && categoryID == 0 {
		return nil, nil
	}

	// CurseForge drives the main results.
	results, cfErr := catalog.SearchCurseForge(ctx, query, gameVersion, categoryID)
	if cfErr != nil && !errors.Is(cfErr, catalog.ErrAPIUnavailable) {
		return nil, cfErr
	}

	var githubResults, wagoResults, wowiResults []catalog.SearchResult
	var githubErr, wagoErr, wowiErr error
	if query != "" {
		// The secondary sources are additive and can run together; a failure
		// in one does not hide results from the others.
		var wg sync.WaitGroup
		wg.Add(3)
		go func() {
			defer wg.Done()
			githubResults, githubErr = catalog.SearchGitHub(ctx, query)
		}()
		go func() {
			defer wg.Done()
			wagoResults, wagoErr = catalog.SearchWago(ctx, query, wagoFlavor)
		}()
		go func() {
			defer wg.Done()
			wowiResults, wowiErr = catalog.SearchWoWInterface(ctx, query)
		}()
		wg.Wait()
		if githubErr == nil {
			results = append(results, githubResults...)
		}
		if wagoErr == nil {
			results = append(results, wagoResults...)
		}
		if wowiErr == nil {
			results = append(results, wowiResults...)
		}
	}

	// A pasted URL or explicit addon:<slug> resolves even when the search
	// index would not rank it first.
	if slug := curseForgeSlug(query); slug != "" {
		results = append([]catalog.SearchResult{{
			Source: catalog.SourceCurseForge,
			Slug:   slug,
		}}, results...)
		if project, err := catalog.GetCurseForgeMod(ctx, slug); err == nil {
			results[0].ID = int64(project.ID)
			results[0].Name = project.Title
			results[0].Summary = project.Summary
			results[0].Thumbnail = project.Thumbnail
			results[0].Downloads = project.Downloads.Total
			results[0].URL = project.URLs.Curseforge
		} else {
			results = results[1:]
		}
	}

	// If CurseForge failed and no secondary source answered, surface its
	// error instead of an empty search.
	if cfErr != nil && len(results) == 0 {
		secondaryOK := query != "" && (githubErr == nil || wagoErr == nil || wowiErr == nil)
		if !secondaryOK {
			if query != "" {
				return nil, githubErr
			}
			return nil, cfErr
		}
	}
	return results, nil
}

// curseForgeSlug extracts a slug from a curseforge URL, an addon: prefix, or
// a bare slug-shaped query.
func curseForgeSlug(query string) string {
	q := strings.TrimSpace(query)
	explicit := strings.HasPrefix(q, "addon:")
	q = strings.TrimPrefix(q, "addon:")
	q = strings.TrimSuffix(q, "/")
	if q == "" {
		return ""
	}

	if strings.Contains(q, "curseforge.com") {
		if _, rest, ok := strings.Cut(q, "/addons/"); ok {
			slug, _, _ := strings.Cut(rest, "/")
			return slug
		}
		return ""
	}

	// A bare "addon:<slug>" query is always treated as a CF slug; this makes
	// "addon:weakauras-2" and "addon:lfg-how-it-should-be" resolve directly.
	if explicit {
		return q
	}
	return ""
}

// installConfigPath returns the file that remembers the chosen install:
// ~/.config/cure/install.
func installConfigPath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "install")
}

func (a *App) savedInstallPath() string {
	path := installConfigPath()
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (a *App) persistInstallPath(path string) {
	cache := installConfigPath()
	if cache == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		log.Printf("Cure: remember install: %v", err)
		return
	}
	if err := os.WriteFile(cache, []byte(path+"\n"), 0o644); err != nil {
		log.Printf("Cure: remember install: %v", err)
	}
}
