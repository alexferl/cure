package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/wow"
)

// QueuedChange is an install or update waiting for the game to close.
type QueuedChange struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	InstallPath string    `json:"installPath,omitempty"`
	InstallName string    `json:"installName,omitempty"`

	Folder    string `json:"folder,omitempty"`
	Slug      string `json:"slug,omitempty"`
	Repo      string `json:"repo,omitempty"`
	FileID    int    `json:"fileId,omitempty"`
	Tag       string `json:"tag,omitempty"`
	ReleaseID string `json:"releaseId,omitempty"`
	Version   string `json:"version,omitempty"`
	Channel   string `json:"channel,omitempty"`
}

// QueuedApplyResult reports what applying the queue did.
type QueuedApplyResult struct {
	Applied  int      `json:"applied"`
	Deferred int      `json:"deferred"`
	Failed   []string `json:"failed"`
	Skipped  bool     `json:"skipped"`
	Reason   string   `json:"reason"`
}

func queuePath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "queue.json")
}

// ListQueuedChanges returns pending installs and updates in queue order.
func (a *App) ListQueuedChanges() ([]QueuedChange, error) {
	a.queueMu.Lock()
	defer a.queueMu.Unlock()
	changes, err := readQueueFile()
	if err != nil {
		return nil, err
	}
	sort.SliceStable(changes, func(i, j int) bool {
		return changes[i].CreatedAt.Before(changes[j].CreatedAt)
	})
	return changes, nil
}

// RemoveQueuedChange drops one pending change.
func (a *App) RemoveQueuedChange(id string) error {
	a.queueMu.Lock()
	defer a.queueMu.Unlock()
	changes, err := readQueueFile()
	if err != nil {
		return err
	}
	remaining := make([]QueuedChange, 0, len(changes))
	for _, change := range changes {
		if change.ID != id {
			remaining = append(remaining, change)
		}
	}
	return writeQueueFile(remaining)
}

// ClearQueuedChanges removes every pending change.
func (a *App) ClearQueuedChanges() error {
	a.queueMu.Lock()
	defer a.queueMu.Unlock()
	return writeQueueFile(nil)
}

// ApplyQueuedChanges runs pending installs and updates. It refuses while the
// game is running and leaves entries for other flavor installs queued.
func (a *App) ApplyQueuedChanges() (QueuedApplyResult, error) {
	install := a.currentInstall()
	if install == nil {
		return QueuedApplyResult{}, wow.ErrNoInstall
	}

	result := QueuedApplyResult{Failed: []string{}}
	if isGameRunning() {
		result.Skipped = true
		result.Reason = "World of Warcraft is running"
		return result, nil
	}

	a.queueMu.Lock()
	changes, err := readQueueFile()
	a.queueMu.Unlock()
	if err != nil {
		return result, err
	}
	if len(changes) == 0 {
		return result, nil
	}
	sort.SliceStable(changes, func(i, j int) bool {
		return changes[i].CreatedAt.Before(changes[j].CreatedAt)
	})

	applied := make(map[string]bool, len(changes))
	for _, change := range changes {
		if filepath.Clean(change.InstallPath) != filepath.Clean(install.Path) {
			result.Deferred++
			continue
		}
		if isGameRunning() {
			result.Skipped = true
			result.Reason = "World of Warcraft started"
			break
		}

		var applyErr error
		switch change.Kind {
		case "update":
			_, applyErr = a.UpdateAddon(change.Folder)
		case "curseforge":
			_, applyErr = a.InstallCurseForgeFile(change.Slug, change.FileID, change.Channel)
		case "github":
			if change.Tag != "" {
				_, applyErr = a.InstallGitHubTag(change.Repo, change.Tag)
			} else {
				_, applyErr = a.InstallGitHub(change.Repo)
			}
		case "wago":
			_, applyErr = a.InstallWagoRelease(change.Slug, change.ReleaseID, change.Channel)
		case "wowinterface":
			_, applyErr = a.InstallWoWInterface(change.Slug)
		default:
			applyErr = fmt.Errorf("unknown queued change %q", change.Kind)
		}
		if applyErr != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s: %v", change.Description, applyErr))
			continue
		}
		applied[change.ID] = true
		result.Applied++
	}

	if len(applied) > 0 {
		a.queueMu.Lock()
		current, readErr := readQueueFile()
		if readErr == nil {
			remaining := make([]QueuedChange, 0, len(current))
			for _, change := range current {
				if !applied[change.ID] {
					remaining = append(remaining, change)
				}
			}
			readErr = writeQueueFile(remaining)
		}
		a.queueMu.Unlock()
		if readErr != nil {
			return result, readErr
		}
	}
	return result, nil
}

// enqueueChange records an install or update until the game closes. Duplicate
// requests are ignored.
func (a *App) enqueueChange(change QueuedChange) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	change.InstallPath = install.Path
	change.InstallName = install.FlavorName
	if change.ID == "" {
		change.ID = "queued-" + time.Now().UTC().Format("20060102-150405.000000000")
	}
	if change.CreatedAt.IsZero() {
		change.CreatedAt = time.Now().UTC()
	}

	a.queueMu.Lock()
	defer a.queueMu.Unlock()
	changes, err := readQueueFile()
	if err != nil {
		return err
	}
	key := queuedChangeKey(change)
	for _, existing := range changes {
		if queuedChangeKey(existing) == key {
			return nil
		}
	}
	changes = append(changes, change)
	return writeQueueFile(changes)
}

func queuedChangeKey(change QueuedChange) string {
	switch change.Kind {
	case "update":
		return "update|" + strings.ToLower(change.Folder)
	case "curseforge":
		return fmt.Sprintf("curseforge|%s|%d", strings.ToLower(change.Slug), change.FileID)
	case "github":
		return "github|" + strings.ToLower(change.Repo) + "|" + strings.ToLower(change.Tag)
	case "wago":
		return "wago|" + strings.ToLower(change.Slug) + "|" + change.ReleaseID
	case "wowinterface":
		return "wowinterface|" + change.Slug
	}
	return change.Kind + "|" + change.ID
}

func readQueueFile() ([]QueuedChange, error) {
	path := queuePath()
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var changes []QueuedChange
	if err := json.Unmarshal(data, &changes); err != nil {
		return nil, fmt.Errorf("parse queue: %w", err)
	}
	return changes, nil
}

func writeQueueFile(changes []QueuedChange) error {
	path := queuePath()
	if path == "" {
		return fmt.Errorf("no config directory available")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if changes == nil {
		changes = []QueuedChange{}
	}
	data, err := json.MarshalIndent(changes, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-queue-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
