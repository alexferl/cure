package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestCheckpointGitHubRollback(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Repo", "## Interface: 16001\n## Title: Repo\n## Version: 1.0\n")

	var downloads int32
	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/releases/tags/v1.0.0", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"tag_name": "v1.0.0",
			"assets": [{"name": "repo-1.0.zip", "browser_download_url": "%s/repo-1.0.zip"}]}`, base)
	})
	mux.HandleFunc("/repo-1.0.zip", func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&downloads, 1)
		_, _ = w.Write(addonZip(t, "Repo"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withGitHubEndpoint(t, server.URL)

	if err := catalog.WriteManifest(filepath.Join(addons, "Repo"), catalog.Manifest{
		Source: "github", Slug: "owner/repo", Tag: "v1.0.0", Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	app := &App{install: &wow.Install{
		Path:       filepath.Dir(filepath.Dir(filepath.Dir(addons))),
		Interface:  "16001",
		AddOnsPath: addons,
	}}
	checkpoint, err := app.CreateCheckpoint()
	if err != nil {
		t.Fatal(err)
	}

	// Simulate a newer install, then roll back to the pinned tag.
	if err := catalog.WriteManifest(filepath.Join(addons, "Repo"), catalog.Manifest{
		Source: "github", Slug: "owner/repo", Tag: "v2.0.0", Version: "2.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	result, err := app.RestoreCheckpoint(checkpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.Reinstalled != 1 || len(result.Failed) != 0 {
		t.Errorf("result = %+v", result)
	}
	if atomic.LoadInt32(&downloads) != 1 {
		t.Errorf("downloads = %d, want 1", downloads)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Repo"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Tag != "v1.0.0" {
		t.Errorf("tag = %q, want v1.0.0", manifest.Tag)
	}
}

func TestCheckpointPrunesAutomaticSnapshots(t *testing.T) {
	app, _, _ := newCheckpointTestApp(t)

	for range maxAutoCheckpoints + 2 {
		if _, err := app.createCheckpoint(true); err != nil {
			t.Fatal(err)
		}
	}
	checkpoints, err := app.ListCheckpoints()
	if err != nil {
		t.Fatal(err)
	}
	autos := 0
	for _, checkpoint := range checkpoints {
		if checkpoint.Auto {
			autos++
		}
	}
	if autos != maxAutoCheckpoints {
		t.Errorf("automatic checkpoints = %d, want %d", autos, maxAutoCheckpoints)
	}
}
