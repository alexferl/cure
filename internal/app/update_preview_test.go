package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestUpdatePreviewCurseForge(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	writeAddonTOC(t, addons, "OldLib", "## Interface: 16001\n## Title: OldLib\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10,
		Version: "1.0", Channel: "stable", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.WriteManifest(filepath.Join(addons, "OldLib"), catalog.Manifest{
		Source: "curseforge", Slug: "oldlib", ProjectID: 2,
		Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("slug") != "some" {
			_, _ = w.Write([]byte(`{"data": []}`))
			return
		}
		_, _ = w.Write([]byte(`{"data": [{"id": 1, "name": "Some", "slug": "some",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/some"}, "logo": {}}]}`))
	})
	mux.HandleFunc("/mods/1/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data": [
			{"id": 20, "displayName": "Some-2.0", "fileName": "Some-2.0.zip", "releaseType": 1,
			 "fileDate": "2026-02-01T00:00:00Z", "fileLength": 1234, "gameVersions": ["1.60.1"],
			 "downloadUrl": "%s/some-20.zip",
			 "dependencies": [
				{"modId": 3, "relationType": 3},
				{"modId": 5, "relationType": 3},
				{"modId": 4, "relationType": 2}
			 ]},
			{"id": 10, "displayName": "Some-1.0", "fileName": "Some-1.0.zip", "releaseType": 1,
			 "fileDate": "2026-01-01T00:00:00Z", "fileLength": 1000, "gameVersions": ["1.60.1"],
			 "downloadUrl": "%s/some-10.zip",
			 "dependencies": [
				{"modId": 2, "relationType": 3},
				{"modId": 3, "relationType": 3},
				{"modId": 4, "relationType": 1}
			 ]}
		]}`, base, base)
	})
	mux.HandleFunc("/mods/1/files/20/changelog", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": "<p>New stuff</p><p>And more</p>"}`))
	})
	mux.HandleFunc("/mods/2", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": {"id": 2, "name": "OldLib", "slug": "oldlib"}}`))
	})
	mux.HandleFunc("/mods/5", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": {"id": 5, "name": "NewLib", "slug": "newlib"}}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withCatalogEndpoint(t, server.URL)

	app := &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}
	preview, err := app.PreviewUpdate("Some")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Title != "Some" || preview.Source != "curseforge" {
		t.Errorf("preview = %+v", preview)
	}
	if preview.CurrentVersion != "1.0" || preview.LatestVersion != "Some-2.0" || !preview.Available {
		t.Errorf("versions = %+v", preview)
	}
	if preview.DownloadSize != 1234 || preview.PublishedAt != "2026-02-01T00:00:00Z" || preview.Channel != "stable" {
		t.Errorf("metadata = %+v", preview)
	}
	if !strings.Contains(preview.Changelog, "New stuff") || !strings.Contains(preview.Changelog, "And more") {
		t.Errorf("changelog = %q", preview.Changelog)
	}
	if !preview.DependencyChangesKnown {
		t.Error("dependency changes reported as unknown")
	}
	if len(preview.AddedDependencies) != 1 {
		t.Fatalf("added = %+v", preview.AddedDependencies)
	}
	if added := preview.AddedDependencies[0]; added.Name != "NewLib" || added.Slug != "newlib" || added.Installed {
		t.Errorf("added = %+v", added)
	}
	if len(preview.RemovedDependencies) != 1 {
		t.Fatalf("removed = %+v", preview.RemovedDependencies)
	}
	if removed := preview.RemovedDependencies[0]; removed.Name != "OldLib" || !removed.Installed {
		t.Errorf("removed = %+v", removed)
	}

	// If the catalog no longer lists the installed file, dependency changes
	// cannot be compared, but the version and changelog are still available.
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 999,
		Version: "1.0", Channel: "stable", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	unknown, err := app.PreviewUpdate("Some")
	if err != nil {
		t.Fatal(err)
	}
	if unknown.DependencyChangesKnown || len(unknown.AddedDependencies) != 0 || len(unknown.RemovedDependencies) != 0 {
		t.Errorf("unknown dependencies = %+v", unknown)
	}
	if unknown.LatestVersion != "Some-2.0" || unknown.Changelog == "" {
		t.Errorf("unknown preview = %+v", unknown)
	}
}

func TestUpdatePreviewGitHub(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	flavor := filepath.Join(t.TempDir(), "_retail_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Repo", "## Interface: 120107\n## Title: Repo\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Repo"), catalog.Manifest{
		Source: "github", Slug: "owner/repo", Tag: "v1.0.0",
		Version: "1.0", Interface: "120107",
	}); err != nil {
		t.Fatal(err)
	}

	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/releases", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `[{"tag_name": "v2.0.0", "name": "v2.0.0",
			"body": "## Changes\n- Faster", "published_at": "2026-02-01T00:00:00Z",
			"assets": [{"name": "repo.zip", "browser_download_url": "%s/repo.zip", "size": 4321}]}]`, base)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withGitHubEndpoint(t, server.URL)

	app := &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorRetail,
		FlavorName: "Retail",
		Interface:  "120107",
		AddOnsPath: addons,
	}}
	preview, err := app.PreviewUpdate("Repo")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Title != "owner/repo" || preview.Source != "github" {
		t.Errorf("preview = %+v", preview)
	}
	if preview.CurrentVersion != "1.0" || preview.LatestVersion != "2.0.0" || !preview.Available {
		t.Errorf("versions = %+v", preview)
	}
	if preview.DownloadSize != 4321 || preview.PublishedAt != "2026-02-01T00:00:00Z" {
		t.Errorf("metadata = %+v", preview)
	}
	if !strings.Contains(preview.Changelog, "Faster") {
		t.Errorf("changelog = %q", preview.Changelog)
	}
	if preview.DependencyChangesKnown || len(preview.AddedDependencies) != 0 || len(preview.RemovedDependencies) != 0 {
		t.Errorf("dependencies = %+v", preview)
	}
}

func TestUpdatePreviewGuards(t *testing.T) {
	app := &App{}
	if _, err := app.PreviewUpdate("Some"); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("err = %v, want no-install", err)
	}

	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	app.install = &wow.Install{Path: t.TempDir(), AddOnsPath: addons, Interface: "16001"}
	if _, err := app.PreviewUpdate("Missing"); err == nil {
		t.Error("missing addon preview succeeded")
	}
	writeAddonTOC(t, addons, "Untracked", "## Interface: 16001\n## Title: Untracked\n")
	if _, err := app.PreviewUpdate("Untracked"); !errors.Is(err, errUntrackedAddon) {
		t.Errorf("err = %v, want untracked", err)
	}
}

func TestTruncateUpdatePreview(t *testing.T) {
	short := "  hello  "
	if got := truncateUpdatePreview(short); got != "hello" {
		t.Errorf("short = %q", got)
	}
	long := strings.Repeat("x", maxUpdatePreviewRunes+10)
	got := truncateUpdatePreview(long)
	if len([]rune(got)) != maxUpdatePreviewRunes+3 {
		t.Errorf("truncated length = %d", len([]rune(got)))
	}
	if !strings.HasSuffix(got, "...") {
		t.Error("truncated text has no ellipsis")
	}
}
