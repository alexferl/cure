package wow

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCharactersAndAccounts(t *testing.T) {
	install := makeInstall(t, t.TempDir())
	account := filepath.Join(install.Path, "WTF", "Account", "ACCOUNT")
	writeFile(t, filepath.Join(account, "SavedVariables", "x.lua"), "--")
	writeFile(t, filepath.Join(account, "91", "Yabika-Earthshield", "AddOns.txt"), "SomeAddon: disabled\n")
	writeFile(t, filepath.Join(account, "91", "Yabika-Earthmender", "AddOns.txt"), "")

	accounts, err := Accounts(install)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || filepath.Base(accounts[0]) != "ACCOUNT" {
		t.Fatalf("accounts = %v", accounts)
	}

	characters, err := Characters(accounts[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(characters) != 2 {
		t.Fatalf("characters = %v", characters)
	}

	byName := map[string]Character{}
	for _, character := range characters {
		byName[character.Name] = character
	}
	shield := byName["Yabika"]
	if shield.Realm != "Earthshield" || shield.Account != "ACCOUNT" || shield.GameVersion != "91" {
		t.Errorf("character = %+v", shield)
	}
	if shield.DisplayName != "Yabika-Earthshield" {
		t.Errorf("display name = %q", shield.DisplayName)
	}
}

func TestReadState(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "AddOns.txt"), "A: disabled\nB: enabled\n")

	state, err := ReadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if state["A"] || !state["B"] {
		t.Errorf("state = %v", state)
	}

	// Missing file means no overrides.
	empty, err := ReadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Errorf("empty state = %v", empty)
	}
}

func TestSetEnabled(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "AddOns.txt")
	writeFile(t, path, "A: enabled\nB: enabled\n")

	if err := SetEnabled(dir, "A", false); err != nil {
		t.Fatal(err)
	}
	if err := SetEnabled(dir, "C", false); err != nil {
		t.Fatal(err)
	}
	if err := SetEnabled(dir, "B", true); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "A: disabled\nB: enabled\nC: disabled\n"
	if string(data) != want {
		t.Errorf("AddOns.txt =\n%q\nwant\n%q", data, want)
	}

	// Idempotent.
	if err := SetEnabled(dir, "A", false); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != want {
		t.Errorf("second write changed file: %q", data)
	}
}

func TestSetEnabledCreatesFile(t *testing.T) {
	dir := t.TempDir()
	if err := SetEnabled(dir, "New", false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "AddOns.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "New: disabled\n" {
		t.Errorf("content = %q", data)
	}
}
