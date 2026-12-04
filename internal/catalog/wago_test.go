package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func wagoTestPage(t *testing.T, props any) string {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{
		"component": "Test",
		"props":     props,
	})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf(`<html><body><script data-page="app" type="application/json">%s</script></body></html>`, encoded)
}

func withWagoTestEndpoint(t *testing.T, server *httptest.Server) {
	t.Helper()
	old := WagoEndpoint
	WagoEndpoint = server.URL
	t.Cleanup(func() { WagoEndpoint = old })
}

func TestWagoFlavor(t *testing.T) {
	tests := map[string]string{
		"retail":  "retail",
		"mists":   "mop",
		"cata":    "cata",
		"wrath":   "wotlk",
		"tbc":     "bc",
		"vanilla": "classic",
		"classic": "classic",
		"forever": "forever",
		"":        "",
	}
	for flavor, want := range tests {
		if got := WagoFlavor(flavor); got != want {
			t.Errorf("WagoFlavor(%q) = %q, want %q", flavor, got, want)
		}
	}
}

func TestSearchWago(t *testing.T) {
	var gameVersion string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		gameVersion = r.URL.Query().Get("game_version")
		if r.URL.Query().Get("search") != "weakauras" {
			t.Errorf("search = %q", r.URL.Query().Get("search"))
		}
		_, _ = fmt.Fprint(w, wagoTestPage(t, map[string]any{
			"addons": map[string]any{
				"data": []map[string]any{{
					"slug":            "weakauras",
					"display_name":    "WeakAuras",
					"summary":         "Auras",
					"thumbnail_image": "https://cdn.wago.io/thumb.png",
					"downloads":       2196065,
					"owner":           "Stanzilla",
				}},
			},
		}))
	}))
	defer server.Close()
	withWagoTestEndpoint(t, server)

	results, err := SearchWago(context.Background(), "weakauras", "retail")
	if err != nil {
		t.Fatal(err)
	}
	if gameVersion != "retail" {
		t.Errorf("game_version = %q", gameVersion)
	}
	if len(results) != 1 {
		t.Fatalf("results = %+v", results)
	}
	result := results[0]
	if result.Source != SourceWago || result.Slug != "weakauras" || result.Name != "WeakAuras" ||
		result.Author != "Stanzilla" || result.Downloads != 2196065 {
		t.Errorf("result = %+v", result)
	}
	if result.URL != server.URL+"/addons/weakauras" {
		t.Errorf("url = %q", result.URL)
	}
}

func TestGetWagoProject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/addons/weakauras" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, wagoTestPage(t, map[string]any{
			"description": "<p>WeakAuras is <b>powerful</b>.</p>",
			"addon": map[string]any{
				"display_name":    "WeakAuras",
				"summary":         "Auras",
				"thumbnail_image": "https://cdn.wago.io/thumb.png",
				"slug":            "weakauras",
				"categories": []map[string]any{
					{"display_name": "Miscellaneous"},
				},
			},
			"metadata": map[string]any{
				"last_update":    "Nov 23, 2026",
				"download_count": 2196065,
				"owner":          "Stanzilla",
				"recent_releases": map[string]any{
					"retail": map[string]any{
						"label":                    "5.21.1",
						"changelog":                "Notes",
						"download_link":            "https://addons.wago.io/download/RETAIL?expires=1",
						"supported_retail_patches": []string{"11.2.7"},
					},
				},
			},
		}))
	}))
	defer server.Close()
	withWagoTestEndpoint(t, server)

	project, err := GetWagoProject(context.Background(), "weakauras")
	if err != nil {
		t.Fatal(err)
	}
	if project.Name != "WeakAuras" || project.Author != "Stanzilla" || project.Downloads != 2196065 {
		t.Errorf("project = %+v", project)
	}
	if project.Description != "WeakAuras is powerful." {
		t.Errorf("description = %q", project.Description)
	}
	if len(project.Categories) != 1 || project.Categories[0] != "Miscellaneous" {
		t.Errorf("categories = %v", project.Categories)
	}
	release, ok := project.Releases["retail"]
	if !ok || release.ID != "RETAIL" || release.Label != "5.21.1" || !release.SupportsFlavor("retail") {
		t.Errorf("release = %+v", release)
	}
}

func TestWagoLatestReleaseUsesFlavorAndChannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/addons/weakauras":
			_, _ = fmt.Fprint(w, wagoTestPage(t, map[string]any{
				"addon": map[string]any{"display_name": "WeakAuras", "slug": "weakauras"},
				"metadata": map[string]any{
					"owner": "Stanzilla",
					"recent_releases": map[string]any{
						"retail": map[string]any{
							"label":                    "5.21.1",
							"download_link":            "https://addons.wago.io/download/RETAIL",
							"supported_retail_patches": []string{"11.2.7"},
						},
					},
				},
			}))
		case "/addons/weakauras/versions":
			stability := r.URL.Query().Get("stability")
			release := map[string]any{
				"id":                       "BETA1",
				"label":                    "5.22.0-beta1",
				"stability":                stability,
				"download_link":            "https://addons.wago.io/download/BETA1",
				"created_at":               "2026-11-24T00:00:00Z",
				"size":                     1234,
				"supported_retail_patches": []string{"12.0.7"},
			}
			_, _ = fmt.Fprint(w, wagoTestPage(t, map[string]any{
				"stability": stability,
				"releases":  map[string]any{"data": []any{release}},
			}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withWagoTestEndpoint(t, server)

	project, release, err := WagoLatestRelease(context.Background(), "weakauras", "retail", "stable")
	if err != nil {
		t.Fatal(err)
	}
	if project.Name != "WeakAuras" || release.ID != "RETAIL" {
		t.Errorf("stable release = %+v", release)
	}

	_, release, err = WagoLatestRelease(context.Background(), "weakauras", "retail", "beta")
	if err != nil {
		t.Fatal(err)
	}
	if release.ID != "BETA1" || release.Stability != "beta" || release.Size != 1234 {
		t.Errorf("beta release = %+v", release)
	}

	if _, _, err := WagoLatestRelease(context.Background(), "weakauras", "classic", "beta"); err == nil {
		t.Error("expected no compatible release")
	}
}

func TestWagoReleaseByIDAndReleases(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/addons/weakauras":
			_, _ = fmt.Fprint(w, wagoTestPage(t, map[string]any{
				"addon": map[string]any{"display_name": "WeakAuras", "slug": "weakauras"},
				"metadata": map[string]any{
					"owner": "Stanzilla",
					"recent_releases": map[string]any{
						"retail": map[string]any{
							"label":                    "5.21.1",
							"download_link":            "https://addons.wago.io/download/RETAIL",
							"supported_retail_patches": []string{"11.2.7"},
						},
					},
				},
			}))
		case "/addons/weakauras/versions":
			stability := r.URL.Query().Get("stability")
			data := []any{}
			if stability == "stable" {
				data = append(data, map[string]any{
					"id":                       "OLD",
					"label":                    "5.20.0",
					"stability":                "stable",
					"download_link":            "https://addons.wago.io/download/OLD",
					"created_at":               "2026-10-01T00:00:00Z",
					"size":                     4321,
					"supported_retail_patches": []string{"11.2.7"},
				})
			}
			_, _ = fmt.Fprint(w, wagoTestPage(t, map[string]any{
				"stability": stability,
				"releases":  map[string]any{"data": data},
			}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withWagoTestEndpoint(t, server)

	project, release, err := WagoReleaseByID(context.Background(), "weakauras", "OLD")
	if err != nil {
		t.Fatal(err)
	}
	if project.Slug != "weakauras" || release.ID != "OLD" || release.Size != 4321 {
		t.Errorf("release = %+v", release)
	}

	releases, err := WagoReleases(context.Background(), "weakauras", "retail")
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, release := range releases {
		seen[release.ID] = true
		if release.PublishedAt != "" && release.Size == 0 {
			t.Errorf("release %q has no size: %+v", release.ID, release)
		}
	}
	if !seen["RETAIL"] || !seen["OLD"] {
		t.Errorf("releases = %+v", releases)
	}
}
