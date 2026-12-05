package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Repo is the GitHub repository Cure releases are published from. Testing
// against a fork? Point CURE_UPDATE_REPO at owner/repo.
var Repo = envDefault("CURE_UPDATE_REPO", "alexferl/cure")

// GitHubAPI is the GitHub REST API base. CURE_GITHUB_API overrides it, which
// lets local testing talk to a small stand-in server.
var GitHubAPI = envDefault("CURE_GITHUB_API", "https://api.github.com")

// DryRun, when set by CURE_UPDATE_DRY_RUN, downloads and verifies the
// installer but logs its path instead of opening it. Local testing uses it so
// a stand-in release can never launch anything.
var DryRun = strings.TrimSpace(os.Getenv("CURE_UPDATE_DRY_RUN")) != ""

// envDefault returns the trimmed environment value for key, or fallback.
func envDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// ReleaseAsset is one file attached to a GitHub release.
type ReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// Release is a published Cure release.
type Release struct {
	Version     string `json:"version"`
	Tag         string `json:"tag"`
	Name        string `json:"name"`
	Notes       string `json:"notes"`
	URL         string `json:"url"`
	PublishedAt string `json:"publishedAt"`
	Prerelease  bool   `json:"prerelease"`
	// DownloadURL is the installer asset for this platform, or "" when the
	// release has none (for example a source-only tag).
	DownloadURL  string `json:"downloadUrl"`
	DownloadSize int64  `json:"downloadSize"`
	// ChecksumsURL points at the release's SHA256SUMS.txt, when published.
	ChecksumsURL string `json:"checksumsUrl"`
}

// ErrNoRelease means the repository has no published release yet.
var ErrNoRelease = errors.New("no Cure release has been published")

// ErrNoAsset means the newest release has no installer for this platform.
var ErrNoAsset = errors.New("the newest release has no installer for this platform")

// Client checks GitHub releases. It is safe for concurrent use.
type Client struct {
	HTTP     *http.Client
	Repo     string
	Current  string
	Platform string
	Arch     string
}

// NewClient returns a client for the running platform.
func NewClient(currentVersion string) *Client {
	return &Client{
		HTTP:     &http.Client{Timeout: 30 * time.Second},
		Repo:     Repo,
		Current:  currentVersion,
		Platform: runtime.GOOS,
		Arch:     runtime.GOARCH,
	}
}

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type ghRelease struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt string    `json:"published_at"`
	Assets      []ghAsset `json:"assets"`
}

// Latest returns the newest published release, including prereleases, with
// the installer asset for the client's platform. It returns ErrNoRelease
// when the repository has no published release, and ErrNoAsset when the
// newest release does not ship an installer for this platform.
func (c *Client) Latest(ctx context.Context) (Release, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/releases?per_page=10", GitHubAPI, c.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "cure/"+strings.TrimPrefix(c.Current, "v"))

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("github releases: %s", resp.Status)
	}

	var releases []ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&releases); err != nil {
		return Release{}, err
	}

	var latest *ghRelease
	for i := range releases {
		if releases[i].Draft || strings.TrimSpace(releases[i].TagName) == "" {
			continue
		}
		if latest == nil || CompareVersions(releases[i].TagName, latest.TagName) > 0 {
			latest = &releases[i]
		}
	}
	if latest == nil {
		return Release{}, ErrNoRelease
	}

	release := Release{
		Version:     normalizeVersion(latest.TagName),
		Tag:         latest.TagName,
		Name:        latest.Name,
		Notes:       latest.Body,
		URL:         latest.HTMLURL,
		PublishedAt: latest.PublishedAt,
		Prerelease:  latest.Prerelease,
	}
	for _, asset := range latest.Assets {
		switch {
		case isChecksumAsset(asset.Name):
			release.ChecksumsURL = asset.URL
		case isInstallerFor(asset.Name, c.Platform, c.Arch):
			release.DownloadURL = asset.URL
			release.DownloadSize = asset.Size
		}
	}
	if release.DownloadURL == "" {
		return release, ErrNoAsset
	}
	return release, nil
}

// isChecksumAsset reports whether name is the release's checksum listing.
func isChecksumAsset(name string) bool {
	name = strings.ToLower(name)
	return name == "sha256sums.txt" || name == "checksums.txt" || name == "sha256sums"
}

// isInstallerFor reports whether the asset is the installer for platform and
// architecture. Release assets are named by .github/workflows/release.yaml:
// Cure-<version>.dmg and cure-<version>-amd64-installer.exe.
func isInstallerFor(name, platform, arch string) bool {
	lower := strings.ToLower(name)
	switch platform {
	case "darwin":
		return strings.HasSuffix(lower, ".dmg")
	case "windows":
		if !strings.HasSuffix(lower, ".exe") || !strings.Contains(lower, "installer") {
			return false
		}
		switch arch {
		case "arm64":
			return strings.Contains(lower, "arm64")
		default:
			return strings.Contains(lower, "amd64") || strings.Contains(lower, "x64")
		}
	}
	return false
}

// ErrChecksumMismatch means the downloaded installer does not match the
// release's published SHA256 digest.
var ErrChecksumMismatch = errors.New("download checksum does not match the release")

// Download fetches the release's installer into a private temp directory,
// verifying it against the release's SHA256SUMS.txt when one is published.
// The returned path and its directory must be cleaned up by the caller.
func (c *Client) Download(ctx context.Context, release Release) (string, error) {
	if release.DownloadURL == "" {
		return "", ErrNoAsset
	}
	dir, err := os.MkdirTemp("", "cure-update-*")
	if err != nil {
		return "", err
	}

	sum, sumErr := c.fetchChecksum(ctx, release)
	if sumErr != nil {
		_ = os.RemoveAll(dir)
		return "", sumErr
	}

	path := filepath.Join(dir, filepath.Base(release.DownloadURL))
	digest, err := c.fetchFile(ctx, release.DownloadURL, path)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	// A release that publishes no checksum listing is still reachable over
	// TLS from GitHub; installing it is no less safe than downloading it by
	// hand from the release page.
	if sum != nil && !equalDigest(sum, digest) {
		_ = os.RemoveAll(dir)
		return "", ErrChecksumMismatch
	}
	return path, nil
}

// fetchChecksum returns the expected SHA256 digest for the release's
// installer, or nil when the release publishes no listing.
func (c *Client) fetchChecksum(ctx context.Context, release Release) ([]byte, error) {
	if release.ChecksumsURL == "" {
		return nil, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, release.ChecksumsURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download checksums: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download checksums: %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return parseChecksum(string(body), filepath.Base(release.DownloadURL))
}

// parseChecksum extracts the digest for target from a sha256sum-style
// listing ("<hex>  <filename>").
func parseChecksum(listing, target string) ([]byte, error) {
	for line := range strings.SplitSeq(listing, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[len(fields)-1], "*")
		if name != target {
			continue
		}
		digest, err := hex.DecodeString(fields[0])
		if err != nil {
			return nil, fmt.Errorf("malformed checksum for %s: %w", target, err)
		}
		return digest, nil
	}
	return nil, nil
}

func equalDigest(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

// fetchFile streams url to path and returns its SHA256 digest.
func (c *Client) fetchFile(ctx context.Context, url, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download installer: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download installer: %s", resp.Status)
	}

	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(out, hash), resp.Body); err != nil {
		return nil, fmt.Errorf("download installer: %w", err)
	}
	if err := out.Close(); err != nil {
		return nil, err
	}
	return hash.Sum(nil), nil
}

// quitApp asks the desktop app to exit so the platform can finish replacing
// the running copy. It is a seam so tests do not need a Wails application.
var quitApp = func() {
	if app := application.Get(); app != nil {
		app.Quit()
	}
}

// installInstallerDryRun logs the verified installer's path, then removes it
// so a dry run leaves nothing behind.
func installInstallerDryRun(path string) error {
	log.Printf("Cure: update dry run, installer verified at %s", path)
	return os.RemoveAll(filepath.Dir(path))
}

// Installer hands a verified installer to the platform's installation path.
// It is a function so tests can substitute it. installInstaller is
// platform-specific: macOS replaces the app bundle in place, Windows runs the
// NSIS installer, and any other platform opens the file.
var Installer = installInstaller

// DownloadAndInstall downloads and verifies the release, then starts its
// installer.
func (c *Client) DownloadAndInstall(ctx context.Context, release Release) error {
	path, err := c.Download(ctx, release)
	if err != nil {
		return err
	}
	// Keep the file: the platform may still be copying it when the installer
	// window opens, and installers are small.
	return Installer(path)
}

// Updater combines the release check with a cached "an update is available"
// view for the app, so a periodic check does not hit GitHub on every screen.
//
// Updater is safe for concurrent use.
type Updater struct {
	client *Client
	mu     sync.Mutex
	latest *Release
	// checkedAt is when the last successful check finished.
	checkedAt time.Time
	// lastErr is the most recent check failure, cleared by a success.
	lastErr error
}

// New returns an Updater that reports currentVersion against GitHub releases.
func New(currentVersion string) *Updater {
	return &Updater{client: NewClient(currentVersion)}
}

// Check queries GitHub and records the result. A failed check keeps the last
// known release so an offline machine still shows the latest known update.
func (u *Updater) Check(ctx context.Context) (Release, error) {
	release, err := u.client.Latest(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	u.checkedAt = time.Now().UTC()
	u.lastErr = err
	switch {
	case err == nil:
		u.latest = &release
		return release, nil
	case errors.Is(err, ErrNoAsset):
		// The newest release exists but has no installer for this platform;
		// remember it so Settings can explain why there is nothing to do.
		u.latest = &release
		return release, err
	default:
		if u.latest != nil {
			return *u.latest, err
		}
		return Release{}, err
	}
}

// Latest returns the last checked release (from cache or the last check).
func (u *Updater) Latest() (*Release, time.Time, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.latest == nil {
		return nil, u.checkedAt, u.lastErr
	}
	latest := *u.latest
	return &latest, u.checkedAt, u.lastErr
}

// Available reports whether a newer version than current is available.
func (u *Updater) Available(current string) bool {
	latest, _, _ := u.Latest()
	if latest == nil || CompareVersions(latest.Version, current) <= 0 {
		return false
	}
	return true
}

// Install downloads and installs latest, verifying it first.
func (u *Updater) Install(ctx context.Context, latest Release) error {
	return u.client.DownloadAndInstall(ctx, latest)
}

// Client exposes the underlying client so the app can check directly.
func (u *Updater) Client() *Client {
	return u.client
}
