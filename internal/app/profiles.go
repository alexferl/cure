package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/wow"
)

// ProfileInfo describes a saved addon-set profile.
type ProfileInfo struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Addons    int       `json:"addons"`
}

// ProfileApplyResult reports what applying a profile changed.
type ProfileApplyResult struct {
	Applied int      `json:"applied"`
	Missing []string `json:"missing"`
}

type profileFile struct {
	Name      string          `json:"name"`
	CreatedAt time.Time       `json:"createdAt"`
	Addons    map[string]bool `json:"addons"`
}

func profileDir() string {
	dir := appDataDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "profiles")
}

// SaveProfile snapshots the effective enabled state of every installed addon
// for a character.
func (a *App) SaveProfile(name, characterPath string) (ProfileInfo, error) {
	install := a.currentInstall()
	if install == nil {
		return ProfileInfo{}, wow.ErrNoInstall
	}
	if characterPath == "" {
		return ProfileInfo{}, errNoCharacter
	}
	name = strings.TrimSpace(name)
	if !validProfileName(name) {
		return ProfileInfo{}, fmt.Errorf("invalid profile name")
	}

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return ProfileInfo{}, err
	}
	state, err := wow.ReadState(characterPath)
	if err != nil {
		return ProfileInfo{}, err
	}

	enabled := make(map[string]bool, len(addons))
	for _, addon := range addons {
		value, ok := state[addon.Folder]
		if !ok {
			value = true
		}
		enabled[addon.Folder] = value
	}

	profile := profileFile{Name: name, CreatedAt: time.Now().UTC(), Addons: enabled}
	if err := writeProfile(profile); err != nil {
		return ProfileInfo{}, err
	}
	return profileInfo(profile), nil
}

// ListProfiles returns the saved profiles, ordered by name.
func (a *App) ListProfiles() ([]ProfileInfo, error) {
	dir := profileDir()
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	profiles := make([]ProfileInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		profile, err := readProfile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		profiles = append(profiles, profileInfo(profile))
	}
	sort.Slice(profiles, func(i, j int) bool {
		return strings.ToLower(profiles[i].Name) < strings.ToLower(profiles[j].Name)
	})
	return profiles, nil
}

// ApplyProfile writes a profile's enabled states to a character's AddOns.txt.
func (a *App) ApplyProfile(name, characterPath string) (ProfileApplyResult, error) {
	install := a.currentInstall()
	if install == nil {
		return ProfileApplyResult{}, wow.ErrNoInstall
	}
	if characterPath == "" {
		return ProfileApplyResult{}, errNoCharacter
	}
	if isGameRunning() {
		return ProfileApplyResult{}, errGameRunning
	}

	profile, err := loadProfile(name)
	if err != nil {
		return ProfileApplyResult{}, err
	}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return ProfileApplyResult{}, err
	}
	installed := make(map[string]bool, len(addons))
	for _, addon := range addons {
		installed[strings.ToLower(addon.Folder)] = true
	}

	folders := make([]string, 0, len(profile.Addons))
	for folder := range profile.Addons {
		folders = append(folders, folder)
	}
	sort.Strings(folders)

	result := ProfileApplyResult{}
	for _, folder := range folders {
		if !installed[strings.ToLower(folder)] {
			result.Missing = append(result.Missing, folder)
			continue
		}
		if err := wow.SetEnabled(characterPath, folder, profile.Addons[folder]); err != nil {
			return result, err
		}
		result.Applied++
	}
	return result, nil
}

// DeleteProfile removes a saved profile.
func (a *App) DeleteProfile(name string) error {
	path, err := profilePath(name)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func profileInfo(profile profileFile) ProfileInfo {
	return ProfileInfo{Name: profile.Name, CreatedAt: profile.CreatedAt, Addons: len(profile.Addons)}
}

func validProfileName(name string) bool {
	if name == "" || len(name) > 64 || name == "." || name == ".." {
		return false
	}
	return filepath.Base(name) == name
}

func profilePath(name string) (string, error) {
	name = strings.TrimSpace(name)
	dir := profileDir()
	if dir == "" {
		return "", fmt.Errorf("no data directory available")
	}
	if !validProfileName(name) {
		return "", fmt.Errorf("invalid profile name")
	}
	return filepath.Join(dir, name+".json"), nil
}

func loadProfile(name string) (profileFile, error) {
	path, err := profilePath(name)
	if err != nil {
		return profileFile{}, err
	}
	return readProfile(path)
}

func readProfile(path string) (profileFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return profileFile{}, err
	}
	var profile profileFile
	if err := json.Unmarshal(data, &profile); err != nil {
		return profileFile{}, fmt.Errorf("parse profile: %w", err)
	}
	if profile.Addons == nil {
		profile.Addons = map[string]bool{}
	}
	return profile, nil
}

func writeProfile(profile profileFile) error {
	dir := profileDir()
	if dir == "" {
		return fmt.Errorf("no data directory available")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	target := filepath.Join(dir, profile.Name+".json")
	tmp, err := os.CreateTemp(dir, ".cure-profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

func uniqueProfileName(name string) string {
	dir := profileDir()
	if dir == "" {
		return name
	}
	candidate := name
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, candidate+".json")); os.IsNotExist(err) {
			return candidate
		}
		candidate = fmt.Sprintf("%s (%d)", name, i)
	}
}
