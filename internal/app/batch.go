package app

import (
	"sort"
	"strings"

	"github.com/alexferl/cure/internal/wow"
)

// BatchEnableResult reports a batch enable or disable operation.
type BatchEnableResult struct {
	Changed int      `json:"changed"`
	Missing []string `json:"missing"`
}

// SetAddonsEnabled enables or disables several installed addons for a
// character in one request. Unknown folders are reported instead of failing
// the whole batch.
func (a *App) SetAddonsEnabled(characterPath string, folders []string, enabled bool) (BatchEnableResult, error) {
	install := a.currentInstall()
	if install == nil {
		return BatchEnableResult{}, wow.ErrNoInstall
	}
	if strings.TrimSpace(characterPath) == "" {
		return BatchEnableResult{}, errNoCharacter
	}
	if isGameRunning() {
		return BatchEnableResult{}, errGameRunning
	}

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return BatchEnableResult{}, err
	}
	installed := make(map[string]string, len(addons))
	for _, addon := range addons {
		installed[strings.ToLower(addon.Folder)] = addon.Folder
	}

	result := BatchEnableResult{Missing: []string{}}
	seen := make(map[string]bool, len(folders))
	for _, requested := range folders {
		requested = strings.TrimSpace(requested)
		if requested == "" {
			continue
		}
		key := strings.ToLower(requested)
		if seen[key] {
			continue
		}
		seen[key] = true
		folder, ok := installed[key]
		if !ok {
			result.Missing = append(result.Missing, requested)
			continue
		}
		if err := wow.SetEnabled(characterPath, folder, enabled); err != nil {
			return result, err
		}
		result.Changed++
	}
	sort.Strings(result.Missing)
	return result, nil
}
