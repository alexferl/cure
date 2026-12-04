package wow

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// AddonState is the per-character enable state of an addon.
type AddonState struct {
	Folder  string `json:"folder"`
	Enabled bool   `json:"enabled"`
}

// Character is a character with a WTF configuration directory. The on-disk
// layout is WTF/Account/<account>/<gameVersion>/<Name>-<Realm>/.
type Character struct {
	// Name is the character name.
	Name string `json:"name"`
	// Realm is the realm name.
	Realm string `json:"realm"`
	// Account is the account folder name.
	Account string `json:"account"`
	// GameVersion is the version folder, e.g. "91".
	GameVersion string `json:"gameVersion"`
	// DisplayName is "Name-Realm".
	DisplayName string `json:"displayName"`
	// Path is the character's WTF directory.
	Path string `json:"path"`
}

// Accounts returns the account directories under the install's WTF folder.
func Accounts(install Install) ([]string, error) {
	dir := filepath.Join(install.Path, "WTF", "Account")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var accounts []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		accountPath := filepath.Join(dir, entry.Name())
		if _, err := os.Stat(filepath.Join(accountPath, "SavedVariables")); err == nil {
			accounts = append(accounts, accountPath)
		}
	}
	sort.Strings(accounts)
	return accounts, nil
}

// Characters lists the characters belonging to an account directory. A
// character is a directory containing an AddOns.txt.
func Characters(accountPath string) ([]Character, error) {
	account := filepath.Base(accountPath)
	entries, err := os.ReadDir(accountPath)
	if err != nil {
		return nil, err
	}

	var characters []Character
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		versionPath := filepath.Join(accountPath, entry.Name())
		if _, err := os.Stat(filepath.Join(versionPath, "AddOns.txt")); err == nil {
			// Unusual layout: character directly under the account.
			characters = append(characters, character(versionPath, account, entry.Name()))
			continue
		}
		chars, err := charactersIn(versionPath, account, entry.Name())
		if err != nil {
			continue
		}
		characters = append(characters, chars...)
	}
	return characters, nil
}

func charactersIn(dir, account, gameVersion string) ([]Character, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var characters []Character
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if _, err := os.Stat(filepath.Join(path, "AddOns.txt")); err != nil {
			continue
		}
		characters = append(characters, character(path, account, gameVersion))
	}
	return characters, nil
}

func character(path, account, gameVersion string) Character {
	folder := filepath.Base(path)
	name, realm, _ := strings.Cut(folder, "-")
	return Character{
		Name:        name,
		Realm:       realm,
		Account:     account,
		GameVersion: gameVersion,
		DisplayName: folder,
		Path:        path,
	}
}

// ReadState reads a character's AddOns.txt. A missing file or missing entry
// means enabled (WoW's default).
func ReadState(characterPath string) (map[string]bool, error) {
	path := filepath.Join(characterPath, "AddOns.txt")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	state := make(map[string]bool)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		folder, status, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		state[strings.TrimSpace(folder)] = strings.TrimSpace(status) == "enabled"
	}
	return state, scanner.Err()
}

// SetEnabled writes an addon's enable state in a character's AddOns.txt,
// preserving the rest of the file.
func SetEnabled(characterPath, folder string, enabled bool) error {
	path := filepath.Join(characterPath, "AddOns.txt")
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	status := "disabled"
	if enabled {
		status = "enabled"
	}
	replacement := folder + ": " + status

	lines := strings.Split(string(existing), "\n")
	// Drop the trailing empty element from a final newline.
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}

	found := false
	for i, line := range lines {
		name, _, ok := strings.Cut(strings.TrimSpace(line), ":")
		if ok && strings.TrimSpace(name) == folder {
			lines[i] = replacement
			found = true
			break
		}
	}
	if !found {
		lines = append(lines, replacement)
	}

	content := strings.Join(lines, "\n") + "\n"
	return os.WriteFile(path, []byte(content), 0o644)
}
