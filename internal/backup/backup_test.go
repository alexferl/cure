package backup

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateAndRestore(t *testing.T) {
	source := t.TempDir()
	writeFile(t, filepath.Join(source, "WTF", "Account", "ACCOUNT", "AddOns.txt"), "Alpha: disabled\n")
	writeFile(t, filepath.Join(source, "WTF", "Account", "ACCOUNT", "SavedVariables", "Alpha.lua"), "AlphaDB = {}\n")

	backups := t.TempDir()
	dest := filepath.Join(backups, "backup.zip")
	if err := Create(source, dest); err != nil {
		t.Fatal(err)
	}

	infos, err := List(backups)
	if err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 || infos[0].Name != "backup.zip" || infos[0].Size == 0 {
		t.Errorf("backups = %+v", infos)
	}

	target := t.TempDir()
	if err := Restore(dest, target); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(target, "WTF", "Account", "ACCOUNT", "AddOns.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "Alpha: disabled\n" {
		t.Errorf("restored AddOns.txt = %q", data)
	}
	saved, err := os.ReadFile(filepath.Join(target, "WTF", "Account", "ACCOUNT", "SavedVariables", "Alpha.lua"))
	if err != nil || string(saved) != "AlphaDB = {}\n" {
		t.Errorf("restored SavedVariables = %q, err = %v", saved, err)
	}
}

func TestCreateNoWTF(t *testing.T) {
	if err := Create(t.TempDir(), filepath.Join(t.TempDir(), "backup.zip")); !errors.Is(err, ErrNoWTF) {
		t.Errorf("err = %v, want ErrNoWTF", err)
	}
}

func TestRestoreRejectsTraversal(t *testing.T) {
	archivePath := filepath.Join(t.TempDir(), "evil.zip")
	file, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	entry, err := writer.Create("../evil.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("nope")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	target := t.TempDir()
	err = Restore(archivePath, target)
	if err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Errorf("err = %v, want unsafe-entry error", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(target), "evil.txt")); !os.IsNotExist(err) {
		t.Errorf("traversal entry was written: %v", err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
