package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// getPage fetches an HTML page through the same disk cache as the JSON
// sources. HTML is stored as a JSON string so the shared cache format stays
// valid JSON. When the source is unreachable, a cached copy is used so
// previously fetched pages remain usable offline.
func getPage(ctx context.Context, rawURL string) ([]byte, error) {
	key := requestCacheKey(http.MethodGet, rawURL, nil)
	cached, hasCache, fresh := readPageCache(key)
	if hasCache && fresh {
		return cached, nil
	}

	body, err := fetchPage(ctx, rawURL)
	if err != nil {
		if hasCache {
			return cached, nil
		}
		return nil, err
	}
	writePageCache(key, body)
	return body, nil
}

func readPageCache(key string) ([]byte, bool, bool) {
	cached, ok := readCache(key)
	if !ok {
		return nil, false, false
	}
	var body string
	if err := json.Unmarshal(cached.Body, &body); err != nil {
		return nil, false, false
	}
	return []byte(body), true, time.Since(cached.Fetched) <= cacheTTL
}

func writePageCache(key string, body []byte) {
	encoded, err := json.Marshal(string(body))
	if err != nil {
		return
	}
	writeCache(key, encoded)
}

func fetchPage(ctx context.Context, rawURL string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, metadataTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("User-Agent", "cure/0.1 (+https://github.com/alexferl/cure)")

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%s: %s", rawURL, resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	return body, nil
}
