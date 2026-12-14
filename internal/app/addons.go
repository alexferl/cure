package app

import (
	"fmt"
	"os"
	"path/filepath"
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
	groups := manifestGroups(addons)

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
			RequiredBy:          withoutSiblings(index.requiredBy(i), addon.Folder, groups),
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

// RemoveCharacter deletes a character's WTF folder. WoW leaves these folders
// behind when a character is deleted, so Cure offers this as an explicit
// cleanup. The path must be one GetCharacters reports for the selected install,
// and the game must be closed so it cannot rewrite the data on exit.
func (a *App) RemoveCharacter(path string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	if isGameRunning() {
		return errGameRunning
	}
	characters, err := a.GetCharacters()
	if err != nil {
		return err
	}
	want := filepath.Clean(path)
	for _, character := range characters {
		if filepath.Clean(character.Path) != want {
			continue
		}
		if err := os.RemoveAll(character.Path); err != nil {
			return fmt.Errorf("remove %s: %w", character.DisplayName, err)
		}
		return nil
	}
	return fmt.Errorf("unknown character folder %q", path)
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

// RemoveAddon deletes an addon from disk, unless another addon outside its
// package requires it. Folders installed from one multi-folder addon (Grid2 and
// its options and LDB modules, for example) are removed together.
func (a *App) RemoveAddon(folder string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return err
	}
	groups := manifestGroups(addons)
	folders := groupFolders(addons, groups, folder)
	index := buildDependencyIndex(addons)

	inGroup := make(map[string]bool, len(folders))
	for _, name := range folders {
		inGroup[strings.ToLower(name)] = true
	}
	seen := make(map[string]bool, len(addons))
	var refs []AddonRef
	for _, name := range folders {
		for _, ref := range index.requiredByFolder(name) {
			key := strings.ToLower(ref.Folder)
			if inGroup[key] || seen[key] {
				continue
			}
			seen[key] = true
			refs = append(refs, ref)
		}
	}
	sortRefs(refs)
	if len(refs) > 0 {
		return fmt.Errorf("cannot remove %s: required by %s", folder, requiredByLabel(refs))
	}
	return catalog.RemoveAddons(install.AddOnsPath, folders)
}

// manifestGroups maps lower-case addon folders to the catalog project they
// came from. Folders installed from one multi-folder addon share a key.
func manifestGroups(addons []wow.Addon) map[string]string {
	groups := make(map[string]string, len(addons))
	for _, addon := range addons {
		manifest, err := catalog.ReadManifest(addon.Path)
		if err != nil {
			continue
		}
		if key := manifest.GroupKey(); key != "" {
			groups[strings.ToLower(addon.Folder)] = key
		}
	}
	return groups
}

// withoutSiblings drops dependents that belong to the same multi-folder addon
// as folder. Their TOC dependency is internal to the package.
func withoutSiblings(refs []AddonRef, folder string, groups map[string]string) []AddonRef {
	key := groups[strings.ToLower(folder)]
	if key == "" {
		return refs
	}
	filtered := refs[:0]
	for _, ref := range refs {
		if groups[strings.ToLower(ref.Folder)] == key {
			continue
		}
		filtered = append(filtered, ref)
	}
	return filtered
}

// groupFolders returns folder and every folder installed from the same
// multi-folder addon. A folder without provenance is a group of its own.
func groupFolders(addons []wow.Addon, groups map[string]string, folder string) []string {
	key := groups[strings.ToLower(folder)]
	if key == "" {
		return []string{folder}
	}
	folders := make([]string, 0, 1)
	for _, addon := range addons {
		if groups[strings.ToLower(addon.Folder)] == key {
			folders = append(folders, addon.Folder)
		}
	}
	if len(folders) == 0 {
		return []string{folder}
	}
	return folders
}
