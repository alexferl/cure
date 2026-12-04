package catalog

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// GitHubEndpoint is the GitHub API base (overrideable in tests).
var GitHubEndpoint = "https://api.github.com"

type ghRepo struct {
	ID          int64  `json:"id"`
	FullName    string `json:"full_name"`
	Name        string `json:"name"`
	Description string `json:"description"`
	HTMLURL     string `json:"html_url"`
	Stargazers  int    `json:"stargazers_count"`
	Owner       struct {
		Login string `json:"login"`
	} `json:"owner"`
}

type ghRelease struct {
	TagName    string    `json:"tag_name"`
	Name       string    `json:"name"`
	Body       string    `json:"body"`
	Prerelease bool      `json:"prerelease"`
	Draft      bool      `json:"draft"`
	Published  string    `json:"published_at"`
	Assets     []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type ghSearch struct {
	Items []ghRepo `json:"items"`
}

// SearchGitHub searches public repositories tagged as WoW addons.
func SearchGitHub(ctx context.Context, query string) ([]SearchResult, error) {
	q := url.QueryEscape("topic:wow-addon " + query)
	endpoint := fmt.Sprintf("%s/search/repositories?q=%s&sort=stars&order=desc&per_page=30", GitHubEndpoint, q)

	var search ghSearch
	if err := getJSON(ctx, endpoint, &search, nil); err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(search.Items))
	for _, repo := range search.Items {
		results = append(results, SearchResult{
			Source:    "github",
			Slug:      repo.FullName,
			ID:        repo.ID,
			Name:      repo.Name,
			Summary:   repo.Description,
			Author:    repo.Owner.Login,
			Downloads: int64(repo.Stargazers),
			URL:       repo.HTMLURL,
		})
	}
	return results, nil
}

// GitHubRelease is a downloadable GitHub release.
type GitHubRelease struct {
	Repo        string
	Tag         string
	Name        string
	URL         string
	Size        int64
	Version     string
	Body        string
	PublishedAt string
	Prerelease  bool
}

// LatestGitHubRelease returns the newest non-draft release with a zip asset.
func LatestGitHubRelease(ctx context.Context, repo string) (*GitHubRelease, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", GitHubEndpoint, repo)
	var release ghRelease
	if err := getJSON(ctx, endpoint, &release, nil); err != nil {
		return nil, err
	}
	return releaseFromGitHub(repo, release)
}

// GetGitHubReleaseByTag returns a specific release, used when rolling back to
// a checkpoint's recorded version.
func GetGitHubReleaseByTag(ctx context.Context, repo, tag string) (*GitHubRelease, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases/tags/%s", GitHubEndpoint, repo, url.PathEscape(tag))
	var release ghRelease
	if err := getJSON(ctx, endpoint, &release, nil); err != nil {
		return nil, err
	}
	return releaseFromGitHub(repo, release)
}

func releaseFromGitHub(repo string, release ghRelease) (*GitHubRelease, error) {
	if release.Draft {
		return nil, ErrNotFound
	}
	var asset *ghAsset
	for i := range release.Assets {
		if strings.HasSuffix(strings.ToLower(release.Assets[i].Name), ".zip") {
			asset = &release.Assets[i]
			break
		}
	}
	if asset == nil {
		return nil, fmt.Errorf("%s %s: no zip asset", repo, release.TagName)
	}
	return &GitHubRelease{
		Repo:        repo,
		Tag:         release.TagName,
		Name:        asset.Name,
		URL:         asset.BrowserDownloadURL,
		Size:        asset.Size,
		Version:     strings.TrimPrefix(release.TagName, "v"),
		Body:        release.Body,
		PublishedAt: release.Published,
		Prerelease:  release.Prerelease,
	}, nil
}

// GitHubAvatarURL returns the owner avatar for an "owner/repo" slug.
func GitHubAvatarURL(repo string) string {
	owner, _, ok := strings.Cut(repo, "/")
	if !ok || owner == "" {
		return ""
	}
	return "https://github.com/" + owner + ".png"
}
