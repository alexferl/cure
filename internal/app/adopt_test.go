package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestAdoptAddonsMatchesFingerprints(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "AdoptMe", "## Interface: 16001\n## Title: Adopt Me\n## Version: 1.0\n")
	writeAddonTOC(t, addons, "NoMatch", "## Interface: 16001\n## Title: No Match\n## Version: 1.0\n")
	writeAddonTOC(t, addons, "Tracked", "## Interface: 16001\n## Title: Tracked\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Tracked"), catalog.Manifest{
		Source: "github",
		Slug:   "owner/tracked",
	}); err != nil {
		t.Fatal(err)
	}

	print, ok := catalog.Fingerprint(filepath.Join(addons, "AdoptMe"))
	if !ok {
		t.Fatal("could not fingerprint AdoptMe")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fingerprints":
			if r.Method != http.MethodPost {
				http.Error(w, "want POST", http.StatusMethodNotAllowed)
				return
			}
			var request struct {
				Fingerprints []uint32 `json:"fingerprints"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode fingerprints: %v", err)
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}

			// Only AdoptMe has a catalog match. The unmatched print still gets
			// sent so the response can prove alignment by fingerprint.
			exact := make([]uint32, 0, 1)
			matches := make([]map[string]any, 0, 1)
			for _, fingerprint := range request.Fingerprints {
				if fingerprint != print {
					continue
				}
				exact = append(exact, fingerprint)
				matches = append(matches, map[string]any{
					"id": 42,
					"file": map[string]any{
						"id":           4242,
						"displayName":  "AdoptMe-1.0",
						"fileName":     "AdoptMe-1.0.zip",
						"releaseType":  1,
						"fileDate":     "2026-01-01T00:00:00Z",
						"gameVersions": []string{"1.60.1"},
					},
				})
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"exactFingerprints": exact,
					"exactMatches":      matches,
				},
			})
		case "/mods/42":
			_, _ = fmt.Fprint(w, `{"data": {"id": 42, "name": "Adopted Project", "slug": "adopted-project",
				"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/adopted-project"},
				"logo": {"thumbnailUrl": "https://media.forgecdn.net/icon.png"}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}
	result, err := app.AdoptAddons()
	if err != nil {
		t.Fatal(err)
	}

	// Tracked is skipped, and only addons with a folder fingerprint are
	// candidates.
	if result.Scanned != 2 || result.Matched != 1 || result.Unmatched != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Addons) != 1 {
		t.Fatalf("addons = %+v", result.Addons)
	}
	adopted := result.Addons[0]
	if adopted.Folder != "AdoptMe" || adopted.Title != "Adopted Project" ||
		adopted.Slug != "adopted-project" || adopted.Version != "AdoptMe-1.0" {
		t.Errorf("adopted = %+v", adopted)
	}

	manifest, err := catalog.ReadManifest(filepath.Join(addons, "AdoptMe"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != "curseforge" || manifest.Slug != "adopted-project" ||
		manifest.ProjectID != 42 || manifest.FileID != 4242 {
		t.Errorf("manifest = %+v", manifest)
	}
	if manifest.Interface != "16001" || manifest.IconURL == "" {
		t.Errorf("manifest metadata = %+v", manifest)
	}

	// A second pass only considers the still-untracked addon.
	result, err = app.AdoptAddons()
	if err != nil {
		t.Fatal(err)
	}
	if result.Scanned != 1 || result.Matched != 0 || result.Unmatched != 1 {
		t.Errorf("second pass = %+v", result)
	}
}

func TestAdoptAddonsNoInstall(t *testing.T) {
	if _, err := (&App{}).AdoptAddons(); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("err = %v, want no-install", err)
	}
}
