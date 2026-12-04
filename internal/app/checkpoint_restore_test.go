package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestCheckpointReportsExtraAndUnrestorable(t *testing.T) {
	app, addons, _ := newCheckpointTestApp(t)
	writeAddonTOC(t, addons, "Plain", "## Interface: 16001\n## Title: Plain\n## Version: 1.0\n")

	checkpoint, err := app.CreateCheckpoint()
	if err != nil {
		t.Fatal(err)
	}
	if checkpoint.Auto {
		t.Error("manual checkpoint marked automatic")
	}
	if checkpoint.Addons != 2 {
		t.Errorf("addons = %d, want 2", checkpoint.Addons)
	}

	writeAddonTOC(t, addons, "Newcomer", "## Interface: 16001\n## Title: Newcomer\n")

	result, err := app.RestoreCheckpoint(checkpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.AlreadyCurrent != 1 {
		t.Errorf("alreadyCurrent = %d, want 1", result.AlreadyCurrent)
	}
	if len(result.Unrestorable) != 1 || result.Unrestorable[0] != "Plain" {
		t.Errorf("unrestorable = %v", result.Unrestorable)
	}
	if len(result.Extra) != 1 || result.Extra[0] != "Newcomer" {
		t.Errorf("extra = %v", result.Extra)
	}
	if len(result.Failed) != 0 {
		t.Errorf("failed = %v", result.Failed)
	}
}

func TestCheckpointRestoreGuards(t *testing.T) {
	app, _, _ := newCheckpointTestApp(t)
	checkpoint, err := app.CreateCheckpoint()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := (&App{}).RestoreCheckpoint(checkpoint.ID); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("no-install err = %v", err)
	}

	other := &App{install: &wow.Install{
		Path:       filepath.Join(t.TempDir(), "_retail_"),
		Flavor:     wow.FlavorRetail,
		FlavorName: "Retail",
		Interface:  "120107",
	}}
	if _, err := other.RestoreCheckpoint(checkpoint.ID); err == nil ||
		!strings.Contains(err.Error(), "belongs to Forever") {
		t.Errorf("wrong-install err = %v", err)
	}

	old := isGameRunning
	isGameRunning = func() bool { return true }
	t.Cleanup(func() { isGameRunning = old })
	if _, err := app.RestoreCheckpoint(checkpoint.ID); !errors.Is(err, errGameRunning) {
		t.Errorf("game-running err = %v", err)
	}
}

func TestCheckpointWithoutWTF(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10, Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}
	checkpoint, err := app.CreateCheckpoint()
	if err != nil {
		t.Fatal(err)
	}
	if checkpoint.HasWTF || checkpoint.Size != 0 {
		t.Errorf("checkpoint = %+v", checkpoint)
	}

	result, err := app.RestoreCheckpoint(checkpoint.ID)
	if err != nil {
		t.Fatal(err)
	}
	if result.WTF {
		t.Error("result claimed WTF was restored")
	}
}

func TestCheckpointInvalidID(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	if err := (&App{}).DeleteCheckpoint("../evil"); err == nil {
		t.Error("expected an error for a path-like id")
	}
	if _, err := (&App{}).RestoreCheckpoint("nope"); err == nil {
		t.Error("expected an error for an unknown checkpoint")
	}
}
