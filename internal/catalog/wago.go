package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// WagoEndpoint is the Wago addons site used for keyless catalog access. The
// site embeds its page data as JSON inside Inertia's data-page script.
var WagoEndpoint = "https://addons.wago.io"

// wagoPageScript matches the Inertia page payload embedded in Wago HTML.
var wagoPageScript = regexp.MustCompile(`(?s)<script[^>]*\bdata-page="app"[^>]*>(.*?)</script>`)

// WagoFlavor maps a Cure flavor to Wago's game_version key.
func WagoFlavor(flavor string) string {
	switch flavor {
	case "retail":
		return "retail"
	case "mists":
		return "mop"
	case "cata":
		return "cata"
	case "wrath":
		return "wotlk"
	case "tbc":
		return "bc"
	case "vanilla", "classic":
		return "classic"
	case "forever":
		return "forever"
	default:
		return ""
	}
}

// WagoFlavorForGameVersion maps a CurseForge-style game version to a Wago
// flavor when the selected install's flavor is unavailable.
func WagoFlavorForGameVersion(gameVersion string) string {
	major, _, _ := strings.Cut(strings.TrimSpace(gameVersion), ".")
	value, err := strconv.Atoi(major)
	if err != nil {
		return ""
	}
	switch {
	case value >= 10:
		return "retail"
	case value == 5:
		return "mop"
	case value == 4:
		return "cata"
	case value == 3:
		return "wotlk"
	case value == 2:
		return "bc"
	case value == 1:
		return "classic"
	default:
		return ""
	}
}

type wagoPage struct {
	Props json.RawMessage `json:"props"`
}

type wagoSearchProps struct {
	Addons struct {
		Data []wagoSearchAddon `json:"data"`
	} `json:"addons"`
}

type wagoSearchAddon struct {
	Slug           string `json:"slug"`
	DisplayName    string `json:"display_name"`
	Summary        string `json:"summary"`
	ThumbnailImage string `json:"thumbnail_image"`
	Updated        string `json:"updated"`
	Downloads      int64  `json:"downloads"`
	Owner          string `json:"owner"`
}

type wagoDetail struct {
	Description string       `json:"description"`
	Addon       wagoAddon    `json:"addon"`
	Metadata    wagoMetadata `json:"metadata"`
	IsLiked     *bool        `json:"isLiked"`
}

type wagoAddon struct {
	DisplayName    string `json:"display_name"`
	Summary        string `json:"summary"`
	Website        string `json:"website"`
	ThumbnailImage string `json:"thumbnail_image"`
	Slug           string `json:"slug"`
	Categories     []struct {
		DisplayName string `json:"display_name"`
	} `json:"categories"`
}

type wagoMetadata struct {
	LastUpdate    string `json:"last_update"`
	DownloadCount int64  `json:"download_count"`
	Owner         string `json:"owner"`
	Developers    []struct {
		Name string `json:"name"`
	} `json:"developers"`
	RecentReleases map[string]wagoRecentRelease `json:"recent_releases"`
}

type wagoReleaseJSON struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Stability   string `json:"stability"`
	Changelog   string `json:"changelog"`
	DownloadURL string `json:"download_link"`
	CreatedAt   string `json:"created_at"`
	Size        int64  `json:"size"`

	RetailPatches  []string `json:"supported_retail_patches"`
	MistsPatches   []string `json:"supported_mop_patches"`
	CataPatches    []string `json:"supported_cata_patches"`
	WrathPatches   []string `json:"supported_wotlk_patches"`
	TBCPatches     []string `json:"supported_bc_patches"`
	ForeverPatches []string `json:"supported_forever_patches"`
	ClassicPatches []string `json:"supported_classic_patches"`
}

type wagoRecentRelease struct {
	Label       string `json:"label"`
	Changelog   string `json:"changelog"`
	DownloadURL string `json:"download_link"`

	RetailPatches  []string `json:"supported_retail_patches"`
	MistsPatches   []string `json:"supported_mop_patches"`
	CataPatches    []string `json:"supported_cata_patches"`
	WrathPatches   []string `json:"supported_wotlk_patches"`
	TBCPatches     []string `json:"supported_bc_patches"`
	ForeverPatches []string `json:"supported_forever_patches"`
	ClassicPatches []string `json:"supported_classic_patches"`
}

// WagoRelease is a downloadable Wago release.
type WagoRelease struct {
	ID          string
	Label       string
	Stability   string
	Changelog   string
	DownloadURL string
	CreatedAt   string
	Size        int64
	// Supports maps a Wago flavor key to the patches it supports.
	Supports map[string]bool
}

// SupportsFlavor reports whether the release targets the given Wago flavor.
func (r WagoRelease) SupportsFlavor(flavor string) bool {
	return flavor != "" && r.Supports[flavor]
}

// WagoProject is the metadata Wago exposes for one addon.
type WagoProject struct {
	ID          int64
	Slug        string
	Name        string
	Summary     string
	Description string
	Author      string
	Thumbnail   string
	URL         string
	Downloads   int64
	Categories  []string
	LastUpdate  string
	Releases    map[string]WagoRelease
}

func (r wagoReleaseJSON) toRelease() WagoRelease {
	return WagoRelease{
		ID:          r.ID,
		Label:       r.Label,
		Stability:   r.Stability,
		Changelog:   r.Changelog,
		DownloadURL: r.DownloadURL,
		CreatedAt:   r.CreatedAt,
		Size:        r.Size,
		Supports: map[string]bool{
			"retail":  len(r.RetailPatches) > 0,
			"mop":     len(r.MistsPatches) > 0,
			"cata":    len(r.CataPatches) > 0,
			"wotlk":   len(r.WrathPatches) > 0,
			"bc":      len(r.TBCPatches) > 0,
			"forever": len(r.ForeverPatches) > 0,
			"classic": len(r.ClassicPatches) > 0,
		},
	}
}

func (r wagoRecentRelease) toRelease() WagoRelease {
	return WagoRelease{
		ID:          wagoReleaseID(r.DownloadURL),
		Label:       r.Label,
		Stability:   "stable",
		Changelog:   r.Changelog,
		DownloadURL: r.DownloadURL,
		Supports: map[string]bool{
			"retail":  len(r.RetailPatches) > 0,
			"mop":     len(r.MistsPatches) > 0,
			"cata":    len(r.CataPatches) > 0,
			"wotlk":   len(r.WrathPatches) > 0,
			"bc":      len(r.TBCPatches) > 0,
			"forever": len(r.ForeverPatches) > 0,
			"classic": len(r.ClassicPatches) > 0,
		},
	}
}

func wagoURL(rawPath string) string {
	return strings.TrimRight(WagoEndpoint, "/") + rawPath
}

func parseWagoPage(body []byte, out any) error {
	match := wagoPageScript.FindSubmatch(body)
	if len(match) < 2 {
		return fmt.Errorf("wago: page data not found")
	}
	var page wagoPage
	if err := json.Unmarshal(match[1], &page); err != nil {
		return fmt.Errorf("wago: parse page data: %w", err)
	}
	if err := json.Unmarshal(page.Props, out); err != nil {
		return fmt.Errorf("wago: parse page props: %w", err)
	}
	return nil
}

// SearchWago searches addons on Wago, optionally restricted to one flavor.
func SearchWago(ctx context.Context, query, flavor string) ([]SearchResult, error) {
	params := url.Values{}
	params.Set("search", query)
	if flavor != "" {
		params.Set("game_version", flavor)
	}
	body, err := getPage(ctx, wagoURL("/?"+params.Encode()))
	if err != nil {
		return nil, err
	}
	var page wagoSearchProps
	if err := parseWagoPage(body, &page); err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(page.Addons.Data))
	for _, addon := range page.Addons.Data {
		if addon.Slug == "" || addon.DisplayName == "" {
			continue
		}
		results = append(results, SearchResult{
			Source:    SourceWago,
			Slug:      addon.Slug,
			Name:      addon.DisplayName,
			Summary:   addon.Summary,
			Author:    addon.Owner,
			Thumbnail: addon.ThumbnailImage,
			Downloads: addon.Downloads,
			URL:       wagoURL("/addons/" + url.PathEscape(addon.Slug)),
		})
	}
	return results, nil
}

// GetWagoProject fetches an addon's details and recent releases.
func GetWagoProject(ctx context.Context, slug string) (*WagoProject, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, ErrNotFound
	}
	body, err := getPage(ctx, wagoURL("/addons/"+url.PathEscape(slug)))
	if err != nil {
		return nil, err
	}
	var page wagoDetail
	if err := parseWagoPage(body, &page); err != nil {
		return nil, err
	}
	if page.Addon.Slug == "" {
		return nil, ErrNotFound
	}

	project := &WagoProject{
		Slug:        page.Addon.Slug,
		Name:        page.Addon.DisplayName,
		Summary:     page.Addon.Summary,
		Description: htmlToText(page.Description),
		Author:      page.Metadata.Owner,
		Thumbnail:   page.Addon.ThumbnailImage,
		URL:         wagoURL("/addons/" + url.PathEscape(page.Addon.Slug)),
		Downloads:   page.Metadata.DownloadCount,
		LastUpdate:  page.Metadata.LastUpdate,
		Releases:    make(map[string]WagoRelease, len(page.Metadata.RecentReleases)),
	}
	if project.Author == "" && len(page.Metadata.Developers) > 0 {
		project.Author = page.Metadata.Developers[0].Name
	}
	for _, category := range page.Addon.Categories {
		if category.DisplayName != "" {
			project.Categories = append(project.Categories, category.DisplayName)
		}
	}
	for flavor, release := range page.Metadata.RecentReleases {
		project.Releases[flavor] = release.toRelease()
	}
	return project, nil
}

// latestReleaseForFlavor returns the recent release for a flavor.
func (p *WagoProject) latestReleaseForFlavor(flavor string) (WagoRelease, bool) {
	release, ok := p.Releases[flavor]
	if !ok || release.Label == "" {
		return WagoRelease{}, false
	}
	return release, true
}

// WagoLatestRelease returns the newest release for a flavor within a release
// channel. The bundled recent release is used for the stable channel; other
// channels are read from the versions page.
func WagoLatestRelease(ctx context.Context, slug, flavor, channel string) (*WagoProject, *WagoRelease, error) {
	if !ValidChannel(channel) {
		channel = "stable"
	}
	project, err := GetWagoProject(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	if channel == "stable" {
		if release, ok := project.latestReleaseForFlavor(flavor); ok && release.ID != "" {
			return project, &release, nil
		}
	}

	// A beta install accepts stable and beta; alpha accepts any channel. Fall
	// back a channel at a time when the preferred one has no matching build.
	channels := []string{"stable"}
	switch channel {
	case "beta":
		channels = []string{"beta", "stable"}
	case "alpha":
		channels = []string{"alpha", "beta", "stable"}
	}
	for _, candidate := range channels {
		if candidate == "stable" {
			if release, ok := project.latestReleaseForFlavor(flavor); ok && release.ID != "" {
				return project, &release, nil
			}
		}
		releases, err := wagoVersionPages(ctx, slug, candidate, 3)
		if err != nil {
			continue
		}
		for _, release := range releases {
			if release.SupportsFlavor(flavor) {
				return project, &release, nil
			}
		}
	}
	return project, nil, ErrNoCompatibleFile
}

// WagoReleases lists recent releases for a flavor across all channels. Wago
// only exposes ten releases per page, so this collects a useful window rather
// than every historical build.
func WagoReleases(ctx context.Context, slug, flavor string) ([]Release, error) {
	project, err := GetWagoProject(ctx, slug)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	releases := make([]Release, 0, 30)
	appendRelease := func(release WagoRelease) {
		if release.ID == "" || release.Label == "" || !release.SupportsFlavor(flavor) {
			return
		}
		if seen[release.ID] {
			// The bundled recent release has no size or timestamp; fill those
			// from the versions page without duplicating it.
			for i := range releases {
				if releases[i].ID != release.ID {
					continue
				}
				if releases[i].Size == 0 {
					releases[i].Size = release.Size
				}
				if releases[i].PublishedAt == "" {
					releases[i].PublishedAt = release.CreatedAt
				}
				break
			}
			return
		}
		seen[release.ID] = true
		releases = append(releases, Release{
			ID:          release.ID,
			Display:     release.Label,
			Name:        release.Label,
			Version:     release.Label,
			Channel:     release.Stability,
			Size:        release.Size,
			PublishedAt: release.CreatedAt,
		})
	}

	if release, ok := project.latestReleaseForFlavor(flavor); ok && release.ID != "" {
		appendRelease(release)
	}
	for _, stability := range []string{"stable", "beta", "alpha"} {
		pageReleases, err := wagoVersionPages(ctx, slug, stability, 2)
		if err != nil {
			if len(releases) == 0 {
				return nil, err
			}
			continue
		}
		for _, release := range pageReleases {
			appendRelease(release)
		}
	}
	sort.SliceStable(releases, func(i, j int) bool {
		left, right := releases[i].PublishedAt, releases[j].PublishedAt
		if left == "" {
			return right != ""
		}
		if right == "" {
			return false
		}
		return left > right
	})
	return releases, nil
}

// WagoReleaseByID finds a specific release so packs, checkpoints, and the
// version picker can install it. Signed download links are not durable, so
// the release is always looked up again.
func WagoReleaseByID(ctx context.Context, slug, releaseID string) (*WagoProject, *WagoRelease, error) {
	project, err := GetWagoProject(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	if releaseID == "" {
		return project, nil, ErrNotFound
	}
	for _, release := range project.Releases {
		if release.ID == releaseID {
			return project, &release, nil
		}
	}

	for _, stability := range []string{"stable", "beta", "alpha"} {
		releases, err := wagoVersionPages(ctx, slug, stability, 10)
		if err != nil {
			continue
		}
		for _, release := range releases {
			if release.ID == releaseID {
				return project, &release, nil
			}
		}
	}
	return project, nil, ErrNotFound
}

func wagoVersionPages(ctx context.Context, slug, stability string, pages int) ([]WagoRelease, error) {
	var all []WagoRelease
	for page := 1; page <= pages; page++ {
		params := url.Values{}
		params.Set("stability", stability)
		if page > 1 {
			params.Set("page", strconv.Itoa(page))
		}
		body, err := getPage(ctx, wagoURL("/addons/"+url.PathEscape(slug)+"/versions?"+params.Encode()))
		if err != nil {
			if len(all) > 0 {
				break
			}
			return nil, err
		}
		var pageData struct {
			Stability string `json:"stability"`
			Releases  struct {
				Data []wagoReleaseJSON `json:"data"`
			} `json:"releases"`
		}
		if err := parseWagoPage(body, &pageData); err != nil {
			if len(all) > 0 {
				break
			}
			return nil, err
		}
		for _, release := range pageData.Releases.Data {
			all = append(all, release.toRelease())
		}
		if len(pageData.Releases.Data) == 0 {
			break
		}
	}
	return all, nil
}

func wagoReleaseID(downloadURL string) string {
	parsed, err := url.Parse(downloadURL)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "download" {
		return ""
	}
	return parts[1]
}

// Details adapts a Wago project to the shared details shape.
func (p *WagoProject) Details() *ProjectDetails {
	return &ProjectDetails{
		Name:        p.Name,
		Slug:        p.Slug,
		Summary:     p.Summary,
		Author:      p.Author,
		Thumbnail:   p.Thumbnail,
		URL:         p.URL,
		Downloads:   p.Downloads,
		Categories:  p.Categories,
		Description: p.Description,
	}
}
