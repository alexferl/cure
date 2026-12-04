package app

import (
	"sync"
	"time"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// AdoptedAddon describes an untracked addon that was matched to a project.
type AdoptedAddon struct {
	Folder  string `json:"folder"`
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	Version string `json:"version"`
}

// AdoptResult reports fingerprint matching for untracked addons.
type AdoptResult struct {
	Scanned   int            `json:"scanned"`
	Matched   int            `json:"matched"`
	Unmatched int            `json:"unmatched"`
	Addons    []AdoptedAddon `json:"addons"`
}

// AdoptAddons matches installed addons that Cure does not track against
// CurseForge using folder fingerprints, then records provenance so update
// checks and one-click updates work for them.
func (a *App) AdoptAddons() (AdoptResult, error) {
	install := a.currentInstall()
	if install == nil {
		return AdoptResult{}, wow.ErrNoInstall
	}
	ctx := a.currentContext()

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return AdoptResult{}, err
	}

	type candidate struct {
		folder string
		dir    string
		print  uint32
	}

	candidates := make([]candidate, 0, len(addons))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, addon := range addons {
		if manifest, err := catalog.ReadManifest(addon.Path); err == nil && manifest.Valid() {
			continue // already tracked
		}
		wg.Add(1)
		go func(folder, dir string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			fingerprint, ok := catalog.Fingerprint(dir)
			if !ok {
				return
			}
			mu.Lock()
			candidates = append(candidates, candidate{folder: folder, dir: dir, print: fingerprint})
			mu.Unlock()
		}(addon.Folder, addon.Path)
	}
	wg.Wait()

	result := AdoptResult{Scanned: len(candidates)}
	if len(candidates) == 0 {
		return result, nil
	}

	prints := make([]uint32, 0, len(candidates))
	seen := make(map[uint32]bool, len(candidates))
	for _, candidate := range candidates {
		if !seen[candidate.print] {
			seen[candidate.print] = true
			prints = append(prints, candidate.print)
		}
	}

	matches, err := catalog.MatchFingerprints(ctx, prints)
	if err != nil {
		return result, err
	}
	byPrint := make(map[uint32]catalog.FingerprintMatch, len(matches))
	for _, match := range matches {
		if match.Fingerprint != 0 {
			byPrint[match.Fingerprint] = match
		}
	}

	for _, candidate := range candidates {
		match, ok := byPrint[candidate.print]
		if !ok {
			result.Unmatched++
			continue
		}
		project, err := catalog.GetCurseForgeModByID(ctx, match.ModID)
		if err != nil || project.Slug == "" {
			result.Unmatched++
			continue
		}

		manifest := catalog.Manifest{
			Source:      "curseforge",
			Slug:        project.Slug,
			ProjectID:   project.ID,
			FileID:      match.File.ID,
			Version:     match.File.Display,
			IconURL:     project.Thumbnail,
			Interface:   install.Interface,
			InstalledAt: time.Now().UTC(),
		}
		if !manifest.Valid() {
			result.Unmatched++
			continue
		}
		if err := catalog.WriteManifest(candidate.dir, manifest); err != nil {
			result.Unmatched++
			continue
		}

		result.Matched++
		result.Addons = append(result.Addons, AdoptedAddon{
			Folder:  candidate.folder,
			Title:   project.Title,
			Slug:    project.Slug,
			Version: match.File.Display,
		})
	}
	return result, nil
}
