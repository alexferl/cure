package app

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/wow"
)

// GetSavedVariables scans the selected character's account-wide and
// per-character SavedVariables directories and groups them by addon.
func (a *App) GetSavedVariables(characterPath string) (SavedVariablesReport, error) {
	install := a.currentInstall()
	if install == nil {
		return SavedVariablesReport{}, wow.ErrNoInstall
	}
	if strings.TrimSpace(characterPath) == "" {
		return SavedVariablesReport{}, errNoCharacter
	}
	files, err := listSavedVariableFiles(characterPath)
	if err != nil {
		return SavedVariablesReport{}, err
	}

	titles := make(map[string]string)
	if addons, err := wow.ScanAddons(*install); err == nil {
		for _, addon := range addons {
			titles[strings.ToLower(addon.Folder)] = addon.Title
		}
	}

	report := SavedVariablesReport{
		Character: filepath.Base(filepath.Clean(characterPath)),
		Addons:    []SavedVariableAddon{},
	}
	groups := make(map[string]*SavedVariableAddon)
	for _, file := range files {
		group, ok := groups[file.Addon]
		if !ok {
			group = &SavedVariableAddon{
				Name:  file.Addon,
				Title: titles[strings.ToLower(file.Addon)],
				Files: []SavedVariableFile{},
			}
			groups[file.Addon] = group
		}
		rel, err := filepath.Rel(install.Path, file.Path)
		if err != nil {
			rel = file.Path
		}
		group.Files = append(group.Files, SavedVariableFile{
			Scope:    file.Scope,
			Path:     filepath.ToSlash(rel),
			Size:     file.Size,
			Modified: file.Modified,
		})
		group.Total += file.Size
		if file.Scope == "account" {
			group.AccountSize += file.Size
			report.AccountTotal += file.Size
		} else {
			group.CharacterSize += file.Size
			report.CharacterTotal += file.Size
		}
		report.Total += file.Size
	}

	for _, group := range groups {
		sort.Slice(group.Files, func(i, j int) bool {
			left, right := group.Files[i], group.Files[j]
			if left.Scope != right.Scope {
				return left.Scope < right.Scope
			}
			return left.Path < right.Path
		})
		report.Addons = append(report.Addons, *group)
	}
	sort.Slice(report.Addons, func(i, j int) bool {
		if report.Addons[i].Total != report.Addons[j].Total {
			return report.Addons[i].Total > report.Addons[j].Total
		}
		return strings.ToLower(report.Addons[i].Name) < strings.ToLower(report.Addons[j].Name)
	})
	return report, nil
}

func listSavedVariableFiles(characterPath string) ([]savedVariableFileRef, error) {
	if strings.TrimSpace(characterPath) == "" {
		return nil, errNoCharacter
	}
	var roots []struct {
		root  string
		scope string
	}
	if account := savedVariablesAccountDir(characterPath); account != "" {
		roots = append(roots, struct {
			root  string
			scope string
		}{account, "account"})
	}
	roots = append(roots, struct {
		root  string
		scope string
	}{characterPath, "character"})

	var files []savedVariableFileRef
	for _, entry := range roots {
		for _, dir := range []string{"SavedVariables", "SavedVariablesPerCharacter"} {
			dirPath := filepath.Join(entry.root, dir)
			if info, err := os.Stat(dirPath); err != nil || !info.IsDir() {
				continue
			}
			err := filepath.WalkDir(dirPath, func(filePath string, dirent os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if dirent.IsDir() || !dirent.Type().IsRegular() {
					return nil
				}
				if !strings.EqualFold(filepath.Ext(dirent.Name()), ".lua") {
					return nil
				}
				info, err := dirent.Info()
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(dirPath, filePath)
				if err != nil {
					return err
				}
				rel = filepath.ToSlash(rel)
				addon := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
				files = append(files, savedVariableFileRef{
					Addon:    addon,
					Scope:    entry.scope,
					Dir:      dir,
					Rel:      rel,
					Path:     filePath,
					Size:     info.Size(),
					Modified: info.ModTime(),
				})
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].Scope != files[j].Scope {
			return files[i].Scope < files[j].Scope
		}
		if files[i].Addon != files[j].Addon {
			return files[i].Addon < files[j].Addon
		}
		return files[i].Path < files[j].Path
	})
	return files, nil
}

// savedVariablesAccountDir finds WTF/Account/<account> from a character path.
// Character folders sit either two levels under the account (with a game
// version folder) or directly under it.
func savedVariablesAccountDir(characterPath string) string {
	clean := filepath.Clean(characterPath)
	for _, candidate := range []string{filepath.Dir(filepath.Dir(clean)), filepath.Dir(clean)} {
		if strings.EqualFold(filepath.Base(filepath.Dir(candidate)), "Account") {
			return candidate
		}
	}
	return ""
}

func savedVariablesFilename(characterPath string) string {
	name := filepath.Base(filepath.Clean(characterPath))
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|', 0:
			return '-'
		}
		return r
	}, name)
	if name == "" || name == "." {
		name = "character"
	}
	return "savedvariables-" + name + "-" + time.Now().Format("20060102-150405") + ".zip"
}
