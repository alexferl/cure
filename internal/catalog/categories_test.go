package catalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestGetCurseForgeCategories(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/categories" {
			http.NotFound(w, r)
			return
		}
		if got := r.URL.Query().Get("gameId"); got != "1" {
			t.Errorf("gameId = %q", got)
		}
		calls.Add(1)
		_, _ = w.Write([]byte(`{"data": [
			{"id": 1, "name": "Addons", "isClass": true},
			{"id": 1001, "name": "Chat & Communication", "classId": 1, "displayIndex": 1},
			{"id": 1002, "name": "Auction & Economy", "classId": 1, "displayIndex": 2}
		]}`))
	}))
	defer server.Close()
	withCFEndpoint(t, server.URL)

	categories, err := GetCurseForgeCategories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 2 {
		t.Fatalf("categories = %+v", categories)
	}
	if categories[0].ID != 1001 || categories[0].Name != "Chat & Communication" {
		t.Errorf("first category = %+v", categories[0])
	}

	// The list is cached per endpoint.
	if _, err := GetCurseForgeCategories(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Errorf("categories fetched %d times", calls.Load())
	}
}
