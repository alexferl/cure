package app

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CompareSavedVariables compares another character (from) with the selected
// character (to) at the file level.
func (a *App) CompareSavedVariables(characterPath, otherCharacterPath string) (SavedVariablesDiff, error) {
	if strings.TrimSpace(characterPath) == "" || strings.TrimSpace(otherCharacterPath) == "" {
		return SavedVariablesDiff{}, errNoCharacter
	}
	from, err := snapshotSavedVariables(otherCharacterPath)
	if err != nil {
		return SavedVariablesDiff{}, err
	}
	to, err := snapshotSavedVariables(characterPath)
	if err != nil {
		return SavedVariablesDiff{}, err
	}
	return buildSavedVariablesDiff(
		filepath.Base(filepath.Clean(otherCharacterPath)),
		filepath.Base(filepath.Clean(characterPath)),
		from,
		to,
	), nil
}

// CompareSavedVariablesFile compares a SavedVariables export (from) with the
// selected character (to), which can show what an import changed.
func (a *App) CompareSavedVariablesFile(characterPath string) (SavedVariablesDiff, error) {
	if strings.TrimSpace(characterPath) == "" {
		return SavedVariablesDiff{}, errNoCharacter
	}
	source, err := application.Get().Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Cure SavedVariables", "*.zip").
		SetTitle("Compare SavedVariables").
		PromptForSingleSelection()
	if err != nil || source == "" {
		return SavedVariablesDiff{}, err
	}
	return compareSavedVariablesArchive(characterPath, source)
}

func compareSavedVariablesArchive(characterPath, source string) (SavedVariablesDiff, error) {
	from, _, err := snapshotSavedVariablesArchive(source)
	if err != nil {
		return SavedVariablesDiff{}, err
	}
	to, err := snapshotSavedVariables(characterPath)
	if err != nil {
		return SavedVariablesDiff{}, err
	}
	return buildSavedVariablesDiff(
		filepath.Base(source),
		filepath.Base(filepath.Clean(characterPath)),
		from,
		to,
	), nil
}

func snapshotSavedVariables(characterPath string) (map[string]savedVariableDigest, error) {
	files, err := listSavedVariableFiles(characterPath)
	if err != nil {
		return nil, err
	}
	snapshot := make(map[string]savedVariableDigest, len(files))
	for _, file := range files {
		sum, err := savedVariablesFileDigest(file.Path)
		if err != nil {
			return nil, err
		}
		snapshot[file.Scope+"/"+file.Dir+"/"+file.Rel] = savedVariableDigest{
			Addon: file.Addon,
			Scope: file.Scope,
			Path:  file.Dir + "/" + file.Rel,
			Size:  file.Size,
			Sum:   sum,
		}
	}
	return snapshot, nil
}

func snapshotSavedVariablesArchive(source string) (map[string]savedVariableDigest, savedVariablesManifest, error) {
	reader, err := zip.OpenReader(source)
	if err != nil {
		return nil, savedVariablesManifest{}, fmt.Errorf("open SavedVariables archive: %w", err)
	}
	defer reader.Close()

	manifest, err := readSavedVariablesManifest(reader)
	if err != nil {
		return nil, savedVariablesManifest{}, err
	}
	snapshot := make(map[string]savedVariableDigest)
	var total int64
	var hashedTotal int64
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() || entry.Name == savedVariablesManifestName {
			continue
		}
		scope, rest, addon, ok := parseSavedVariablesEntry(entry.Name)
		if !ok || !entry.Mode().IsRegular() {
			return nil, savedVariablesManifest{}, fmt.Errorf("unsafe or unexpected archive entry %q", entry.Name)
		}
		total += int64(entry.UncompressedSize64)
		if total > maxSavedVariablesBytes || len(snapshot) >= maxSavedVariablesFiles {
			return nil, savedVariablesManifest{}, fmt.Errorf("SavedVariables archive is too large")
		}
		source, err := entry.Open()
		if err != nil {
			return nil, savedVariablesManifest{}, err
		}
		hash := sha256.New()
		written, copyErr := io.Copy(hash, io.LimitReader(source, maxSavedVariablesBytes+1))
		closeErr := source.Close()
		if copyErr != nil {
			return nil, savedVariablesManifest{}, copyErr
		}
		if closeErr != nil {
			return nil, savedVariablesManifest{}, closeErr
		}
		if written > maxSavedVariablesBytes {
			return nil, savedVariablesManifest{}, fmt.Errorf("SavedVariables archive is too large")
		}
		hashedTotal += written
		if hashedTotal > maxSavedVariablesBytes {
			return nil, savedVariablesManifest{}, fmt.Errorf("SavedVariables archive is too large")
		}
		var sum [sha256.Size]byte
		copy(sum[:], hash.Sum(nil))
		snapshot[scope+"/"+rest] = savedVariableDigest{
			Addon: addon,
			Scope: scope,
			Path:  rest,
			Size:  int64(entry.UncompressedSize64),
			Sum:   sum,
		}
	}
	return snapshot, manifest, nil
}

func buildSavedVariablesDiff(fromLabel, toLabel string, from, to map[string]savedVariableDigest) SavedVariablesDiff {
	diff := SavedVariablesDiff{
		From:    fromLabel,
		To:      toLabel,
		Entries: []SavedVariablesDiffEntry{},
	}
	for key, after := range to {
		before, ok := from[key]
		if !ok {
			diff.Added++
			diff.Entries = append(diff.Entries, SavedVariablesDiffEntry{
				Addon:     after.Addon,
				Scope:     after.Scope,
				Path:      after.Path,
				Status:    "added",
				AfterSize: after.Size,
				Delta:     after.Size,
			})
			continue
		}
		if before.Sum == after.Sum {
			diff.Same++
			continue
		}
		diff.Changed++
		diff.Entries = append(diff.Entries, SavedVariablesDiffEntry{
			Addon:      after.Addon,
			Scope:      after.Scope,
			Path:       after.Path,
			Status:     "changed",
			BeforeSize: before.Size,
			AfterSize:  after.Size,
			Delta:      after.Size - before.Size,
		})
	}
	for key, before := range from {
		if _, ok := to[key]; ok {
			continue
		}
		diff.Removed++
		diff.Entries = append(diff.Entries, SavedVariablesDiffEntry{
			Addon:      before.Addon,
			Scope:      before.Scope,
			Path:       before.Path,
			Status:     "removed",
			BeforeSize: before.Size,
			Delta:      -before.Size,
		})
	}
	sort.Slice(diff.Entries, func(i, j int) bool {
		left, right := diff.Entries[i], diff.Entries[j]
		if savedVariablesStatusRank(left.Status) != savedVariablesStatusRank(right.Status) {
			return savedVariablesStatusRank(left.Status) < savedVariablesStatusRank(right.Status)
		}
		if strings.ToLower(left.Addon) != strings.ToLower(right.Addon) {
			return strings.ToLower(left.Addon) < strings.ToLower(right.Addon)
		}
		return left.Path < right.Path
	})
	return diff
}

func savedVariablesStatusRank(status string) int {
	switch status {
	case "changed":
		return 0
	case "added":
		return 1
	default:
		return 2
	}
}

func savedVariablesFileDigest(filePath string) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte
	file, err := os.Open(filePath)
	if err != nil {
		return sum, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return sum, err
	}
	copy(sum[:], hash.Sum(nil))
	return sum, nil
}
