package app

import (
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestApplyQueuedUpdate(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var downloads int32
	server := newAutoUpdateServer(t, &downloads)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	app := newDependencyTestApp(t)
	writeAddonTOC(t, app.install.AddOnsPath, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(app.install.AddOnsPath, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10, Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	old := isGameRunning
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return true }
	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}

	isGameRunning = func() bool { return false }
	result, err := app.ApplyQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if result.Applied != 1 || len(result.Failed) != 0 || result.Deferred != 0 {
		t.Errorf("result = %+v", result)
	}
	if got := atomic.LoadInt32(&downloads); got != 1 {
		t.Errorf("downloads = %d, want 1", got)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 0 {
		t.Errorf("queue after apply = %+v", queue)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(app.install.AddOnsPath, "Some"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 20 {
		t.Errorf("file id = %d, want 20", manifest.FileID)
	}
}

func TestApplyQueuedSkippedWhileGameRunning(t *testing.T) {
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

	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}
	result, err := app.ApplyQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if !result.Skipped || result.Applied != 0 {
		t.Errorf("result = %+v", result)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 {
		t.Errorf("queue = %+v", queue)
	}
}

func TestApplyQueuedDefersOtherFlavor(t *testing.T) {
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
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return true }
	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}

	isGameRunning = func() bool { return false }
	other := &wow.Install{
		Path:       filepath.Join(t.TempDir(), "_retail_"),
		Flavor:     wow.FlavorRetail,
		FlavorName: "Retail",
		Interface:  "120107",
		AddOnsPath: filepath.Join(t.TempDir(), "AddOns"),
	}
	app.install = other

	result, err := app.ApplyQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if result.Applied != 0 || result.Deferred != 1 || len(result.Failed) != 0 {
		t.Errorf("result = %+v", result)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 {
		t.Errorf("queue = %+v", queue)
	}
}

func TestRemoveAndClearQueuedChanges(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	app := newDependencyTestApp(t)
	for _, folder := range []string{"One", "Two"} {
		writeAddonTOC(t, app.install.AddOnsPath, folder, "## Interface: 16001\n## Title: "+folder+"\n")
		if err := catalog.WriteManifest(filepath.Join(app.install.AddOnsPath, folder), catalog.Manifest{
			Source: "curseforge", Slug: folder, ProjectID: 1, FileID: 1, Version: "1.0", Interface: "16001",
		}); err != nil {
			t.Fatal(err)
		}
	}

	old := isGameRunning
	isGameRunning = func() bool { return true }
	t.Cleanup(func() { isGameRunning = old })

	for _, folder := range []string{"One", "Two"} {
		if _, err := app.UpdateAddon(folder); err != nil {
			t.Fatal(err)
		}
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 2 {
		t.Fatalf("queue = %+v", queue)
	}

	if err := app.RemoveQueuedChange(queue[0].ID); err != nil {
		t.Fatal(err)
	}
	queue, err = app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 || queue[0].Folder != "Two" {
		t.Errorf("queue after remove = %+v", queue)
	}

	if err := app.ClearQueuedChanges(); err != nil {
		t.Fatal(err)
	}
	queue, err = app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 0 {
		t.Errorf("queue after clear = %+v", queue)
	}
}

func TestApplyQueuedRequiresInstall(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if _, err := (&App{}).ApplyQueuedChanges(); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("err = %v, want no-install", err)
	}
}
