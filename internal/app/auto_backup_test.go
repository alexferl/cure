package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutoBackupSettingsRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := &App{}

	defaults := app.GetAutoBackupSettings()
	if defaults.Cloud || defaults.Local || defaults.IntervalHours != 24 ||
		defaults.LocalRetention != 10 || defaults.HistoryLimit != 10 {
		t.Errorf("defaults = %+v", defaults)
	}

	want := AutoBackupSettings{Cloud: true, Local: true, IntervalHours: 168, LocalRetention: 5, HistoryLimit: 25}
	saved, err := app.SaveAutoBackupSettings(want)
	if err != nil {
		t.Fatal(err)
	}
	if saved != want {
		t.Errorf("saved = %+v", saved)
	}
	if got := app.GetAutoBackupSettings(); got != want {
		t.Errorf("loaded = %+v", got)
	}

	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		IntervalHours: 0, LocalRetention: 10, HistoryLimit: 10,
	}); err == nil {
		t.Error("an invalid interval should fail")
	}
	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		IntervalHours: 24, LocalRetention: 0, HistoryLimit: 10,
	}); err == nil {
		t.Error("an invalid local retention should fail")
	}
	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		IntervalHours: 24, LocalRetention: 10, HistoryLimit: 1,
	}); err == nil {
		t.Error("an invalid history limit should fail")
	}
}

func TestRunAutoBackupsCloud(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")
	fake := newFakeGitHub(t)
	t.Setenv("CURE_GITHUB_API", fake.server.URL)

	app := &App{}
	if _, err := app.SaveCloudBackupConfig("alex/cure-backup"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		Cloud:          true,
		IntervalHours:  24,
		LocalRetention: 10,
		HistoryLimit:   10,
	}); err != nil {
		t.Fatal(err)
	}

	result, err := app.RunAutoBackups("")
	if err != nil {
		t.Fatal(err)
	}
	if !result.CloudRan || result.CloudError != "" {
		t.Errorf("result = %+v", result)
	}
	if fake.commits != 1 {
		t.Errorf("commits = %d", fake.commits)
	}

	// The first automatic backup satisfies the interval.
	result, err = app.RunAutoBackups("")
	if err != nil {
		t.Fatal(err)
	}
	if result.CloudRan || fake.commits != 1 {
		t.Errorf("second run = %+v, commits = %d", result, fake.commits)
	}
}

func TestRunAutoBackupsLocal(t *testing.T) {
	app, _ := newBackupTestApp(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	oldRunning := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = oldRunning })

	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		Local:          true,
		IntervalHours:  24,
		LocalRetention: 10,
		HistoryLimit:   10,
	}); err != nil {
		t.Fatal(err)
	}

	result, err := app.RunAutoBackups("")
	if err != nil {
		t.Fatal(err)
	}
	if !result.LocalRan || result.LocalName == "" || result.LocalError != "" {
		t.Errorf("result = %+v", result)
	}
	if !strings.HasPrefix(result.LocalName, autoBackupFilePrefix) {
		t.Errorf("automatic backup name = %q", result.LocalName)
	}
	backups, err := app.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 || backups[0].Name != result.LocalName {
		t.Errorf("backups = %+v", backups)
	}

	result, err = app.RunAutoBackups("")
	if err != nil {
		t.Fatal(err)
	}
	if result.LocalRan {
		t.Errorf("second run = %+v", result)
	}
}

func TestAutoRetentionPrunesOnlyAutomaticBackups(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := &App{}

	dir := backupDir()
	if dir == "" {
		t.Fatal("no backup directory")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-time.Hour)
	files := []string{
		autoBackupFilePrefix + "old.zip",
		"cure-backup-manual.zip",
		autoBackupFilePrefix + "middle.zip",
		autoBackupFilePrefix + "new.zip",
	}
	for i, name := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("backup"), 0o644); err != nil {
			t.Fatal(err)
		}
		stamp := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		Local:          true,
		IntervalHours:  24,
		LocalRetention: 2,
		HistoryLimit:   10,
	}); err != nil {
		t.Fatal(err)
	}
	backups, err := app.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	remaining := make(map[string]bool, len(backups))
	for _, item := range backups {
		remaining[item.Name] = true
	}
	if len(backups) != 3 {
		t.Errorf("backups = %+v", backups)
	}
	if remaining[autoBackupFilePrefix+"old.zip"] {
		t.Error("oldest automatic backup was not pruned")
	}
	for _, keep := range []string{"cure-backup-manual.zip", autoBackupFilePrefix + "middle.zip", autoBackupFilePrefix + "new.zip"} {
		if !remaining[keep] {
			t.Errorf("%s should have been kept", keep)
		}
	}
}

func TestCloudHistoryLimit(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")
	fake := newFakeGitHub(t)
	t.Setenv("CURE_GITHUB_API", fake.server.URL)

	app := &App{}
	if _, err := app.SaveCloudBackupConfig("alex/cure-backup"); err != nil {
		t.Fatal(err)
	}
	for range 7 {
		if _, err := app.CreateCloudBackup(""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := app.SaveAutoBackupSettings(AutoBackupSettings{
		IntervalHours:  24,
		LocalRetention: 10,
		HistoryLimit:   5,
	}); err != nil {
		t.Fatal(err)
	}
	revisions, err := app.ListCloudBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(revisions) != 5 {
		t.Errorf("revisions = %d, want 5", len(revisions))
	}
	if !revisions[0].Current {
		t.Errorf("newest revision should be current: %+v", revisions[0])
	}
}

func TestAutoBackupSettingsCorruptFileUsesDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := autoBackupSettingsPath()
	if path == "" {
		t.Fatal("no auto backup settings path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("{", 10)), 0o644); err != nil {
		t.Fatal(err)
	}
	got := loadAutoBackupSettings()
	if got.Cloud || got.Local || got.IntervalHours != 24 ||
		got.LocalRetention != 10 || got.HistoryLimit != 10 {
		t.Errorf("settings = %+v", got)
	}
}
