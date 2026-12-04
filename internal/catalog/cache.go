package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// defaultCacheTTL is how long cached catalog data is served without contacting
// the source. Older entries are used when the network is unavailable.
const defaultCacheTTL = 5 * time.Minute

type cacheEntry struct {
	Fetched time.Time       `json:"fetched"`
	Body    json.RawMessage `json:"body"`
}

var (
	cacheMu  sync.Mutex
	cacheDir string
	cacheTTL = defaultCacheTTL
)

// SetCacheDir enables the disk cache in dir. An empty dir disables it. The app
// sets this at startup; tests may point it at a temporary directory.
func SetCacheDir(dir string) {
	cacheMu.Lock()
	cacheDir = dir
	cacheMu.Unlock()
}

// PruneCache removes entries older than maxAge, keeping the cache bounded.
func PruneCache(maxAge time.Duration) error {
	dir := currentCacheDir()
	if dir == "" {
		return nil
	}
	cutoff := time.Now().Add(-maxAge)
	return filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			return nil
		}
		cached, ok := readCacheFile(path)
		if !ok {
			return nil
		}
		if cached.Fetched.Before(cutoff) {
			_ = os.Remove(path)
		}
		return nil
	})
}

func currentCacheDir() string {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	return cacheDir
}

func requestCacheKey(method, resource string, query url.Values) string {
	value := method + " " + resource
	if len(query) > 0 {
		value += "?" + query.Encode()
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func cacheFilePath(key string) (string, bool) {
	dir := currentCacheDir()
	if dir == "" {
		return "", false
	}
	return filepath.Join(dir, key+".json"), true
}

func readCache(key string) (cacheEntry, bool) {
	path, ok := cacheFilePath(key)
	if !ok {
		return cacheEntry{}, false
	}
	return readCacheFile(path)
}

func readCacheFile(path string) (cacheEntry, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return cacheEntry{}, false
	}
	var cached cacheEntry
	if err := json.Unmarshal(data, &cached); err != nil || len(cached.Body) == 0 {
		return cacheEntry{}, false
	}
	return cached, true
}

func readFreshCache(key string) (cacheEntry, bool) {
	cached, ok := readCache(key)
	if !ok {
		return cacheEntry{}, false
	}
	if time.Since(cached.Fetched) > cacheTTL {
		return cacheEntry{}, false
	}
	return cached, true
}

func writeCache(key string, body []byte) {
	path, ok := cacheFilePath(key)
	if !ok {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}

	data, err := json.Marshal(cacheEntry{Fetched: time.Now().UTC(), Body: body})
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-cache-*")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	_ = os.Rename(tmp.Name(), path)
}
