package app

import (
	"path/filepath"
	"testing"
)

func TestAppCacheDirUsesXDG(t *testing.T) {
	cacheHome := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheHome)

	if got, want := appCacheDir(), filepath.Join(cacheHome, "cure"); got != want {
		t.Errorf("appCacheDir() = %q, want %q", got, want)
	}
}
