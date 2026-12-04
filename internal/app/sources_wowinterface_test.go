package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
)

func TestInstallWoWInterface(t *testing.T) {
	archive := addonZip(t, "LoginGlue")
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/downloads/info25941.html":
			_, _ = fmt.Fprint(w, `<html><body>
				<h1>Login Glue</h1>
				<div id="version">Version: 3.2.4</div>
				<div id="author"><a href="/x"><b>Eltreum</b></a></div>
				<div class="postmessage"><p>Changes the login screen.</p></div>
				<table><tr><td class="alt1 titletext">Compatibility:</td><td class="alt1"><div>Midnight Patch (12.0.7)</div></td></tr></table>
			</body></html>`)
		case "/downloads/landing.php":
			if r.URL.Query().Get("fileid") != "25941" {
				http.NotFound(w, r)
				return
			}
			_, _ = fmt.Fprintf(w, `<a href="%s/downloads/file25941/1-login.zip">Download</a>`, server.URL)
		case "/downloads/file25941/1-login.zip":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withWoWInterfaceEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	result, err := app.InstallWoWInterface("25941")
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != "1.0" || result.Source != "wowinterface:25941" {
		t.Errorf("result = %+v", result)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(app.install.AddOnsPath, "LoginGlue"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != catalog.SourceWoWInterface || manifest.Slug != "25941" {
		t.Errorf("manifest = %+v", manifest)
	}
}

func TestInstallWoWInterfaceRejectsOtherFlavor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/info25941.html" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<html><body><h1>Login Glue</h1>
			<table><tr><td class="alt1 titletext">Compatibility:</td><td class="alt1"><div>Midnight Patch (12.0.7)</div></td></tr></table>
		</body></html>`)
	}))
	defer server.Close()
	withWoWInterfaceEndpoint(t, server.URL)

	app := newSourceTestApp(t, "11509")
	_, err := app.InstallWoWInterface("25941")
	if err == nil {
		t.Fatal("expected an incompatible-flavor error")
	}
}

func TestPreviewUpdateWoWInterface(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/info25941.html" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<html><body><h1>Login Glue</h1>
			<div id="version">Version: 3.2.4</div>
			<div id="size">(2MB)</div>
			<div class="boxtab-section-hide" id="changelog_t"><div class="postmessage">New glues</div></div>
		</body></html>`)
	}))
	defer server.Close()
	withWoWInterfaceEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	dir := filepath.Join(app.install.AddOnsPath, "LoginGlue")
	writeAddonTOC(t, app.install.AddOnsPath, "LoginGlue", "## Interface: 120007\n## Title: Login Glue\n## Version: 1.0\n")
	if err := catalog.WriteManifest(dir, catalog.Manifest{
		Source: catalog.SourceWoWInterface, Slug: "25941", ReleaseID: "3.2.3", Version: "1.0", Interface: "120007",
	}); err != nil {
		t.Fatal(err)
	}

	preview, err := app.PreviewUpdate("LoginGlue")
	if err != nil {
		t.Fatal(err)
	}
	if !preview.Available || preview.LatestVersion != "3.2.4" ||
		preview.Changelog != "New glues" || preview.DownloadSize != 2<<20 {
		t.Errorf("preview = %+v", preview)
	}
}

func TestCheckUpdatesWoWInterface(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/info25941.html" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<html><body><h1>Login Glue</h1>
			<div id="version">Version: 3.2.4</div>
		</body></html>`)
	}))
	defer server.Close()
	withWoWInterfaceEndpoint(t, server.URL)

	app := newSourceTestApp(t, "120007")
	dir := filepath.Join(app.install.AddOnsPath, "LoginGlue")
	writeAddonTOC(t, app.install.AddOnsPath, "LoginGlue", "## Interface: 120007\n## Title: Login Glue\n## Version: 3.2.3\n")
	if err := catalog.WriteManifest(dir, catalog.Manifest{
		Source: catalog.SourceWoWInterface, Slug: "25941", Version: "3.2.3", Interface: "120007",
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
	if !update.Available || update.LatestVersion != "3.2.4" || update.Source != catalog.SourceWoWInterface {
		t.Errorf("update = %+v", update)
	}
}
