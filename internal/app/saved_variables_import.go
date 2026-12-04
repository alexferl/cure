package app

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/alexferl/cure/internal/wow"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// ImportSavedVariables reads a SavedVariables archive chosen by the user,
// creates a WTF backup, and restores the archive to the selected character.
func (a *App) ImportSavedVariables(characterPath string) (SavedVariablesImportResult, error) {
	if a.currentInstall() == nil {
		return SavedVariablesImportResult{}, wow.ErrNoInstall
	}
	if strings.TrimSpace(characterPath) == "" {
		return SavedVariablesImportResult{}, errNoCharacter
	}
	if isGameRunning() {
		return SavedVariablesImportResult{}, errGameRunning
	}
	source, err := application.Get().Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Cure SavedVariables", "*.zip").
		SetTitle("Import SavedVariables").
		PromptForSingleSelection()
	if err != nil || source == "" {
		return SavedVariablesImportResult{}, err
	}
	return a.importSavedVariablesArchive(characterPath, source)
}

func (a *App) importSavedVariablesArchive(characterPath, source string) (SavedVariablesImportResult, error) {
	reader, err := zip.OpenReader(source)
	if err != nil {
		return SavedVariablesImportResult{}, fmt.Errorf("open SavedVariables archive: %w", err)
	}
	defer reader.Close()

	if _, err := readSavedVariablesManifest(reader); err != nil {
		return SavedVariablesImportResult{}, err
	}

	type restoreFile struct {
		scope string
		rest  string
		entry *zip.File
	}
	var restores []restoreFile
	var declared int64
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		if entry.Name == savedVariablesManifestName {
			continue
		}
		scope, rest, _, ok := parseSavedVariablesEntry(entry.Name)
		if !ok {
			return SavedVariablesImportResult{}, fmt.Errorf("unsafe or unexpected archive entry %q", entry.Name)
		}
		if !entry.Mode().IsRegular() {
			return SavedVariablesImportResult{}, fmt.Errorf("archive entry %q is not a regular file", entry.Name)
		}
		declared += int64(entry.UncompressedSize64)
		if declared > maxSavedVariablesBytes {
			return SavedVariablesImportResult{}, fmt.Errorf("SavedVariables archive is too large")
		}
		if len(restores) >= maxSavedVariablesFiles {
			return SavedVariablesImportResult{}, fmt.Errorf("SavedVariables archive has too many files")
		}
		restores = append(restores, restoreFile{scope: scope, rest: rest, entry: entry})
	}
	if len(restores) == 0 {
		return SavedVariablesImportResult{}, fmt.Errorf("archive has no SavedVariables files")
	}

	accountDir := savedVariablesAccountDir(characterPath)
	for _, restore := range restores {
		if restore.scope == "account" && accountDir == "" {
			return SavedVariablesImportResult{}, fmt.Errorf("could not find the account folder for this character")
		}
	}
	if info, err := os.Stat(characterPath); err != nil || !info.IsDir() {
		return SavedVariablesImportResult{}, fmt.Errorf("character folder not found")
	}

	// The backup covers every file the import can overwrite.
	backupInfo, err := a.CreateBackup()
	if err != nil {
		return SavedVariablesImportResult{}, fmt.Errorf("back up WTF before import: %w", err)
	}

	result := SavedVariablesImportResult{Files: len(restores), Backup: backupInfo.Name}
	var writtenTotal int64
	for _, restore := range restores {
		root := characterPath
		if restore.scope == "account" {
			root = accountDir
		}
		target := filepath.Join(root, filepath.FromSlash(restore.rest))
		if !savedVariablesPathWithin(root, target) {
			return result, fmt.Errorf("unsafe archive entry %q", restore.entry.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return result, err
		}
		entryReader, err := restore.entry.Open()
		if err != nil {
			return result, err
		}
		written, writeErr := writeSavedVariablesFile(target, entryReader)
		closeErr := entryReader.Close()
		if writeErr != nil {
			return result, writeErr
		}
		if closeErr != nil {
			return result, closeErr
		}
		writtenTotal += written
		if writtenTotal > maxSavedVariablesBytes {
			return result, fmt.Errorf("SavedVariables archive is too large")
		}
		result.Bytes = writtenTotal
		if restore.scope == "account" {
			result.Account++
		} else {
			result.Character++
		}
	}
	return result, nil
}

func readSavedVariablesManifest(reader *zip.ReadCloser) (savedVariablesManifest, error) {
	for _, entry := range reader.File {
		if entry.Name != savedVariablesManifestName {
			continue
		}
		source, err := entry.Open()
		if err != nil {
			return savedVariablesManifest{}, err
		}
		data, readErr := io.ReadAll(io.LimitReader(source, maxSavedVariablesManifest))
		closeErr := source.Close()
		if readErr != nil {
			return savedVariablesManifest{}, readErr
		}
		if closeErr != nil {
			return savedVariablesManifest{}, closeErr
		}
		var manifest savedVariablesManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return savedVariablesManifest{}, fmt.Errorf("parse SavedVariables manifest: %w", err)
		}
		if manifest.Format != savedVariablesFormat {
			return savedVariablesManifest{}, fmt.Errorf("not a Cure SavedVariables export")
		}
		if manifest.Version != savedVariablesVersion {
			return savedVariablesManifest{}, fmt.Errorf("unsupported SavedVariables version %d", manifest.Version)
		}
		return manifest, nil
	}
	return savedVariablesManifest{}, fmt.Errorf("not a Cure SavedVariables export")
}

func parseSavedVariablesEntry(name string) (scope, rest, addon string, ok bool) {
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	if clean == "." || path.IsAbs(clean) || clean == ".." ||
		strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") || clean != name {
		return "", "", "", false
	}
	scope, rest, ok = strings.Cut(clean, "/")
	if !ok || (scope != "account" && scope != "character") {
		return "", "", "", false
	}
	if !strings.HasPrefix(rest, "SavedVariables/") &&
		!strings.HasPrefix(rest, "SavedVariablesPerCharacter/") {
		return "", "", "", false
	}
	if path.Clean(rest) != rest || !strings.EqualFold(path.Ext(rest), ".lua") {
		return "", "", "", false
	}
	addon = strings.TrimSuffix(path.Base(rest), path.Ext(rest))
	if addon == "" {
		return "", "", "", false
	}
	return scope, rest, addon, true
}

func writeSavedVariablesFile(target string, source io.Reader) (int64, error) {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".cure-sv-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())

	written, copyErr := io.Copy(tmp, io.LimitReader(source, maxSavedVariablesBytes+1))
	if copyErr != nil {
		_ = tmp.Close()
		return 0, copyErr
	}
	if written > maxSavedVariablesBytes {
		_ = tmp.Close()
		return 0, fmt.Errorf("SavedVariables file is too large")
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return 0, err
	}
	return written, nil
}

func savedVariablesPathWithin(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
