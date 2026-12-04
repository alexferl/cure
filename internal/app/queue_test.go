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
)

func TestQueueUpdateWhileGameRunning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	app := newDependencyTestApp(t)
	writeAddonTOC(t, app.install.AddOnsPath, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(app.install.AddOnsPath, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10, Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	old := isGameRunning
	isGameRunning = func() bool { return true }
	t.Cleanup(func() { isGameRunning = old })

	result, err := app.UpdateAddon("Some")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Queued {
		t.Errorf("result = %+v, want queued", result)
	}

	// A duplicate request is ignored.
	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 {
		t.Fatalf("queue = %+v", queue)
	}
	if queue[0].Kind != "update" || queue[0].Folder != "Some" ||
		queue[0].InstallPath != app.install.Path || queue[0].Description != "Update Some" {
		t.Errorf("queued change = %+v", queue[0])
	}
}

func TestQueueCurseForgeInstallsWhileGameRunning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var downloads int32
	server := newAutoUpdateServer(t, &downloads)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	app := newDependencyTestApp(t)
	old := isGameRunning
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return true }

	result, err := app.InstallCurseForge("some", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Queued || atomic.LoadInt32(&downloads) != 0 {
		t.Errorf("result = %+v, downloads = %d", result, downloads)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 || queue[0].Kind != "curseforge" || queue[0].Slug != "some" || queue[0].FileID != 20 {
		t.Fatalf("queue = %+v", queue)
	}

	isGameRunning = func() bool { return false }
	applied, err := app.ApplyQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if applied.Applied != 1 || len(applied.Failed) != 0 {
		t.Errorf("applied = %+v", applied)
	}
	if atomic.LoadInt32(&downloads) != 1 {
		t.Errorf("downloads = %d, want 1", downloads)
	}
	if _, err := os.Stat(filepath.Join(app.install.AddOnsPath, "Some")); err != nil {
		t.Errorf("addon was not installed: %v", err)
	}
}

func TestQueueGitHubInstallsWhileGameRunning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var downloads int32
	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"tag_name": "v1.2.0",
			"assets": [{"name": "repo-1.2.0.zip", "browser_download_url": "%s/repo-1.2.0.zip"}]}`, base)
	})
	mux.HandleFunc("/repo-1.2.0.zip", func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&downloads, 1)
		_, _ = w.Write(addonZip(t, "Repo"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withGitHubEndpoint(t, server.URL)

	app := newDependencyTestApp(t)
	old := isGameRunning
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return true }

	result, err := app.InstallGitHub("owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Queued || atomic.LoadInt32(&downloads) != 0 {
		t.Errorf("result = %+v, downloads = %d", result, downloads)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 || queue[0].Kind != "github" || queue[0].Repo != "owner/repo" {
		t.Fatalf("queue = %+v", queue)
	}

	isGameRunning = func() bool { return false }
	applied, err := app.ApplyQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if applied.Applied != 1 || len(applied.Failed) != 0 {
		t.Errorf("applied = %+v", applied)
	}
	if atomic.LoadInt32(&downloads) != 1 {
		t.Errorf("downloads = %d, want 1", downloads)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(app.install.AddOnsPath, "Repo"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Tag != "v1.2.0" {
		t.Errorf("tag = %q", manifest.Tag)
	}
}
