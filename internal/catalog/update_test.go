package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestManifestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	manifest := Manifest{
		Source:      "github",
		Slug:        "owner/repo",
		Tag:         "v1.2.3",
		Version:     "1.2.3",
		Channel:     "beta",
		Interface:   "16001",
		InstalledAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	if err := WriteManifest(dir, manifest); err != nil {
		t.Fatal(err)
	}

	got, err := ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != manifest.Source || got.Slug != manifest.Slug || got.Tag != manifest.Tag {
		t.Errorf("manifest = %+v", got)
	}
	if got.Channel != "beta" {
		t.Errorf("channel = %q", got.Channel)
	}
	if !got.InstalledAt.Equal(manifest.InstalledAt) {
		t.Errorf("installedAt = %v", got.InstalledAt)
	}
	if !got.Valid() {
		t.Error("manifest should be valid")
	}

	// No temp files left behind.
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if entry.Name() != ManifestName {
			t.Errorf("unexpected file %q", entry.Name())
		}
	}
}

func TestReadManifestMissing(t *testing.T) {
	_, err := ReadManifest(t.TempDir())
	if !IsNoManifest(err) {
		t.Fatalf("err = %v, want no-manifest", err)
	}
}

func TestManifestUpdateChannel(t *testing.T) {
	tests := map[string]string{
		"":        "stable",
		"stable":  "stable",
		"beta":    "beta",
		"alpha":   "alpha",
		"nightly": "stable",
	}
	for channel, want := range tests {
		if got := (Manifest{Channel: channel}).UpdateChannel(); got != want {
			t.Errorf("UpdateChannel(%q) = %q, want %q", channel, got, want)
		}
	}
}

func TestManifestValid(t *testing.T) {
	tests := []struct {
		manifest Manifest
		want     bool
	}{
		{Manifest{Source: "github", Slug: "a/b"}, true},
		{Manifest{Source: "curseforge", Slug: "x"}, true},
		{Manifest{Source: "", Slug: "x"}, false},
		{Manifest{Source: "github", Slug: ""}, false},
		{Manifest{Source: "other", Slug: "x"}, false},
	}
	for _, tt := range tests {
		if got := tt.manifest.Valid(); got != tt.want {
			t.Errorf("Valid(%+v) = %v", tt.manifest, got)
		}
	}
}

func TestCheckForUpdateCurseForge(t *testing.T) {
	server := newCFServer(t, 2, "2.0.0")
	defer server.Close()
	withCFEndpoint(t, server.URL)

	dir := t.TempDir()
	writeTestManifest(t, dir, Manifest{Source: "curseforge", Slug: "some-slug", FileID: 1, Version: "1.0.0"})

	info, err := CheckForUpdate(context.Background(), "Some", dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available {
		t.Error("expected an update")
	}
	if info.CurrentVersion != "1.0.0" || info.LatestVersion != "2.0.0" {
		t.Errorf("versions = %q -> %q", info.CurrentVersion, info.LatestVersion)
	}
	if info.URL == "" {
		t.Error("expected a project URL")
	}
}

func TestCheckForUpdateCurseForgeCurrent(t *testing.T) {
	server := newCFServer(t, 7, "1.0.0")
	defer server.Close()
	withCFEndpoint(t, server.URL)

	dir := t.TempDir()
	writeTestManifest(t, dir, Manifest{Source: "curseforge", Slug: "s", FileID: 7, Version: "1.0.0"})

	info, err := CheckForUpdate(context.Background(), "S", dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available {
		t.Error("same file id should not be an update")
	}
}

func TestCheckForUpdateCurseForgeDoesNotOfferOlderFile(t *testing.T) {
	server := newCFServer(t, 200, "1.9.4")
	defer server.Close()
	withCFEndpoint(t, server.URL)

	dir := t.TempDir()
	// The installed 1.9.5 file was pulled from CurseForge, so only the older
	// 1.9.4 file is listed. That is a downgrade, not an update.
	writeTestManifest(t, dir, Manifest{Source: "curseforge", Slug: "s", FileID: 300, Version: "1.9.5"})

	info, err := CheckForUpdate(context.Background(), "S", dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available {
		t.Errorf("older latest file should not be offered as an update: %+v", info)
	}
}

func TestCheckForUpdateCurseForgeChannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mods/search":
			_, _ = w.Write([]byte(`{"data": [{"id": 1, "name": "Some", "slug": "some-slug",
				"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/some-slug"}}]}`))
		case "/mods/1/files":
			_, _ = w.Write([]byte(`{"data": [
				{"id": 300, "displayName": "3.0.0-beta", "fileName": "Some-3.0.0-beta.zip", "releaseType": 2,
				 "fileDate": "2026-02-01T00:00:00Z", "gameVersions": ["1.60.1"]},
				{"id": 200, "displayName": "2.0.0", "fileName": "Some-2.0.0.zip", "releaseType": 1,
				 "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"]}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	dir := t.TempDir()
	writeTestManifest(t, dir, Manifest{Source: "curseforge", Slug: "some-slug", FileID: 200, Version: "2.0.0"})

	// The default (stable) channel ignores the newer beta.
	info, err := CheckForUpdate(context.Background(), "Some", dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available {
		t.Errorf("stable channel should not offer a beta: %+v", info)
	}

	// Following the beta channel makes it an update.
	manifest, err := ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Channel = "beta"
	if err := WriteManifest(dir, manifest); err != nil {
		t.Fatal(err)
	}
	info, err = CheckForUpdate(context.Background(), "Some", dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.LatestVersion != "3.0.0-beta" {
		t.Errorf("beta info = %+v", info)
	}
}

func TestCheckForUpdateGitHub(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/o/r/releases" {
			http.NotFound(w, r)
			return
		}
		// First release is a draft, second is the newest usable one.
		_, _ = w.Write([]byte(`[
			{"tag_name": "v9", "draft": true, "assets": [{"name": "x.zip", "browser_download_url": "https://example.com/x.zip"}]},
			{"tag_name": "v2.0.0", "assets": [{"name": "r-2.zip", "browser_download_url": "https://example.com/r-2.zip"}]}
		]`))
	}))
	defer server.Close()
	withGitHubEndpoint(t, server.URL)

	dir := t.TempDir()
	writeTestManifest(t, dir, Manifest{Source: "github", Slug: "o/r", Tag: "v1.0.0", Version: "1.0.0"})

	info, err := CheckForUpdate(context.Background(), "r", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.LatestVersion != "2.0.0" {
		t.Errorf("info = %+v", info)
	}
}

func TestCheckForUpdateUntracked(t *testing.T) {
	dir := t.TempDir()
	info, err := CheckForUpdate(context.Background(), "Plain", dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available || info.Source != "" {
		t.Errorf("untracked addon should not report an update: %+v", info)
	}
}

func TestGetGitHubReleaseByTag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/o/r/releases/tags/v1.2.3" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{
			"tag_name": "v1.2.3",
			"assets": [{"name": "r-1.2.3.zip", "browser_download_url": "https://example.com/r-1.2.3.zip", "size": 1234}]
		}`))
	}))
	defer server.Close()
	withGitHubEndpoint(t, server.URL)

	release, err := GetGitHubReleaseByTag(context.Background(), "o/r", "v1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	if release.Tag != "v1.2.3" || release.Version != "1.2.3" ||
		release.URL != "https://example.com/r-1.2.3.zip" || release.Size != 1234 {
		t.Errorf("release = %+v", release)
	}
}

func TestManifestUpdatePolicy(t *testing.T) {
	tests := map[string]string{
		"":        "auto",
		"auto":    "auto",
		"notify":  "notify",
		"hold":    "hold",
		"pin":     "pin",
		"unknown": "auto",
	}
	for policy, want := range tests {
		if got := (Manifest{Policy: policy}).UpdatePolicy(); got != want {
			t.Errorf("UpdatePolicy(%q) = %q, want %q", policy, got, want)
		}
	}
	for _, policy := range []string{"auto", "notify", "hold", "pin"} {
		if !ValidUpdatePolicy(policy) {
			t.Errorf("ValidUpdatePolicy(%q) = false", policy)
		}
	}
	if ValidUpdatePolicy("unknown") {
		t.Error("unknown policy should be rejected")
	}
}

func TestCheckForUpdatePolicy(t *testing.T) {
	server := newCFServer(t, 2, "2.0.0")
	defer server.Close()
	withCFEndpoint(t, server.URL)

	tests := []struct {
		name   string
		policy string
		want   bool
	}{
		{"default", "", true},
		{"auto", "auto", true},
		{"notify", "notify", true},
		{"hold", "hold", false},
		{"pin", "pin", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTestManifest(t, dir, Manifest{
				Source: "curseforge", Slug: "some-slug", FileID: 1, Version: "1.0.0", Policy: tt.policy,
			})
			info, err := CheckForUpdate(context.Background(), "Some", dir, "1.60.1")
			if err != nil {
				t.Fatal(err)
			}
			if info.Available != tt.want {
				t.Errorf("available = %v, want %v (info %+v)", info.Available, tt.want, info)
			}
		})
	}
}

func TestHighestGitHubReleasePrereleaseOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			{"tag_name": "r5-beta", "prerelease": true, "assets": [{"name": "a.zip", "browser_download_url": "https://example.com/a.zip"}]},
			{"tag_name": "r4-beta", "prerelease": true, "assets": [{"name": "b.zip", "browser_download_url": "https://example.com/b.zip"}]}
		]`))
	}))
	defer server.Close()
	withGitHubEndpoint(t, server.URL)

	release, err := HighestGitHubRelease(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	if release.Tag != "r5-beta" {
		t.Errorf("tag = %q", release.Tag)
	}
}

func TestVersionDiffers(t *testing.T) {
	if VersionDiffers("v1.2.3", "1.2.3") {
		t.Error("v prefix should not count as a difference")
	}
	if !VersionDiffers("1.2.3", "1.2.4") {
		t.Error("different versions should differ")
	}
}

func writeTestManifest(t *testing.T, dir string, manifest Manifest) {
	t.Helper()
	if err := WriteManifest(dir, manifest); err != nil {
		t.Fatal(err)
	}
}

func withCFEndpoint(t *testing.T, url string) {
	t.Helper()
	old := CurseForgeAPI
	CurseForgeAPI = url
	t.Cleanup(func() { CurseForgeAPI = old })
}

func withGitHubEndpoint(t *testing.T, url string) {
	t.Helper()
	old := GitHubEndpoint
	GitHubEndpoint = url
	t.Cleanup(func() { GitHubEndpoint = old })
}

// Ensure the manifest file is not picked up as addon content by the scanner's
// idea of files, and that it lives where we expect.
func TestManifestPath(t *testing.T) {
	dir := t.TempDir()
	if err := WriteManifest(dir, Manifest{Source: "github", Slug: "a/b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".cure.json")); err != nil {
		t.Fatal(err)
	}
}

// newCFServer fakes the keyless CurseForge API shape used by the client:
// /mods/search?slug= for the project, /mods/<id>/files for its files.
func newCFServer(t *testing.T, latestFileID int, latestVersion string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Query().Get("slug")
		if slug == "" {
			// Search results are empty in these tests.
			_, _ = w.Write([]byte(`{"data": []}`))
			return
		}
		_, _ = w.Write([]byte(`{"data": [{
			"id": 1, "name": "Some", "slug": "` + slug + `",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/` + slug + `"},
			"logo": {"thumbnailUrl": "https://media.forgecdn.net/x.png"}
		}]}`))
	})

	mux.HandleFunc("/mods/1/files", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data": [{
			"id": ` + itoa(latestFileID) + `, "displayName": "` + latestVersion + `",
			"fileName": "Some.zip", "releaseType": 1,
			"fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"]
		}]}`))
	})

	return httptest.NewServer(mux)
}

func itoa(i int) string {
	return strconv.Itoa(i)
}

func TestCheckForUpdateCurseForgeFlavor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mods/search":
			_, _ = w.Write([]byte(`{"data": [{"id": 1, "name": "Some", "slug": "some-slug",
				"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/some-slug"}}]}`))
		case "/mods/1/files":
			// Newest is Retail-only; the Forever files are older.
			_, _ = w.Write([]byte(`{"data": [
				{"id": 300, "displayName": "3.0.0", "fileName": "Some-3.0.0.zip", "releaseType": 1,
				 "fileDate": "2026-03-01T00:00:00Z", "gameVersions": ["12.1.7"]},
				{"id": 200, "displayName": "2.0.0", "fileName": "Some-2.0.0.zip", "releaseType": 1,
				 "fileDate": "2026-02-01T00:00:00Z", "gameVersions": ["1.60.1"]},
				{"id": 100, "displayName": "1.0.0", "fileName": "Some-1.0.0.zip", "releaseType": 1,
				 "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"]}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	dir := t.TempDir()
	writeTestManifest(t, dir, Manifest{Source: "curseforge", Slug: "some-slug", FileID: 100, Version: "1.0.0"})

	// The Forever update is newer than the installed file, even though the
	// overall newest file targets Retail.
	info, err := CheckForUpdate(context.Background(), "Some", dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.LatestVersion != "2.0.0" {
		t.Errorf("forever info = %+v", info)
	}

	// A flavor the project has no files for is simply not an update.
	info, err = CheckForUpdate(context.Background(), "Some", dir, "5.5.4")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available || info.LatestVersion != "" {
		t.Errorf("mists info = %+v", info)
	}
}
