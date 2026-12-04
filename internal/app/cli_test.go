package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
)

func TestRunCLIHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	handled, code := runCLI([]string{"help"}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("handled = %v, code = %d", handled, code)
	}
	if !strings.Contains(stdout.String(), "cure update --all") {
		t.Errorf("usage = %q", stdout.String())
	}

	handled, _ = runCLI([]string{"--hidden"}, &stdout, &stderr)
	if handled {
		t.Error("a GUI flag was handled as a CLI command")
	}

	stdout.Reset()
	handled, code = runCLI([]string{"version"}, &stdout, &stderr)
	if !handled || code != 0 || !strings.HasPrefix(stdout.String(), "Cure ") {
		t.Errorf("version output = %q", stdout.String())
	}
}

func TestRunCLIUpdateCheckAndAll(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Cleanup(func() { catalog.SetCacheDir("") })

	oldRunning := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = oldRunning })

	root := t.TempDir()
	flavor := filepath.Join(root, "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10,
		Version: "1.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(appConfigDir(), "install")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(flavor+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var downloads int32
	server := newAutoUpdateServer(t, &downloads)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	var stdout, stderr bytes.Buffer
	handled, code := runCLI([]string{"update", "--check"}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("check handled = %v, code = %d, stderr = %s", handled, code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Some: 1.0 -> Some-2.0") {
		t.Errorf("check output = %q", stdout.String())
	}
	if atomic.LoadInt32(&downloads) != 0 {
		t.Error("check mode downloaded an addon")
	}

	stdout.Reset()
	handled, code = runCLI([]string{"update", "--all"}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("update handled = %v, code = %d, stderr = %s", handled, code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Updated Some to Some-2.0.") {
		t.Errorf("update output = %q", stdout.String())
	}
	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Some"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 20 {
		t.Errorf("manifest file id = %d, want 20", manifest.FileID)
	}
	if atomic.LoadInt32(&downloads) != 1 {
		t.Errorf("downloads = %d, want 1", downloads)
	}
}
