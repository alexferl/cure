package app

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/wow"
)

func TestSavedVariablesReport(t *testing.T) {
	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "WeakAuras", "## Interface: 16001\n## Title: Weak Auras\n")
	writeAddonTOC(t, addons, "ElvUI", "## Interface: 16001\n## Title: ElvUI\n")

	account := filepath.Join(flavor, "WTF", "Account", "ACCOUNT")
	character := filepath.Join(account, "91", "Yabika-Earthshield")
	writeSavedVariableTestFile(t, filepath.Join(account, "SavedVariables", "WeakAuras.lua"), strings.Repeat("w", 100))
	writeSavedVariableTestFile(t, filepath.Join(account, "SavedVariables", "ElvUI.lua"), "12345")
	writeSavedVariableTestFile(t, filepath.Join(character, "SavedVariables", "SomeAddon.lua"), "123")
	writeSavedVariableTestFile(t, filepath.Join(character, "SavedVariablesPerCharacter", "Other.lua"), "1234567")
	// Backups, non-Lua files, and loose files are ignored.
	writeSavedVariableTestFile(t, filepath.Join(account, "SavedVariables", "WeakAuras.lua.bak"), "backup")
	writeSavedVariableTestFile(t, filepath.Join(account, "SavedVariables", "notes.txt"), "notes")
	writeSavedVariableTestFile(t, filepath.Join(account, "SavedVariables.lua"), "loose")

	app := &App{install: &wow.Install{
		Path:       flavor,
		AddOnsPath: addons,
		Interface:  "16001",
	}}
	report, err := app.GetSavedVariables(character)
	if err != nil {
		t.Fatal(err)
	}
	if report.Character != "Yabika-Earthshield" {
		t.Errorf("character = %q", report.Character)
	}
	if report.Total != 115 || report.AccountTotal != 105 || report.CharacterTotal != 10 {
		t.Errorf("totals = %+v", report)
	}
	if len(report.Addons) != 4 {
		t.Fatalf("addons = %+v", report.Addons)
	}

	byName := make(map[string]SavedVariableAddon, len(report.Addons))
	for _, addon := range report.Addons {
		byName[addon.Name] = addon
	}
	weak := byName["WeakAuras"]
	if weak.Title != "Weak Auras" || weak.AccountSize != 100 || weak.CharacterSize != 0 || weak.Total != 100 {
		t.Errorf("WeakAuras = %+v", weak)
	}
	if len(weak.Files) != 1 || weak.Files[0].Scope != "account" ||
		!strings.HasPrefix(weak.Files[0].Path, "WTF/Account/ACCOUNT/SavedVariables/") {
		t.Errorf("WeakAuras files = %+v", weak.Files)
	}
	other := byName["Other"]
	if other.CharacterSize != 7 || other.Total != 7 || len(other.Files) != 1 ||
		other.Files[0].Scope != "character" {
		t.Errorf("Other = %+v", other)
	}
	// Largest addons come first.
	if report.Addons[0].Name != "WeakAuras" {
		t.Errorf("order = %+v", report.Addons)
	}
}

func TestSavedVariablesExportImport(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	sourceFlavor := filepath.Join(t.TempDir(), "_forever_")
	sourceCharacter := filepath.Join(sourceFlavor, "WTF", "Account", "ACCOUNT", "91", "Source-Realm")
	sourceAccount := filepath.Dir(filepath.Dir(sourceCharacter))
	writeSavedVariableTestFile(t, filepath.Join(sourceAccount, "SavedVariables", "WeakAuras.lua"), "wa-source")
	writeSavedVariableTestFile(t, filepath.Join(sourceAccount, "SavedVariables", "ElvUI.lua"), "elv-source")
	writeSavedVariableTestFile(t, filepath.Join(sourceCharacter, "SavedVariables", "SomeAddon.lua"), "some-source")
	writeSavedVariableTestFile(t, filepath.Join(sourceCharacter, "SavedVariablesPerCharacter", "Other.lua"), "other-source")

	archive := filepath.Join(t.TempDir(), "savedvariables.zip")
	files, bytes, err := writeSavedVariablesArchive(sourceCharacter, archive)
	if err != nil {
		t.Fatal(err)
	}
	if files != 4 || bytes != int64(len("wa-source")+len("elv-source")+len("some-source")+len("other-source")) {
		t.Errorf("export = %d files, %d bytes", files, bytes)
	}

	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string]bool)
	for _, entry := range reader.File {
		names[entry.Name] = true
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		savedVariablesManifestName,
		"account/SavedVariables/WeakAuras.lua",
		"character/SavedVariables/SomeAddon.lua",
		"character/SavedVariablesPerCharacter/Other.lua",
	} {
		if !names[name] {
			t.Errorf("archive missing %q", name)
		}
	}

	targetFlavor := filepath.Join(t.TempDir(), "_retail_")
	targetAccount := filepath.Join(targetFlavor, "WTF", "Account", "OTHER")
	targetCharacter := filepath.Join(targetAccount, "91", "Target-Realm")
	writeSavedVariableTestFile(t, filepath.Join(targetAccount, "SavedVariables", "WeakAuras.lua"), "old")
	writeSavedVariableTestFile(t, filepath.Join(targetAccount, "SavedVariables", "Keep.lua"), "keep")
	writeSavedVariableTestFile(t, filepath.Join(targetCharacter, "SavedVariables", "SomeAddon.lua"), "old")
	if err := os.MkdirAll(filepath.Join(targetFlavor, "WTF", "Account", "OTHER", "SavedVariables"), 0o755); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{Path: targetFlavor}}
	result, err := app.importSavedVariablesArchive(targetCharacter, archive)
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 4 || result.Account != 2 || result.Character != 2 {
		t.Errorf("result = %+v", result)
	}
	if result.Backup == "" {
		t.Error("no backup was created")
	}
	if _, err := os.Stat(filepath.Join(backupDir(), result.Backup)); err != nil {
		t.Errorf("backup missing: %v", err)
	}
	assertSavedVariableContent(t, filepath.Join(targetAccount, "SavedVariables", "WeakAuras.lua"), "wa-source")
	assertSavedVariableContent(t, filepath.Join(targetAccount, "SavedVariables", "ElvUI.lua"), "elv-source")
	assertSavedVariableContent(t, filepath.Join(targetCharacter, "SavedVariables", "SomeAddon.lua"), "some-source")
	assertSavedVariableContent(t, filepath.Join(targetCharacter, "SavedVariablesPerCharacter", "Other.lua"), "other-source")
	// Files not in the archive are left alone.
	assertSavedVariableContent(t, filepath.Join(targetAccount, "SavedVariables", "Keep.lua"), "keep")
}

func writeSavedVariableTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeSavedVariablesTestZip(t *testing.T, dest string, entries map[string]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(dest)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func assertSavedVariableContent(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Errorf("%s = %q, want %q", path, data, want)
	}
}
