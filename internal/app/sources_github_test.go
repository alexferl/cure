package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
)

func TestInstallGitHubTag(t *testing.T) {
	var archive []byte
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/owner/repo/releases/tags/v2.0.0-beta.1":
			_, _ = fmt.Fprintf(w, `{
				"tag_name": "v2.0.0-beta.1",
				"name": "Beta",
				"prerelease": true,
				"assets": [{"name": "repo.zip", "browser_download_url": %q, "size": 123}]
			}`, server.URL+"/repo.zip")
		case "/repo.zip":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withGitHubEndpoint(t, server.URL)
	archive = addonZip(t, "RepoAddon")

	app := newSourceTestApp(t, "120007")
	result, err := app.InstallGitHubTag("owner/repo", "v2.0.0-beta.1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != "1.0" {
		t.Errorf("result = %+v", result)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(app.install.AddOnsPath, "RepoAddon"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != catalog.SourceGitHub || manifest.Tag != "v2.0.0-beta.1" {
		t.Errorf("manifest = %+v", manifest)
	}
}

func TestInstallGitHubFallsBackToPrerelease(t *testing.T) {
	archive := addonZip(t, "PreAddon")
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/owner/repo/releases/latest":
			http.NotFound(w, r)
		case "/repos/owner/repo/releases":
			_, _ = fmt.Fprintf(w, `[{
				"tag_name": "v1.0.0-beta.1",
				"prerelease": true,
				"assets": [{"name": "pre.zip", "browser_download_url": %q}]
			}]`, server.URL+"/pre.zip")
		case "/pre.zip":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withGitHubEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	if _, err := app.InstallGitHub("owner/repo"); err != nil {
		t.Fatal(err)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(app.install.AddOnsPath, "PreAddon"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Tag != "v1.0.0-beta.1" {
		t.Errorf("manifest = %+v", manifest)
	}
}

func TestGetAddonReleasesGitHubIncludesPrereleases(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/releases" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `[
			{"tag_name": "v3.0.0-beta", "prerelease": true,
			 "assets": [{"name": "beta.zip", "browser_download_url": "https://example.com/beta.zip", "size": 10}]},
			{"tag_name": "v2.0.0",
			 "assets": [{"name": "stable.zip", "browser_download_url": "https://example.com/stable.zip", "size": 20}]}
		]`)
	}))
	defer server.Close()
	withGitHubEndpoint(t, server.URL)

	releases, err := (&App{}).GetAddonReleases(catalog.SourceGitHub, "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if len(releases) != 2 {
		t.Fatalf("releases = %+v", releases)
	}
	if releases[0].ID != "v3.0.0-beta" || !releases[0].Prerelease || releases[0].Channel != "prerelease" {
		t.Errorf("prerelease = %+v", releases[0])
	}
	if releases[1].ID != "v2.0.0" || releases[1].Prerelease || releases[1].Channel != "stable" {
		t.Errorf("stable = %+v", releases[1])
	}
}
