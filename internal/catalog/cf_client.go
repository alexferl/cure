package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
)

// cfGet performs a GET against the CurseForge mirror and decodes JSON.
func cfGet(ctx context.Context, path string, query url.Values, out any) error {
	return cfDo(ctx, http.MethodGet, path, query, nil, out)
}

// cfPost performs a POST with a JSON body against the CurseForge mirror.
func cfPost(ctx context.Context, path string, query url.Values, body, out any) error {
	return cfDo(ctx, http.MethodPost, path, query, body, out)
}

func cfDo(ctx context.Context, method, path string, query url.Values, payload, out any) error {
	cacheKey := ""
	if method == http.MethodGet {
		cacheKey = requestCacheKey(method, path, query)
		if cached, ok := readFreshCache(cacheKey); ok {
			if err := json.Unmarshal(cached.Body, out); err == nil {
				return nil
			}
		}
	}

	responseBody, err := cfFetch(ctx, method, path, query, payload)
	if err != nil {
		// Offline fallback: any cached response beats a failed request.
		if cacheKey != "" && !errors.Is(err, ErrNotFound) {
			if cached, ok := readCache(cacheKey); ok {
				if cacheErr := json.Unmarshal(cached.Body, out); cacheErr == nil {
					return nil
				}
			}
		}
		return err
	}
	if cacheKey != "" {
		writeCache(cacheKey, responseBody)
	}
	return json.Unmarshal(responseBody, out)
}

// cfFetch tries the primary CurseForge endpoint and then any configured
// mirrors, returning the raw JSON body of the first usable response.
func cfFetch(ctx context.Context, method, path string, query url.Values, payload any) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()

	var encoded []byte
	if payload != nil {
		var err error
		encoded, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
	}

	var lastErr error
	for _, endpoint := range curseForgeEndpoints() {
		rawURL := endpoint + path
		if len(query) > 0 {
			rawURL += "?" + query.Encode()
		}

		var reader io.Reader
		if encoded != nil {
			reader = bytes.NewReader(encoded)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "cure/0.1 (+https://github.com/alexferl/cure)")
		if encoded != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := HTTPClient.Do(req)
		if err != nil {
			lastErr = ErrAPIUnavailable
			continue
		}
		switch {
		case resp.StatusCode == http.StatusNotFound:
			_ = resp.Body.Close()
			return nil, ErrNotFound
		case resp.StatusCode == http.StatusForbidden,
			resp.StatusCode == http.StatusTooManyRequests,
			resp.StatusCode >= 500:
			_ = resp.Body.Close()
			lastErr = ErrAPIUnavailable
			continue
		case resp.StatusCode != http.StatusOK:
			_ = resp.Body.Close()
			return nil, fmt.Errorf("curseforge: %s", resp.Status)
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		closeErr := resp.Body.Close()
		if readErr != nil || closeErr != nil || !json.Valid(body) {
			lastErr = ErrAPIUnavailable
			continue
		}
		return body, nil
	}
	if lastErr == nil {
		lastErr = ErrAPIUnavailable
	}
	return nil, lastErr
}

// cfMod is a project from the CurseForge API.
type cfMod struct {
	ID            int             `json:"id"`
	Name          string          `json:"name"`
	Slug          string          `json:"slug"`
	Summary       string          `json:"summary"`
	Links         cfModLinks      `json:"links"`
	Logo          cfLogo          `json:"logo"`
	DownloadCount int64           `json:"downloadCount"`
	Authors       []cfAuthor      `json:"authors"`
	Categories    []cfCategoryRef `json:"categories"`
	Screenshots   []cfScreenshot  `json:"screenshots"`
}

type cfModLinks struct {
	WebsiteURL string `json:"websiteUrl"`
}

type cfLogo struct {
	ThumbnailURL string `json:"thumbnailUrl"`
	URL          string `json:"url"`
}

type cfAuthor struct {
	Name string `json:"name"`
}

type cfCategoryRef struct {
	Name string `json:"name"`
}

type cfScreenshot struct {
	Title        string `json:"title"`
	ThumbnailURL string `json:"thumbnailUrl"`
	URL          string `json:"url"`
}

// toCFProject normalises a project from the API.
func (mod cfMod) toCFProject() *CFProject {
	project := &CFProject{
		ID:        mod.ID,
		Title:     mod.Name,
		Slug:      mod.Slug,
		Summary:   mod.Summary,
		Thumbnail: mod.Logo.ThumbnailURL,
		Downloads: struct {
			Total int64 `json:"total"`
		}{Total: mod.DownloadCount},
	}
	if len(mod.Authors) > 0 {
		project.Author = mod.Authors[0].Name
	}
	for _, category := range mod.Categories {
		if category.Name != "" {
			project.Categories = append(project.Categories, category.Name)
		}
	}
	for _, shot := range mod.Screenshots {
		project.Screenshots = append(project.Screenshots, ProjectScreenshot{
			Title:        shot.Title,
			ThumbnailURL: shot.ThumbnailURL,
			URL:          shot.URL,
		})
	}
	project.URLs.Curseforge = mod.Links.WebsiteURL
	return project
}

// cfModFile is a project file from the CurseForge API.
type cfModFile struct {
	ID           int                `json:"id"`
	DisplayName  string             `json:"displayName"`
	FileName     string             `json:"fileName"`
	DownloadURL  string             `json:"downloadUrl"`
	ReleaseType  int                `json:"releaseType"`
	FileDate     string             `json:"fileDate"`
	FileLength   int64              `json:"fileLength"`
	GameVersions []string           `json:"gameVersions"`
	Dependencies []CFFileDependency `json:"dependencies"`
}

// CurseForge release types.
const (
	cfRelease = 1
	cfBeta    = 2
	cfAlpha   = 3
)

// SearchCurseForge searches the WoW addon catalog. A non-empty gameVersion
// (e.g. "1.60.1") restricts results to addons that publish files for it; a
// non-zero categoryID restricts them to one category.
func SearchCurseForge(ctx context.Context, query, gameVersion string, categoryID int) ([]SearchResult, error) {
	params := url.Values{}
	params.Set("gameId", strconv.Itoa(cfGameID))
	params.Set("pageSize", "40")
	params.Set("sortField", "6") // total downloads
	params.Set("sortOrder", "desc")
	if query != "" {
		params.Set("searchFilter", query)
	}
	if gameVersion != "" {
		params.Set("gameVersion", gameVersion)
	}
	if categoryID > 0 {
		params.Set("categoryId", strconv.Itoa(categoryID))
	}

	var response struct {
		Data []cfMod `json:"data"`
	}
	if err := cfGet(ctx, "/mods/search", params, &response); err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(response.Data))
	for _, mod := range response.Data {
		author := ""
		if len(mod.Authors) > 0 {
			author = mod.Authors[0].Name
		}
		results = append(results, SearchResult{
			Source:    "curseforge",
			Slug:      mod.Slug,
			ID:        int64(mod.ID),
			Name:      mod.Name,
			Summary:   mod.Summary,
			Author:    author,
			Thumbnail: mod.Logo.ThumbnailURL,
			Downloads: mod.DownloadCount,
			URL:       mod.Links.WebsiteURL,
		})
	}
	return results, nil
}

// GetCurseForgeMod fetches a project by slug, including its file list.
func GetCurseForgeMod(ctx context.Context, slug string) (*CFProject, error) {
	params := url.Values{}
	params.Set("gameId", strconv.Itoa(cfGameID))
	params.Set("slug", slug)
	params.Set("pageSize", "1")

	var response struct {
		Data []cfMod `json:"data"`
	}
	if err := cfGet(ctx, "/mods/search", params, &response); err != nil {
		return nil, err
	}
	if len(response.Data) == 0 {
		return nil, ErrNotFound
	}
	mod := response.Data[0]
	project := mod.toCFProject()

	files, err := GetCurseForgeModFiles(ctx, mod.ID)
	if err != nil {
		return nil, err
	}
	project.Files = files
	project.Versions = groupFilesByVersion(files)
	project.Download = latestRelease(files)
	return project, nil
}

// GetCurseForgeModFiles lists a project's files, newest first.
func GetCurseForgeModFiles(ctx context.Context, modID int) ([]CFFile, error) {
	params := url.Values{}
	params.Set("pageSize", "50")

	var response struct {
		Data []cfModFile `json:"data"`
	}
	if err := cfGet(ctx, fmt.Sprintf("/mods/%d/files", modID), params, &response); err != nil {
		return nil, err
	}

	files := make([]CFFile, 0, len(response.Data))
	for _, file := range response.Data {
		files = append(files, file.toCFFile())
	}
	sort.SliceStable(files, func(i, j int) bool {
		return files[i].UploadedAt > files[j].UploadedAt
	})
	return files, nil
}

// toCFFile normalises an API file for the rest of Cure.
func (f cfModFile) toCFFile() CFFile {
	downloadURL := f.DownloadURL
	if downloadURL == "" {
		// Some projects have no API download URL; the CDN path still works
		// for the same file.
		downloadURL = CFFile{ID: f.ID, Name: f.FileName}.CDNURL()
	}
	return CFFile{
		ID:           f.ID,
		Display:      f.DisplayName,
		Name:         f.FileName,
		Version:      firstVersion(f.GameVersions),
		Versions:     f.GameVersions,
		FileSize:     f.FileLength,
		UploadedAt:   f.FileDate,
		ReleaseType:  f.ReleaseType,
		Channel:      FileChannel(f.ReleaseType),
		Dependencies: f.Dependencies,
		DownloadURL:  downloadURL,
	}
}

// FileChannel names a file's CurseForge release channel.
func FileChannel(releaseType int) string {
	switch releaseType {
	case cfBeta:
		return "beta"
	case cfAlpha:
		return "alpha"
	default:
		return "stable"
	}
}

// ValidChannel reports whether name is a CurseForge release channel.
func ValidChannel(name string) bool {
	return name == "stable" || name == "beta" || name == "alpha"
}

// LatestFileForVersion picks the newest file for gameVersion within the given
// release channel. The stable channel prefers stable releases, beta accepts
// stable and beta, and alpha accepts everything; when a channel has no files
// at all for the flavor, the newest file of any type is used. An empty
// channel means stable, and an empty gameVersion means any flavor.
func LatestFileForVersion(files []CFFile, gameVersion, channel string) *CFFile {
	maxType := cfRelease
	switch channel {
	case "beta":
		maxType = cfBeta
	case "alpha":
		maxType = cfAlpha
	}

	for i := range files {
		if !FileSupportsVersion(files[i], gameVersion) {
			continue
		}
		if files[i].ReleaseType <= maxType {
			return &files[i]
		}
	}
	// Nothing in the preferred channel for this flavor: fall back to any
	// release so the addon can still be installed or updated.
	for i := range files {
		if FileSupportsVersion(files[i], gameVersion) {
			return &files[i]
		}
	}
	return nil
}

// FileSupportsVersion reports whether a file is published for gameVersion.
func FileSupportsVersion(file CFFile, gameVersion string) bool {
	return gameVersion == "" || slices.Contains(file.Versions, gameVersion)
}

// FilesForVersion returns the files tagged for gameVersion, preserving order.
func FilesForVersion(files []CFFile, gameVersion string) []CFFile {
	if gameVersion == "" {
		return files
	}
	filtered := make([]CFFile, 0, len(files))
	for _, file := range files {
		if FileSupportsVersion(file, gameVersion) {
			filtered = append(filtered, file)
		}
	}
	return filtered
}

// latestRelease returns the newest stable file, falling back to the newest
// file of any type.
func latestRelease(files []CFFile) *CFFile {
	for i := range files {
		if files[i].ReleaseType == cfRelease {
			return &files[i]
		}
	}
	if len(files) > 0 {
		return &files[0]
	}
	return nil
}

func groupFilesByVersion(files []CFFile) map[string][]CFFile {
	grouped := make(map[string][]CFFile)
	for _, file := range files {
		for _, version := range file.Versions {
			grouped[version] = append(grouped[version], file)
		}
	}
	return grouped
}

func firstVersion(versions []string) string {
	if len(versions) > 0 {
		return versions[0]
	}
	return ""
}

// GetCurseForgeModByID fetches a project by its numeric ID.
func GetCurseForgeModByID(ctx context.Context, id int) (*CFProject, error) {
	var response struct {
		Data cfMod `json:"data"`
	}
	if err := cfGet(ctx, fmt.Sprintf("/mods/%d", id), nil, &response); err != nil {
		return nil, err
	}
	mod := response.Data
	if mod.ID == 0 {
		return nil, ErrNotFound
	}

	return mod.toCFProject(), nil
}

// FingerprintMatch maps an installed addon's fingerprint to a catalog file.
type FingerprintMatch struct {
	Fingerprint uint32 `json:"fingerprint"`
	ModID       int    `json:"modId"`
	File        CFFile `json:"file"`
}

// MatchFingerprints finds catalog files for installed addon fingerprints.
// The API accepts batches; larger lists are split to keep requests small.
func MatchFingerprints(ctx context.Context, fingerprints []uint32) ([]FingerprintMatch, error) {
	if len(fingerprints) == 0 {
		return nil, nil
	}

	var matches []FingerprintMatch
	const batchSize = 100
	for start := 0; start < len(fingerprints); start += batchSize {
		end := min(start+batchSize, len(fingerprints))
		batch := fingerprints[start:end]

		query := url.Values{}
		query.Set("gameId", strconv.Itoa(cfGameID))
		body := struct {
			Fingerprints []uint32 `json:"fingerprints"`
		}{Fingerprints: batch}

		var response struct {
			Data struct {
				ExactFingerprints []uint32 `json:"exactFingerprints"`
				ExactMatches      []struct {
					ID   int       `json:"id"`
					File cfModFile `json:"file"`
				} `json:"exactMatches"`
			} `json:"data"`
		}
		if err := cfPost(ctx, "/fingerprints", query, body, &response); err != nil {
			return nil, err
		}
		// The response lists matched fingerprints and matches in the same
		// order, so a folder fingerprint maps back to its file.
		for i, match := range response.Data.ExactMatches {
			var print uint32
			if i < len(response.Data.ExactFingerprints) {
				print = response.Data.ExactFingerprints[i]
			}
			matches = append(matches, FingerprintMatch{
				Fingerprint: print,
				ModID:       match.ID,
				File:        match.File.toCFFile(),
			})
		}
	}
	return matches, nil
}
