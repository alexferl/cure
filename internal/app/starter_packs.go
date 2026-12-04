package app

import (
	"fmt"
	"strings"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// StarterPackAddon is one curated CurseForge project.
type StarterPackAddon struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// StarterPack is a curated set of addons for a common play style.
type StarterPack struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Addons      []StarterPackAddon `json:"addons"`
}

// StarterPackResult reports what installing a starter pack did.
type StarterPackResult struct {
	Pack             string   `json:"pack"`
	Installed        []string `json:"installed"`
	AlreadyInstalled []string `json:"alreadyInstalled"`
	Queued           []string `json:"queued"`
	Failed           []string `json:"failed"`
}

var starterPacks = []StarterPack{
	{
		ID:          "raid-ready",
		Name:        "Raid ready",
		Description: "Boss timers, auras, damage meters, and cooldown tracking for group content.",
		Addons: []StarterPackAddon{
			{Slug: "deadly-boss-mods", Name: "Deadly Boss Mods"},
			{Slug: "weakauras-2", Name: "WeakAuras"},
			{Slug: "details-damage-meter", Name: "Details! Damage Meter"},
			{Slug: "omnicd", Name: "OmniCD"},
		},
	},
	{
		ID:          "interface-refresh",
		Name:        "Interface refresh",
		Description: "A full interface replacement, flexible action bars, and UI skinning.",
		Addons: []StarterPackAddon{
			{Slug: "elvui", Name: "ElvUI"},
			{Slug: "bartender4", Name: "Bartender4"},
			{Slug: "masque", Name: "Masque"},
		},
	},
	{
		ID:          "quality-of-life",
		Name:        "Quality of life",
		Description: "Better bags, mail handling, and gear upgrade hints.",
		Addons: []StarterPackAddon{
			{Slug: "bagnon", Name: "Bagnon"},
			{Slug: "postal", Name: "Postal"},
			{Slug: "pawn", Name: "Pawn"},
		},
	},
}

// GetStarterPacks returns the curated discovery packs.
func (a *App) GetStarterPacks() []StarterPack {
	return append([]StarterPack(nil), starterPacks...)
}

// InstallStarterPack installs every addon in a curated pack, skipping projects
// that are already installed. While the game is running the installs are
// queued. Incompatible or unavailable addons are reported without aborting the
// rest of the pack.
func (a *App) InstallStarterPack(id string) (StarterPackResult, error) {
	id = strings.TrimSpace(id)
	for _, pack := range starterPacks {
		if pack.ID == id {
			return a.installStarterPack(pack)
		}
	}
	return StarterPackResult{}, fmt.Errorf("unknown starter pack %q", id)
}

func (a *App) installStarterPack(pack StarterPack) (StarterPackResult, error) {
	install := a.currentInstall()
	if install == nil {
		return StarterPackResult{}, wow.ErrNoInstall
	}
	if len(pack.Addons) == 0 {
		return StarterPackResult{}, fmt.Errorf("starter pack %q has no addons", pack.ID)
	}

	installedSlugs := map[string]bool{}
	if addons, err := wow.ScanAddons(*install); err == nil {
		for _, addon := range addons {
			manifest, err := catalog.ReadManifest(addon.Path)
			if err == nil && manifest.Valid() && manifest.Source == "curseforge" {
				installedSlugs[strings.ToLower(manifest.Slug)] = true
			}
		}
	}

	result := StarterPackResult{
		Pack:             pack.Name,
		Installed:        []string{},
		AlreadyInstalled: []string{},
		Queued:           []string{},
		Failed:           []string{},
	}
	seen := make(map[string]bool, len(pack.Addons))
	for _, addon := range pack.Addons {
		key := strings.ToLower(addon.Slug)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if installedSlugs[key] {
			result.AlreadyInstalled = append(result.AlreadyInstalled, addon.Name)
			continue
		}
		installed, err := a.InstallCurseForge(addon.Slug, "", "")
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", addon.Name, err))
			continue
		}
		if installed.Queued {
			result.Queued = append(result.Queued, addon.Name)
		} else {
			result.Installed = append(result.Installed, addon.Name)
		}
		installedSlugs[key] = true
	}
	return result, nil
}
