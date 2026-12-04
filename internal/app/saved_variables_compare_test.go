package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/wow"
)

func TestCompareSavedVariables(t *testing.T) {
	account := filepath.Join(t.TempDir(), "WTF", "Account", "ACCOUNT")
	fromCharacter := filepath.Join(account, "91", "From-Realm")
	toCharacter := filepath.Join(account, "91", "To-Realm")
	writeSavedVariableTestFile(t, filepath.Join(fromCharacter, "SavedVariables", "Foo.lua"), "one")
	writeSavedVariableTestFile(t, filepath.Join(fromCharacter, "SavedVariables", "Bar.lua"), "bar")
	writeSavedVariableTestFile(t, filepath.Join(fromCharacter, "SavedVariables", "Same.lua"), "same")
	writeSavedVariableTestFile(t, filepath.Join(toCharacter, "SavedVariables", "Foo.lua"), "two-two")
	writeSavedVariableTestFile(t, filepath.Join(toCharacter, "SavedVariables", "Baz.lua"), "baz")
	writeSavedVariableTestFile(t, filepath.Join(toCharacter, "SavedVariables", "Same.lua"), "same")

	app := &App{}
	diff, err := app.CompareSavedVariables(toCharacter, fromCharacter)
	if err != nil {
		t.Fatal(err)
	}
	if diff.From != "From-Realm" || diff.To != "To-Realm" {
		t.Errorf("labels = %q to %q", diff.From, diff.To)
	}
	if diff.Added != 1 || diff.Removed != 1 || diff.Changed != 1 || diff.Same != 1 {
		t.Errorf("diff = %+v", diff)
	}
	byStatus := make(map[string]SavedVariablesDiffEntry)
	for _, entry := range diff.Entries {
		byStatus[entry.Status] = entry
	}
	if changed := byStatus["changed"]; changed.Addon != "Foo" || changed.BeforeSize != 3 || changed.AfterSize != 7 || changed.Delta != 4 {
		t.Errorf("changed = %+v", changed)
	}
	if added := byStatus["added"]; added.Addon != "Baz" || added.AfterSize != 3 {
		t.Errorf("added = %+v", added)
	}
	if removed := byStatus["removed"]; removed.Addon != "Bar" || removed.BeforeSize != 3 || removed.Delta != -3 {
		t.Errorf("removed = %+v", removed)
	}

	archive := filepath.Join(t.TempDir(), "before.zip")
	if _, _, err := writeSavedVariablesArchive(fromCharacter, archive); err != nil {
		t.Fatal(err)
	}
	archiveDiff, err := compareSavedVariablesArchive(toCharacter, archive)
	if err != nil {
		t.Fatal(err)
	}
	if archiveDiff.Added != 1 || archiveDiff.Removed != 1 || archiveDiff.Changed != 1 || archiveDiff.Same != 1 {
		t.Errorf("archive diff = %+v", archiveDiff)
	}
}

func TestSavedVariablesGuards(t *testing.T) {
	oldRunning := isGameRunning
	t.Cleanup(func() { isGameRunning = oldRunning })

	app := &App{}
	if _, err := app.GetSavedVariables(t.TempDir()); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("report err = %v, want no-install", err)
	}
	if _, err := app.ExportSavedVariables(""); !errors.Is(err, errNoCharacter) {
		t.Errorf("export err = %v, want no-character", err)
	}
	if _, err := app.ImportSavedVariables(""); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("import err = %v, want no-install", err)
	}
	if _, err := app.CompareSavedVariables("", ""); !errors.Is(err, errNoCharacter) {
		t.Errorf("compare err = %v, want no-character", err)
	}

	flavor := filepath.Join(t.TempDir(), "_forever_")
	if err := os.MkdirAll(filepath.Join(flavor, "WTF"), 0o755); err != nil {
		t.Fatal(err)
	}
	app.install = &wow.Install{Path: flavor}
	if _, err := app.GetSavedVariables(""); !errors.Is(err, errNoCharacter) {
		t.Errorf("empty character report err = %v", err)
	}
	if _, err := app.ImportSavedVariables(""); !errors.Is(err, errNoCharacter) {
		t.Errorf("empty character import err = %v", err)
	}
	isGameRunning = func() bool { return true }
	if _, err := app.ImportSavedVariables(t.TempDir()); !errors.Is(err, errGameRunning) {
		t.Errorf("running import err = %v, want game-running", err)
	}
	isGameRunning = func() bool { return false }

	emptyCharacter := filepath.Join(t.TempDir(), "WTF", "Account", "ACCOUNT", "91", "Empty-Realm")
	if err := os.MkdirAll(emptyCharacter, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := writeSavedVariablesArchive(emptyCharacter, filepath.Join(t.TempDir(), "empty.zip")); err == nil {
		t.Error("empty export succeeded")
	}
}

func TestSavedVariablesArchiveRejectsUnsafeEntries(t *testing.T) {
	validManifest := `{"format":"cure-savedvars","version":1,"character":"Test"}`
	unsafe := filepath.Join(t.TempDir(), "unsafe.zip")
	writeSavedVariablesTestZip(t, unsafe, map[string]string{
		savedVariablesManifestName:           validManifest,
		"account/SavedVariables/Good.lua":    "good",
		"account/SavedVariables/../Evil.lua": "evil",
	})
	app := &App{install: &wow.Install{Path: t.TempDir()}}
	if _, err := app.importSavedVariablesArchive(t.TempDir(), unsafe); err == nil {
		t.Error("unsafe archive was accepted")
	}

	noManifest := filepath.Join(t.TempDir(), "nomanifest.zip")
	writeSavedVariablesTestZip(t, noManifest, map[string]string{
		"account/SavedVariables/Good.lua": "good",
	})
	if _, err := app.importSavedVariablesArchive(t.TempDir(), noManifest); err == nil {
		t.Error("archive without a manifest was accepted")
	}
	if _, _, err := snapshotSavedVariablesArchive(noManifest); err == nil {
		t.Error("snapshot without a manifest was accepted")
	}

	outsideWTF := filepath.Join(t.TempDir(), "outside.zip")
	writeSavedVariablesTestZip(t, outsideWTF, map[string]string{
		savedVariablesManifestName:        validManifest,
		"account/SavedVariables/Good.lua": "good",
	})
	if _, err := app.importSavedVariablesArchive(t.TempDir(), outsideWTF); err == nil {
		t.Error("account files were accepted without an account folder")
	}
}

func TestParseSavedVariablesEntry(t *testing.T) {
	for _, name := range []string{
		"account/SavedVariables/WeakAuras.lua",
		"account/SavedVariablesPerCharacter/WeakAuras.lua",
		"character/SavedVariables/WeakAuras.lua",
		"character/SavedVariables/Sub/Foo.lua",
	} {
		if _, _, _, ok := parseSavedVariablesEntry(name); !ok {
			t.Errorf("valid entry rejected: %q", name)
		}
	}
	for _, name := range []string{
		"",
		"SavedVariables/Foo.lua",
		"account/Foo.lua",
		"account/Other/Foo.lua",
		"account/SavedVariables/../Foo.lua",
		"account/SavedVariables/Foo.txt",
		"account/SavedVariables/Foo.lua.bak",
		"/account/SavedVariables/Foo.lua",
		"../account/SavedVariables/Foo.lua",
		"account/SavedVariables/",
	} {
		if _, _, _, ok := parseSavedVariablesEntry(name); ok {
			t.Errorf("invalid entry accepted: %q", name)
		}
	}
}

func TestSavedVariablesAccountDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "WTF", "Account", "ACCOUNT")
	normal := filepath.Join(root, "91", "Name-Realm")
	unusual := filepath.Join(root, "Name-Realm")
	for _, character := range []string{normal, unusual} {
		if got := savedVariablesAccountDir(character); got != root {
			t.Errorf("account dir for %q = %q, want %q", character, got, root)
		}
	}
	if got := savedVariablesAccountDir(t.TempDir()); got != "" {
		t.Errorf("account dir outside WTF = %q", got)
	}
}
