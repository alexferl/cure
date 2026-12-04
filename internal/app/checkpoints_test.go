package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestCheckpointRollbackAfterUpdate(t *testing.T) {
	app, addons, savedVariables := newCheckpointTestApp(t)
	server := newCheckpointServer(t)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}
	assertFileID(t, filepath.Join(addons, "Some"), 20)
	if manifest, err := catalog.ReadManifest(filepath.Join(addons, "Some")); err != nil || manifest.UpdatePolicy() != "notify" {
		t.Fatalf("policy after update = %+v, %v", manifest, err)
	}

	checkpoints, err := app.ListCheckpoints()
	if err != nil {
		t.Fatal(err)
	}
	if len(checkpoints) != 1 {
		t.Fatalf("checkpoints = %+v", checkpoints)
	}
	checkpoint := checkpoints[0]
	if !checkpoint.Auto || !checkpoint.HasWTF || checkpoint.Addons != 1 || checkpoint.Size <= 0 {
		t.Errorf("checkpoint = %+v", checkpoint)
	}
	if checkpoint.Flavor != "forever" || checkpoint.FlavorName != "Forever" || checkpoint.Interface != "16001" {
		t.Errorf("checkpoint install = %+v", checkpoint)
	}

	// A second update within the dedupe window reuses the same snapshot.
	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}
	checkpoints, err = app.ListCheckpoints()
	if err != nil {
		t.Fatal(err)
	}
	if len(checkpoints) != 1 {
		t.Errorf("update batch created extra checkpoints: %+v", checkpoints)
	}

	if err := os.WriteFile(savedVariables, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := app.RestoreCheckpoint(checkpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.Reinstalled != 1 || result.AlreadyCurrent != 0 || len(result.Failed) != 0 || !result.WTF {
		t.Errorf("result = %+v", result)
	}
	assertFileID(t, filepath.Join(addons, "Some"), 10)
	if manifest, err := catalog.ReadManifest(filepath.Join(addons, "Some")); err != nil || manifest.UpdatePolicy() != "notify" {
		t.Fatalf("policy after rollback = %+v, %v", manifest, err)
	}
	data, err := os.ReadFile(savedVariables)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Errorf("restored content = %q", data)
	}

	if err := app.DeleteCheckpoint(checkpoint.ID); err != nil {
		t.Fatal(err)
	}
	checkpoints, err = app.ListCheckpoints()
	if err != nil {
		t.Fatal(err)
	}
	if len(checkpoints) != 0 {
		t.Errorf("checkpoints after delete = %+v", checkpoints)
	}
}

func newCheckpointTestApp(t *testing.T) (*App, string, string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	savedVariables := filepath.Join(flavor, "WTF", "Account", "ACCOUNT", "SavedVariables.lua")
	if err := os.MkdirAll(filepath.Dir(savedVariables), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(savedVariables, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	writeAddonTOC(t, addons, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source:    "curseforge",
		Slug:      "some",
		ProjectID: 1,
		FileID:    10,
		Version:   "1.0",
		Interface: "16001",
		Policy:    "notify",
	}); err != nil {
		t.Fatal(err)
	}

	return &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}, addons, savedVariables
}

func newCheckpointServer(t *testing.T) *httptest.Server {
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
		_, _ = fmt.Fprintf(w, `{"data": [
			{"id": 20, "displayName": "Some-2.0", "fileName": "Some-2.0.zip", "releaseType": 1,
			 "fileDate": "2026-02-01T00:00:00Z", "gameVersions": ["1.60.1"], "downloadUrl": "%s/some-20.zip"},
			{"id": 10, "displayName": "Some-1.0", "fileName": "Some-1.0.zip", "releaseType": 1,
			 "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"], "downloadUrl": "%s/some-10.zip"}
		]}`, base, base)
	})
	for _, name := range []string{"some-20.zip", "some-10.zip"} {
		mux.HandleFunc("/"+name, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(addonZip(t, "Some"))
		})
	}

	server := httptest.NewServer(mux)
	base = server.URL
	return server
}

func assertFileID(t *testing.T, addonDir string, want int) {
	t.Helper()
	manifest, err := catalog.ReadManifest(addonDir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != want {
		t.Errorf("file id = %d, want %d", manifest.FileID, want)
	}
}
