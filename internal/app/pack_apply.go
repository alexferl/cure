package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func (a *App) buildPack(characterPath, name string) (Pack, error) {
	install := a.currentInstall()
	if install == nil {
		return Pack{}, wow.ErrNoInstall
	}
	if characterPath == "" {
		return Pack{}, errNoCharacter
	}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return Pack{}, err
	}
	state, err := wow.ReadState(characterPath)
	if err != nil {
		return Pack{}, err
	}

	pack := Pack{
		Format:     packFormat,
		Version:    packVersion,
		Name:       strings.TrimSpace(name),
		CreatedAt:  time.Now().UTC(),
		Flavor:     string(install.Flavor),
		FlavorName: install.FlavorName,
		Interface:  install.Interface,
		Addons:     make([]PackAddon, 0, len(addons)),
	}
	if pack.Name == "" {
		pack.Name = "Cure pack"
	}

	for _, addon := range addons {
		enabled := true
		if value, ok := state[addon.Folder]; ok {
			enabled = value
		}
		entry := PackAddon{
			Folder:  addon.Folder,
			Title:   addon.Title,
			Enabled: enabled,
			Version: addon.Version,
		}
		if manifest, err := catalog.ReadManifest(addon.Path); err == nil && manifest.Valid() {
			entry.Source = manifest.Source
			entry.Slug = manifest.Slug
			entry.ProjectID = manifest.ProjectID
			entry.FileID = manifest.FileID
			entry.Tag = manifest.Tag
			entry.ReleaseID = manifest.ReleaseID
			if manifest.Version != "" {
				entry.Version = manifest.Version
			}
			if manifest.Source == catalog.SourceCurseForge || manifest.Source == catalog.SourceWago {
				entry.Channel = manifest.UpdateChannel()
			}
		}
		pack.Addons = append(pack.Addons, entry)
	}
	return pack, nil
}

func (a *App) applyPack(pack Pack, characterPath string) (PackImportResult, error) {
	return a.applyPackInternal(pack, characterPath, true)
}

func (a *App) applyPackInternal(pack Pack, characterPath string, saveProfile bool) (PackImportResult, error) {
	if err := validatePack(pack); err != nil {
		return PackImportResult{}, err
	}
	install := a.currentInstall()
	if install == nil {
		return PackImportResult{}, wow.ErrNoInstall
	}
	if characterPath == "" {
		return PackImportResult{}, errNoCharacter
	}
	if isGameRunning() {
		return PackImportResult{}, errGameRunning
	}

	initial, err := wow.ScanAddons(*install)
	if err != nil {
		return PackImportResult{}, err
	}
	initialFolders := make(map[string]bool, len(initial))
	for _, addon := range initial {
		initialFolders[strings.ToLower(addon.Folder)] = true
	}

	result := PackImportResult{Unavailable: []string{}, Failed: []string{}}
	seen := make(map[string]bool, len(pack.Addons))
	for _, entry := range pack.Addons {
		if initialFolders[strings.ToLower(entry.Folder)] {
			continue
		}
		if entry.Source == "" || entry.Slug == "" {
			result.Unavailable = append(result.Unavailable, entryLabel(entry))
			continue
		}

		// Multi-folder addons share one archive and one manifest source.
		key := entry.Source + "|" + entry.Slug
		if seen[key] {
			continue
		}
		seen[key] = true

		var installErr error
		switch entry.Source {
		case catalog.SourceCurseForge:
			if entry.FileID != 0 {
				_, installErr = a.InstallCurseForgeFile(entry.Slug, entry.FileID, entry.Channel)
			} else {
				_, installErr = a.InstallCurseForge(entry.Slug, entry.Version, entry.Channel)
			}
		case catalog.SourceGitHub:
			if entry.Tag != "" {
				_, installErr = a.InstallGitHubTag(entry.Slug, entry.Tag)
			} else {
				_, installErr = a.InstallGitHub(entry.Slug)
			}
		case catalog.SourceWago:
			if entry.ReleaseID != "" {
				_, installErr = a.InstallWagoRelease(entry.Slug, entry.ReleaseID, entry.Channel)
			} else {
				_, installErr = a.InstallWago(entry.Slug)
			}
		case catalog.SourceWoWInterface:
			_, installErr = a.InstallWoWInterface(entry.Slug)
		default:
			installErr = fmt.Errorf("unknown source %q", entry.Source)
		}
		if installErr != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", entryLabel(entry), installErr))
		}
	}

	// Re-scan because an archive can install several folders at once.
	installed, err := wow.ScanAddons(*install)
	if err != nil {
		return result, err
	}
	present := make(map[string]wow.Addon, len(installed))
	for _, addon := range installed {
		present[strings.ToLower(addon.Folder)] = addon
	}

	enabledState := make(map[string]bool, len(pack.Addons))
	for _, entry := range pack.Addons {
		addon, ok := present[strings.ToLower(entry.Folder)]
		if !ok {
			continue
		}
		enabledState[addon.Folder] = entry.Enabled
		if initialFolders[strings.ToLower(entry.Folder)] {
			result.AlreadyInstalled++
		} else {
			result.Installed++
		}
		if err := wow.SetEnabled(characterPath, addon.Folder, entry.Enabled); err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", entryLabel(entry), err))
			continue
		}
		result.Enabled++
	}

	if saveProfile {
		profileName := safeProfileName(pack.Name)
		profile := profileFile{
			Name:      uniqueProfileName(profileName),
			CreatedAt: time.Now().UTC(),
			Addons:    enabledState,
		}
		if err := writeProfile(profile); err != nil {
			result.Failed = append(result.Failed, "save profile: "+err.Error())
		} else {
			result.Profile = profile.Name
		}
	}
	return result, nil
}

func validatePack(pack Pack) error {
	if pack.Format != packFormat {
		return fmt.Errorf("not a Cure pack")
	}
	if pack.Version != packVersion {
		return fmt.Errorf("unsupported pack version %d", pack.Version)
	}
	if len(pack.Addons) == 0 {
		return fmt.Errorf("pack has no addons")
	}
	return nil
}

func entryLabel(entry PackAddon) string {
	if entry.Title != "" {
		return entry.Title
	}
	return entry.Folder
}
