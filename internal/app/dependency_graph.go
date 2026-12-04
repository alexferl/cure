package app

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexferl/cure/internal/wow"
)

// AddonRef names an installed addon in dependency relationships.
type AddonRef struct {
	Folder string `json:"folder"`
	Title  string `json:"title"`
}

// DependencyIssue describes a library that may be removable or duplicated.
type DependencyIssue struct {
	Folder string `json:"folder"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

// DependencyReport lists library health issues for the selected install.
type DependencyReport struct {
	OrphanedLibraries  []DependencyIssue `json:"orphanedLibraries"`
	DuplicateLibraries []DependencyIssue `json:"duplicateLibraries"`
}

// dependencyIndex resolves which addons provide folders and embedded
// libraries, so reverse dependencies can be computed in one pass.
type dependencyIndex struct {
	addons    []wow.Addon
	byFolder  map[string]int
	embedded  map[int][]string
	providers map[string]map[int]bool
}

func buildDependencyIndex(addons []wow.Addon) *dependencyIndex {
	index := &dependencyIndex{
		addons:    addons,
		byFolder:  make(map[string]int, len(addons)),
		embedded:  make(map[int][]string, len(addons)),
		providers: make(map[string]map[int]bool),
	}
	for i, addon := range addons {
		index.byFolder[strings.ToLower(addon.Folder)] = i
		index.providersOf(strings.ToLower(addon.Folder))[i] = true
		libs := embeddedLibraryNames(addon.Path)
		index.embedded[i] = libs
		for _, lib := range libs {
			index.providersOf(strings.ToLower(lib))[i] = true
		}
	}
	return index
}

func (index *dependencyIndex) providersOf(name string) map[int]bool {
	providers := index.providers[name]
	if providers == nil {
		providers = make(map[int]bool)
		index.providers[name] = providers
	}
	return providers
}

// requiredBy returns the addons that would break if target were removed.
func (index *dependencyIndex) requiredBy(target int) []AddonRef {
	if target < 0 || target >= len(index.addons) {
		return nil
	}
	targetName := strings.ToLower(index.addons[target].Folder)
	var refs []AddonRef
	for i, addon := range index.addons {
		if i == target {
			continue
		}
		for _, dependency := range addon.Dependencies {
			name := strings.ToLower(dependency)
			if name == targetName || index.soleProvider(target, name) {
				refs = append(refs, addonRef(addon))
				break
			}
		}
	}
	sortRefs(refs)
	return refs
}

// optionalReferenced reports whether another addon lists the target or one of
// its embedded libraries as an optional dependency. Those libraries are kept
// out of the orphan list because they may still be used when present.
func (index *dependencyIndex) optionalReferenced(target int) bool {
	targetName := strings.ToLower(index.addons[target].Folder)
	for i, addon := range index.addons {
		if i == target {
			continue
		}
		for _, dependency := range addon.OptionalDeps {
			name := strings.ToLower(dependency)
			if name == targetName || index.soleProvider(target, name) {
				return true
			}
		}
	}
	return false
}

func (index *dependencyIndex) soleProvider(target int, lib string) bool {
	providers := index.providers[lib]
	return len(providers) == 1 && providers[target]
}

func (index *dependencyIndex) requiredByFolder(folder string) []AddonRef {
	if target, ok := index.byFolder[strings.ToLower(folder)]; ok {
		return index.requiredBy(target)
	}
	// The folder may not have a readable TOC. Direct TOC dependencies still
	// protect it.
	return directDependents(folder, index.addons)
}

func directDependents(folder string, addons []wow.Addon) []AddonRef {
	var refs []AddonRef
	for _, addon := range addons {
		if strings.EqualFold(addon.Folder, folder) {
			continue
		}
		for _, dependency := range addon.Dependencies {
			if strings.EqualFold(dependency, folder) {
				refs = append(refs, addonRef(addon))
				break
			}
		}
	}
	sortRefs(refs)
	return refs
}

func addonRef(addon wow.Addon) AddonRef {
	title := addon.Title
	if title == "" {
		title = addon.Folder
	}
	return AddonRef{Folder: addon.Folder, Title: title}
}

func sortRefs(refs []AddonRef) {
	sort.Slice(refs, func(i, j int) bool {
		return strings.ToLower(refs[i].Folder) < strings.ToLower(refs[j].Folder)
	})
}

// embeddedLibraryNames lists the folders inside an addon's Libs directory.
func embeddedLibraryNames(addonDir string) []string {
	entries, err := os.ReadDir(filepath.Join(addonDir, "Libs"))
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names
}

func isLibraryAddon(addon wow.Addon) bool {
	if addon.IsLibrary {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(addon.Category), "libraries") {
		return true
	}
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(addon.Folder)), "lib")
}

// GetDependencyReport finds standalone libraries nothing depends on and
// libraries provided in more than one place.
func (a *App) GetDependencyReport() (DependencyReport, error) {
	install := a.currentInstall()
	if install == nil {
		return DependencyReport{}, wow.ErrNoInstall
	}
	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return DependencyReport{}, err
	}
	index := buildDependencyIndex(addons)
	report := DependencyReport{
		OrphanedLibraries:  []DependencyIssue{},
		DuplicateLibraries: []DependencyIssue{},
	}

	for i, addon := range addons {
		if !isLibraryAddon(addon) {
			continue
		}
		name := strings.ToLower(addon.Folder)
		if providers := index.providers[name]; len(providers) > 1 {
			others := make([]string, 0, len(providers)-1)
			for j := range providers {
				if j != i {
					others = append(others, addons[j].Title)
				}
			}
			sort.Strings(others)
			report.DuplicateLibraries = append(report.DuplicateLibraries, DependencyIssue{
				Folder: addon.Folder,
				Title:  addon.Title,
				Detail: "Also provided by " + strings.Join(others, ", "),
			})
		}
		if len(index.requiredBy(i)) == 0 && !index.optionalReferenced(i) {
			report.OrphanedLibraries = append(report.OrphanedLibraries, DependencyIssue{
				Folder: addon.Folder,
				Title:  addon.Title,
				Detail: "No installed addon depends on this library.",
			})
		}
	}

	sortIssues(report.OrphanedLibraries)
	sortIssues(report.DuplicateLibraries)
	return report, nil
}

func sortIssues(issues []DependencyIssue) {
	sort.Slice(issues, func(i, j int) bool {
		return strings.ToLower(issues[i].Folder) < strings.ToLower(issues[j].Folder)
	})
}

// requiredByLabel formats dependents for an error message.
func requiredByLabel(refs []AddonRef) string {
	names := make([]string, 0, len(refs))
	for _, ref := range refs {
		names = append(names, ref.Title)
	}
	return strings.Join(names, ", ")
}
