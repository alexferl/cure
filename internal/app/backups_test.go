package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/backup"
	"github.com/alexferl/cure/internal/wow"
)

func TestBackupServiceRoundTrip(t *testing.T) {
	app, savedVariables := newBackupTestApp(t)

	backups, err := app.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 0 {
		t.Fatalf("backups = %+v, want none", backups)
	}

	info, err := app.CreateBackup()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(info.Name, "cure-backup-") || !strings.HasSuffix(info.Name, ".zip") {
		t.Errorf("name = %q", info.Name)
	}
	if info.Size <= 0 {
		t.Errorf("size = %d", info.Size)
	}

	backups, err = app.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 || backups[0].Name != info.Name {
		t.Fatalf("backups = %+v", backups)
	}

	// Restore puts the archived file back.
	if err := os.WriteFile(savedVariables, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := app.RestoreBackup(info.Name); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(savedVariables)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Errorf("restored content = %q", data)
	}

	// Restoring is refused while the client owns the files.
	old := isGameRunning
	isGameRunning = func() bool { return true }
	t.Cleanup(func() { isGameRunning = old })
	if err := app.RestoreBackup(info.Name); !errors.Is(err, errGameRunning) {
		t.Errorf("err = %v, want game-running", err)
	}

	// Names that could escape the backup directory are rejected.
	if err := app.RestoreBackup("../evil.zip"); err == nil {
		t.Error("expected an error for a path-like backup name")
	}
	if err := app.DeleteBackup("not-a-zip"); err == nil {
		t.Error("expected an error for a non-zip backup name")
	}

	if err := app.DeleteBackup(info.Name); err != nil {
		t.Fatal(err)
	}
	backups, err = app.ListBackups()
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 0 {
		t.Errorf("backups after delete = %+v", backups)
	}
}

func TestBackupServiceRequiresInstall(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	if _, err := (&App{}).CreateBackup(); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("create err = %v, want no-install", err)
	}
	if err := (&App{}).RestoreBackup("x.zip"); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("restore err = %v, want no-install", err)
	}
}

func TestCreateBackupWithoutWTF(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	app := &App{install: &wow.Install{Path: t.TempDir()}}
	if _, err := app.CreateBackup(); !errors.Is(err, backup.ErrNoWTF) {
		t.Errorf("err = %v, want no-WTF", err)
	}
}

func newBackupTestApp(t *testing.T) (*App, string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	flavor := filepath.Join(t.TempDir(), "_forever_")
	savedVariables := filepath.Join(flavor, "WTF", "Account", "ACCOUNT", "SavedVariables.lua")
	if err := os.MkdirAll(filepath.Dir(savedVariables), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(savedVariables, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	return &App{install: &wow.Install{
		Path:      flavor,
		Interface: "16001",
	}}, savedVariables
}
