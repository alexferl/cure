package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCloudBackupRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")
	fake := newFakeGitHub(t)
	t.Setenv("CURE_GITHUB_API", fake.server.URL)

	profile := profileFile{
		Name:      "Raid",
		CreatedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
		Addons:    map[string]bool{"SomeAddon": true},
	}
	if err := writeProfile(profile); err != nil {
		t.Fatal(err)
	}
	checkpoint := checkpointFile{
		Version:   1,
		ID:        "checkpoint-20260101-120000",
		CreatedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
		Auto:      true,
		Install:   checkpointInstall{Path: "/Applications/World of Warcraft/_retail_"},
		Addons: []checkpointAddon{
			{Folder: "SomeAddon", Title: "Some Addon", Version: "2.0.0"},
		},
		HasWTF: true,
	}
	if err := writeCheckpoint(checkpoint); err != nil {
		t.Fatal(err)
	}
	settings := Settings{
		AutoUpdate:           true,
		PeriodicChecks:       true,
		CheckIntervalMinutes: 60,
		ShowDockIcon:         false,
		ShowMenuBarIcon:      true,
	}
	if err := writeSettings(settings); err != nil {
		t.Fatal(err)
	}

	app := &App{}
	if _, err := app.SaveCloudBackupConfig("alex/cure-backup"); err != nil {
		t.Fatal(err)
	}
	result, err := app.CreateCloudBackup("")
	if err != nil {
		t.Fatal(err)
	}
	if result.Repo != "alex/cure-backup" || result.Profiles != 1 || result.Checkpoints != 1 || !result.Settings {
		t.Errorf("result = %+v", result)
	}
	if result.CommitURL == "" {
		t.Error("commit URL is empty")
	}
	if !fake.repoExists {
		t.Error("the private repository was not created")
	}
	if fake.commits != 1 {
		t.Errorf("commits = %d", fake.commits)
	}
	if config := readCloudConfig(); config.LastBackup == "" || config.Login != "alex" {
		t.Errorf("config = %+v", config)
	}
	contents, err := app.GetCloudBackupContents("")
	if err != nil {
		t.Fatal(err)
	}
	if len(contents.Profiles) != 1 || contents.Profiles[0].Name != "Raid" ||
		contents.Profiles[0].Addons != 1 || contents.Profiles[0].Enabled != 1 {
		t.Errorf("contents profiles = %+v", contents.Profiles)
	}
	if len(contents.Checkpoints) != 1 || contents.Checkpoints[0].Addons != 1 {
		t.Errorf("contents checkpoints = %+v", contents.Checkpoints)
	}
	if len(contents.Addons) != 0 {
		t.Errorf("contents addons = %+v", contents.Addons)
	}

	var payload cloudBackupPayload
	if err := json.Unmarshal(fake.files["cure-backup.json"], &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Format != cloudBackupFormat || payload.Version != cloudBackupVersion {
		t.Errorf("payload = %+v", payload)
	}
	if len(payload.Profiles) != 1 || payload.Profiles[0].Name != "Raid" {
		t.Errorf("profiles = %+v", payload.Profiles)
	}
	if len(payload.Checkpoints) != 1 {
		t.Fatalf("checkpoints = %+v", payload.Checkpoints)
	}
	var uploadedCheckpoint checkpointFile
	if err := json.Unmarshal(payload.Checkpoints[0].Data, &uploadedCheckpoint); err != nil {
		t.Fatal(err)
	}
	if uploadedCheckpoint.HasWTF {
		t.Error("checkpoint metadata should say the WTF archive is not uploaded")
	}
	if _, err := os.Stat(filepath.Join(checkpointDir(), uploadedCheckpoint.ID+".zip")); err == nil {
		t.Error("WTF archive was uploaded")
	}

	// Replace the local state, then restore the cloud copy.
	if err := app.DeleteProfile("Raid"); err != nil {
		t.Fatal(err)
	}
	if err := deleteCheckpointFiles(checkpoint.ID); err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(Settings{PeriodicChecks: false, CheckIntervalMinutes: 180, ShowMenuBarIcon: true}); err != nil {
		t.Fatal(err)
	}

	restored, err := app.RestoreCloudBackup()
	if err != nil {
		t.Fatal(err)
	}
	if restored.Profiles != 1 || restored.Checkpoints != 1 || !restored.Settings {
		t.Errorf("restored = %+v", restored)
	}
	restoredProfile, err := loadProfile("Raid")
	if err != nil {
		t.Fatal(err)
	}
	if !restoredProfile.Addons["SomeAddon"] {
		t.Errorf("profile = %+v", restoredProfile)
	}
	checkpoints, err := listCheckpointFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(checkpoints) != 1 || checkpoints[0].ID != checkpoint.ID || checkpoints[0].HasWTF {
		t.Errorf("checkpoints = %+v", checkpoints)
	}
	if got := loadSettings(); !got.AutoUpdate || !got.PeriodicChecks || got.CheckIntervalMinutes != 60 {
		t.Errorf("settings = %+v", got)
	}
}
