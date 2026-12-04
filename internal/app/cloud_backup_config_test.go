package app

import (
	"strings"
	"testing"
)

func TestCloudBackupRefusesPublicRepo(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")
	fake := newFakeGitHub(t)
	fake.repoExists = true
	fake.repoPrivate = false
	t.Setenv("CURE_GITHUB_API", fake.server.URL)

	app := &App{}
	if _, err := app.SaveCloudBackupConfig("alex/cure-backup"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CreateCloudBackup(""); err == nil || !strings.Contains(err.Error(), "private") {
		t.Errorf("error = %v", err)
	}
	if _, err := app.ListCloudBackups(); err == nil || !strings.Contains(err.Error(), "private") {
		t.Errorf("history error = %v", err)
	}
	if fake.commits != 0 {
		t.Error("backup was uploaded to a public repository")
	}
}

func TestCloudBackupRequiresRepository(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "test-token")

	app := &App{}
	if _, err := app.CreateCloudBackup(""); err == nil || !strings.Contains(err.Error(), "repository") {
		t.Errorf("error = %v", err)
	}
}

func TestNormalizeCloudRepo(t *testing.T) {
	tests := []struct {
		input string
		login string
		want  string
	}{
		{"cure-backups", "alex", "alex/cure-backups"},
		{"alex/cure-backups", "alex", "alex/cure-backups"},
		{"https://github.com/alex/cure-backups", "alex", "alex/cure-backups"},
		{"https://github.com/alex/cure-backups.git", "alex", "alex/cure-backups"},
		{"git@github.com:alex/cure-backups.git", "alex", "alex/cure-backups"},
	}
	for _, test := range tests {
		got, err := normalizeCloudRepo(test.input, test.login)
		if err != nil {
			t.Errorf("normalizeCloudRepo(%q) error = %v", test.input, err)
			continue
		}
		if got != test.want {
			t.Errorf("normalizeCloudRepo(%q) = %q, want %q", test.input, got, test.want)
		}
	}
	if _, err := normalizeCloudRepo("cure-backups", ""); err == nil {
		t.Error("a short name should require a signed-in account")
	}
}

func TestCloudBackupRejectsUnknownFormat(t *testing.T) {
	err := validateCloudBackup(cloudBackupPayload{Format: "something-else", Version: 1})
	if err == nil {
		t.Error("expected an error")
	}
}
