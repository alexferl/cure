package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/alexferl/cure/internal/updater"
)

// UpdateState is the frontend view of Cure's own update status.
type UpdateState struct {
	// CurrentVersion is the running Cure version.
	CurrentVersion string `json:"currentVersion"`
	// LatestVersion is the newest published release, when one is known.
	LatestVersion string `json:"latestVersion"`
	// LatestName and LatestURL describe that release for the changelog panel.
	LatestName string `json:"latestName"`
	LatestURL  string `json:"latestUrl"`
	// Notes is the release body, the closest thing to a changelog the release
	// publishes.
	Notes       string `json:"notes"`
	PublishedAt string `json:"publishedAt"`
	Prerelease  bool   `json:"prerelease"`
	// UpdateAvailable is true when LatestVersion is newer than CurrentVersion.
	UpdateAvailable bool `json:"updateAvailable"`
	// DownloadSize is the installer size in bytes, when GitHub reports it.
	DownloadSize int64 `json:"downloadSize"`
	// CheckedAt is when the last successful check ran (RFC 3339, UTC).
	CheckedAt string `json:"checkedAt"`
	// DryRun reports that installs stop after verification instead of
	// replacing the running app, so the UI can say so.
	DryRun bool `json:"dryRun"`
	// Error reports the last check failure; LatestVersion still shows the
	// last known release so an offline machine keeps its update badge.
	Error string `json:"error"`
}

// appUpdateNotified is persisted next to settings so each release notifies
// once, even across launches.
type appUpdateNotified struct {
	Version string `json:"version"`
}

func appUpdatePath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "app-update.json")
}

func loadNotifiedVersion() string {
	path := appUpdatePath()
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var state appUpdateNotified
	if err := json.Unmarshal(data, &state); err != nil {
		return ""
	}
	return state.Version
}

func saveNotifiedVersion(version string) {
	path := appUpdatePath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(appUpdateNotified{Version: version}, "", "  ")
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-app-update-*")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	_ = os.Rename(tmp.Name(), path)
}

// newAppUpdater is a seam so tests can replace the GitHub client. The app
// owns one Updater per process, so checks share the last known release.
var newAppUpdater = updater.New

// notifyRecorder is the single point desktop notifications pass through, so
// tests can observe them without a notification service.
var notifyRecorder = func(a *App, title, body string) {
	a.notify(title, body)
}

// appUpdater returns this process's updater, creating it on first use.
func (a *App) appUpdater() *updater.Updater {
	a.updateMu.Lock()
	defer a.updateMu.Unlock()
	if a.updater == nil {
		a.updater = newAppUpdater(Version)
	}
	return a.updater
}

// emitAppUpdate tells an open frontend that the update state changed. The
// tray and the periodic check can both produce it; Settings follows along.
func emitAppUpdate(state UpdateState) {
	app := application.Get()
	if app == nil {
		return
	}
	app.Event.Emit("cure:app-update", state)
}

// GetAppUpdate reports the last known update status without contacting
// GitHub. The frontend combines it with its periodic checks.
func (a *App) GetAppUpdate() UpdateState {
	state := UpdateState{CurrentVersion: Version}
	latest, checkedAt, err := a.appUpdater().Latest()
	if latest != nil {
		state.LatestVersion = latest.Version
		state.LatestName = latest.Name
		state.LatestURL = latest.URL
		state.Notes = truncateUpdatePreview(latest.Notes)
		state.PublishedAt = latest.PublishedAt
		state.Prerelease = latest.Prerelease
		state.DownloadSize = latest.DownloadSize
	}
	if err != nil {
		state.Error = err.Error()
	}
	if !checkedAt.IsZero() {
		state.CheckedAt = checkedAt.Format(time.RFC3339)
	}
	state.UpdateAvailable = latest != nil && updater.CompareVersions(latest.Version, Version) > 0
	state.DryRun = updater.DryRun
	return state
}

// CheckAppUpdate queries GitHub for the newest Cure release and notifies
// once per version. It does nothing for development builds, whose version is
// not comparable with release tags.
func (a *App) CheckAppUpdate() (UpdateState, error) {
	if Version == "dev" {
		return UpdateState{CurrentVersion: Version}, nil
	}
	release, err := a.appUpdater().Check(a.currentContext())
	// ErrNoAsset still carries the release, so the changelog stays visible on
	// platforms the newest release does not target.
	if err != nil && !errors.Is(err, updater.ErrNoAsset) {
		return a.GetAppUpdate(), err
	}
	if release.DownloadURL != "" && updater.IsNewer(Version, release.Version) &&
		loadNotifiedVersion() != release.Version {
		saveNotifiedVersion(release.Version)
		body := fmt.Sprintf("Cure %s is available. Open Settings to update.", release.Version)
		if release.Name != "" {
			body = fmt.Sprintf("%s. Open Settings to update.", release.Name)
		}
		notifyRecorder(a, "Cure update available", body)
	}
	state := a.GetAppUpdate()
	emitAppUpdate(state)
	return state, nil
}

// InstallAppUpdate downloads, verifies, and starts the installer for the
// newest release. The platform installer replaces Cure in place; the player
// confirms the final step there.
func (a *App) InstallAppUpdate() error {
	// Use the last known release: a failed re-check must not block an
	// install the player explicitly asked for.
	release, _, _ := a.appUpdater().Latest()
	if release == nil {
		return errUpdateCheckFailed
	}
	if !updater.IsNewer(Version, release.Version) {
		return errNoAppUpdate
	}

	if !a.updating.TryLock() {
		return errUpdateInProgress
	}
	defer a.updating.Unlock()

	return a.appUpdater().Install(a.currentContext(), *release)
}

var (
	errUpdateCheckFailed = errors.New("no Cure release has been checked yet")
	errNoAppUpdate       = errors.New("cure is already up to date")
	errUpdateInProgress  = errors.New("a Cure update is already being installed")
)
