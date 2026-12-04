package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestSetAddonChannel(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	folder := filepath.Join(addons, "SomeAddon")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	app := &App{install: &wow.Install{AddOnsPath: addons}}

	writeChannelManifest(t, folder, catalog.Manifest{
		Source: "curseforge", Slug: "some-addon", FileID: 1, Version: "1.0.0",
	})

	if err := app.SetAddonChannel("SomeAddon", "beta"); err != nil {
		t.Fatal(err)
	}
	manifest, err := catalog.ReadManifest(folder)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Channel != "beta" {
		t.Errorf("channel = %q", manifest.Channel)
	}

	if err := app.SetAddonChannel("SomeAddon", "nightly"); err == nil {
		t.Error("expected an unknown-channel error")
	}

	// GitHub addons have no release channels.
	writeChannelManifest(t, folder, catalog.Manifest{Source: "github", Slug: "owner/repo", Tag: "v1.0.0"})
	if err := app.SetAddonChannel("SomeAddon", "beta"); err == nil {
		t.Error("expected GitHub addons to be rejected")
	}
}

func writeChannelManifest(t *testing.T, dir string, manifest catalog.Manifest) {
	t.Helper()
	if err := catalog.WriteManifest(dir, manifest); err != nil {
		t.Fatal(err)
	}
}
