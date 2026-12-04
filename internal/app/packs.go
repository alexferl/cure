package app

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	packFormat  = "cure-pack"
	packVersion = 1
	packPrefix  = "cure1:"
	// maxPackBytes caps pack files and decoded codes so a malformed or hostile
	// pack cannot exhaust memory.
	maxPackBytes = 8 << 20
)

// PackAddon is one addon in a shareable pack, including the provenance needed
// to reinstall it elsewhere.
type PackAddon struct {
	Folder  string `json:"folder"`
	Title   string `json:"title"`
	Enabled bool   `json:"enabled"`

	Source    string `json:"source,omitempty"`
	Slug      string `json:"slug,omitempty"`
	ProjectID int    `json:"projectId,omitempty"`
	FileID    int    `json:"fileId,omitempty"`
	Tag       string `json:"tag,omitempty"`
	ReleaseID string `json:"releaseId,omitempty"`
	Version   string `json:"version,omitempty"`
	Channel   string `json:"channel,omitempty"`
}

// Pack is a shareable, versioned addon set.
type Pack struct {
	Format     string      `json:"format"`
	Version    int         `json:"version"`
	Name       string      `json:"name"`
	CreatedAt  time.Time   `json:"createdAt"`
	Flavor     string      `json:"flavor"`
	FlavorName string      `json:"flavorName"`
	Interface  string      `json:"interface"`
	Addons     []PackAddon `json:"addons"`
}

// PackImportResult reports what importing a pack changed.
type PackImportResult struct {
	Profile          string   `json:"profile"`
	Installed        int      `json:"installed"`
	AlreadyInstalled int      `json:"alreadyInstalled"`
	Enabled          int      `json:"enabled"`
	Unavailable      []string `json:"unavailable"`
	Failed           []string `json:"failed"`
}

// ExportPack writes a pack for the selected character to a user-chosen file.
func (a *App) ExportPack(characterPath, name string) (string, error) {
	pack, err := a.buildPack(characterPath, name)
	if err != nil {
		return "", err
	}
	dest, err := application.Get().Dialog.SaveFile().
		SetFilename(packFilename(pack.Name)).
		AddFilter("Cure pack", "*.json").
		PromptForSingleSelection()
	if err != nil || dest == "" {
		return "", err
	}

	data, err := json.MarshalIndent(pack, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

// ExportPackCode returns the pack as a short shareable code.
func (a *App) ExportPackCode(characterPath, name string) (string, error) {
	pack, err := a.buildPack(characterPath, name)
	if err != nil {
		return "", err
	}
	return encodePack(pack)
}

// ImportPack reads a pack chosen by the user and applies it to the character.
func (a *App) ImportPack(characterPath string) (PackImportResult, error) {
	source, err := application.Get().Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Cure pack", "*.json").
		SetTitle("Import pack").
		PromptForSingleSelection()
	if err != nil || source == "" {
		return PackImportResult{}, err
	}

	info, err := os.Stat(source)
	if err != nil {
		return PackImportResult{}, err
	}
	if info.Size() > maxPackBytes {
		return PackImportResult{}, fmt.Errorf("pack file is too large")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return PackImportResult{}, err
	}
	var pack Pack
	if err := json.Unmarshal(data, &pack); err != nil {
		return PackImportResult{}, fmt.Errorf("parse pack: %w", err)
	}
	return a.applyPack(pack, characterPath)
}

// ImportPackCode applies a pack from a code produced by ExportPackCode.
func (a *App) ImportPackCode(characterPath, code string) (PackImportResult, error) {
	pack, err := decodePack(code)
	if err != nil {
		return PackImportResult{}, err
	}
	return a.applyPack(pack, characterPath)
}
