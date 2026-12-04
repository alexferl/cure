package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchCurseForge(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if got := query.Get("gameId"); got != "1" {
			t.Errorf("gameId = %q", got)
		}
		if got := query.Get("searchFilter"); got != "ouf" {
			t.Errorf("searchFilter = %q", got)
		}
		if got := query.Get("sortField"); got != "6" {
			t.Errorf("sortField = %q", got)
		}
		if got := query.Get("gameVersion"); got != "1.60.1" {
			t.Errorf("gameVersion = %q", got)
		}
		if got := query.Get("categoryId"); got != "1001" {
			t.Errorf("categoryId = %q", got)
		}
		_, _ = w.Write([]byte(`{"data": [{
			"id": 42,
			"name": "oUF",
			"slug": "ouf",
			"summary": "Unit frame framework",
			"downloadCount": 1234567,
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/ouf"},
			"logo": {"thumbnailUrl": "https://media.forgecdn.net/avatars/ouf.png"},
			"authors": [{"name": "Haste"}]
		}]}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	withCFEndpoint(t, server.URL)

	results, err := SearchCurseForge(context.Background(), "ouf", "1.60.1", 1001)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results = %d", len(results))
	}
	got := results[0]
	want := SearchResult{
		Source:    "curseforge",
		Slug:      "ouf",
		ID:        42,
		Name:      "oUF",
		Summary:   "Unit frame framework",
		Author:    "Haste",
		Thumbnail: "https://media.forgecdn.net/avatars/ouf.png",
		Downloads: 1234567,
		URL:       "https://www.curseforge.com/wow/addons/ouf",
	}
	if got != want {
		t.Errorf("result = %+v, want %+v", got, want)
	}
}

func TestSearchCurseForgeUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	if _, err := SearchCurseForge(context.Background(), "ouf", "", 0); !errors.Is(err, ErrAPIUnavailable) {
		t.Errorf("err = %v, want ErrAPIUnavailable", err)
	}
}

func TestGetCurseForgeMod(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/mods/search", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("slug"); got != "ouf" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data": [{
			"id": 42,
			"name": "oUF",
			"slug": "ouf",
			"summary": "Unit frame framework",
			"downloadCount": 1234567,
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/ouf"},
			"logo": {"thumbnailUrl": "https://media.forgecdn.net/avatars/ouf.png"}
		}]}`))
	})
	mux.HandleFunc("/mods/42/files", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": [
			{"id": 300, "displayName": "14.3.1", "fileName": "oUF-14.3.1.zip", "releaseType": 2,
			 "fileDate": "2026-02-01T00:00:00Z", "fileLength": 300,
			 "gameVersions": ["1.60.1"], "downloadUrl": "https://edge.forgecdn.net/files/300.zip"},
			{"id": 200, "displayName": "14.2.0", "fileName": "oUF-14.2.0.zip", "releaseType": 1,
			 "fileDate": "2026-01-01T00:00:00Z", "fileLength": 200,
			 "gameVersions": ["1.60.1"], "downloadUrl": "https://edge.forgecdn.net/files/200.zip"},
			{"id": 100, "displayName": "14.1.1", "fileName": "oUF-14.1.1.zip", "releaseType": 1,
			 "fileDate": "2025-12-01T00:00:00Z", "fileLength": 100,
			 "gameVersions": ["1.60.1"], "downloadUrl": ""}
		]}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	withCFEndpoint(t, server.URL)

	project, err := GetCurseForgeMod(context.Background(), "ouf")
	if err != nil {
		t.Fatal(err)
	}
	if project.ID != 42 || project.Title != "oUF" {
		t.Errorf("project = %+v", project)
	}
	if project.URLs.Curseforge != "https://www.curseforge.com/wow/addons/ouf" {
		t.Errorf("url = %q", project.URLs.Curseforge)
	}
	if project.Downloads.Total != 1234567 {
		t.Errorf("downloads = %d", project.Downloads.Total)
	}
	if len(project.Files) != 3 {
		t.Fatalf("files = %d", len(project.Files))
	}
	if project.Files[0].ID != 300 || project.Files[1].ID != 200 || project.Files[2].ID != 100 {
		t.Errorf("files not newest first: %+v", project.Files)
	}

	// The newest stable file wins over the newer beta.
	if project.Download == nil || project.Download.ID != 200 {
		t.Errorf("download = %+v, want file 200", project.Download)
	}
	if len(project.Versions["1.60.1"]) != 3 {
		t.Errorf("versions = %+v", project.Versions)
	}

	// A missing download URL falls back to the CDN path.
	old := project.Files[2]
	wantURL := CFFile{ID: 100, Name: "oUF-14.1.1.zip"}.CDNURL()
	if old.DownloadURL != wantURL {
		t.Errorf("download url = %q, want %q", old.DownloadURL, wantURL)
	}

	if file := ResolveCurseForgeFile(project, ""); file == nil || file.ID != 200 {
		t.Errorf("latest file = %+v", file)
	}
	if file := ResolveCurseForgeFile(project, "14.1.1"); file == nil || file.ID != 100 {
		t.Errorf("by display = %+v", file)
	}
	if file := ResolveCurseForgeFile(project, "nope"); file != nil {
		t.Errorf("unknown version = %+v", file)
	}
}

func TestGetCurseForgeModMissing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data": []}`))
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	if _, err := GetCurseForgeMod(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestGameVersion(t *testing.T) {
	tests := map[string]string{
		"16001":  "1.60.1",
		"120107": "12.1.7",
		"50504":  "5.5.4",
		"11509":  "1.15.9",
		"":       "",
		"abc":    "abc",
	}
	for iface, want := range tests {
		if got := GameVersion(iface); got != want {
			t.Errorf("GameVersion(%q) = %q, want %q", iface, got, want)
		}
	}
}

func TestLatestFileForVersion(t *testing.T) {
	files := []CFFile{
		{ID: 4, ReleaseType: cfBeta, Versions: []string{"1.60.1"}, Display: "4.0.0-beta"},
		{ID: 3, ReleaseType: cfRelease, Versions: []string{"12.1.7"}, Display: "3.0.0"},
		{ID: 2, ReleaseType: cfRelease, Versions: []string{"1.60.1"}, Display: "2.0.0"},
		{ID: 1, ReleaseType: cfRelease, Versions: []string{"1.60.1"}, Display: "1.0.0"},
	}

	// The newest stable file for the version wins over a newer beta and over
	// a newer stable file for another flavor.
	if got := LatestFileForVersion(files, "1.60.1", "stable"); got == nil || got.ID != 2 {
		t.Errorf("stable 1.60.1 = %+v, want file 2", got)
	}
	// Beta accepts stable and beta; the newer beta wins.
	if got := LatestFileForVersion(files, "1.60.1", "beta"); got == nil || got.ID != 4 {
		t.Errorf("beta 1.60.1 = %+v, want file 4", got)
	}
	if got := LatestFileForVersion(files, "1.60.1", "alpha"); got == nil || got.ID != 4 {
		t.Errorf("alpha 1.60.1 = %+v, want file 4", got)
	}
	// No stable file for this version: fall back to any release type.
	betaOnly := []CFFile{{ID: 9, ReleaseType: cfBeta, Versions: []string{"1.60.1"}}}
	if got := LatestFileForVersion(betaOnly, "1.60.1", "stable"); got == nil || got.ID != 9 {
		t.Errorf("beta fallback = %+v", got)
	}
	// No file for the flavor at all.
	if got := LatestFileForVersion(files, "5.5.4", "stable"); got != nil {
		t.Errorf("5.5.4 = %+v, want nil", got)
	}
	// No flavor given: newest stable overall.
	if got := LatestFileForVersion(files, "", "stable"); got == nil || got.ID != 3 {
		t.Errorf("unfiltered = %+v, want file 3", got)
	}
}

func TestMatchFingerprints(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/fingerprints" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("gameId"); got != "1" {
			t.Errorf("gameId = %q", got)
		}
		var body struct {
			Fingerprints []uint32 `json:"fingerprints"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if len(body.Fingerprints) != 2 || body.Fingerprints[0] != 1 || body.Fingerprints[1] != 4294967295 {
			t.Errorf("fingerprints = %v", body.Fingerprints)
		}
		_, _ = w.Write([]byte(`{"data": {
			"exactFingerprints": [4294967295],
			"exactMatches": [{
				"id": 42,
				"file": {
					"id": 7, "displayName": "Test-1.0", "fileName": "Test-1.0.zip",
					"releaseType": 1, "gameVersions": ["1.60.1"]
				}
			}]
		}}`))
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	matches, err := MatchFingerprints(context.Background(), []uint32{1, 4294967295})
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("matches = %+v", matches)
	}
	if matches[0].ModID != 42 || matches[0].File.ID != 7 || matches[0].File.Display != "Test-1.0" {
		t.Errorf("match = %+v", matches[0])
	}
	if matches[0].Fingerprint != 4294967295 {
		t.Errorf("fingerprint = %d", matches[0].Fingerprint)
	}
	if want := (CFFile{ID: 7, Name: "Test-1.0.zip"}).CDNURL(); matches[0].File.DownloadURL != want {
		t.Errorf("download url = %q, want %q", matches[0].File.DownloadURL, want)
	}
}

func TestMatchFingerprintsEmpty(t *testing.T) {
	matches, err := MatchFingerprints(context.Background(), nil)
	if err != nil || matches != nil {
		t.Errorf("matches = %v, err = %v", matches, err)
	}
}
