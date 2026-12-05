package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.3", "1.2.4", -1},
		{"1.2.10", "1.2.9", 1},
		{"1.2", "1.2.0", 0},
		{"v0.1.0", "0.1.0", 0},
		{"0.9.0", "0.10.0", -1},
		{"2", "1.99.99", 1},
		{"1.2.3-rc1", "1.2.3", 0},
		{"dev", "1.2.3", 0},
		{"", "1.2.3", 0},
	}
	for _, tt := range tests {
		if got := CompareVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestIsNewer(t *testing.T) {
	if !IsNewer("0.1.0", "0.2.0") {
		t.Error("0.2.0 should be newer than 0.1.0")
	}
	if IsNewer("0.2.0", "0.2.0") {
		t.Error("equal versions are not newer")
	}
	if IsNewer("0.2.0", "0.1.0") {
		t.Error("an older version is not newer")
	}
}

func TestIsInstallerFor(t *testing.T) {
	tests := []struct {
		name, platform, arch string
		want                 bool
	}{
		{"Cure-0.2.0.dmg", "darwin", "arm64", true},
		{"Cure-0.2.0.dmg", "darwin", "amd64", true},
		{"cure-0.2.0-amd64-installer.exe", "windows", "amd64", true},
		{"cure-0.2.0-amd64-installer.exe", "windows", "arm64", false},
		{"cure-0.2.0-arm64-installer.exe", "windows", "arm64", true},
		{"cure.exe", "windows", "amd64", false},
		{"SHA256SUMS.txt", "darwin", "arm64", false},
		{"Cure-0.2.0.dmg", "windows", "amd64", false},
		{"cure-0.2.0-amd64-installer.exe", "linux", "amd64", false},
	}
	for _, tt := range tests {
		if got := isInstallerFor(tt.name, tt.platform, tt.arch); got != tt.want {
			t.Errorf("isInstallerFor(%q, %q, %q) = %v, want %v", tt.name, tt.platform, tt.arch, got, tt.want)
		}
	}
}

func TestParseChecksum(t *testing.T) {
	digest := strings.Repeat("ab", 32)
	listing := "# checksums\n0123  Cure-0.1.0.dmg\n" + digest + "  *Cure-0.2.0.dmg\n"

	got, err := parseChecksum(listing, "Cure-0.2.0.dmg")
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(got) != digest {
		t.Errorf("digest = %x, want %s", got, digest)
	}

	missing, err := parseChecksum(listing, "Other.dmg")
	if err != nil || missing != nil {
		t.Errorf("missing = %x, %v; want nil, nil", missing, err)
	}
}

func TestLatestAndDownload(t *testing.T) {
	payload := "installer-bytes"
	sum := sha256.Sum256([]byte(payload))

	// The release listing needs absolute asset URLs, so bind a server first
	// and build the listing from its address.
	var srvURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/alexferl/cure/releases":
			fmt.Fprintf(w, `[
				{"tag_name":"v0.2.0","html_url":"https://github.com/alexferl/cure/releases/tag/v0.2.0",
				 "body":"Release notes","published_at":"2026-12-01T00:00:00Z",
				 "assets":[
					{"name":"Cure-0.2.0.dmg","browser_download_url":%q,"size":%d},
					{"name":"SHA256SUMS.txt","browser_download_url":%q}
				 ]}
			]`, srvURL+"/Cure-0.2.0.dmg", len(payload), srvURL+"/SHA256SUMS.txt")
		case "/Cure-0.2.0.dmg":
			_, _ = w.Write([]byte(payload))
		case "/SHA256SUMS.txt":
			fmt.Fprintf(w, "%s  Cure-0.2.0.dmg\n", hex.EncodeToString(sum[:]))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	srvURL = server.URL

	oldAPI := GitHubAPI
	GitHubAPI = server.URL
	t.Cleanup(func() { GitHubAPI = oldAPI })

	client := NewClient("0.1.0")
	client.Platform = "darwin"
	client.Arch = "arm64"
	release, err := client.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "0.2.0" || release.Tag != "v0.2.0" {
		t.Errorf("release = %+v", release)
	}
	if release.DownloadURL != srvURL+"/Cure-0.2.0.dmg" {
		t.Errorf("download URL = %q", release.DownloadURL)
	}
	if release.ChecksumsURL != srvURL+"/SHA256SUMS.txt" {
		t.Errorf("checksums URL = %q", release.ChecksumsURL)
	}

	path, err := client.Download(context.Background(), release)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(strings.TrimSuffix(path, "/Cure-0.2.0.dmg")) })
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != payload {
		t.Errorf("downloaded %q, want %q", got, payload)
	}
}

func TestDownloadChecksumMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Cure-0.2.0.dmg":
			_, _ = w.Write([]byte("tampered"))
		case "/SHA256SUMS.txt":
			_, _ = w.Write([]byte(strings.Repeat("00", 32) + "  Cure-0.2.0.dmg\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient("0.1.0")
	release := Release{
		Version:      "0.2.0",
		DownloadURL:  server.URL + "/Cure-0.2.0.dmg",
		ChecksumsURL: server.URL + "/SHA256SUMS.txt",
	}
	if _, err := client.Download(context.Background(), release); !errors.Is(err, ErrChecksumMismatch) {
		t.Errorf("err = %v, want checksum mismatch", err)
	}
}

func TestLatestWithoutInstaller(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"tag_name":"v0.2.0","assets":[{"name":"source.tar.gz"}]}]`))
	}))
	t.Cleanup(server.Close)

	oldAPI := GitHubAPI
	GitHubAPI = server.URL
	t.Cleanup(func() { GitHubAPI = oldAPI })

	client := NewClient("0.1.0")
	client.Platform = "windows"
	client.Arch = "amd64"
	if _, err := client.Latest(context.Background()); !errors.Is(err, ErrNoAsset) {
		t.Errorf("err = %v, want no-asset", err)
	}
}

func TestUpdaterCachesLastRelease(t *testing.T) {
	oldAPI := GitHubAPI
	t.Cleanup(func() { GitHubAPI = oldAPI })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"tag_name":"v0.2.0","assets":[
			{"name":"Cure-0.2.0.dmg","browser_download_url":"https://example.com/Cure-0.2.0.dmg"}
		]}]`))
	}))
	t.Cleanup(server.Close)
	GitHubAPI = server.URL

	updater := New("0.1.0")
	updater.client.Platform = "darwin"

	release, err := updater.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "0.2.0" {
		t.Errorf("release = %+v", release)
	}
	if !updater.Available("0.1.0") {
		t.Error("0.2.0 should be available for 0.1.0")
	}
	if updater.Available("0.2.0") {
		t.Error("0.2.0 should not be available for 0.2.0")
	}

	// A later failure keeps the last known release.
	server.Close()
	if _, err := updater.Check(context.Background()); err == nil {
		t.Error("expected the closed server to report an error")
	}
	latest, _, err := updater.Latest()
	if err == nil {
		t.Error("expected the failed check to be reported")
	}
	if latest == nil || latest.Version != "0.2.0" {
		t.Errorf("cached latest = %+v", latest)
	}
}
