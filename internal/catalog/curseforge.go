// Package catalog talks to the addon sources used by Cure: CurseForge
// (through its keyless public API mirror) and GitHub releases.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// ErrNotFound is returned when a project or file does not exist.
var ErrNotFound = errors.New("not found")

// HTTPClient is the shared HTTP client. The zero value is a client with a
// sane timeout.
var HTTPClient = &http.Client{Timeout: 60 * time.Second}

// metadataTimeout bounds catalog metadata requests so an offline network falls
// back to the cache quickly. Downloads use the longer HTTPClient timeout.
var metadataTimeout = 15 * time.Second

func getJSON(ctx context.Context, rawURL string, out any, headers map[string]string) error {
	cacheKey := requestCacheKey(http.MethodGet, rawURL, nil)
	if cached, ok := readFreshCache(cacheKey); ok {
		if err := json.Unmarshal(cached.Body, out); err == nil {
			return nil
		}
	}

	body, err := getJSONBody(ctx, rawURL, headers)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			if cached, ok := readCache(cacheKey); ok {
				if cacheErr := json.Unmarshal(cached.Body, out); cacheErr == nil {
					return nil
				}
			}
		}
		return err
	}
	writeCache(cacheKey, body)
	return json.Unmarshal(body, out)
}

func getJSONBody(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cure/0.1 (+https://github.com/alexferl/cure)")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	switch {
	case resp.StatusCode == http.StatusNotFound:
		_ = resp.Body.Close()
		return nil, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s: %s", rawURL, resp.Status)
	}

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	closeErr := resp.Body.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return body, nil
}

// CFProject is a CurseForge addon project.
type CFProject struct {
	ID          int                 `json:"id"`
	Title       string              `json:"title"`
	Slug        string              `json:"slug"`
	Summary     string              `json:"summary"`
	Author      string              `json:"author"`
	Thumbnail   string              `json:"thumbnail"`
	Categories  []string            `json:"categories"`
	Screenshots []ProjectScreenshot `json:"screenshots"`
	Files       []CFFile            `json:"files"`
	Versions    map[string][]CFFile `json:"versions"`
	Download    *CFFile             `json:"download"`
	URLs        struct {
		Curseforge string `json:"curseforge"`
	} `json:"urls"`
	Downloads struct {
		Total int64 `json:"total"`
	} `json:"downloads"`
}

// CFFile is a downloadable project file.
type CFFile struct {
	ID         int      `json:"id"`
	Display    string   `json:"display"`
	Name       string   `json:"name"`
	Version    string   `json:"version"`
	Versions   []string `json:"versions"`
	FileSize   int64    `json:"filesize"`
	UploadedAt string   `json:"uploaded_at"`
	// ReleaseType is the CurseForge release type: 1 stable, 2 beta, 3 alpha.
	ReleaseType int `json:"releaseType"`
	// Channel is the release channel name derived from ReleaseType.
	Channel string `json:"channel"`
	// Dependencies are the projects this file needs.
	Dependencies []CFFileDependency `json:"dependencies"`
	// DownloadURL is a direct download URL when the source provides one.
	DownloadURL string `json:"downloadUrl"`
}

// CFFileDependency is a project reference attached to a file.
type CFFileDependency struct {
	ModID        int `json:"modId"`
	RelationType int `json:"relationType"`
}

// CurseForge file dependency relation types.
const (
	// RelationEmbedded means the library is bundled in the addon.
	RelationEmbedded = 1
	// RelationOptional means the project is recommended but not required.
	RelationOptional = 2
	// RelationRequired means the project must be installed.
	RelationRequired = 3
)

// CDNURL builds the direct download URL for a CurseForge file. The CDN path
// splits the file ID into a package (id/1000) and a zero-padded remainder.
func (f CFFile) CDNURL() string {
	return fmt.Sprintf("https://mediafilez.forgecdn.net/files/%d/%03d/%s",
		f.ID/1000, f.ID%1000, url.PathEscape(f.Name))
}

// ResolveCurseForgeFileID returns the project file with the given ID, or nil.
func ResolveCurseForgeFileID(project *CFProject, id int) *CFFile {
	for i := range project.Files {
		if project.Files[i].ID == id {
			return &project.Files[i]
		}
	}
	return nil
}

// ResolveCurseForgeFile finds a project file by its display name or game
// version string (e.g. "1.9.4"). An empty version returns the latest release.
func ResolveCurseForgeFile(project *CFProject, version string) *CFFile {
	if version == "" {
		return project.Download
	}
	for _, files := range project.Versions {
		for i := range files {
			if files[i].Display == version || files[i].Version == version {
				return &files[i]
			}
		}
	}
	for i := range project.Files {
		if project.Files[i].Display == version {
			return &project.Files[i]
		}
	}
	return nil
}

// SearchResult is a catalog search hit normalised across sources.
type SearchResult struct {
	// Source is "curseforge", "github", "wago", or "wowinterface".
	Source string `json:"source"`
	// Slug is the CurseForge project slug, Wago addon slug, WoWInterface file
	// ID, or "owner/repo" for GitHub.
	Slug string `json:"slug"`
	// ID is the CurseForge project ID, the GitHub repository ID, or the source's
	// numeric project ID when it has one.
	ID int64 `json:"id"`
	// Name is the project name.
	Name string `json:"name"`
	// Summary is a short description.
	Summary string `json:"summary"`
	// Author is the project author or owner.
	Author string `json:"author"`
	// Thumbnail is an icon URL (may be empty).
	Thumbnail string `json:"thumbnail"`
	// Downloads is the total download count (0 if unknown).
	Downloads int64 `json:"downloads"`
	// URL is the project page.
	URL string `json:"url"`
}

// Release is one downloadable release from any catalog source.
type Release struct {
	// ID identifies the release for InstallRelease: a CurseForge file ID, a
	// Wago release ID, or a GitHub release tag.
	ID string `json:"id"`
	// Display is the release's display version.
	Display string `json:"display"`
	// Name is an archive or release name, when the source provides one.
	Name string `json:"name"`
	// Version is the clean version string, when it differs from Display.
	Version string `json:"version"`
	// Channel is "stable", "beta", or "alpha"; GitHub prereleases use
	// "prerelease".
	Channel string `json:"channel"`
	// Size is the archive size in bytes (0 if unknown).
	Size int64 `json:"size"`
	// PublishedAt is the source's upload or release timestamp.
	PublishedAt string `json:"publishedAt"`
	// Prerelease marks GitHub prereleases.
	Prerelease bool `json:"prerelease"`
}
