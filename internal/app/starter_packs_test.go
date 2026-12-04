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

func TestGetSimilarAddons(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/categories", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": [{"id": 1001, "name": "Chat & Communication", "slug": "chat"}]}`))
	})
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		project := `{"id": 1, "name": "Some", "slug": "some",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/some"}, "logo": {},
			"categories": [{"name": "Chat & Communication"}]}`
		other := `{"id": 2, "name": "Other", "slug": "other",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/other"}, "logo": {}}`
		switch {
		case query.Get("slug") == "some":
			_, _ = fmt.Fprintf(w, `{"data": [%s]}`, project)
		case query.Get("categoryId") == "1001":
			_, _ = fmt.Fprintf(w, `{"data": [%s, %s]}`, project, other)
		case query.Get("searchFilter") == "Some":
			_, _ = fmt.Fprintf(w, `{"data": [%s, %s]}`, project, other)
		default:
			_, _ = w.Write([]byte(`{"data": []}`))
		}
	})
	mux.HandleFunc("/mods/1/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": []}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	app := newDependencyTestApp(t)
	results, err := app.GetSimilarAddons("some")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Slug != "other" {
		t.Errorf("results = %+v", results)
	}

	if _, err := app.GetSimilarAddons(""); err == nil {
		t.Error("empty slug was accepted")
	}
}

func TestStarterPacks(t *testing.T) {
	packs := (&App{}).GetStarterPacks()
	if len(packs) < 3 {
		t.Fatalf("packs = %+v", packs)
	}
	ids := map[string]bool{}
	for _, pack := range packs {
		if pack.ID == "" || pack.Name == "" || len(pack.Addons) == 0 {
			t.Errorf("pack = %+v", pack)
		}
		if ids[pack.ID] {
			t.Errorf("duplicate pack id %q", pack.ID)
		}
		ids[pack.ID] = true
		for _, addon := range pack.Addons {
			if addon.Slug == "" || addon.Name == "" {
				t.Errorf("pack %q addon = %+v", pack.ID, addon)
			}
		}
	}
	if _, err := (&App{}).InstallStarterPack("missing"); err == nil {
		t.Error("unknown pack was accepted")
	}
}

func TestInstallStarterPack(t *testing.T) {
	var base string
	mux := http.NewServeMux()
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("slug") {
		case "new":
			_, _ = w.Write([]byte(`{"data": [{"id": 2, "name": "New", "slug": "new",
				"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/new"}, "logo": {}}]}`))
		default:
			_, _ = w.Write([]byte(`{"data": []}`))
		}
	})
	mux.HandleFunc("/mods/2/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data": [{"id": 20, "displayName": "New-1.0", "fileName": "New-1.0.zip",
			"releaseType": 1, "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"],
			"downloadUrl": "%s/new.zip"}]}`, base)
	})
	mux.HandleFunc("/new.zip", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(addonZip(t, "New"))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	base = server.URL
	withCatalogEndpoint(t, server.URL)

	oldRunning := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = oldRunning })

	app := newDependencyTestApp(t)
	writeAddonTOC(t, app.install.AddOnsPath, "Some", "## Interface: 16001\n## Title: Some\n")
	if err := catalog.WriteManifest(filepath.Join(app.install.AddOnsPath, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10,
		Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	pack := StarterPack{
		ID:   "test",
		Name: "Test pack",
		Addons: []StarterPackAddon{
			{Slug: "some", Name: "Some"},
			{Slug: "new", Name: "New"},
			{Slug: "missing", Name: "Missing"},
		},
	}
	result, err := app.installStarterPack(pack)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.AlreadyInstalled) != 1 || result.AlreadyInstalled[0] != "Some" {
		t.Errorf("already installed = %+v", result.AlreadyInstalled)
	}
	if len(result.Installed) != 1 || result.Installed[0] != "New" {
		t.Errorf("installed = %+v", result.Installed)
	}
	if len(result.Queued) != 0 || len(result.Failed) != 1 {
		t.Errorf("result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(app.install.AddOnsPath, "New")); err != nil {
		t.Errorf("New was not installed: %v", err)
	}
}
