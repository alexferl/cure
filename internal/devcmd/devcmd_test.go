//go:build devcmd

// Package devcmd's tests drive the macOS bundle replacement against a staged
// bundle, so the swap is exercised without touching a real installation.
package devcmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/updater"
)

func TestStagedBundleIsFound(t *testing.T) {
	root, err := buildDevBundle()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })

	bundle, err := updater.BundleAt(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if bundle == "" {
		t.Fatal("staged executable is not inside a bundle")
	}
	if filepath.Base(bundle) != "Cure.app" {
		t.Errorf("bundle = %q", bundle)
	}
	exe := filepath.Join(bundle, "Contents", "MacOS", "cure")
	if _, err := os.Stat(exe); err != nil {
		t.Errorf("staged executable: %v", err)
	}
}
