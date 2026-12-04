package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTMLToText(t *testing.T) {
	raw := `<h1>Project</h1><p>Hello &amp; welcome</p><ul><li>One</li><li>Two</li></ul>`
	got := htmlToText(raw)
	for _, want := range []string{"Project", "Hello & welcome", "• One", "• Two"} {
		if !strings.Contains(got, want) {
			t.Errorf("htmlToText missing %q in %q", want, got)
		}
	}
	if strings.Contains(got, "<") {
		t.Errorf("htmlToText left markup: %q", got)
	}
	if htmlToText("") != "" {
		t.Error("empty input should stay empty")
	}
}

func TestGetCurseForgeDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mods/search":
			_, _ = w.Write([]byte(`{"data": [{
				"id": 1, "name": "Proj", "slug": "proj", "summary": "Does things",
				"downloadCount": 1234,
				"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/proj"},
				"logo": {"thumbnailUrl": "https://media.forgecdn.net/icon.png"},
				"authors": [{"name": "Author"}],
				"categories": [{"name": "Buffs & Debuffs"}, {"name": "Combat"}],
				"screenshots": [{"title": "Shot", "thumbnailUrl": "https://media.forgecdn.net/t.jpg",
					"url": "https://media.forgecdn.net/f.jpg"}]
			}]}`))
		case "/mods/1/files":
			_, _ = w.Write([]byte(`{"data": [{"id": 10, "displayName": "1.0", "fileName": "Proj-1.0.zip",
				"releaseType": 1, "fileDate": "2026-01-01T00:00:00Z", "gameVersions": ["1.60.1"]}]}`))
		case "/mods/1/description":
			_, _ = w.Write([]byte(`{"data": "<h1>About</h1><p>Does &amp; things</p>"}`))
		case "/mods/1/files/10/changelog":
			_, _ = w.Write([]byte(`{"data": "<ul><li>Fixed</li></ul>"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	details, err := GetCurseForgeDetails(context.Background(), "proj", "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if details.ID != 1 || details.Name != "Proj" || details.Author != "Author" {
		t.Errorf("details = %+v", details)
	}
	if details.Downloads != 1234 || details.URL == "" || details.Thumbnail == "" {
		t.Errorf("details = %+v", details)
	}
	if len(details.Categories) != 2 || details.Categories[1] != "Combat" {
		t.Errorf("categories = %v", details.Categories)
	}
	if len(details.Screenshots) != 1 || details.Screenshots[0].Title != "Shot" {
		t.Errorf("screenshots = %+v", details.Screenshots)
	}
	if details.Description != "About\nDoes & things" {
		t.Errorf("description = %q", details.Description)
	}
	if details.ChangelogVersion != "1.0" || details.Changelog != "• Fixed" {
		t.Errorf("changelog = %q (%q)", details.ChangelogVersion, details.Changelog)
	}
}
