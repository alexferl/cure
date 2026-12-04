package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/backup"
	"github.com/alexferl/cure/internal/wow"
)

const autoBackupFilePrefix = "cure-auto-backup-"

func backupDir() string {
	dir := appDataDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "backups")
}

// ListBackups returns the WTF backups stored for this user, newest first.
func (a *App) ListBackups() ([]backup.Info, error) {
	dir := backupDir()
	if dir == "" {
		return nil, nil
	}
	return backup.List(dir)
}

// pruneAutoLocalBackups keeps the newest keep automatic WTF archives. Manual
// backups use a different prefix and are never removed.
func (a *App) pruneAutoLocalBackups(keep int) error {
	if keep < minAutoLocalRetention {
		return nil
	}
	backups, err := a.ListBackups()
	if err != nil {
		return err
	}
	automatic := make([]backup.Info, 0, len(backups))
	for _, item := range backups {
		if strings.HasPrefix(item.Name, autoBackupFilePrefix) {
			automatic = append(automatic, item)
		}
	}
	if len(automatic) <= keep {
		return nil
	}
	for _, item := range automatic[keep:] {
		path, err := backupPath(item.Name)
		if err != nil {
			continue
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// CreateBackup zips the selected install's WTF folder.
func (a *App) CreateBackup() (backup.Info, error) {
	return a.createBackup(false)
}

// createBackup gives automatic archives a distinct prefix so retention can
// remove them without ever touching a manual backup.
func (a *App) createBackup(auto bool) (backup.Info, error) {
	install := a.currentInstall()
	if install == nil {
		return backup.Info{}, wow.ErrNoInstall
	}
	dir := backupDir()
	if dir == "" {
		return backup.Info{}, fmt.Errorf("no data directory available")
	}

	prefix := "cure-backup-"
	if auto {
		prefix = autoBackupFilePrefix
	}
	now := time.Now()
	name := prefix + now.Format("20060102-150405") + ".zip"
	dest := filepath.Join(dir, name)
	if _, err := os.Stat(dest); err == nil {
		// Two backups in the same second; keep milliseconds.
		name = prefix + now.Format("20060102-150405.000") + ".zip"
		dest = filepath.Join(dir, name)
	}

	if err := backup.Create(install.Path, dest); err != nil {
		return backup.Info{}, err
	}
	info, err := os.Stat(dest)
	if err != nil {
		return backup.Info{}, err
	}
	return backup.Info{Name: name, Size: info.Size(), CreatedAt: info.ModTime()}, nil
}

// RestoreBackup extracts a backup over the selected install's WTF folder. It
// refuses while the game is running because the client owns those files.
func (a *App) RestoreBackup(name string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	if isGameRunning() {
		return errGameRunning
	}
	path, err := backupPath(name)
	if err != nil {
		return err
	}
	return backup.Restore(path, install.Path)
}

// DeleteBackup removes a stored backup.
func (a *App) DeleteBackup(name string) error {
	path, err := backupPath(name)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func backupPath(name string) (string, error) {
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name ||
		!strings.HasSuffix(strings.ToLower(name), ".zip") {
		return "", fmt.Errorf("invalid backup name")
	}
	dir := backupDir()
	if dir == "" {
		return "", fmt.Errorf("no data directory available")
	}
	return filepath.Join(dir, name), nil
}
