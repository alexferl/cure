package app

import (
	"encoding/json"
	"time"
)

// CloudBackupInfo is the frontend view of the GitHub backup configuration.
// It never contains the token itself.
type CloudBackupInfo struct {
	Available     bool   `json:"available"`
	SignedIn      bool   `json:"signedIn"`
	BrowserSignIn bool   `json:"browserSignIn"`
	Login         string `json:"login"`
	Repo          string `json:"repo"`
	RepoURL       string `json:"repoUrl"`
	LastBackup    string `json:"lastBackup"`
	LastCommitURL string `json:"lastCommitUrl"`
}

// CloudBackupResult reports what a backup uploaded.
type CloudBackupResult struct {
	Repo        string `json:"repo"`
	RepoURL     string `json:"repoUrl"`
	Profiles    int    `json:"profiles"`
	Checkpoints int    `json:"checkpoints"`
	PackAddons  int    `json:"packAddons"`
	Settings    bool   `json:"settings"`
	CreatedAt   string `json:"createdAt"`
	CommitURL   string `json:"commitUrl"`
}

// CloudRestoreResult reports what a restore changed locally.
type CloudRestoreResult struct {
	Repo        string `json:"repo"`
	Profiles    int    `json:"profiles"`
	Checkpoints int    `json:"checkpoints"`
	PackAddons  int    `json:"packAddons"`
	Settings    bool   `json:"settings"`
	CreatedAt   string `json:"createdAt"`
}

// CloudBackupRevision is one backup commit in the repository history.
type CloudBackupRevision struct {
	SHA       string `json:"sha"`
	CreatedAt string `json:"createdAt"`
	Message   string `json:"message"`
	Author    string `json:"author"`
	URL       string `json:"url"`
	Current   bool   `json:"current"`
}

// CloudBackupProfileSummary describes a profile stored in a backup.
type CloudBackupProfileSummary struct {
	Name    string `json:"name"`
	Addons  int    `json:"addons"`
	Enabled int    `json:"enabled"`
}

// CloudBackupCheckpointSummary describes checkpoint metadata stored in a
// backup.
type CloudBackupCheckpointSummary struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
	Addons    int    `json:"addons"`
	Auto      bool   `json:"auto"`
}

// CloudBackupAddon describes one addon recorded in a backup's pack.
type CloudBackupAddon struct {
	Folder  string `json:"folder"`
	Title   string `json:"title"`
	Enabled bool   `json:"enabled"`
	Version string `json:"version"`
	Source  string `json:"source"`
	Slug    string `json:"slug"`
	Channel string `json:"channel"`
}

// CloudBackupContents is a read-only preview of one backup revision.
type CloudBackupContents struct {
	Repo        string                         `json:"repo"`
	Revision    string                         `json:"revision"`
	CreatedAt   string                         `json:"createdAt"`
	Profiles    []CloudBackupProfileSummary    `json:"profiles"`
	Checkpoints []CloudBackupCheckpointSummary `json:"checkpoints"`
	Addons      []CloudBackupAddon             `json:"addons"`
	Settings    bool                           `json:"settings"`
}

// cloudConfig is stored next to settings but separately, so saving preferences
// never overwrites the backup target and a cloud restore never rewrites the
// cloud configuration with a stale copy.
type cloudConfig struct {
	Repo          string `json:"repo,omitempty"`
	Login         string `json:"login,omitempty"`
	LastBackup    string `json:"lastBackup,omitempty"`
	LastCommitURL string `json:"lastCommitUrl,omitempty"`
	LastCommitSHA string `json:"lastCommitSha,omitempty"`
}

type cloudBackupPayload struct {
	Format      string            `json:"format"`
	Version     int               `json:"version"`
	CreatedAt   time.Time         `json:"createdAt"`
	Settings    json.RawMessage   `json:"settings,omitempty"`
	Profiles    []cloudBackupFile `json:"profiles"`
	Checkpoints []cloudBackupFile `json:"checkpoints"`
	// Pack records exact addon versions and sources for the selected
	// character. It contains metadata only, never addon files.
	Pack *Pack `json:"pack,omitempty"`
}

type cloudBackupFile struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

type cloudCounts struct {
	profiles    int
	checkpoints int
	packAddons  int
	settings    bool
}

const (
	cloudBackupFormat   = "cure-cloud-backup"
	cloudBackupVersion  = 1
	cloudBackupFilename = "cure-backup.json"
	// cloudMaxBackupBytes keeps a cloud backup small enough for the Contents
	// API and for the memory budget of the restore path.
	cloudMaxBackupBytes = 8 << 20

	cloudAPIEnv = "CURE_GITHUB_API"
)
