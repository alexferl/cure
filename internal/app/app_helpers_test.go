package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCurseForgeSlug(t *testing.T) {
	tests := []struct {
		query string
		want  string
	}{
		{"addon:weakauras-2", "weakauras-2"},
		{"  addon:lfg-how-it-should-be/ ", "lfg-how-it-should-be"},
		{"addon:", ""},
		{"https://www.curseforge.com/wow/addons/weakauras-2", "weakauras-2"},
		{"https://www.curseforge.com/wow/addons/weakauras-2/files", "weakauras-2"},
		{"https://www.curseforge.com/wow/addons/", ""},
		{"https://example.com/addons/weakauras-2", ""},
		{"weakauras-2", ""}, // bare queries are searched, not auto-resolved
		{"", ""},
	}
	for _, tt := range tests {
		if got := curseForgeSlug(tt.query); got != tt.want {
			t.Errorf("curseForgeSlug(%q) = %q, want %q", tt.query, got, tt.want)
		}
	}
}

func TestSelectInstallSwitchesFlavor(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	root := t.TempDir()
	for _, flavor := range []string{"_retail_", "_forever_"} {
		if err := os.MkdirAll(filepath.Join(root, flavor, "Interface", "AddOns"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	app := &App{}
	info, err := app.SelectInstall(filepath.Join(root, "_forever_"))
	if err != nil {
		t.Fatal(err)
	}
	if !info.Detected || info.Flavor != "forever" || info.Name != "Forever" {
		t.Errorf("install = %+v", info)
	}
	if app.currentInstall() == nil || app.currentInstall().Path != filepath.Join(root, "_forever_") {
		t.Errorf("current install = %+v", app.currentInstall())
	}

	// The exact flavor folder is remembered, not just the WoW root.
	saved, err := os.ReadFile(installConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(saved)); got != filepath.Join(root, "_forever_") {
		t.Errorf("saved install = %q", got)
	}
}
