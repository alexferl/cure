package app

import (
	"fmt"
	"strings"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// ListAddons returns the addons installed for the selected install, with
// enable state resolved for the given character (may be empty).
func (a *App) ListAddons(characterPath string) (AddonList, error) {
	install := a.currentInstall()
	if install == nil {
		return AddonList{}, wow.ErrNoInstall
	}

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return AddonList{}, err
	}

	state := map[string]bool{}
	if characterPath != "" {
		if s, err := wow.ReadState(characterPath); err == nil {
			state = s
		}
	}

	folders := make(map[string]bool, len(addons))
	for _, addon := range addons {
		folders[strings.ToLower(addon.Folder)] = true
	}
	libs := embeddedLibraries(addons)
	index := buildDependencyIndex(addons)

	list := AddonList{Addons: make([]AddonView, 0, len(addons))}
	for i, addon := range addons {
		enabled := true
		if value, ok := state[addon.Folder]; ok {
			enabled = value
		}
		manifest, err := catalog.ReadManifest(addon.Path)
		channel := ""
		iconURL := ""
		policy := ""
		source := ""
		slug := ""
		if err == nil && manifest.Valid() {
			iconURL = manifest.IconURL
			policy = manifest.UpdatePolicy()
			source = manifest.Source
			slug = manifest.Slug
			if manifest.Source == catalog.SourceCurseForge || manifest.Source == catalog.SourceWago {
				channel = manifest.UpdateChannel()
			}
		}
		embedded := index.embedded[i]
		if embedded == nil {
			embedded = []string{}
		}
		list.Addons = append(list.Addons, AddonView{
			Addon:               addon,
			Enabled:             enabled,
			OutOfDate:           addon.OutOfDate(install.Interface),
			Tracked:             err == nil && manifest.Valid(),
			Source:              source,
			Slug:                slug,
			Channel:             channel,
			IconURL:             iconURL,
			Policy:              policy,
			MissingDependencies: missingDependencies(addon.Dependencies, folders, libs),
			RequiredBy:          index.requiredBy(i),
			EmbeddedLibraries:   embedded,
			InstalledAt:         install.Path,
		})
	}
	return list, nil
}

// AddonList wraps the addon list so the binding generator has a named type.
type AddonList struct {
	Addons []AddonView `json:"addons"`
}

// AddonView is an addon plus install-specific state.
type AddonView struct {
	wow.Addon
	Enabled             bool       `json:"enabled"`
	OutOfDate           bool       `json:"outOfDate"`
	Tracked             bool       `json:"tracked"`
	Source              string     `json:"source"`
	Slug                string     `json:"slug"`
	Channel             string     `json:"channel"`
	IconURL             string     `json:"iconUrl"`
	Policy              string     `json:"policy"`
	MissingDependencies []string   `json:"missingDependencies"`
	RequiredBy          []AddonRef `json:"requiredBy"`
	EmbeddedLibraries   []string   `json:"embeddedLibraries"`
	InstalledAt         string     `json:"installedAt"`
}

// GetCharacters returns the characters that have addon state for the install.
func (a *App) GetCharacters() ([]wow.Character, error) {
	install := a.currentInstall()
	if install == nil {
		return nil, wow.ErrNoInstall
	}
	accounts, err := wow.Accounts(*install)
	if err != nil {
		return nil, err
	}
	var characters []wow.Character
	for _, account := range accounts {
		chars, err := wow.Characters(account)
		if err != nil {
			continue
		}
		characters = append(characters, chars...)
	}
	return characters, nil
}

// SetAddonEnabled updates the enable state for a character. It refuses to
// write while the game is running, because the client would overwrite the file
// the next time it saves addon state.
func (a *App) SetAddonEnabled(characterPath, folder string, enabled bool) error {
	if characterPath == "" {
		return errNoCharacter
	}
	if isGameRunning() {
		return errGameRunning
	}
	return wow.SetEnabled(characterPath, folder, enabled)
}

// GetGameRunning reports whether a WoW client is currently running. The
// frontend polls this to gate addon toggles.
func (a *App) GetGameRunning() bool {
	return isGameRunning()
}

// RemoveAddon deletes an addon folder from disk, unless another installed
// addon requires it.
func (a *App) RemoveAddon(folder string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return err
	}
	index := buildDependencyIndex(addons)
	if refs := index.requiredByFolder(folder); len(refs) > 0 {
		return fmt.Errorf("cannot remove %s: required by %s", folder, requiredByLabel(refs))
	}
	return catalog.RemoveAddon(install.AddOnsPath, folder)
}
