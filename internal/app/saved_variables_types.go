package app

import (
	"crypto/sha256"
	"time"
)

const (
	savedVariablesFormat       = "cure-savedvars"
	savedVariablesVersion      = 1
	savedVariablesManifestName = "cure-savedvars.json"
	maxSavedVariablesFiles     = 10000
	maxSavedVariablesBytes     = 512 << 20
	maxSavedVariablesManifest  = 1 << 20
)

// SavedVariableFile is one SavedVariables file belonging to an addon.

// SavedVariableFile is one SavedVariables file belonging to an addon.
type SavedVariableFile struct {
	Scope    string    `json:"scope"`
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

// SavedVariableAddon groups the account-wide and per-character files for one
// addon.
type SavedVariableAddon struct {
	Name          string              `json:"name"`
	Title         string              `json:"title,omitempty"`
	AccountSize   int64               `json:"accountSize"`
	CharacterSize int64               `json:"characterSize"`
	Total         int64               `json:"total"`
	Files         []SavedVariableFile `json:"files"`
}

// SavedVariablesReport is the per-addon size breakdown for a character.
type SavedVariablesReport struct {
	Character      string               `json:"character"`
	Addons         []SavedVariableAddon `json:"addons"`
	Total          int64                `json:"total"`
	AccountTotal   int64                `json:"accountTotal"`
	CharacterTotal int64                `json:"characterTotal"`
}

// SavedVariablesExportResult describes the archive written by an export.
type SavedVariablesExportResult struct {
	Path  string `json:"path"`
	Files int    `json:"files"`
	Bytes int64  `json:"bytes"`
}

// SavedVariablesImportResult reports what an import restored.
type SavedVariablesImportResult struct {
	Files     int    `json:"files"`
	Account   int    `json:"account"`
	Character int    `json:"character"`
	Bytes     int64  `json:"bytes"`
	Backup    string `json:"backup,omitempty"`
}

// SavedVariablesDiffEntry is one file-level difference between two snapshots.
type SavedVariablesDiffEntry struct {
	Addon      string `json:"addon"`
	Scope      string `json:"scope"`
	Path       string `json:"path"`
	Status     string `json:"status"`
	BeforeSize int64  `json:"beforeSize"`
	AfterSize  int64  `json:"afterSize"`
	Delta      int64  `json:"delta"`
}

// SavedVariablesDiff summarises file changes from one character snapshot to
// another, or from an export to the current character.
type SavedVariablesDiff struct {
	From    string                    `json:"from"`
	To      string                    `json:"to"`
	Added   int                       `json:"added"`
	Removed int                       `json:"removed"`
	Changed int                       `json:"changed"`
	Same    int                       `json:"same"`
	Entries []SavedVariablesDiffEntry `json:"entries"`
}

type savedVariablesManifest struct {
	Format    string    `json:"format"`
	Version   int       `json:"version"`
	Character string    `json:"character"`
	CreatedAt time.Time `json:"createdAt"`
}

type savedVariableFileRef struct {
	Addon    string
	Scope    string
	Dir      string
	Rel      string
	Path     string
	Size     int64
	Modified time.Time
}

type savedVariableDigest struct {
	Addon string
	Scope string
	Path  string
	Size  int64
	Sum   [sha256.Size]byte
}
