//go:build devcmd

// Package devcmd adds a `cure dev` command for exercising the update flow
// locally. It is excluded from released builds and is compiled only with
// -tags devcmd.
package devcmd

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/alexferl/cure/internal/updater"
)

// Usage returns the help text appended to `cure help` in development builds.
func Usage() string {
	return `
Development (only when built with -tags devcmd):
  cure dev update-check    Run the whole update flow against a local stand-in
`
}

// Run handles the dev commands. handled reports whether args named one.
func Run(args []string, stdout, stderr io.Writer) (handled bool, code int) {
	if len(args) == 0 || args[0] != "dev" {
		return false, 0
	}
	if handled, code := e2eCommand(args, stdout, stderr); handled {
		return true, code
	}
	switch {
	case len(args) > 1 && args[1] == "update-check":
		return true, runUpdateCheck(stdout, stderr)
	case len(args) > 1 && (args[1] == "help" || args[1] == "--help" || args[1] == "-h"):
		fmt.Fprint(stdout, Usage())
		return true, 0
	default:
		fmt.Fprint(stderr, "Usage: cure dev update-check\n")
		return true, 2
	}
}

// runUpdateCheck stands up a fake GitHub release server and drives the real
// updater through check, availability, download, checksum verification, and
// install. The install step logs the path instead of opening anything. Nothing
// here touches the network or the developer's addons.
func runUpdateCheck(stdout, stderr io.Writer) int {
	version := strings.TrimSpace(os.Getenv("CURE_DEV_RELEASE_VERSION"))
	if version == "" {
		version = "9.9.9"
	}

	server := httptest.NewServer(fakeRelease(version))
	defer server.Close()

	oldAPI, oldDryRun := updater.GitHubAPI, updater.DryRun
	updater.GitHubAPI = server.URL
	updater.DryRun = true
	defer func() {
		updater.GitHubAPI = oldAPI
		updater.DryRun = oldDryRun
	}()

	current := "0.0.1"
	client := updater.NewClient(current)

	fmt.Fprintf(stdout, "Checking %s for releases newer than %s via %s\n", updater.Repo, current, server.URL)
	release, err := client.Latest(context.Background())
	if err != nil {
		fmt.Fprintf(stderr, "latest: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Found Cure %s\n", release.Version)
	if !updater.IsNewer(current, release.Version) {
		fmt.Fprintln(stdout, "Up to date.")
		return 0
	}
	fmt.Fprintf(stdout, "Update available: %s -> %s\n", current, release.Version)
	fmt.Fprintf(stdout, "Changelog:\n%s\n", release.Notes)

	path, err := client.Download(context.Background(), release)
	if err != nil {
		fmt.Fprintf(stderr, "download: %v\n", err)
		return 1
	}
	defer os.RemoveAll(filepath.Dir(path))
	fmt.Fprintf(stdout, "Installer downloaded and checksum verified: %s\n", path)

	// The install step replaces the running .app bundle, so it only makes
	// sense when this binary is inside one. buildDevBundle stages a throwaway
	// bundle around a copy of the running executable for that purpose.
	sandbox, err := buildDevBundle()
	if err != nil {
		fmt.Fprintf(stderr, "stage app bundle: %v\n", err)
		return 1
	}
	defer os.RemoveAll(sandbox)

	staged, err := updater.BundleAt(os.Args[0])
	if err != nil {
		fmt.Fprintf(stderr, "resolve bundle: %v\n", err)
		return 1
	}
	if staged != "" {
		fmt.Fprintf(stdout, "Install would replace %s\n", staged)
	}
	if err := updater.Installer(path); err != nil {
		fmt.Fprintf(stderr, "install: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "Install step completed (dry run).")
	return 0
}

// buildDevBundle arranges for this executable to live inside a throwaway
// .app bundle, so the install step's bundle lookup succeeds. It returns the
// temporary root to remove, and rewrites os.Args[0] to point at the copy.
func buildDevBundle() (string, error) {
	if runtime.GOOS != "darwin" {
		// The Windows and fallback paths never look for a bundle.
		return "", nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	if found, _ := updater.BundleAt(exe); found != "" {
		// Already running from a bundle (a packaged build).
		return "", nil
	}

	root, err := os.MkdirTemp("", "cure-dev-bundle-*")
	if err != nil {
		return "", err
	}
	app := filepath.Join(root, "Cure.app")
	if err := os.MkdirAll(filepath.Join(app, "Contents", "MacOS"), 0o755); err != nil {
		return "", err
	}
	copied := filepath.Join(app, "Contents", "MacOS", "cure")
	if err := updater.CopyFile(exe, copied, 0o755); err != nil {
		return "", err
	}
	// BundleAt reads os.Args[0], which is the staged path from here on.
	os.Args[0] = copied
	return root, nil
}

// fakeRelease serves a GitHub-style releases listing plus the installer asset
// it names, with a matching SHA256SUMS.txt.
func fakeRelease(version string) http.Handler {
	name := "Cure-" + version + ".dmg"
	if runtime.GOOS == "windows" {
		name = "cure-" + version + "-amd64-installer.exe"
	}
	installer := []byte("cure dev installer\n")
	sum := fmt.Sprintf("%x  %s\n", sha256.Sum256(installer), name)

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/"+updater.Repo+"/releases", func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host
		release := map[string]any{
			"tag_name":     "v" + version,
			"name":         "Cure " + version,
			"body":         "Fake release notes",
			"draft":        false,
			"prerelease":   false,
			"html_url":     "https://example.test/releases",
			"published_at": "2026-12-05T00:00:00Z",
			"assets": []map[string]any{
				{"name": name, "browser_download_url": base + "/assets/" + name, "size": len(installer)},
				{"name": "SHA256SUMS.txt", "browser_download_url": base + "/assets/SHA256SUMS.txt"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]any{release})
	})
	mux.HandleFunc("/assets/"+name, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(installer)
	})
	mux.HandleFunc("/assets/SHA256SUMS.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, sum)
	})
	return mux
}

// e2eCommand runs the end-to-end swap test. It is inert unless the devcmd
// package is compiled with the e2eswap tag, which replaces it (see e2e.go).
var e2eCommand = func(args []string, stdout, stderr io.Writer) (bool, int) {
	return false, 0
}
