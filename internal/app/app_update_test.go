package app

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/updater"
)

// withAppUpdateServer points the updater at a fake GitHub releases listing
// for version with a darwin installer asset.
func withAppUpdateServer(t *testing.T, version string) {
	t.Helper()
	var srvURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/alexferl/cure/releases":
			fmt.Fprintf(w, `[{"tag_name":"v%s","name":"Cure %s","html_url":"https://example.test",
				"body":"Release notes","published_at":"2026-12-01T00:00:00Z",
				"assets":[{"name":"Cure-%s.dmg","browser_download_url":%q,"size":42}]}]`,
				version, version, version, srvURL+"/Cure-"+version+".dmg")
		case "/Cure-" + version + ".dmg":
			_, _ = w.Write([]byte("installer"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	srvURL = server.URL

	old := updater.GitHubAPI
	updater.GitHubAPI = server.URL
	t.Cleanup(func() { updater.GitHubAPI = old })
}

func TestCheckAppUpdateReportsNewerRelease(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	withAppUpdateServer(t, "9.9.9")

	oldVersion := Version
	Version = "0.1.0"
	t.Cleanup(func() { Version = oldVersion })

	var notified string
	app := &App{notifier: nil}
	oldNotify := notifyRecorder
	notifyRecorder = func(_ *App, title, body string) { notified = title + "|" + body }
	t.Cleanup(func() { notifyRecorder = oldNotify })

	state, err := app.CheckAppUpdate()
	if err != nil {
		t.Fatal(err)
	}
	if !state.UpdateAvailable {
		t.Errorf("state = %+v, want an available update", state)
	}
	if state.LatestVersion != "9.9.9" || state.LatestName != "Cure 9.9.9" {
		t.Errorf("state = %+v", state)
	}
	if state.Notes != "Release notes" || state.DownloadSize != 42 || state.CheckedAt == "" {
		t.Errorf("state = %+v", state)
	}
	if notified != "Cure update available|Cure 9.9.9. Open Settings to update." {
		t.Fatalf("notification = %q", notified)
	}
	if loadNotifiedVersion() != "9.9.9" {
		t.Errorf("notified version = %q", loadNotifiedVersion())
	}

	// A second check does not notify again.
	notified = ""
	if _, err := app.CheckAppUpdate(); err != nil {
		t.Fatal(err)
	}
	if notified != "" {
		t.Errorf("notification = %q, want none", notified)
	}

	// Once the new version is running there is nothing left to install.
	Version = "9.9.9"
	state = app.GetAppUpdate()
	if state.UpdateAvailable {
		t.Errorf("state = %+v, want up to date", state)
	}
}

func TestInstallAppUpdateRequiresCheck(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	oldVersion := Version
	Version = "0.1.0"
	t.Cleanup(func() { Version = oldVersion })

	if err := (&App{}).InstallAppUpdate(); !errors.Is(err, errUpdateCheckFailed) {
		t.Errorf("err = %v, want update-check-failed", err)
	}
}

func TestInstallAppUpdateRunsInstaller(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	withAppUpdateServer(t, "9.9.9")

	oldVersion := Version
	Version = "0.1.0"
	t.Cleanup(func() { Version = oldVersion })

	oldUpdater := newAppUpdater
	newAppUpdater = func(current string) *updater.Updater {
		u := updater.New(current)
		u.Client().Platform = "darwin"
		return u
	}
	t.Cleanup(func() { newAppUpdater = oldUpdater })

	var installed string
	oldInstaller := updater.Installer
	updater.Installer = func(path string) error {
		installed = path
		return nil
	}
	t.Cleanup(func() { updater.Installer = oldInstaller })

	app := &App{}
	if _, err := app.CheckAppUpdate(); err != nil {
		t.Fatal(err)
	}
	if err := app.InstallAppUpdate(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(installed)) })

	if filepath.Base(installed) != "Cure-9.9.9.dmg" {
		t.Errorf("installed = %q", installed)
	}
	data, err := os.ReadFile(installed)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "installer" {
		t.Errorf("installer contents = %q", data)
	}
}

func TestInstallAppUpdateNoNewerRelease(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	withAppUpdateServer(t, "0.1.0")

	oldVersion := Version
	Version = "0.1.0"
	t.Cleanup(func() { Version = oldVersion })

	oldUpdater := newAppUpdater
	newAppUpdater = func(current string) *updater.Updater {
		u := updater.New(current)
		u.Client().Platform = "darwin"
		return u
	}
	t.Cleanup(func() { newAppUpdater = oldUpdater })

	app := &App{}
	if _, err := app.CheckAppUpdate(); err != nil {
		t.Fatal(err)
	}
	if err := app.InstallAppUpdate(); !errors.Is(err, errNoAppUpdate) {
		t.Errorf("err = %v, want no-app-update", err)
	}
}

func TestAppUpdateNotesAreTruncated(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	oldVersion := Version
	Version = "0.1.0"
	t.Cleanup(func() { Version = oldVersion })

	// The release body is user-generated; a huge changelog must not be sent
	// through the bindings verbatim.
	body := strings.Repeat("x", 50000)
	var srvURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/alexferl/cure/releases":
			fmt.Fprintf(w, `[{"tag_name":"v9.9.9","body":%q,"assets":[{"name":"Cure-9.9.9.dmg","browser_download_url":%q}]}]`,
				body, srvURL+"/Cure-9.9.9.dmg")
		case "/Cure-9.9.9.dmg":
			_, _ = w.Write([]byte("installer"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	srvURL = server.URL

	old := updater.GitHubAPI
	updater.GitHubAPI = server.URL
	t.Cleanup(func() { updater.GitHubAPI = old })

	oldUpdater := newAppUpdater
	newAppUpdater = func(current string) *updater.Updater {
		u := updater.New(current)
		u.Client().Platform = "darwin"
		return u
	}
	t.Cleanup(func() { newAppUpdater = oldUpdater })

	state, err := (&App{}).CheckAppUpdate()
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Notes) > 64*1024 {
		t.Errorf("notes length = %d", len(state.Notes))
	}
}
