//go:build !live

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

// TestMain points the HTML-backed sources at empty local pages so the normal
// test suite never depends on the network. Individual tests override these
// endpoints with their own fixtures.
func TestMain(m *testing.M) {
	// Keep every test away from the developer's real Cure state. Tests that
	// need a specific directory use t.Setenv, which restores these values.
	temp, err := os.MkdirTemp("", "cure-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(temp, "config"))
	os.Setenv("XDG_DATA_HOME", filepath.Join(temp, "data"))
	os.Setenv("XDG_CACHE_HOME", filepath.Join(temp, "cache"))

	// The developer's game may be open; tests that need it running override
	// this seam themselves.
	oldGameRunning := isGameRunning
	isGameRunning = func() bool { return false }

	wago := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<script data-page="app" type="application/json">
			{"component":"Home","props":{"addons":{"data":[]}}}
		</script>`)
	}))
	wowi := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/downloads/search.php" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `<html><body>No results</body></html>`)
	}))

	oldWago, oldWoWI := catalog.WagoEndpoint, catalog.WoWInterfaceEndpoint
	catalog.WagoEndpoint = wago.URL
	catalog.WoWInterfaceEndpoint = wowi.URL

	code := m.Run()

	catalog.WagoEndpoint = oldWago
	catalog.WoWInterfaceEndpoint = oldWoWI
	isGameRunning = oldGameRunning
	wago.Close()
	wowi.Close()
	_ = os.RemoveAll(temp)
	os.Exit(code)
}
