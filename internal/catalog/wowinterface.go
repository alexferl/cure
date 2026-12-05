package catalog

import (
	"context"
	"fmt"
	stdhtml "html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// WoWInterfaceEndpoint is the WoWInterface downloads site.
var WoWInterfaceEndpoint = "https://www.wowinterface.com"

var (
	wowiRowRE       = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	wowiCellRE      = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	wowiFileLinkRE  = regexp.MustCompile(`(?s)fileinfo\.php[^"]*[?&;]id=(\d+)"[^>]*>(.*?)</a>`)
	wowiTitleRE     = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	wowiVersionRE   = regexp.MustCompile(`(?s)id="version"[^>]*>\s*Version:\s*([^<]+)`)
	wowiAuthorRE    = regexp.MustCompile(`(?s)id="author".*?<a[^>]*>\s*<b>(.*?)</b>`)
	wowiPatchRE     = regexp.MustCompile(`(?s)id="patch"[^>]*>\s*(?:<abbr[^>]*>)?(.*?)(?:</abbr>)?\s*</div>`)
	wowiMessageRE   = regexp.MustCompile(`(?s)<div class="postmessage">(.*?)</div>`)
	wowiChangelogRE = regexp.MustCompile(`(?s)id="changelog_t".*?<div class="postmessage">(.*?)</div>`)
	wowiShotRE      = regexp.MustCompile(`(?s)<a\s+href="([^"]+)"[^>]*class="lightbox"[^>]*(?:title="([^"]*)")?`)
	wowiCompatRE    = regexp.MustCompile(`(?s)Compatibility:</td>\s*<td class="alt1">(.*?)</td>`)
	wowiCompatItem  = regexp.MustCompile(`(?s)<div>(.*?)</div>`)
	wowiDownloadRE  = regexp.MustCompile(`(?s)Downloads:</td>\s*<td class="alt[12]">\s*([\d,]+)`)
	wowiSizeRE      = regexp.MustCompile(`(?s)id="size"[^>]*>\s*\(?([^)<]+)\)?`)
	wowiUpdatedRE   = regexp.MustCompile(`(?s)id="safe"[^>]*>\s*Updated:\s*([^<]+)`)
	wowiOGImageRE   = regexp.MustCompile(`(?s)<meta property="og:image" content="([^"]+)"`)
	wowiArchiveRE   = regexp.MustCompile(`https?://[^"'\s<>]*/downloads/file\d+/[^"'\s<>]+\.zip`)
	wowiGameVersion = regexp.MustCompile(`\(([0-9][0-9.]*)\)`)
)

// WoWInterfaceProject is one addon page on WoWInterface.
type WoWInterfaceProject struct {
	ID            int64
	Slug          string
	Name          string
	Summary       string
	Version       string
	Author        string
	Patch         string
	Description   string
	Changelog     string
	Thumbnail     string
	URL           string
	Downloads     int64
	Size          int64
	Updated       string
	Compatibility []string
	Versions      []string
	Screenshots   []ProjectScreenshot
}

// SupportsGameVersion reports whether the page lists the selected game
// version. An empty compatibility list means the source did not say.
func (p *WoWInterfaceProject) SupportsGameVersion(gameVersion string) bool {
	if gameVersion == "" || len(p.Versions) == 0 {
		return true
	}
	return slices.Contains(p.Versions, gameVersion)
}

// Details adapts a WoWInterface page to the shared details shape.
func (p *WoWInterfaceProject) Details() *ProjectDetails {
	return &ProjectDetails{
		// ID is the source's numeric page ID.
		ID:          int64ToInt(p.ID),
		Name:        p.Name,
		Slug:        p.Slug,
		Summary:     p.Summary,
		Author:      p.Author,
		Thumbnail:   p.Thumbnail,
		URL:         p.URL,
		Downloads:   p.Downloads,
		Screenshots: p.Screenshots,
		Description: p.Description,
		Changelog:   p.Changelog,
	}
}

const maxInt = int(^uint(0) >> 1)

// int64ToInt converts v to int, returning 0 when it would overflow.
func int64ToInt(v int64) int {
	if v < 0 || v > int64(maxInt) {
		return 0
	}
	return int(v)
}

// SearchWoWInterface searches WoWInterface's addon file index.
func SearchWoWInterface(ctx context.Context, query string) ([]SearchResult, error) {
	params := url.Values{}
	params.Set("search", query)
	body, err := getPage(ctx, wowInterfaceURL("/downloads/search.php?"+params.Encode()))
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	results := make([]SearchResult, 0, 25)
	for _, row := range wowiRowRE.FindAllSubmatch(body, -1) {
		link := wowiFileLinkRE.FindSubmatch(row[1])
		if len(link) < 3 {
			continue
		}
		id := string(link[1])
		if seen[id] {
			continue
		}
		name := wowiText(link[2])
		if name == "" {
			continue
		}
		seen[id] = true

		cells := wowiCellRE.FindAllSubmatch(row[1], -1)
		author := ""
		summary := ""
		downloads := int64(0)
		if len(cells) > 2 {
			author = wowiText(cells[2][1])
		}
		if len(cells) > 3 {
			summary = wowiText(cells[3][1])
		}
		if len(cells) > 4 {
			value := strings.ReplaceAll(wowiText(cells[4][1]), ",", "")
			downloads, _ = strconv.ParseInt(value, 10, 64)
		}
		results = append(results, SearchResult{
			Source:    SourceWoWInterface,
			Slug:      id,
			ID:        parseWowiID(id),
			Name:      name,
			Summary:   summary,
			Author:    author,
			Downloads: downloads,
			URL:       wowInterfaceURL("/downloads/info" + id + ".html"),
		})
	}
	return results, nil
}

// GetWoWInterfaceProject fetches and parses an addon page.
func GetWoWInterfaceProject(ctx context.Context, slug string) (*WoWInterfaceProject, error) {
	id := strings.TrimSpace(slug)
	if _, err := strconv.ParseInt(id, 10, 64); err != nil || id == "" {
		return nil, ErrNotFound
	}
	body, err := getPage(ctx, wowInterfaceURL("/downloads/info"+id+".html"))
	if err != nil {
		return nil, err
	}

	project := &WoWInterfaceProject{
		ID:    parseWowiID(id),
		Slug:  id,
		URL:   wowInterfaceURL("/downloads/info" + id + ".html"),
		Patch: wowiMatch(body, wowiPatchRE),
	}
	if match := wowiTitleRE.FindSubmatch(body); len(match) > 1 {
		project.Name = wowiText(match[1])
	}
	if project.Name == "" {
		return nil, ErrNotFound
	}
	project.Version = wowiMatch(body, wowiVersionRE)
	project.Author = wowiMatch(body, wowiAuthorRE)
	project.Updated = wowiMatch(body, wowiUpdatedRE)
	if match := wowiOGImageRE.FindSubmatch(body); len(match) > 1 {
		project.Thumbnail = wowiURL(string(match[1]))
	}
	if match := wowiMessageRE.FindSubmatch(body); len(match) > 1 {
		project.Description = htmlToText(string(match[1]))
	}
	if match := wowiChangelogRE.FindSubmatch(body); len(match) > 1 {
		project.Changelog = htmlToText(string(match[1]))
	}
	if match := wowiDownloadRE.FindSubmatch(body); len(match) > 1 {
		value := strings.ReplaceAll(string(match[1]), ",", "")
		project.Downloads, _ = strconv.ParseInt(value, 10, 64)
	}
	if match := wowiSizeRE.FindSubmatch(body); len(match) > 1 {
		project.Size = parseSize(string(match[1]))
	}

	compat := wowiCompatRE.FindSubmatch(body)
	if len(compat) > 1 {
		for _, item := range wowiCompatItem.FindAllSubmatch(compat[1], -1) {
			label := wowiText(item[1])
			if label == "" {
				continue
			}
			project.Compatibility = append(project.Compatibility, label)
			for _, version := range wowiGameVersion.FindAllStringSubmatch(label, -1) {
				project.Versions = appendUnique(project.Versions, version[1])
			}
		}
	}
	if project.Summary == "" && len(project.Compatibility) > 0 {
		project.Summary = "Compatible with " + project.Compatibility[0]
	}
	project.Screenshots = wowiScreenshots(body)
	return project, nil
}

// WoWInterfaceDownloadURL resolves the current CDN archive URL for an addon.
// WoWInterface serves the file through a short landing page.
func WoWInterfaceDownloadURL(ctx context.Context, slug string) (string, error) {
	body, err := getPage(ctx, wowInterfaceURL("/downloads/landing.php?fileid="+url.QueryEscape(slug)))
	if err != nil {
		return "", err
	}
	match := wowiArchiveRE.Find(body)
	if match == nil {
		return "", fmt.Errorf("wowinterface: download link not found")
	}
	return string(match), nil
}

func wowInterfaceURL(rawPath string) string {
	return strings.TrimRight(WoWInterfaceEndpoint, "/") + rawPath
}

func wowiText(raw []byte) string {
	text := htmlTagRE.ReplaceAllString(string(raw), " ")
	text = stdhtml.UnescapeString(text)
	return strings.Join(strings.Fields(text), " ")
}

func wowiMatch(body []byte, re *regexp.Regexp) string {
	match := re.FindSubmatch(body)
	if len(match) < 2 {
		return ""
	}
	return wowiText(match[1])
}

func wowiScreenshots(body []byte) []ProjectScreenshot {
	var shots []ProjectScreenshot
	seen := make(map[string]bool)
	for _, match := range wowiShotRE.FindAllSubmatch(body, -1) {
		full := wowiURL(string(match[1]))
		if !strings.Contains(full, "/preview/") || strings.Contains(full, "_thumb.") || seen[full] {
			continue
		}
		seen[full] = true
		title := ""
		if len(match) > 2 {
			title = stdhtml.UnescapeString(string(match[2]))
		}
		shots = append(shots, ProjectScreenshot{Title: title, ThumbnailURL: full, URL: full})
	}
	return shots
}

func wowiURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	return raw
}

func parseWowiID(value string) int64 {
	id, _ := strconv.ParseInt(value, 10, 64)
	return id
}

func parseSize(value string) int64 {
	value = strings.TrimSpace(strings.ToUpper(value))
	multiplier := int64(1)
	switch {
	case strings.HasSuffix(value, "GB"):
		multiplier = 1 << 30
		value = strings.TrimSuffix(value, "GB")
	case strings.HasSuffix(value, "MB"):
		multiplier = 1 << 20
		value = strings.TrimSuffix(value, "MB")
	case strings.HasSuffix(value, "KB"):
		multiplier = 1 << 10
		value = strings.TrimSuffix(value, "KB")
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return int64(number * float64(multiplier))
}

func appendUnique(values []string, value string) []string {
	if slices.Contains(values, value) {
		return values
	}
	return append(values, value)
}
