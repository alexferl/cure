package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestInstallCurseForgeInstallsDependencies(t *testing.T) {
	server := newDependencyServer(t, []string{"1.60.1"})
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	app := newDependencyTestApp(t)
	result, err := app.InstallCurseForge("parent", "", "")
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Dependencies) != 1 {
		t.Fatalf("dependencies = %+v", result.Dependencies)
	}
	dependency := result.Dependencies[0]
	if dependency.Folder != "Dep" || dependency.Slug != "dep" || dependency.Title != "Dep" {
		t.Errorf("dependency = %+v", dependency)
	}
	if len(result.MissingDependencies) != 0 {
		t.Errorf("missing = %v", result.MissingDependencies)
	}

	depDir := filepath.Join(app.install.AddOnsPath, "Dep")
	manifest, err := catalog.ReadManifest(depDir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != "curseforge" || manifest.ProjectID != 2 || manifest.Slug != "dep" {
		t.Errorf("dependency manifest = %+v", manifest)
	}

	// Installing the parent again must not reinstall an existing dependency.
	result, err = app.InstallCurseForge("parent", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Dependencies) != 0 {
		t.Errorf("dependency was reinstalled: %+v", result.Dependencies)
	}
}

func TestInstallCurseForgeMissingDependency(t *testing.T) {
	// The dependency only publishes files for another flavor.
	server := newDependencyServer(t, []string{"5.5.4"})
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	app := newDependencyTestApp(t)
	result, err := app.InstallCurseForge("parent", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Dependencies) != 0 {
		t.Errorf("dependencies = %+v", result.Dependencies)
	}
	if len(result.MissingDependencies) != 1 || result.MissingDependencies[0] != "Dep" {
		t.Errorf("missing = %v", result.MissingDependencies)
	}
	if _, err := os.Stat(filepath.Join(app.install.AddOnsPath, "Dep")); !os.IsNotExist(err) {
		t.Errorf("dependency folder should not exist: %v", err)
	}
}

func TestListAddonsMissingDependencies(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "Parent", "## Interface: 16001\n## Title: Parent\n## Dependencies: Dep, Bundled, Absent\n")
	writeAddonTOC(t, addons, "Dep", "## Interface: 16001\n## Title: Dep\n")
	if err := os.MkdirAll(filepath.Join(addons, "Parent", "Libs", "Bundled"), 0o755); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}
	list, err := app.ListAddons("")
	if err != nil {
		t.Fatal(err)
	}

	var parent *AddonView
	for i := range list.Addons {
		if list.Addons[i].Folder == "Parent" {
			parent = &list.Addons[i]
		}
	}
	if parent == nil {
		t.Fatal("Parent not listed")
	}
	if len(parent.MissingDependencies) != 1 || parent.MissingDependencies[0] != "Absent" {
		t.Errorf("missing = %v", parent.MissingDependencies)
	}
}

func newDependencyTestApp(t *testing.T) *App {
	t.Helper()
	addons := filepath.Join(t.TempDir(), "_forever_", "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	return &App{install: &wow.Install{
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}
}

func newDependencyServer(t *testing.T, depGameVersions []string) *httptest.Server {
	t.Helper()

	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("slug") != "parent" {
			_, _ = w.Write([]byte(`{"data": []}`))
			return
		}
		_, _ = w.Write([]byte(`{"data": [{"id": 1, "name": "Parent", "slug": "parent",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/parent"}, "logo": {}}]}`))
	})
	mux.HandleFunc("/mods/1/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data": [{"id": 10, "displayName": "Parent-1.0", "fileName": "Parent-1.0.zip",
			"releaseType": 1, "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"],
			"dependencies": [{"modId": 2, "relationType": 3}], "downloadUrl": "%s/parent.zip"}]}`, base)
	})
	mux.HandleFunc("/mods/2", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": {"id": 2, "name": "Dep", "slug": "dep",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/dep"}, "logo": {}}}`))
	})
	mux.HandleFunc("/mods/2/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data": [{"id": 20, "displayName": "Dep-1.0", "fileName": "Dep-1.0.zip",
			"releaseType": 1, "fileDate": "2026-01-01T00:00:00Z", "gameVersions": [%q],
			"downloadUrl": "%s/dep.zip"}]}`, depGameVersions[0], base)
	})
	mux.HandleFunc("/parent.zip", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(addonZip(t, "Parent"))
	})
	mux.HandleFunc("/dep.zip", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(addonZip(t, "Dep"))
	})

	server := httptest.NewServer(mux)
	base = server.URL
	return server
}

func addonZip(t *testing.T, folder string) []byte {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for name, content := range map[string]string{
		folder + "/" + folder + ".toc": "## Interface: 16001\n## Title: " + folder + "\n## Version: 1.0\n",
		folder + "/Core.lua":           "-- " + folder + "\n",
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeAddonTOC(t *testing.T, addonsDir, folder, toc string) {
	t.Helper()
	dir := filepath.Join(addonsDir, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, folder+".toc"), []byte(toc), 0o644); err != nil {
		t.Fatal(err)
	}
}

func withCatalogEndpoint(t *testing.T, url string) {
	t.Helper()
	old := catalog.CurseForgeAPI
	catalog.CurseForgeAPI = url
	t.Cleanup(func() { catalog.CurseForgeAPI = old })
}
