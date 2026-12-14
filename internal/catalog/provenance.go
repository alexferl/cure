package catalog

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// ManifestName is the provenance file Cure writes into an addon folder after
// installing it. It records which catalog project and file the folder came
// from, so updates can be detected later.
const ManifestName = ".cure.json"

// Catalog sources recorded in manifests.
const (
	SourceCurseForge   = "curseforge"
	SourceGitHub       = "github"
	SourceWago         = "wago"
	SourceWoWInterface = "wowinterface"
)

// Manifest records where an installed addon came from.
type Manifest struct {
	// Source is one of SourceCurseForge, SourceGitHub, SourceWago, or
	// SourceWoWInterface.
	Source string `json:"source"`
	// Slug is the CurseForge project slug, Wago addon slug, WoWInterface file
	// ID, or "owner/repo" for GitHub.
	Slug string `json:"slug"`
	// ProjectID is the CurseForge project ID (0 for other sources).
	ProjectID int `json:"projectId,omitempty"`
	// FileID is the CurseForge file ID (0 for other sources).
	FileID int `json:"fileId,omitempty"`
	// Tag is the GitHub release tag (empty for other sources).
	Tag string `json:"tag,omitempty"`
	// ReleaseID is the source-specific release marker: a Wago release ID or a
	// WoWInterface page version (empty for other sources).
	ReleaseID string `json:"releaseId,omitempty"`
	// Version is the display version that was installed.
	Version string `json:"version"`
	// Channel is the CurseForge release channel the addon follows: "stable",
	// "beta", or "alpha". Empty means stable (manifests from older versions).
	Channel string `json:"channel,omitempty"`
	// IconURL is the project icon recorded at install time, when known.
	IconURL string `json:"iconUrl,omitempty"`
	// Policy controls automatic updates: "auto" (default), "notify", "hold",
	// or "pin". Hold and pin suppress update availability.
	Policy string `json:"policy,omitempty"`
	// Interface is the client interface version Cure installed for.
	Interface string `json:"interface"`
	// InstalledAt is when Cure last installed or updated the addon.
	InstalledAt time.Time `json:"installedAt"`
}

// UpdateChannel returns the release channel updates should follow.
func (m Manifest) UpdateChannel() string {
	switch m.Channel {
	case "beta", "alpha":
		return m.Channel
	default:
		return "stable"
	}
}

// UpdatePolicy returns the addon's effective update policy.
func (m Manifest) UpdatePolicy() string {
	switch m.Policy {
	case "auto", "notify", "hold", "pin":
		return m.Policy
	default:
		return "auto"
	}
}

// ValidUpdatePolicy reports whether policy is a known update policy.
func ValidUpdatePolicy(policy string) bool {
	switch policy {
	case "auto", "notify", "hold", "pin":
		return true
	default:
		return false
	}
}

// Valid reports whether the manifest has a usable source and slug.
func (m Manifest) Valid() bool {
	switch m.Source {
	case SourceCurseForge, SourceGitHub, SourceWago, SourceWoWInterface:
		return m.Slug != ""
	default:
		return false
	}
}

// GroupKey identifies the catalog project a manifest came from. Folders
// installed from one multi-folder addon share the same key.
func (m Manifest) GroupKey() string {
	if !m.Valid() {
		return ""
	}
	return m.Source + "|" + m.Slug
}

// ReadManifest reads the provenance file from an addon folder. A missing file
// returns errNoManifest.
func ReadManifest(addonDir string) (Manifest, error) {
	root, err := os.OpenRoot(addonDir)
	if os.IsNotExist(err) {
		return Manifest{}, errNoManifest
	}
	if err != nil {
		return Manifest{}, err
	}
	defer root.Close()

	data, err := root.ReadFile(ManifestName)
	if os.IsNotExist(err) {
		return Manifest{}, errNoManifest
	}
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("parse %s: %w", ManifestName, err)
	}
	return manifest, nil
}

// WriteManifest writes the provenance file into an addon folder atomically.
func WriteManifest(addonDir string, manifest Manifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	root, err := os.OpenRoot(addonDir)
	if err != nil {
		return err
	}
	defer root.Close()

	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	tmpName := fmt.Sprintf("%s.%x.tmp", ManifestName, suffix)
	defer func() { _ = root.Remove(tmpName) }()

	tmp, err := root.OpenFile(tmpName, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return root.Rename(tmpName, ManifestName)
}

// errNoManifest means the addon was not installed by Cure.
var errNoManifest = errors.New("no cure manifest")

// IsNoManifest reports whether err means "not installed by Cure".
func IsNoManifest(err error) bool {
	return errors.Is(err, errNoManifest)
}
