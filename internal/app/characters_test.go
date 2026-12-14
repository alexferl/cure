package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/wow"
)

func TestRemoveCharacter(t *testing.T) {
	app, charDir := newCharacterTestApp(t, "Hero-Realm")

	if err := app.RemoveCharacter(charDir); err != nil {
		t.Fatalf("remove character: %v", err)
	}
	if _, err := os.Stat(charDir); !os.IsNotExist(err) {
		t.Errorf("character folder still exists: %v", err)
	}
}

func TestRemoveCharacterRejectsUnknownPath(t *testing.T) {
	app, _ := newCharacterTestApp(t, "Hero-Realm")

	err := app.RemoveCharacter(filepath.Join(t.TempDir(), "Elsewhere"))
	if err == nil || !strings.Contains(err.Error(), "unknown character folder") {
		t.Fatalf("err = %v, want unknown-character error", err)
	}
}

func TestRemoveCharacterRefusesWhileGameRunning(t *testing.T) {
	app, charDir := newCharacterTestApp(t, "Hero-Realm")
	old := isGameRunning
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return true }

	if err := app.RemoveCharacter(charDir); !errors.Is(err, errGameRunning) {
		t.Fatalf("err = %v, want %v", err, errGameRunning)
	}
	if _, err := os.Stat(charDir); err != nil {
		t.Errorf("character folder was removed: %v", err)
	}
}

func newCharacterTestApp(t *testing.T, folder string) (*App, string) {
	t.Helper()
	old := isGameRunning
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return false }

	root := t.TempDir()
	account := filepath.Join(root, "WTF", "Account", "ACCOUNT")
	if err := os.MkdirAll(filepath.Join(account, "SavedVariables"), 0o755); err != nil {
		t.Fatal(err)
	}
	charDir := filepath.Join(account, "91", folder)
	if err := os.MkdirAll(charDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(charDir, "AddOns.txt"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}

	return &App{install: &wow.Install{
		Path:       root,
		AddOnsPath: filepath.Join(root, "Interface", "AddOns"),
	}}, charDir
}
