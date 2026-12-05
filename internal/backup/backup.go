// Package backup creates and restores archives of a WoW flavor's WTF folder
// (per-character addon state and SavedVariables).
package backup

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/safepath"
)

// ErrNoWTF means the install has no WTF folder to back up.
var ErrNoWTF = errors.New("this install has no WTF folder to back up")

// maxRestoreEntryBytes caps a single restored file so a malicious archive
// cannot exhaust memory or disk during unpacking.
const maxRestoreEntryBytes = 2 << 30

// Info describes a backup archive on disk.
type Info struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

// List returns the backups in dir, newest first. A missing directory is not an
// error.
func List(dir string) ([]Info, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	backups := make([]Info, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".zip") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		backups = append(backups, Info{
			Name:      entry.Name(),
			Size:      info.Size(),
			CreatedAt: info.ModTime(),
		})
	}
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})
	return backups, nil
}

// Create zips the WTF folder under flavorPath into destPath.
func Create(flavorPath, destPath string) error {
	wtf := filepath.Join(flavorPath, "WTF")
	if info, err := os.Stat(wtf); err != nil || !info.IsDir() {
		return ErrNoWTF
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(destPath), ".cure-backup-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	writer := zip.NewWriter(tmp)
	root := filepath.Clean(flavorPath)
	walkErr := filepath.Walk(wtf, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		entry, err := writer.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(entry, file)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if walkErr != nil {
		_ = writer.Close()
		_ = tmp.Close()
		return walkErr
	}
	if err := writer.Close(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), destPath)
}

// Restore extracts a backup archive into flavorPath. Entries that would escape
// the flavor directory are rejected.
func Restore(backupPath, flavorPath string) error {
	reader, err := zip.OpenReader(backupPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	root, err := os.OpenRoot(filepath.Clean(flavorPath))
	if err != nil {
		return err
	}
	defer root.Close()

	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() || !entry.Mode().IsRegular() {
			continue
		}
		rel, ok := safepath.Archive(entry.Name)
		if !ok {
			return fmt.Errorf("unsafe backup entry %q", entry.Name)
		}
		local := filepath.FromSlash(rel)
		if !filepath.IsLocal(local) {
			return fmt.Errorf("unsafe backup entry %q", entry.Name)
		}
		if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
			return err
		}

		if entry.UncompressedSize64 > uint64(maxRestoreEntryBytes) {
			return fmt.Errorf("backup entry %q is too large", entry.Name)
		}
		source, err := entry.Open()
		if err != nil {
			return err
		}
		dest, err := root.OpenFile(local, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			_ = source.Close()
			return err
		}
		written, copyErr := io.Copy(dest, io.LimitReader(source, maxRestoreEntryBytes+1))
		closeErr := dest.Close()
		sourceErr := source.Close()
		if copyErr != nil {
			return copyErr
		}
		if written > maxRestoreEntryBytes {
			return fmt.Errorf("backup entry %q is too large", entry.Name)
		}
		if closeErr != nil {
			return closeErr
		}
		if sourceErr != nil {
			return sourceErr
		}
	}
	return nil
}
