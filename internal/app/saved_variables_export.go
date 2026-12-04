package app

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ExportSavedVariables writes the selected character's account-wide and
// per-character SavedVariables files to a user-chosen zip archive.
func (a *App) ExportSavedVariables(characterPath string) (SavedVariablesExportResult, error) {
	if strings.TrimSpace(characterPath) == "" {
		return SavedVariablesExportResult{}, errNoCharacter
	}
	dest, err := application.Get().Dialog.SaveFile().
		SetFilename(savedVariablesFilename(characterPath)).
		AddFilter("Cure SavedVariables", "*.zip").
		PromptForSingleSelection()
	if err != nil || dest == "" {
		return SavedVariablesExportResult{}, err
	}
	files, bytes, err := writeSavedVariablesArchive(characterPath, dest)
	if err != nil {
		return SavedVariablesExportResult{}, err
	}
	return SavedVariablesExportResult{Path: dest, Files: files, Bytes: bytes}, nil
}

func writeSavedVariablesArchive(characterPath, dest string) (int, int64, error) {
	files, err := listSavedVariableFiles(characterPath)
	if err != nil {
		return 0, 0, err
	}
	if len(files) == 0 {
		return 0, 0, fmt.Errorf("no SavedVariables found for this character")
	}
	if len(files) > maxSavedVariablesFiles {
		return 0, 0, fmt.Errorf("too many SavedVariables files")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return 0, 0, err
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".cure-savedvars-*")
	if err != nil {
		return 0, 0, err
	}
	defer os.Remove(tmp.Name())

	writer := zip.NewWriter(tmp)
	manifest := savedVariablesManifest{
		Format:    savedVariablesFormat,
		Version:   savedVariablesVersion,
		Character: filepath.Base(filepath.Clean(characterPath)),
		CreatedAt: time.Now().UTC(),
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = writer.Close()
		_ = tmp.Close()
		return 0, 0, err
	}
	data = append(data, '\n')
	entry, err := writer.Create(savedVariablesManifestName)
	if err != nil {
		_ = writer.Close()
		_ = tmp.Close()
		return 0, 0, err
	}
	if _, err := entry.Write(data); err != nil {
		_ = writer.Close()
		_ = tmp.Close()
		return 0, 0, err
	}

	var total int64
	for _, file := range files {
		entry, err := writer.Create(file.Scope + "/" + file.Dir + "/" + file.Rel)
		if err != nil {
			_ = writer.Close()
			_ = tmp.Close()
			return 0, 0, err
		}
		source, err := os.Open(file.Path)
		if err != nil {
			_ = writer.Close()
			_ = tmp.Close()
			return 0, 0, err
		}
		written, copyErr := io.Copy(entry, source)
		closeErr := source.Close()
		total += written
		if copyErr != nil {
			_ = writer.Close()
			_ = tmp.Close()
			return 0, 0, copyErr
		}
		if closeErr != nil {
			_ = writer.Close()
			_ = tmp.Close()
			return 0, 0, closeErr
		}
	}
	if err := writer.Close(); err != nil {
		_ = tmp.Close()
		return 0, 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, 0, err
	}
	if err := os.Rename(tmp.Name(), dest); err != nil {
		return 0, 0, err
	}
	return len(files), total, nil
}
