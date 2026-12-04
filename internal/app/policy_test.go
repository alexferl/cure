package app

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestSetAddonPolicy(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	folder := filepath.Join(addons, "SomeAddon")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	writeChannelManifest(t, folder, catalog.Manifest{
		Source: "curseforge", Slug: "some-addon", FileID: 1, Version: "1.0.0",
	})
	app := &App{install: &wow.Install{AddOnsPath: addons}}

	for _, policy := range []string{"auto", "notify", "hold", "pin"} {
		if err := app.SetAddonPolicy("SomeAddon", policy); err != nil {
			t.Fatal(err)
		}
		manifest, err := catalog.ReadManifest(folder)
		if err != nil {
			t.Fatal(err)
		}
		if manifest.Policy != policy || manifest.UpdatePolicy() != policy {
			t.Errorf("policy = %q, effective = %q, want %q", manifest.Policy, manifest.UpdatePolicy(), policy)
		}
	}

	if err := app.SetAddonPolicy("SomeAddon", "sometimes"); err == nil {
		t.Error("expected an unknown-policy error")
	}
	if err := app.SetAddonPolicy("Missing", "auto"); err == nil {
		t.Error("expected an error for an untracked addon")
	}
}

func TestUpdateAddonRefusesHeldPolicies(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	folder := filepath.Join(addons, "SomeAddon")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	app := &App{install: &wow.Install{AddOnsPath: addons}}

	for _, policy := range []string{"hold", "pin"} {
		writeChannelManifest(t, folder, catalog.Manifest{
			Source: "curseforge", Slug: "some-addon", FileID: 1, Version: "1.0.0", Policy: policy,
		})
		if _, err := app.UpdateAddon("SomeAddon"); err == nil ||
			!strings.Contains(err.Error(), "on hold") {
			t.Errorf("policy %q err = %v", policy, err)
		}
	}
}

func TestAutoUpdateSkipsNotifyPolicy(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	var downloads int32
	server := newAutoUpdateServer(t, &downloads)
	defer server.Close()
	withCatalogEndpoint(t, server.URL)

	old := isGameRunning
	isGameRunning = func() bool { return false }
	t.Cleanup(func() { isGameRunning = old })

	app := newDependencyTestApp(t)
	settings := defaultSettings()
	settings.AutoUpdate = true
	if err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	addons := app.install.AddOnsPath
	writeAddonTOC(t, addons, "Some", "## Interface: 16001\n## Title: Some\n## Version: 1.0\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Some"), catalog.Manifest{
		Source: "curseforge", Slug: "some", ProjectID: 1, FileID: 10, Version: "1.0",
		Interface: "16001", Policy: "notify",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := app.AutoUpdateAddons()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Updated) != 0 || atomic.LoadInt32(&downloads) != 0 {
		t.Errorf("notify addon was auto-updated: %+v", result)
	}

	// A manual update is still allowed, and keeps the notify policy.
	if _, err := app.UpdateAddon("Some"); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&downloads) != 1 {
		t.Errorf("downloads = %d, want 1", downloads)
	}
	manifest, err := catalog.ReadManifest(filepath.Join(addons, "Some"))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.UpdatePolicy() != "notify" {
		t.Errorf("policy after update = %q", manifest.UpdatePolicy())
	}
}
