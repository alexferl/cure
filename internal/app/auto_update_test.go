package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
)

func TestAutoUpdateSkippedWhenDisabled(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	result, err := newDependencyTestApp(t).AutoUpdateAddons()
	if err != nil {
		t.Fatal(err)
	}
	if !result.Skipped {
		t.Errorf("result = %+v, want skipped", result)
	}
	if !strings.Contains(result.Reason, "disabled") {
		t.Errorf("reason = %q", result.Reason)
	}
}

func TestAutoUpdateSkippedWhileGameRunning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	app := newDependencyTestApp(t)
	settings := defaultSettings()
	settings.AutoUpdate = true
	if err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	old := isGameRunning
	isGameRunning = func() bool { return true }
	t.Cleanup(func() { isGameRunning = old })

	result, err := app.AutoUpdateAddons()
	if err != nil {
		t.Fatal(err)
	}
	if !result.Skipped || !strings.Contains(result.Reason, "running") {
		t.Errorf("result = %+v, want skipped while running", result)
	}
}

func TestAutoUpdateInstallsAvailableUpdates(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var downloads int32
	server := newAutoUpdateServer(t, &downloads)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	old := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = old })

	app := newDependencyTestApp(t)
	settings := defaultSettings()
	settings.AutoUpdate = true
	if err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	addons := app.install.AddOnsPath
	for _, folder := range []string{"Some", "SomeOptions"} {
		writeAddonTOC(t, addons, folder, "## Interface: 16001\n## Title: "+folder+"\n## Version: 1.0\n")
		if err := catalog.WriteManifest(filepath.Join(addons, folder), catalog.Manifest{
			Source:    "curseforge",
			Slug:      "some",
			ProjectID: 1,
			FileID:    10,
			Version:   "1.0",
			Interface: "16001",
		}); err != nil {
			t.Fatal(err)
		}
	}

	result, err := app.AutoUpdateAddons()
	if err != nil {
		t.Fatal(err)
	}
	if result.Skipped {
		t.Fatalf("auto-update was skipped: %s", result.Reason)
	}
	if len(result.Failed) != 0 {
		t.Fatalf("failed = %v", result.Failed)
	}
	// Both folders share one CurseForge project, so the archive is downloaded
	// and installed once.
	if len(result.Updated) != 1 {
		t.Fatalf("updated = %+v, want one addon", result.Updated)
	}
	if got := atomic.LoadInt32(&downloads); got != 1 {
		t.Errorf("downloads = %d, want 1", got)
	}

	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Some"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 20 {
		t.Errorf("manifest file id = %d, want 20", manifest.FileID)
	}
}

func TestUpdateAllAddonsIgnoresAutoPreference(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var downloads int32
	server := newAutoUpdateServer(t, &downloads)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	old := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = old })

	app := newDependencyTestApp(t)
	addons := app.install.AddOnsPath
	writeAddonTOC(t, addons, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source:    "curseforge",
		Slug:      "some",
		ProjectID: 1,
		FileID:    10,
		Version:   "1.0",
		Policy:    "notify",
		Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := app.UpdateAllAddons()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failed) != 0 {
		t.Fatalf("failed = %v", result.Failed)
	}
	if len(result.Updated) != 1 || result.Updated[0].Queued {
		t.Fatalf("updated = %+v", result.Updated)
	}
	if result.Updated[0].Version != "Some-2.0" {
		t.Errorf("version = %q, want Some-2.0", result.Updated[0].Version)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Some"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 20 {
		t.Errorf("manifest file id = %d, want 20", manifest.FileID)
	}
}

func newAutoUpdateServer(t *testing.T, downloads *int32) *httptest.Server {
	t.Helper()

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
		_, _ = fmt.Fprintf(w, `{"data": [{"id": 20, "displayName": "Some-2.0", "fileName": "Some-2.0.zip",
			"releaseType": 1, "fileDate": "2026-02-01T00:00:00Z", "gameVersions": ["1.60.1"],
			"downloadUrl": "%s/some.zip"}]}`, base)
	})
	mux.HandleFunc("/some.zip", func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(downloads, 1)
		_, _ = w.Write(addonZip(t, "Some"))
	})

	server := httptest.NewServer(mux)
	base = server.URL
	return server
}
