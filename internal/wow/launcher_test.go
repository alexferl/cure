package wow

import (
	"path/filepath"
	"testing"
)

// An install on another drive, as the launcher reports it, must still be found
// even when it sits nowhere near the conventional folders.
func TestDetectFindsLauncherReportedInstall(t *testing.T) {
	old := blizzardInstallPath
	t.Cleanup(func() { blizzardInstallPath = old })

	dir := t.TempDir()
	root := filepath.Join(dir, "World of Warcraft")
	addons := filepath.Join(root, "_retail_", "Interface", "AddOns")
	writeFile(t, filepath.Join(addons, "SomeAddon", "SomeAddon.toc"), "## Interface: 110105\n## Title: Some Addon\n")
	blizzardInstallPath = func() string { return root }

	installs := DetectBlizzardInstall()
	if len(installs) != 1 {
		t.Fatalf("installs = %d, want 1", len(installs))
	}
	if installs[0].Path != filepath.Join(root, "_retail_") {
		t.Errorf("path = %q", installs[0].Path)
	}

	roots := DefaultRoots()
	if len(roots) == 0 || roots[0] != root {
		t.Errorf("roots = %v, want the launcher path first", roots)
	}
}

// When the launcher has no record, a missing folder must not produce an
// install or an error.
func TestDetectLauncherInstallMissing(t *testing.T) {
	old := blizzardInstallPath
	t.Cleanup(func() { blizzardInstallPath = old })

	blizzardInstallPath = func() string { return filepath.Join(t.TempDir(), "nowhere") }
	if got := DetectBlizzardInstall(); len(got) != 0 {
		t.Errorf("installs = %v, want none", got)
	}
}
