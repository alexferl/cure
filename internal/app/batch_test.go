package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestSetAddonsEnabled(t *testing.T) {
	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Alpha", "## Interface: 16001\n## Title: Alpha\n")
	writeAddonTOC(t, addons, "Beta", "## Interface: 16001\n## Title: Beta\n")
	character := t.TempDir()

	oldRunning := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = oldRunning })

	app := &App{install: &wow.Install{Path: flavor, AddOnsPath: addons, Interface: "16001"}}
	result, err := app.SetAddonsEnabled(character, []string{"Alpha", "alpha", "Missing"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed != 1 || len(result.Missing) != 1 || result.Missing[0] != "Missing" {
		t.Errorf("result = %+v", result)
	}
	state, err := wow.ReadState(character)
	if err != nil {
		t.Fatal(err)
	}
	if enabled, ok := state["Alpha"]; !ok || enabled {
		t.Errorf("state = %+v", state)
	}

	result, err = app.SetAddonsEnabled(character, []string{"Alpha", "Beta"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if result.Changed != 2 {
		t.Errorf("enable result = %+v", result)
	}
	state, _ = wow.ReadState(character)
	if !state["Alpha"] || !state["Beta"] {
		t.Errorf("state = %+v", state)
	}

	if _, err := app.SetAddonsEnabled("", []string{"Alpha"}, true); !errors.Is(err, errNoCharacter) {
		t.Errorf("empty character err = %v", err)
	}
	isGameRunning = func() bool { return true }
	if _, err := app.SetAddonsEnabled(character, []string{"Alpha"}, true); !errors.Is(err, errGameRunning) {
		t.Errorf("running err = %v", err)
	}
}

func TestListAddonsExposesProvenance(t *testing.T) {
	app := newDependencyTestApp(t)
	writeAddonTOC(t, app.install.AddOnsPath, "Some", "## Interface: 16001\n## Title: Some\n")
	if err := catalog.WriteManifest(filepath.Join(app.install.AddOnsPath, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10,
		Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	list, err := app.ListAddons("")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Addons) != 1 {
		t.Fatalf("addons = %+v", list.Addons)
	}
	if list.Addons[0].Source != "curseforge" || list.Addons[0].Slug != "some" {
		t.Errorf("provenance = %+v", list.Addons[0])
	}
}
