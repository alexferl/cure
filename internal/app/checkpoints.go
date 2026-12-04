package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/alexferl/cure/internal/backup"
	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

const (
	// autoCheckpointWindow avoids creating a new automatic checkpoint for
	// every addon in an update batch.
	autoCheckpointWindow = 10 * time.Minute
	// maxAutoCheckpoints bounds the disk used by WTF snapshots. Manual
	// checkpoints are kept until deleted.
	maxAutoCheckpoints = 10
)

// CheckpointInfo describes a saved addon-set and WTF snapshot.
type CheckpointInfo struct {
	ID         string    `json:"id"`
	CreatedAt  time.Time `json:"createdAt"`
	Auto       bool      `json:"auto"`
	Flavor     string    `json:"flavor"`
	FlavorName string    `json:"flavorName"`
	Interface  string    `json:"interface"`
	Addons     int       `json:"addons"`
	HasWTF     bool      `json:"hasWtf"`
	Size       int64     `json:"size"`
}

// CheckpointRestoreResult reports what a rollback changed.
type CheckpointRestoreResult struct {
	Reinstalled    int      `json:"reinstalled"`
	AlreadyCurrent int      `json:"alreadyCurrent"`
	Unrestorable   []string `json:"unrestorable"`
	Failed         []string `json:"failed"`
	// Extra lists addons installed after the checkpoint. They are left in
	// place rather than deleted.
	Extra []string `json:"extra"`
	WTF   bool     `json:"wtf"`
}

type checkpointInstall struct {
	Path       string `json:"path"`
	Flavor     string `json:"flavor"`
	FlavorName string `json:"flavorName"`
	Interface  string `json:"interface"`
}

type checkpointAddon struct {
	Folder   string           `json:"folder"`
	Title    string           `json:"title"`
	Version  string           `json:"version"`
	Manifest catalog.Manifest `json:"manifest"`
}

type checkpointFile struct {
	Version   int               `json:"version"`
	ID        string            `json:"id"`
	CreatedAt time.Time         `json:"createdAt"`
	Auto      bool              `json:"auto"`
	Install   checkpointInstall `json:"install"`
	Addons    []checkpointAddon `json:"addons"`
	HasWTF    bool              `json:"hasWtf"`
}

func checkpointDir() string {
	dir := appDataDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "checkpoints")
}

// CreateCheckpoint snapshots the current addon set and WTF folder. Updates
// create one automatically before they change anything.
func (a *App) CreateCheckpoint() (CheckpointInfo, error) {
	return a.createCheckpoint(false)
}

func (a *App) createCheckpoint(auto bool) (CheckpointInfo, error) {
	install := a.currentInstall()
	if install == nil {
		return CheckpointInfo{}, wow.ErrNoInstall
	}
	dir := checkpointDir()
	if dir == "" {
		return CheckpointInfo{}, fmt.Errorf("no data directory available")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return CheckpointInfo{}, err
	}

	addons, err := wow.ScanAddons(*install)
	if err != nil {
		return CheckpointInfo{}, err
	}
	createdAt := time.Now().UTC()
	checkpoint := checkpointFile{
		Version:   1,
		ID:        newCheckpointID(dir),
		CreatedAt: createdAt,
		Auto:      auto,
		Install: checkpointInstall{
			Path:       install.Path,
			Flavor:     string(install.Flavor),
			FlavorName: install.FlavorName,
			Interface:  install.Interface,
		},
		Addons: make([]checkpointAddon, 0, len(addons)),
	}
	for _, addon := range addons {
		entry := checkpointAddon{
			Folder:  addon.Folder,
			Title:   addon.Title,
			Version: addon.Version,
		}
		if manifest, err := catalog.ReadManifest(addon.Path); err == nil && manifest.Valid() {
			entry.Manifest = manifest
		}
		checkpoint.Addons = append(checkpoint.Addons, entry)
	}

	zipPath := filepath.Join(dir, checkpoint.ID+".zip")
	var size int64
	if err := backup.Create(install.Path, zipPath); err != nil {
		if !errors.Is(err, backup.ErrNoWTF) {
			return CheckpointInfo{}, err
		}
	} else {
		checkpoint.HasWTF = true
		if info, err := os.Stat(zipPath); err == nil {
			size = info.Size()
		}
	}

	if err := writeCheckpoint(checkpoint); err != nil {
		if checkpoint.HasWTF {
			_ = os.Remove(zipPath)
		}
		return CheckpointInfo{}, err
	}
	if auto {
		pruneAutoCheckpoints(maxAutoCheckpoints)
	}
	return checkpointInfo(checkpoint, size), nil
}

// ListCheckpoints returns saved checkpoints, newest first.
func (a *App) ListCheckpoints() ([]CheckpointInfo, error) {
	files, err := listCheckpointFiles()
	if err != nil {
		return nil, err
	}
	infos := make([]CheckpointInfo, 0, len(files))
	for _, checkpoint := range files {
		var size int64
		if checkpoint.HasWTF {
			if info, err := os.Stat(checkpointZipPath(checkpoint.ID)); err == nil {
				size = info.Size()
			}
		}
		infos = append(infos, checkpointInfo(checkpoint, size))
	}
	return infos, nil
}

// DeleteCheckpoint removes a saved checkpoint and its WTF snapshot.
func (a *App) DeleteCheckpoint(id string) error {
	return deleteCheckpointFiles(id)
}

// ensureAutoCheckpoint creates a checkpoint before an update, reusing a recent
// automatic one so an update batch only snapshots once.
func (a *App) ensureAutoCheckpoint() error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}

	checkpoints, err := listCheckpointFiles()
	if err != nil {
		return err
	}
	cutoff := time.Now().Add(-autoCheckpointWindow)
	for _, checkpoint := range checkpoints {
		if checkpoint.CreatedAt.Before(cutoff) {
			break // sorted newest first
		}
		if checkpoint.Auto && filepath.Clean(checkpoint.Install.Path) == filepath.Clean(install.Path) {
			return nil
		}
	}
	_, err = a.createCheckpoint(true)
	return err
}

func checkpointInfo(checkpoint checkpointFile, size int64) CheckpointInfo {
	return CheckpointInfo{
		ID:         checkpoint.ID,
		CreatedAt:  checkpoint.CreatedAt,
		Auto:       checkpoint.Auto,
		Flavor:     checkpoint.Install.Flavor,
		FlavorName: checkpoint.Install.FlavorName,
		Interface:  checkpoint.Install.Interface,
		Addons:     len(checkpoint.Addons),
		HasWTF:     checkpoint.HasWTF,
		Size:       size,
	}
}

func checkpointFlavorLabel(checkpoint checkpointFile) string {
	if checkpoint.Install.FlavorName != "" {
		return checkpoint.Install.FlavorName
	}
	return checkpoint.Install.Flavor
}

func newCheckpointID(dir string) string {
	base := "checkpoint-" + time.Now().Format("20060102-150405")
	id := base
	for n := 2; checkpointExists(dir, id); n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	return id
}

func checkpointExists(dir, id string) bool {
	for _, ext := range []string{".json", ".zip"} {
		if _, err := os.Stat(filepath.Join(dir, id+ext)); err == nil {
			return true
		}
	}
	return false
}
