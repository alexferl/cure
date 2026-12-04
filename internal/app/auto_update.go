package app

import (
	"fmt"

	"github.com/alexferl/cure/internal/wow"
)

// AutoUpdateItem describes one addon updated by an update pass.
type AutoUpdateItem struct {
	Folder  string `json:"folder"`
	Version string `json:"version"`
	Source  string `json:"source"`
	// Queued means the game was running and the update was saved for later.
	Queued bool `json:"queued"`
}

// AutoUpdateResult reports what the launch-time update pass did.
type AutoUpdateResult struct {
	// Skipped means no update ran, either because the preference is off or
	// because a running client owns the addon files.
	Skipped bool             `json:"skipped"`
	Reason  string           `json:"reason"`
	Updated []AutoUpdateItem `json:"updated"`
	Failed  []string         `json:"failed"`
}

// AutoUpdateAddons applies every available update to tracked addons. The
// frontend calls it once at startup when the preference is enabled. It returns
// a skipped result, not an error, when auto-update is off or the game is
// running.
func (a *App) AutoUpdateAddons() (AutoUpdateResult, error) {
	install := a.currentInstall()
	if install == nil {
		return AutoUpdateResult{}, wow.ErrNoInstall
	}
	if !loadSettings().AutoUpdate {
		return AutoUpdateResult{Skipped: true, Reason: "automatic updates are disabled"}, nil
	}
	if isGameRunning() {
		return AutoUpdateResult{Skipped: true, Reason: "World of Warcraft is running"}, nil
	}

	result, err := a.applyAvailableUpdates(true)
	if err != nil {
		return AutoUpdateResult{}, err
	}
	if len(result.Updated) > 0 {
		a.notify("Cure", fmt.Sprintf("Automatically updated %d addon%s.", len(result.Updated), plural(len(result.Updated))))
	}
	return result, nil
}

// UpdateAllAddons applies every available update. It ignores the launch-time
// auto-update preference and installs notify-policy addons, but still respects
// hold and pin. While the game is running the updates are queued.
func (a *App) UpdateAllAddons() (AutoUpdateResult, error) {
	if a.currentInstall() == nil {
		return AutoUpdateResult{}, wow.ErrNoInstall
	}
	result, err := a.applyAvailableUpdates(false)
	if err != nil {
		return AutoUpdateResult{}, err
	}
	queued := 0
	for _, item := range result.Updated {
		if item.Queued {
			queued++
		}
	}
	switch {
	case queued > 0 && len(result.Updated) == queued:
		a.notify("Cure", fmt.Sprintf("Queued %d update%s until World of Warcraft closes.", queued, plural(queued)))
	case len(result.Updated) > 0:
		a.notify("Cure", fmt.Sprintf("Updated %d addon%s.", len(result.Updated)-queued, plural(len(result.Updated)-queued)))
	case len(result.Failed) > 0:
		a.notify("Cure", fmt.Sprintf("%d addon update%s failed.", len(result.Failed), plural(len(result.Failed))))
	}
	return result, nil
}

func (a *App) applyAvailableUpdates(onlyAuto bool) (AutoUpdateResult, error) {
	updates, err := a.CheckUpdates()
	if err != nil {
		return AutoUpdateResult{}, err
	}

	result := AutoUpdateResult{Updated: []AutoUpdateItem{}, Failed: []string{}}
	seen := make(map[string]bool, len(updates))
	for _, update := range updates {
		if !update.Available || !update.Manifest.Valid() {
			continue
		}
		// The launch-time pass only touches addons explicitly on auto-update.
		// Notify, hold, and pin always wait for the player.
		if onlyAuto && update.Manifest.UpdatePolicy() != "auto" {
			continue
		}
		// Multi-folder addons (WeakAuras and its modules, for example) share
		// one archive and one manifest source, so update the set only once.
		key := update.Manifest.Source + "|" + update.Manifest.Slug
		if seen[key] {
			continue
		}
		seen[key] = true

		installed, err := a.UpdateAddon(update.Folder)
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", update.Folder, err))
			continue
		}
		result.Updated = append(result.Updated, AutoUpdateItem{
			Folder:  installed.Folder,
			Version: update.LatestVersion,
			Source:  installed.Source,
			Queued:  installed.Queued,
		})
	}
	return result, nil
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}
