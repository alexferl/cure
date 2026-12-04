package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
)

func TestSearchWithContextCombinesSources(t *testing.T) {
	var cfParams url.Values
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mods/search" {
			http.NotFound(w, r)
			return
		}
		cfParams = r.URL.Query()
		_, _ = fmt.Fprint(w, `{"data": [{
			"id": 1, "name": "WeakAuras", "slug": "weakauras-2", "summary": "Auras",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/weakauras-2"},
			"logo": {"thumbnailUrl": "https://media.forgecdn.net/weakauras.png"},
			"authors": [{"name": "Author"}], "downloadCount": 1000
		}]}`)
	}))
	defer cf.Close()
	withCatalogEndpoint(t, cf.URL)

	var ghParams url.Values
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/repositories" {
			http.NotFound(w, r)
			return
		}
		ghParams = r.URL.Query()
		_, _ = fmt.Fprint(w, `{"items": [{
			"id": 2, "full_name": "owner/repo", "name": "repo", "description": "GitHub addon",
			"html_url": "https://github.com/owner/repo", "stargazers_count": 42,
			"owner": {"login": "owner"}
		}]}`)
	}))
	defer gh.Close()
	withGitHubEndpoint(t, gh.URL)

	results, err := (&App{}).searchWithContext(context.Background(), "weakauras", "1.60.1", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %+v", results)
	}
	if results[0].Source != "curseforge" || results[0].Slug != "weakauras-2" ||
		results[0].Author != "Author" || results[0].Downloads != 1000 {
		t.Errorf("curseforge result = %+v", results[0])
	}
	if results[1].Source != "github" || results[1].Slug != "owner/repo" || results[1].Downloads != 42 {
		t.Errorf("github result = %+v", results[1])
	}

	if cfParams.Get("searchFilter") != "weakauras" || cfParams.Get("gameVersion") != "1.60.1" ||
		cfParams.Get("gameId") != "1" {
		t.Errorf("curseforge params = %v", cfParams)
	}
	if got := ghParams.Get("q"); got != "topic:wow-addon weakauras" {
		t.Errorf("github q = %q", got)
	}
}

func TestSearchWithContextCategorySkipsGitHub(t *testing.T) {
	var cfParams url.Values
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mods/search" {
			http.NotFound(w, r)
			return
		}
		cfParams = r.URL.Query()
		_, _ = fmt.Fprint(w, `{"data": [{"id": 1, "name": "Chat Addon", "slug": "chat-addon",
			"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/chat-addon"}}]}`)
	}))
	defer cf.Close()
	withCatalogEndpoint(t, cf.URL)

	githubCalled := false
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		githubCalled = true
		http.NotFound(w, r)
	}))
	defer gh.Close()
	withGitHubEndpoint(t, gh.URL)

	results, err := (&App{}).searchWithContext(context.Background(), "", "1.60.1", 1001, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Slug != "chat-addon" {
		t.Fatalf("results = %+v", results)
	}
	if cfParams.Get("categoryId") != "1001" {
		t.Errorf("categoryId = %q", cfParams.Get("categoryId"))
	}
	if cfParams.Get("searchFilter") != "" {
		t.Errorf("searchFilter = %q, want empty", cfParams.Get("searchFilter"))
	}
	if githubCalled {
		t.Error("GitHub should not be searched without a query")
	}
}

func TestSearchWithContextResolvesPastedURL(t *testing.T) {
	var slugs []string
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mods/7/files":
			_, _ = fmt.Fprint(w, `{"data": []}`)
		case "/mods/search":
			slug := r.URL.Query().Get("slug")
			if slug == "" {
				_, _ = fmt.Fprint(w, `{"data": []}`)
				return
			}
			slugs = append(slugs, slug)
			_, _ = fmt.Fprintf(w, `{"data": [{"id": 7, "name": "LFG - How It Should Be", "slug": %q,
				"links": {"websiteUrl": "https://www.curseforge.com/wow/addons/%s"}}]}`, slug, slug)
		default:
			http.NotFound(w, r)
		}
	}))
	defer cf.Close()
	withCatalogEndpoint(t, cf.URL)

	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"items": []}`)
	}))
	defer gh.Close()
	withGitHubEndpoint(t, gh.URL)

	results, err := (&App{}).searchWithContext(
		context.Background(),
		"https://www.curseforge.com/wow/addons/lfg-how-it-should-be",
		"1.60.1",
		0,
		"",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Slug != "lfg-how-it-should-be" ||
		results[0].Name != "LFG - How It Should Be" {
		t.Fatalf("results = %+v", results)
	}
	if len(slugs) != 1 || slugs[0] != "lfg-how-it-should-be" {
		t.Errorf("slug lookups = %v", slugs)
	}
}

func TestSearchWithContextFallsBackToGitHub(t *testing.T) {
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer cf.Close()
	withCatalogEndpoint(t, cf.URL)

	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"items": [{
			"id": 2, "full_name": "owner/repo", "name": "repo",
			"html_url": "https://github.com/owner/repo", "owner": {"login": "owner"}
		}]}`)
	}))
	defer gh.Close()
	withGitHubEndpoint(t, gh.URL)

	results, err := (&App{}).searchWithContext(context.Background(), "weakauras", "1.60.1", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Source != "github" {
		t.Fatalf("results = %+v", results)
	}
}

func TestSearchWithContextBothSourcesFail(t *testing.T) {
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer cf.Close()
	withCatalogEndpoint(t, cf.URL)

	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer gh.Close()
	withGitHubEndpoint(t, gh.URL)

	wago := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer wago.Close()
	withWagoEndpoint(t, wago.URL)

	wowi := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	defer wowi.Close()
	withWoWInterfaceEndpoint(t, wowi.URL)

	if _, err := (&App{}).searchWithContext(context.Background(), "weakauras", "1.60.1", 0, ""); err == nil {
		t.Error("expected an error when every source fails")
	}
}

func TestSearchWithContextEmptyQuery(t *testing.T) {
	results, err := (&App{}).searchWithContext(context.Background(), "   ", "", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if results != nil {
		t.Errorf("results = %+v, want nil", results)
	}
}

func withGitHubEndpoint(t *testing.T, endpoint string) {
	t.Helper()
	old := catalog.GitHubEndpoint
	catalog.GitHubEndpoint = endpoint
	t.Cleanup(func() { catalog.GitHubEndpoint = old })
}

func withWagoEndpoint(t *testing.T, endpoint string) {
	t.Helper()
	old := catalog.WagoEndpoint
	catalog.WagoEndpoint = endpoint
	t.Cleanup(func() { catalog.WagoEndpoint = old })
}

func withWoWInterfaceEndpoint(t *testing.T, endpoint string) {
	t.Helper()
	old := catalog.WoWInterfaceEndpoint
	catalog.WoWInterfaceEndpoint = endpoint
	t.Cleanup(func() { catalog.WoWInterfaceEndpoint = old })
}
