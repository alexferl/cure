package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestCacheServesFreshCurseForgeResponses(t *testing.T) {
	withTestCache(t)

	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = fmt.Fprint(w, `{"data": {"id": 1, "name": "Cached"}}`)
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	var first struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	if err := cfGet(context.Background(), "/mods/1", nil, &first); err != nil {
		t.Fatal(err)
	}
	if first.Data.ID != 1 {
		t.Errorf("first = %+v", first)
	}

	// A second request inside the TTL is served from disk.
	var second struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	if err := cfGet(context.Background(), "/mods/1", nil, &second); err != nil {
		t.Fatal(err)
	}
	if second.Data.ID != 1 {
		t.Errorf("second = %+v", second)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("server hits = %d, want 1", got)
	}
}

func TestCacheFallsBackWhenCurseForgeIsOffline(t *testing.T) {
	withTestCache(t)
	cacheTTL = -time.Second // force the network path

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"data": {"id": 2, "name": "Offline"}}`)
	}))
	withCFEndpoint(t, server.URL)

	var out struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	if err := cfGet(context.Background(), "/mods/2", nil, &out); err != nil {
		t.Fatal(err)
	}
	server.Close()

	out = struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}{}
	if err := cfGet(context.Background(), "/mods/2", nil, &out); err != nil {
		t.Fatalf("offline fallback: %v", err)
	}
	if out.Data.ID != 2 {
		t.Errorf("cached = %+v", out)
	}
}

func TestCacheDoesNotHideNotFound(t *testing.T) {
	withTestCache(t)
	cacheTTL = -time.Second

	var missing atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if missing.Load() {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = fmt.Fprint(w, `{"data": {"id": 3}}`)
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	var out struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	if err := cfGet(context.Background(), "/mods/3", nil, &out); err != nil {
		t.Fatal(err)
	}
	missing.Store(true)

	if err := cfGet(context.Background(), "/mods/3", nil, &out); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want not-found", err)
	}
}

func TestCacheDisabledByDefaultInTests(t *testing.T) {
	SetCacheDir("")
	t.Cleanup(func() { SetCacheDir("") })

	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = fmt.Fprint(w, `{"data": {"id": 4}}`)
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	var out struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	for range 2 {
		if err := cfGet(context.Background(), "/mods/4", nil, &out); err != nil {
			t.Fatal(err)
		}
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Errorf("server hits = %d, want 2", got)
	}
}

func TestCacheCoversGitHubResponses(t *testing.T) {
	withTestCache(t)

	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/repositories" {
			http.NotFound(w, r)
			return
		}
		atomic.AddInt32(&hits, 1)
		_, _ = fmt.Fprint(w, `{"items": [{
			"id": 5, "full_name": "owner/repo", "name": "repo",
			"html_url": "https://github.com/owner/repo", "owner": {"login": "owner"}
		}]}`)
	}))
	withGitHubEndpoint(t, server.URL)

	results, err := SearchGitHub(context.Background(), "repo")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Slug != "owner/repo" {
		t.Fatalf("results = %+v", results)
	}

	// Fresh cache: no second request.
	results, err = SearchGitHub(context.Background(), "repo")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || atomic.LoadInt32(&hits) != 1 {
		t.Errorf("hits = %d, results = %+v", hits, results)
	}

	// Offline: stale entries are used when the source is unreachable.
	cacheTTL = -time.Second
	server.Close()
	results, err = SearchGitHub(context.Background(), "repo")
	if err != nil {
		t.Fatalf("offline fallback: %v", err)
	}
	if len(results) != 1 || results[0].Slug != "owner/repo" {
		t.Errorf("cached results = %+v", results)
	}
}

func TestCurseForgeMirrorFallback(t *testing.T) {
	withTestCache(t)

	var mirrorHits int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "slow down", http.StatusTooManyRequests)
	}))
	defer primary.Close()
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&mirrorHits, 1)
		_, _ = fmt.Fprint(w, `{"data": {"id": 6, "name": "Mirror"}}`)
	}))
	defer mirror.Close()

	withCFEndpoint(t, primary.URL)
	CurseForgeMirrors = []string{mirror.URL}

	var out struct {
		Data struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := cfGet(context.Background(), "/mods/6", nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.Data.ID != 6 || out.Data.Name != "Mirror" {
		t.Errorf("out = %+v", out)
	}
	if got := atomic.LoadInt32(&mirrorHits); got != 1 {
		t.Errorf("mirror hits = %d, want 1", got)
	}
}

func TestPruneCache(t *testing.T) {
	dir := withTestCache(t)

	writeCache("old", []byte(`{"data": {}}`))
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %d", len(entries))
	}

	// A negative max age puts the cutoff in the future, so everything is old.
	if err := PruneCache(-time.Minute); err != nil {
		t.Fatal(err)
	}
	entries, err = os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("entries after prune = %d", len(entries))
	}
}

func withTestCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	SetCacheDir(dir)
	oldMirrors := CurseForgeMirrors
	CurseForgeMirrors = nil
	cacheTTL = defaultCacheTTL
	t.Cleanup(func() {
		SetCacheDir("")
		CurseForgeMirrors = oldMirrors
		cacheTTL = defaultCacheTTL
	})
	return dir
}

func TestPruneCacheMissingDirectory(t *testing.T) {
	withTestCache(t)
	SetCacheDir(filepath.Join(t.TempDir(), "missing"))

	if err := PruneCache(time.Hour); err != nil {
		t.Errorf("prune missing dir: %v", err)
	}
}
