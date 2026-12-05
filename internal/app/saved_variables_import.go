package app

import (
	"archive/zip"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/alexferl/cure/internal/safepath"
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
		if entry.UncompressedSize64 > uint64(maxSavedVariablesBytes) {
			return SavedVariablesImportResult{}, fmt.Errorf("SavedVariables archive is too large")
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
		rootPath := characterPath
		if restore.scope == "account" {
			rootPath = accountDir
		}
		root, err := os.OpenRoot(rootPath)
		if err != nil {
			return result, err
		}
		entryReader, err := restore.entry.Open()
		if err != nil {
			_ = root.Close()
			return result, err
		}
		written, writeErr := writeSavedVariablesFile(root, restore.rest, entryReader)
		closeErr := entryReader.Close()
		rootErr := root.Close()
		if writeErr != nil {
			return result, writeErr
		}
		if closeErr != nil {
			return result, closeErr
		}
		if rootErr != nil {
			return result, rootErr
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
	clean, ok := safepath.Archive(name)
	if !ok || clean != name {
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

func writeSavedVariablesFile(root *os.Root, rel string, source io.Reader) (int64, error) {
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return 0, fmt.Errorf("unsafe SavedVariables path %q", rel)
	}
	if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return 0, err
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return 0, err
	}
	tmpName := fmt.Sprintf(".cure-sv-%x", suffix)
	tmp, err := root.OpenFile(tmpName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	defer func() { _ = root.Remove(tmpName) }()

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
	if err := root.Rename(tmpName, local); err != nil {
		return 0, err
	}
	return written, nil
}
