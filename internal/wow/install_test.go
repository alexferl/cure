package wow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// makeInstall builds a fake WoW install rooted at dir with a single flavor.
func makeInstall(t *testing.T, dir string) Install {
	t.Helper()
	root := filepath.Join(dir, "World of Warcraft")
	flavor := filepath.Join(root, "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	writeFile(t, filepath.Join(addons, "SomeAddon", "SomeAddon.toc"), "## Interface: 16001\n## Title: Some Addon\n## Version: 2.0.0\n## Author: A\n## Notes: N\n## Dependencies: LibA, LibB\nSomeAddon.lua\n")
	writeFile(t, filepath.Join(addons, "SomeAddon", "SomeAddon.lua"), "-- code\n")
	writeFile(t, filepath.Join(addons, "Suffixed", "Suffixed_Forever.toc"), "## Interface: 16001\n## Title: Suffixed\n## Version: 1\n")
	writeFile(t, filepath.Join(addons, "Suffixed", "Suffixed.lua"), "-- code\n")
	writeFile(t, filepath.Join(addons, "Legacy", "Legacy.toc"), "## Interface: 11509\n## Title: Legacy\n## Version: 1\n")

	installs, err := Detect(root)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if len(installs) != 1 {
		t.Fatalf("expected 1 install, got %d", len(installs))
	}
	return installs[0]
}

func TestDetect(t *testing.T) {
	install := makeInstall(t, t.TempDir())

	if install.Flavor != FlavorForever {
		t.Errorf("flavor = %q, want %q", install.Flavor, FlavorForever)
	}
	if install.FlavorName != "Forever" {
		t.Errorf("flavor name = %q", install.FlavorName)
	}
	if install.Interface != interfaceVersions[FlavorForever] {
		t.Errorf("interface = %q, want %q", install.Interface, interfaceVersions[FlavorForever])
	}
	if !strings.HasSuffix(install.AddOnsPath, filepath.Join("Interface", "AddOns")) {
		t.Errorf("addons path = %q", install.AddOnsPath)
	}
}

func TestDetectMissing(t *testing.T) {
	if _, err := Detect(t.TempDir()); err == nil {
		t.Fatal("expected ErrNoInstall")
	}
}

func TestScanAddons(t *testing.T) {
	install := makeInstall(t, t.TempDir())

	addons, err := ScanAddons(install)
	if err != nil {
		t.Fatal(err)
	}
	if len(addons) != 3 {
		t.Fatalf("expected 3 addons, got %d", len(addons))
	}

	byFolder := map[string]Addon{}
	for _, addon := range addons {
		byFolder[addon.Folder] = addon
	}

	some := byFolder["SomeAddon"]
	if some.Title != "Some Addon" || some.Version != "2.0.0" || some.Author != "A" {
		t.Errorf("SomeAddon metadata = %+v", some)
	}
	if got := some.Dependencies; len(got) != 2 || got[0] != "LibA" || got[1] != "LibB" {
		t.Errorf("dependencies = %v", got)
	}
	if some.FileCount != 2 {
		t.Errorf("file count = %d, want 2", some.FileCount)
	}
	if some.OutOfDate(install.Interface) {
		t.Error("SomeAddon should be current")
	}
	if !byFolder["Legacy"].OutOfDate(install.Interface) {
		t.Error("Legacy should be out of date")
	}

	// The suffixed TOC should win over nothing, and the folder name is used.
	if suffixed := byFolder["Suffixed"]; suffixed.Title != "Suffixed" {
		t.Errorf("Suffixed title = %q", suffixed.Title)
	}
}

func TestScanAddonsStripsTOCMarkup(t *testing.T) {
	install := makeInstall(t, t.TempDir())
	writeFile(t, filepath.Join(install.AddOnsPath, "Grid2", "Grid2.toc"),
		"## Interface: 16001\n## Title: Grid2 |cd0ff7d0aOptions|r\n## Notes: See |cffff0000this|r.\n")

	addons, err := ScanAddons(install)
	if err != nil {
		t.Fatal(err)
	}
	var grid2 Addon
	for _, addon := range addons {
		if addon.Folder == "Grid2" {
			grid2 = addon
		}
	}
	if grid2.Title != "Grid2 Options" {
		t.Errorf("title = %q, want %q", grid2.Title, "Grid2 Options")
	}
	if grid2.Notes != "See this." {
		t.Errorf("notes = %q, want %q", grid2.Notes, "See this.")
	}
}

func TestScanAddonsSkipsNonAddons(t *testing.T) {
	install := makeInstall(t, t.TempDir())
	writeFile(t, filepath.Join(install.AddOnsPath, "NotAnAddon", "readme.txt"), "hi")

	addons, err := ScanAddons(install)
	if err != nil {
		t.Fatal(err)
	}
	for _, addon := range addons {
		if addon.Folder == "NotAnAddon" {
			t.Fatal("directory without a TOC should not be listed")
		}
	}
}

func TestChooseTOC(t *testing.T) {
	tests := []struct {
		name   string
		tocs   []string
		folder string
		want   string
	}{
		{"exact", []string{"Foo.toc", "Foo_Forever.toc"}, "Foo", "Foo.toc"},
		{"suffixed", []string{"Foo_Forever.toc", "Foo_Wrath.toc"}, "Foo", "Foo_Forever.toc"},
		{"case", []string{"FOO.toc"}, "foo", "FOO.toc"},
		{"fallback", []string{"Other.toc"}, "Foo", "Other.toc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := chooseTOC(tt.tocs, tt.folder); got != tt.want {
				t.Errorf("chooseTOC(%v, %q) = %q, want %q", tt.tocs, tt.folder, got, tt.want)
			}
		})
	}
}

func TestOutOfDate(t *testing.T) {
	tests := []struct {
		iface  string
		client string
		want   bool
	}{
		{"16001", "16001", false},
		{"16001, 11509", "11509", false},
		{"120107", "16001", true},
		{"", "16001", false},
		{"garbage", "16001", false},
	}
	for _, tt := range tests {
		addon := Addon{Interface: tt.iface}
		if got := addon.OutOfDate(tt.client); got != tt.want {
			t.Errorf("OutOfDate(%q, %q) = %v, want %v", tt.iface, tt.client, got, tt.want)
		}
	}
}
