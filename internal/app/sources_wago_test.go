package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
)

func TestInstallWago(t *testing.T) {
	archive := addonZip(t, "WeakAuras")
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/addons/weakauras":
			_, _ = fmt.Fprintf(w, `<script data-page="app" type="application/json">%s</script>`, `{
				"props": {
					"description": "<p>WeakAuras</p>",
					"addon": {"display_name": "WeakAuras", "slug": "weakauras",
						"categories": [{"display_name": "Miscellaneous"}]},
					"metadata": {"owner": "Stanzilla", "recent_releases": {
						"retail": {"label": "5.21.1", "changelog": "Notes",
							"download_link": "`+server.URL+`/download/RETAIL",
							"supported_retail_patches": ["12.0.7"]}
					}}
				}
			}`)
		case "/download/RETAIL":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withWagoEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	result, err := app.InstallWago("weakauras")
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != "1.0" || result.Source != "wago:weakauras" {
		t.Errorf("result = %+v", result)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(app.install.AddOnsPath, "WeakAuras"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != catalog.SourceWago || manifest.ReleaseID != "RETAIL" {
		t.Errorf("manifest = %+v", manifest)
	}
	if manifest.Channel != "stable" || manifest.Version != "1.0" {
		t.Errorf("manifest = %+v", manifest)
	}
}

func TestPreviewUpdateWago(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/addons/weakauras" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<script data-page="app" type="application/json">{
			"props": {
				"addon": {"display_name": "WeakAuras", "slug": "weakauras"},
				"metadata": {"owner": "Stanzilla", "recent_releases": {
					"retail": {"label": "2.0", "changelog": "Big changes",
						"download_link": "https://example.com/download/NEW",
						"supported_retail_patches": ["12.0.7"]}
				}}
			}
		}</script>`)
	}))
	defer server.Close()
	withWagoEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	dir := filepath.Join(app.install.AddOnsPath, "WeakAuras")
	writeAddonTOC(t, app.install.AddOnsPath, "WeakAuras", "## Interface: 120007\n## Title: WeakAuras\n## Version: 1.0\n")
	if err := catalog.WriteManifest(dir, catalog.Manifest{
		Source: catalog.SourceWago, Slug: "weakauras", ReleaseID: "OLD", Version: "1.0", Interface: "120007",
	}); err != nil {
		t.Fatal(err)
	}

	preview, err := app.PreviewUpdate("WeakAuras")
	if err != nil {
		t.Fatal(err)
	}
	if !preview.Available || preview.LatestVersion != "2.0" || preview.Changelog != "Big changes" {
		t.Errorf("preview = %+v", preview)
	}
}

func TestQueueWagoInstallWhileGameRunning(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	archive := addonZip(t, "WeakAuras")
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/addons/weakauras":
			_, _ = fmt.Fprintf(w, `<script data-page="app" type="application/json">%s</script>`, `{
				"props": {
					"addon": {"display_name": "WeakAuras", "slug": "weakauras"},
					"metadata": {"owner": "Stanzilla", "recent_releases": {
						"retail": {"label": "5.21.1", "download_link": "`+server.URL+`/download/WEAK",
							"supported_retail_patches": ["12.0.7"]}
					}}
				}
			}`)
		case "/download/WEAK":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withWagoEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	old := isGameRunning
	t.Cleanup(func() { isGameRunning = old })
	isGameRunning = func() bool { return true }

	result, err := app.InstallWago("weakauras")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Queued {
		t.Errorf("result = %+v", result)
	}
	queue, err := app.ListQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) != 1 || queue[0].Kind != catalog.SourceWago ||
		queue[0].ReleaseID != "WEAK" || queue[0].Channel != "stable" {
		t.Fatalf("queue = %+v", queue)
	}

	isGameRunning = func() bool { return false }
	applied, err := app.ApplyQueuedChanges()
	if err != nil {
		t.Fatal(err)
	}
	if applied.Applied != 1 || len(applied.Failed) != 0 {
		t.Errorf("applied = %+v", applied)
	}
	if _, err := os.Stat(filepath.Join(app.install.AddOnsPath, "WeakAuras")); err != nil {
		t.Errorf("addon was not installed: %v", err)
	}
}

func TestCheckUpdatesDeduplicatesMultiFolderAddons(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/addons/weakauras" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<script data-page="app" type="application/json">{
			"props": {
				"addon": {"display_name": "WeakAuras", "slug": "weakauras"},
				"metadata": {"owner": "Stanzilla", "recent_releases": {
					"retail": {"label": "2.0", "download_link": "https://example.com/download/NEW",
						"supported_retail_patches": ["12.0.7"]}
				}}
			}
		}</script>`)
	}))
	defer server.Close()
	withWagoEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	for _, folder := range []string{"WeakAuras", "WeakAurasOptions"} {
		writeAddonTOC(t, app.install.AddOnsPath, folder,
			"## Interface: 120007\n## Title: "+folder+"\n## Version: 1.0\n")
		if err := catalog.WriteManifest(filepath.Join(app.install.AddOnsPath, folder), catalog.Manifest{
			Source: catalog.SourceWago, Slug: "weakauras", ReleaseID: "OLD", Version: "1.0", Interface: "120007",
		}); err != nil {
			t.Fatal(err)
		}
	}

	updates, err := app.CheckUpdates()
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 {
		t.Fatalf("updates = %+v, want one entry per package", updates)
	}
	if updates[0].Folder != "WeakAuras" || !updates[0].Available {
		t.Errorf("update = %+v", updates[0])
	}
}

func TestCheckUpdatesWago(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/addons/weakauras" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<script data-page="app" type="application/json">{
			"props": {
				"addon": {"display_name": "WeakAuras", "slug": "weakauras"},
				"metadata": {"owner": "Stanzilla", "recent_releases": {
					"retail": {"label": "2.0", "download_link": "https://example.com/download/NEW",
						"supported_retail_patches": ["12.0.7"]}
				}}
			}
		}</script>`)
	}))
	defer server.Close()
	withWagoEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	dir := filepath.Join(app.install.AddOnsPath, "WeakAuras")
	writeAddonTOC(t, app.install.AddOnsPath, "WeakAuras", "## Interface: 120007\n## Title: WeakAuras\n## Version: 1.0\n")
	if err := catalog.WriteManifest(dir, catalog.Manifest{
		Source: catalog.SourceWago, Slug: "weakauras", ReleaseID: "OLD", Version: "1.0", Interface: "120007",
	}); err != nil {
		t.Fatal(err)
	}

	updates, err := app.CheckUpdates()
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 {
		t.Fatalf("updates = %+v", updates)
	}
	update := updates[0]
	if !update.Available || update.LatestVersion != "2.0" || update.Source != catalog.SourceWago {
		t.Errorf("update = %+v", update)
	}
}
