package catalog

import (
	"context"
	"fmt"
	stdhtml "html"
	"regexp"
	"strings"
)

// ProjectScreenshot is a screenshot attached to a CurseForge project.
type ProjectScreenshot struct {
	Title        string `json:"title"`
	ThumbnailURL string `json:"thumbnailUrl"`
	URL          string `json:"url"`
}

// ProjectDetails is the catalog information shown on a project page.
type ProjectDetails struct {
	ID               int64               `json:"id"`
	Name             string              `json:"name"`
	Slug             string              `json:"slug"`
	Summary          string              `json:"summary"`
	Author           string              `json:"author"`
	Thumbnail        string              `json:"thumbnail"`
	URL              string              `json:"url"`
	Downloads        int64               `json:"downloads"`
	Categories       []string            `json:"categories"`
	Screenshots      []ProjectScreenshot `json:"screenshots"`
	Description      string              `json:"description"`
	ChangelogVersion string              `json:"changelogVersion"`
	Changelog        string              `json:"changelog"`
}

// GetCurseForgeDetails fetches the description and latest changelog of a
// project. The HTML bodies are converted to plain text so they can be shown
// without injecting catalog HTML into the app.
func GetCurseForgeDetails(ctx context.Context, slug, gameVersion string) (*ProjectDetails, error) {
	project, err := GetCurseForgeMod(ctx, slug)
	if err != nil {
		return nil, err
	}

	details := &ProjectDetails{
		ID:          int64(project.ID),
		Name:        project.Title,
		Slug:        project.Slug,
		Summary:     project.Summary,
		Author:      project.Author,
		Thumbnail:   project.Thumbnail,
		URL:         project.URLs.Curseforge,
		Downloads:   project.Downloads.Total,
		Categories:  project.Categories,
		Screenshots: project.Screenshots,
	}

	if body, err := cfHTML(ctx, fmt.Sprintf("/mods/%d/description", project.ID)); err == nil {
		details.Description = htmlToText(body)
	}

	latest := LatestFileForVersion(project.Files, gameVersion, "stable")
	if latest == nil {
		latest = project.Download
	}
	if latest != nil {
		details.ChangelogVersion = latest.Display
		if body, err := cfHTML(ctx, fmt.Sprintf("/mods/%d/files/%d/changelog", project.ID, latest.ID)); err == nil {
			details.Changelog = htmlToText(body)
		}
	}
	return details, nil
}

// GetCurseForgeFileChangelog fetches one file's changelog as plain text, for
// the update preview. A missing changelog is not an error.
func GetCurseForgeFileChangelog(ctx context.Context, projectID, fileID int) (string, error) {
	body, err := cfHTML(ctx, fmt.Sprintf("/mods/%d/files/%d/changelog", projectID, fileID))
	if err != nil {
		return "", err
	}
	return htmlToText(body), nil
}

// cfHTML fetches one of the API's HTML payloads.
func cfHTML(ctx context.Context, path string) (string, error) {
	var response struct {
		Data string `json:"data"`
	}
	if err := cfGet(ctx, path, nil, &response); err != nil {
		return "", err
	}
	return response.Data, nil
}

// maxDescriptionRunes keeps very long project pages readable in the panel.
const maxDescriptionRunes = 20000

var (
	htmlBreakRE    = regexp.MustCompile(`(?i)<\s*(?:br|/p|/div|/li|/h[1-6]|/tr|/ul|/ol)\s*/?>`)
	htmlListItemRE = regexp.MustCompile(`(?i)<li[^>]*>`)
	htmlTagRE      = regexp.MustCompile(`(?s)<[^>]*>`)
)

// HTMLToText converts a catalog HTML body to plain text for safe display.
func HTMLToText(raw string) string {
	return htmlToText(raw)
}

// htmlToText turns catalog HTML into plain text for safe display.
func htmlToText(raw string) string {
	if raw == "" {
		return ""
	}

	text := htmlBreakRE.ReplaceAllString(raw, "\n")
	text = htmlListItemRE.ReplaceAllString(text, "\n• ")
	text = htmlTagRE.ReplaceAllString(text, "")
	text = stdhtml.UnescapeString(text)

	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if blank {
				continue
			}
			blank = true
			continue
		}
		blank = false
		out = append(out, line)
	}

	text = strings.TrimSpace(strings.Join(out, "\n"))
	if runes := []rune(text); len(runes) > maxDescriptionRunes {
		text = string(runes[:maxDescriptionRunes]) + "..."
	}
	return text
}
