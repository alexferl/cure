package app

import (
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/wow"
)

func TestProfilesSaveApplyAndDelete(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "Alpha", "## Interface: 16001\n## Title: Alpha\n")
	writeAddonTOC(t, addons, "Beta", "## Interface: 16001\n## Title: Beta\n")
	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}

	character := t.TempDir()
	if err := wow.SetEnabled(character, "Alpha", false); err != nil {
		t.Fatal(err)
	}
	if err := wow.SetEnabled(character, "Beta", true); err != nil {
		t.Fatal(err)
	}

	info, err := app.SaveProfile("Raid", character)
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != "Raid" || info.Addons != 2 {
		t.Errorf("profile = %+v", info)
	}

	// Change the character's state, then apply the profile over it.
	if err := wow.SetEnabled(character, "Alpha", true); err != nil {
		t.Fatal(err)
	}
	if err := wow.SetEnabled(character, "Beta", false); err != nil {
		t.Fatal(err)
	}
	result, err := app.ApplyProfile("Raid", character)
	if err != nil {
		t.Fatal(err)
	}
	if result.Applied != 2 || len(result.Missing) != 0 {
		t.Errorf("apply result = %+v", result)
	}
	state, err := wow.ReadState(character)
	if err != nil {
		t.Fatal(err)
	}
	if state["Alpha"] != false || state["Beta"] != true {
		t.Errorf("state = %+v", state)
	}

	profiles, err := app.ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 || profiles[0].Name != "Raid" {
		t.Errorf("profiles = %+v", profiles)
	}

	if _, err := app.SaveProfile("../oops", character); err == nil {
		t.Error("expected an invalid-name error")
	}
	if _, err := app.ApplyProfile("Missing", character); err == nil {
		t.Error("expected a missing-profile error")
	}

	if err := app.DeleteProfile("Raid"); err != nil {
		t.Fatal(err)
	}
	if profiles, _ := app.ListProfiles(); len(profiles) != 0 {
		t.Errorf("profiles after delete = %+v", profiles)
	}
}
