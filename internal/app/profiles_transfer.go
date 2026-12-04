package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ExportProfile writes a copy of a profile to a user-chosen file.
func (a *App) ExportProfile(name string) error {
	path, err := profilePath(name)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	dest, err := application.Get().Dialog.SaveFile().
		SetFilename(strings.TrimSpace(name)+".json").
		AddFilter("cure profile", "*.json").
		PromptForSingleSelection()
	if err != nil || dest == "" {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

// ImportProfile reads a profile file chosen by the user and saves it under a
// non-conflicting name.
func (a *App) ImportProfile() (ProfileInfo, error) {
	source, err := application.Get().Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("cure profile", "*.json").
		SetTitle("Import profile").
		PromptForSingleSelection()
	if err != nil || source == "" {
		return ProfileInfo{}, err
	}

	profile, err := readProfile(source)
	if err != nil {
		return ProfileInfo{}, err
	}
	if !validProfileName(profile.Name) {
		profile.Name = strings.TrimSuffix(filepath.Base(source), ".json")
	}
	if !validProfileName(profile.Name) {
		return ProfileInfo{}, fmt.Errorf("invalid profile name")
	}
	profile.Name = uniqueProfileName(profile.Name)
	profile.CreatedAt = time.Now().UTC()
	if profile.Addons == nil {
		profile.Addons = map[string]bool{}
	}
	if err := writeProfile(profile); err != nil {
		return ProfileInfo{}, err
	}
	return profileInfo(profile), nil
}
