package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestApplyPackInstallsAndAppliesState(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	oldRunning := isGameRunning
	t.Cleanup(func() { isGameRunning = oldRunning })
	isGameRunning = func() bool { return false }

	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("slug") != "alpha" {
			_, _ = w.Write([]byte(`{"data": []}`))
			return
		}
		_, _ = w.Write([]byte(`{"data": [{"id": 1, "name": "Alpha", "slug": "alpha",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/alpha"}, "logo": {}}]}`))
	})
	mux.HandleFunc("/mods/1/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data": [
			{"id": 10, "displayName": "Alpha-1.0", "fileName": "Alpha-1.0.zip", "releaseType": 1,
			 "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"], "downloadUrl": "%s/alpha-10.zip"}
		]}`, base)
	})
	mux.HandleFunc("/alpha-10.zip", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(addonZip(t, "Alpha"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withCatalogEndpoint(t, server.URL)

	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	app := &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}
	character := t.TempDir()

	pack := Pack{
		Format:  packFormat,
		Version: packVersion,
		Name:    "Raid",
		Addons: []PackAddon{
			{Folder: "Alpha", Title: "Alpha", Enabled: false, Source: "curseforge", Slug: "alpha", FileID: 10, Channel: "stable"},
			{Folder: "Ghost", Title: "Ghost", Enabled: true},
		},
	}
	code, err := encodePack(pack)
	if err != nil {
		t.Fatal(err)
	}
	result, err := app.ImportPackCode(character, code)
	if err != nil {
		t.Fatal(err)
	}
	if result.Installed != 1 || result.Enabled != 1 || result.AlreadyInstalled != 0 {
		t.Errorf("result = %+v", result)
	}
	if len(result.Unavailable) != 1 || result.Unavailable[0] != "Ghost" {
		t.Errorf("unavailable = %+v", result.Unavailable)
	}
	if len(result.Failed) != 0 {
		t.Errorf("failed = %+v", result.Failed)
	}
	if result.Profile != "Raid" {
		t.Errorf("profile = %q", result.Profile)
	}

	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Alpha"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 10 || manifest.Source != "curseforge" {
		t.Errorf("manifest = %+v", manifest)
	}
	state, err := wow.ReadState(character)
	if err != nil {
		t.Fatal(err)
	}
	if enabled, ok := state["Alpha"]; !ok || enabled {
		t.Errorf("state = %+v", state)
	}
	profiles, err := app.ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].Name != "Raid" || profiles[0].Addons != 1 {
		t.Errorf("profiles = %+v", profiles)
	}

	// A second import sees the addon already present and does not download it.
	result, err = app.applyPack(pack, character)
	if err != nil {
		t.Fatal(err)
	}
	if result.AlreadyInstalled != 1 || result.Installed != 0 {
		t.Errorf("second result = %+v", result)
	}
	if result.Profile != "Raid (2)" {
		t.Errorf("second profile = %q", result.Profile)
	}
}

func TestApplyPackGitHubTag(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	oldRunning := isGameRunning
	t.Cleanup(func() { isGameRunning = oldRunning })
	isGameRunning = func() bool { return false }

	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/releases/tags/v1.0.0", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"tag_name": "v1.0.0",
			"assets": [{"name": "repo-1.0.zip", "browser_download_url": "%s/repo-1.0.zip"}]}`, base)
	})
	mux.HandleFunc("/repo-1.0.zip", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(addonZip(t, "Repo"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withGitHubEndpoint(t, server.URL)

	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	app := &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}
	character := t.TempDir()

	pack := Pack{
		Format:  packFormat,
		Version: packVersion,
		Name:    "GitHub pack",
		Addons: []PackAddon{
			{Folder: "Repo", Title: "Repo", Enabled: true, Source: "github", Slug: "owner/repo", Tag: "v1.0.0"},
		},
	}
	result, err := app.applyPack(pack, character)
	if err != nil {
		t.Fatal(err)
	}
	if result.Installed != 1 || result.Enabled != 1 || len(result.Failed) != 0 {
		t.Errorf("result = %+v", result)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Repo"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Tag != "v1.0.0" || manifest.Source != "github" {
		t.Errorf("manifest = %+v", manifest)
	}
}

func TestApplyPackGuards(t *testing.T) {
	oldRunning := isGameRunning
	t.Cleanup(func() { isGameRunning = oldRunning })
	isGameRunning = func() bool { return true }

	pack := Pack{
		Format:  packFormat,
		Version: packVersion,
		Name:    "Pack",
		Addons:  []PackAddon{{Folder: "Alpha"}},
	}
	app := &App{}
	if _, err := app.applyPack(pack, t.TempDir()); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("err = %v, want no-install", err)
	}

	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	app.install = &wow.Install{AddOnsPath: addons}
	if _, err := app.applyPack(pack, ""); !errors.Is(err, errNoCharacter) {
		t.Errorf("err = %v, want no-character", err)
	}
	if _, err := app.applyPack(pack, t.TempDir()); !errors.Is(err, errGameRunning) {
		t.Errorf("err = %v, want game-running", err)
	}
	if _, err := app.applyPack(Pack{Format: "other"}, t.TempDir()); err == nil {
		t.Error("invalid pack accepted")
	}
	if _, err := app.buildPack("", "Pack"); !errors.Is(err, errNoCharacter) {
		t.Errorf("buildPack err = %v, want no-character", err)
	}
}
