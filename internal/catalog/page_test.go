package catalog

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestGetPageCachesAndFallsBack(t *testing.T) {
	dir := t.TempDir()
	SetCacheDir(dir)
	t.Cleanup(func() { SetCacheDir("") })

	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		_, _ = fmt.Fprint(w, "<html>cached page</html>")
	}))

	body, err := getPage(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "<html>cached page</html>" {
		t.Errorf("body = %q", body)
	}

	// A fresh cache entry answers without contacting the source.
	if _, err := getPage(context.Background(), server.URL); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("calls = %d, want 1", got)
	}

	// Expire the entry, then take the source down. The stale page is used.
	oldTTL := cacheTTL
	cacheTTL = 0
	t.Cleanup(func() { cacheTTL = oldTTL })
	server.Close()

	body, err = getPage(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "<html>cached page</html>" {
		t.Errorf("fallback body = %q", body)
	}
}
