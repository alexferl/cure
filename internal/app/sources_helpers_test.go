package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/wow"
)

func newSourceTestApp(t *testing.T, interfaceVersion string) *App {
	t.Helper()
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	return &App{install: &wow.Install{
		Flavor:     wow.FlavorRetail,
		FlavorName: "Retail",
		Interface:  interfaceVersion,
		AddOnsPath: addons,
	}}
}
