package app

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestCloudBackupCreatesDefaultProfile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")
	fake := newFakeGitHub(t)
	t.Setenv("CURE_GITHUB_API", fake.server.URL)

	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "LFG", "## Interface: 16001\n## Title: LFG\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "LFG"), catalog.Manifest{
		Source:    catalog.SourceCurseForge,
		Slug:      "lfg-how-it-should-be",
		ProjectID: 42,
		FileID:    4242,
		Version:   "1.9.4",
		Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	character := t.TempDir()
	if err := wow.SetEnabled(character, "LFG", true); err != nil {
		t.Fatal(err)
	}
	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}
	if _, err := app.SaveCloudBackupConfig("alex/cure-backup"); err != nil {
		t.Fatal(err)
	}

	result, err := app.CreateCloudBackup(character)
	if err != nil {
		t.Fatal(err)
	}
	if result.Profiles != 1 {
		t.Errorf("profiles = %d", result.Profiles)
	}
	if result.PackAddons != 1 {
		t.Errorf("pack addons = %d", result.PackAddons)
	}
	profile, err := loadProfile("Default")
	if err != nil {
		t.Fatal(err)
	}
	if !profile.Addons["LFG"] {
		t.Errorf("default profile = %+v", profile.Addons)
	}

	var payload cloudBackupPayload
	if err := json.Unmarshal(fake.files["cure-backup.json"], &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Profiles) != 1 || payload.Profiles[0].Name != "Default" {
		t.Errorf("profiles = %+v", payload.Profiles)
	}
	if payload.Pack == nil || len(payload.Pack.Addons) != 1 {
		t.Fatalf("pack = %+v", payload.Pack)
	}
	entry := payload.Pack.Addons[0]
	if entry.Folder != "LFG" || entry.Source != catalog.SourceCurseForge ||
		entry.Slug != "lfg-how-it-should-be" || entry.FileID != 4242 || entry.Version != "1.9.4" {
		t.Errorf("pack entry = %+v", entry)
	}

	revisions, err := app.ListCloudBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(revisions) != 1 || !revisions[0].Current {
		t.Fatalf("revisions = %+v", revisions)
	}
	contents, err := app.GetCloudBackupContents(revisions[0].SHA)
	if err != nil {
		t.Fatal(err)
	}
	if contents.Repo != "alex/cure-backup" || contents.Revision != revisions[0].SHA || !contents.Settings {
		t.Errorf("contents = %+v", contents)
	}
	if len(contents.Profiles) != 1 || contents.Profiles[0].Name != "Default" ||
		contents.Profiles[0].Addons != 1 || contents.Profiles[0].Enabled != 1 {
		t.Errorf("contents profiles = %+v", contents.Profiles)
	}
	if len(contents.Addons) != 1 {
		t.Fatalf("contents addons = %+v", contents.Addons)
	}
	addon := contents.Addons[0]
	if addon.Folder != "LFG" || !addon.Enabled || addon.Version != "1.9.4" ||
		addon.Source != catalog.SourceCurseForge || addon.Slug != "lfg-how-it-should-be" {
		t.Errorf("contents addon = %+v", addon)
	}
	if len(contents.Checkpoints) != 0 {
		t.Errorf("contents checkpoints = %+v", contents.Checkpoints)
	}

	if err := wow.SetEnabled(character, "LFG", false); err != nil {
		t.Fatal(err)
	}
	restored, err := app.RestoreCloudAddonsRevision(character, revisions[0].SHA)
	if err != nil {
		t.Fatal(err)
	}
	if restored.AlreadyInstalled != 1 || restored.Enabled != 1 {
		t.Errorf("restored addons from revision = %+v", restored)
	}
	state, err := wow.ReadState(character)
	if err != nil {
		t.Fatal(err)
	}
	if !state["LFG"] {
		t.Errorf("state = %+v", state)
	}

	if err := wow.SetEnabled(character, "LFG", false); err != nil {
		t.Fatal(err)
	}
	restored, err = app.RestoreCloudAddons(character)
	if err != nil {
		t.Fatal(err)
	}
	if restored.AlreadyInstalled != 1 || restored.Enabled != 1 {
		t.Errorf("restored addons = %+v", restored)
	}
	state, err = wow.ReadState(character)
	if err != nil {
		t.Fatal(err)
	}
	if !state["LFG"] {
		t.Errorf("state = %+v", state)
	}
	defaultProfile, err := loadProfile("Default")
	if err != nil {
		t.Fatal(err)
	}
	if !defaultProfile.Addons["LFG"] {
		t.Errorf("default profile = %+v", defaultProfile.Addons)
	}
}

func TestCloudBackupHistoryRestoresRevision(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")
	fake := newFakeGitHub(t)
	t.Setenv("CURE_GITHUB_API", fake.server.URL)

	app := &App{}
	if _, err := app.SaveCloudBackupConfig("alex/cure-backup"); err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(Settings{
		AutoUpdate:           true,
		PeriodicChecks:       false,
		CheckIntervalMinutes: 60,
		ShowMenuBarIcon:      true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateCloudBackup(""); err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(Settings{
		AutoUpdate:           false,
		PeriodicChecks:       true,
		CheckIntervalMinutes: 30,
		ShowMenuBarIcon:      true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateCloudBackup(""); err != nil {
		t.Fatal(err)
	}

	revisions, err := app.ListCloudBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(revisions) != 2 {
		t.Fatalf("revisions = %+v", revisions)
	}
	if revisions[0].SHA == "" || revisions[0].SHA == revisions[1].SHA || !revisions[0].Current {
		t.Errorf("latest revision = %+v", revisions[0])
	}
	if revisions[1].Current {
		t.Errorf("older revision = %+v", revisions[1])
	}
	if revisions[0].Message == "" || revisions[0].CreatedAt == "" || revisions[0].Author != "Alex" {
		t.Errorf("revision metadata = %+v", revisions[0])
	}

	if err := writeSettings(Settings{
		AutoUpdate:           false,
		PeriodicChecks:       false,
		CheckIntervalMinutes: 180,
		ShowMenuBarIcon:      true,
	}); err != nil {
		t.Fatal(err)
	}
	restored, err := app.RestoreCloudBackupRevision(revisions[1].SHA)
	if err != nil {
		t.Fatal(err)
	}
	if !restored.Settings || restored.Repo != "alex/cure-backup" {
		t.Errorf("restored = %+v", restored)
	}
	settings := loadSettings()
	if !settings.AutoUpdate || settings.PeriodicChecks || settings.CheckIntervalMinutes != 60 {
		t.Errorf("settings after revision restore = %+v", settings)
	}

	if _, err := app.RestoreCloudBackupRevision(""); err == nil {
		t.Error("an empty revision should fail")
	}
	if _, err := app.RestoreCloudBackupRevision("../main"); err == nil {
		t.Error("a non-commit revision should fail")
	}
}

func TestCloudBackupSettingsSanitizedOnRestore(t *testing.T) {
	settings, ok, err := parseCloudSettings(json.RawMessage(`{"periodicChecks":true,"checkIntervalMinutes":1,"showDockIcon":false,"showMenuBarIcon":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("settings were not parsed")
	}
	if !settings.PeriodicChecks {
		t.Error("a valid default interval should keep periodic checks enabled")
	}
	if settings.CheckIntervalMinutes != defaultCheckIntervalMinutes {
		t.Errorf("interval = %d", settings.CheckIntervalMinutes)
	}
	if !settings.ShowMenuBarIcon {
		t.Error("the menu bar icon should be forced on so Cure stays reachable")
	}
}
