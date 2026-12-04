package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// oversizedSavedVariablesBytes is the threshold for reporting a SavedVariables
// file as oversized.
const oversizedSavedVariablesBytes int64 = 10 * 1024 * 1024

// HealthIssue is one problem found by the addon health scan.
type HealthIssue struct {
	Kind   string `json:"kind"`
	Folder string `json:"folder,omitempty"`
	Title  string `json:"title,omitempty"`
	Detail string `json:"detail"`
	Path   string `json:"path,omitempty"`
	Size   int64  `json:"size,omitempty"`
}

// HealthReport summarises the selected install's addon health.
type HealthReport struct {
	Scanned int           `json:"scanned"`
	Issues  []HealthIssue `json:"issues"`
}

var healthKindOrder = map[string]int{
	"broken-toc":        0,
	"duplicate-folder":  1,
	"interface":         2,
	"orphan-library":    3,
	"duplicate-library": 4,
	"untracked":         5,
	"saved-variables":   6,
}

// GetHealthReport scans the selected install for broken TOCs, conflicts,
// untracked addons, library issues, and oversized SavedVariables files.
func (a *App) GetHealthReport() (HealthReport, error) {
	install := a.currentInstall()
	if install == nil {
		return HealthReport{}, wow.ErrNoInstall
	}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return HealthReport{}, err
	}
	entries, err := os.ReadDir(install.AddOnsPath)
	if err != nil {
		return HealthReport{}, err
	}

	report := HealthReport{Scanned: len(addons), Issues: []HealthIssue{}}
	scanned := make(map[string]bool, len(addons))
	for _, addon := range addons {
		scanned[strings.ToLower(addon.Folder)] = true
	}

	folders := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		folders = append(folders, name)
		if isBlizzardFolder(name) {
			continue
		}
		if scanned[strings.ToLower(name)] {
			continue
		}
		path := filepath.Join(install.AddOnsPath, name)
		detail := "No .toc file found."
		if hasTOCFile(path) {
			detail = "TOC could not be read."
		}
		report.Issues = append(report.Issues, HealthIssue{
			Kind:   "broken-toc",
			Folder: name,
			Title:  name,
			Detail: detail,
		})
	}

	for _, addon := range addons {
		if isBlizzardFolder(addon.Folder) {
			continue
		}
		if strings.TrimSpace(addon.Interface) == "" && !isLibraryAddon(addon) {
			report.Issues = append(report.Issues, HealthIssue{
				Kind:   "broken-toc",
				Folder: addon.Folder,
				Title:  addon.Title,
				Detail: "TOC has no Interface.",
			})
		}
		if addon.OutOfDate(install.Interface) {
			report.Issues = append(report.Issues, HealthIssue{
				Kind:   "interface",
				Folder: addon.Folder,
				Title:  addon.Title,
				Detail: fmt.Sprintf("Interface %s does not match client %s.", addon.Interface, install.Interface),
			})
		}
		if manifest, err := catalog.ReadManifest(addon.Path); err != nil || !manifest.Valid() {
			report.Issues = append(report.Issues, HealthIssue{
				Kind:   "untracked",
				Folder: addon.Folder,
				Title:  addon.Title,
				Detail: "No Cure provenance. Adopt it to track updates.",
			})
		}
	}

	report.Issues = append(report.Issues, duplicateFolderIssues(folders)...)

	if dependencies, err := a.GetDependencyReport(); err == nil {
		for _, issue := range dependencies.OrphanedLibraries {
			report.Issues = append(report.Issues, HealthIssue{
				Kind:   "orphan-library",
				Folder: issue.Folder,
				Title:  issue.Title,
				Detail: issue.Detail,
			})
		}
		for _, issue := range dependencies.DuplicateLibraries {
			report.Issues = append(report.Issues, HealthIssue{
				Kind:   "duplicate-library",
				Folder: issue.Folder,
				Title:  issue.Title,
				Detail: issue.Detail,
			})
		}
	}

	report.Issues = append(report.Issues, oversizedSavedVariables(install)...)
	sortHealthIssues(report.Issues)
	return report, nil
}

func duplicateFolderIssues(names []string) []HealthIssue {
	groups := make(map[string][]string, len(names))
	for _, name := range names {
		key := strings.ToLower(name)
		groups[key] = append(groups[key], name)
	}

	var issues []HealthIssue
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		sort.Strings(group)
		for _, name := range group {
			others := make([]string, 0, len(group)-1)
			for _, other := range group {
				if other != name {
					others = append(others, other)
				}
			}
			issues = append(issues, HealthIssue{
				Kind:   "duplicate-folder",
				Folder: name,
				Title:  name,
				Detail: "Folder name collides with " + strings.Join(others, ", ") + ".",
			})
		}
	}
	return issues
}

func oversizedSavedVariables(install *wow.Install) []HealthIssue {
	root := filepath.Join(install.Path, "WTF")
	issues := []HealthIssue{}
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".lua") {
			return nil
		}
		slash := filepath.ToSlash(path)
		if !strings.Contains(slash, "/SavedVariables/") &&
			!strings.Contains(slash, "/SavedVariablesPerCharacter/") {
			return nil
		}
		info, err := entry.Info()
		if err != nil || info.Size() <= oversizedSavedVariablesBytes {
			return nil
		}
		rel, err := filepath.Rel(install.Path, path)
		if err != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)
		issues = append(issues, HealthIssue{
			Kind:   "saved-variables",
			Title:  filepath.Base(path),
			Detail: rel,
			Path:   rel,
			Size:   info.Size(),
		})
		return nil
	})
	return issues
}

func sortHealthIssues(issues []HealthIssue) {
	sort.SliceStable(issues, func(i, j int) bool {
		left, right := issues[i], issues[j]
		if healthKindOrder[left.Kind] != healthKindOrder[right.Kind] {
			return healthKindOrder[left.Kind] < healthKindOrder[right.Kind]
		}
		leftName := strings.ToLower(left.Folder + left.Title + left.Path)
		rightName := strings.ToLower(right.Folder + right.Title + right.Path)
		if leftName != rightName {
			return leftName < rightName
		}
		return left.Size > right.Size
	})
}

func hasTOCFile(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".toc") {
			return true
		}
	}
	return false
}

func isBlizzardFolder(folder string) bool {
	return strings.HasPrefix(strings.ToLower(folder), "blizzard_")
}
