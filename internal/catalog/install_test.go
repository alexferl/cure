package catalog

import (
	"archive/zip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeZip writes a zip archive from a map of name -> contents. A name ending
// in "/" is an empty directory.
func makeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for name, content := range files {
		if strings.HasSuffix(name, "/") {
			if _, err := zw.Create(name); err != nil {
				t.Fatal(err)
			}
			continue
		}
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestInspect(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "addon.zip")
	makeZip(t, archive, map[string]string{
		"Foo/Foo.toc":                    "## Title: Foo\n## Version: 1.2.3\n## Interface: 16001\n",
		"Foo/core.lua":                   "--",
		"Foo/Libs/LibX-1.0/LibX-1.0.toc": "## Title: LibX\n",
		"Bar/Bar_Forever.toc":            "## Title: Bar\n## Version: 2\n",
		"README.md":                      "not an addon",
	})

	dirs, err := Inspect(archive)
	if err != nil {
		t.Fatal(err)
	}

	byFolder := map[string]AddonDir{}
	for _, d := range dirs {
		byFolder[d.Folder] = d
	}
	if len(byFolder) != 2 {
		t.Fatalf("expected 2 addons, got %v", dirs)
	}
	if foo := byFolder["Foo"]; foo.TOC.Title != "Foo" || foo.TOC.Version != "1.2.3" || foo.TOC.Interface != "16001" {
		t.Errorf("Foo = %+v", foo)
	}
	if _, ok := byFolder["Bar"]; !ok {
		t.Error("Bar (suffixed TOC) not found")
	}
}

func TestInspectNoAddon(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "empty.zip")
	makeZip(t, archive, map[string]string{
		"README.md":     "hi",
		"Foo/other.toc": "## Title: x\n", // TOC base does not match folder
	})

	if _, err := Inspect(archive); err != ErrNoAddonInArchive {
		t.Fatalf("err = %v, want %v", err, ErrNoAddonInArchive)
	}
}

func TestInspectIgnoresEmbeddedLibraries(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "addon.zip")
	// Grid2 ships LibCustomGlow-1.0 and LibStub under Grid2/Libs, each with a
	// TOC matching its own folder name. Those are part of Grid2, not separate
	// addons, and Extract only writes top-level folders.
	makeZip(t, archive, map[string]string{
		"Grid2/Grid2.toc": "## Title: Grid2\n",
		"Grid2/Libs/LibCustomGlow-1.0/LibCustomGlow-1.0.toc": "## Title: LibCustomGlow\n",
		"Grid2/Libs/LibStub/LibStub.toc":                     "## Title: LibStub\n",
	})

	dirs, err := Inspect(archive)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0].Folder != "Grid2" {
		t.Fatalf("dirs = %+v, want only Grid2", dirs)
	}

	addons := filepath.Join(dir, "AddOns")
	if err := Extract(archive, addons, []string{dirs[0].Folder}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(addons, "Grid2", "Libs", "LibCustomGlow-1.0", "LibCustomGlow-1.0.toc")); err != nil {
		t.Errorf("embedded library not extracted with parent: %v", err)
	}
}

func TestExtractMissingFolder(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "addon.zip")
	makeZip(t, archive, map[string]string{"Foo/Foo.toc": "## Title: Foo\n"})

	err := Extract(archive, t.TempDir(), []string{"Foo", "Bar"})
	if err == nil || !strings.Contains(err.Error(), `"Bar" not found in archive`) {
		t.Fatalf("err = %v, want missing-folder error", err)
	}
}

func TestExtract(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "addon.zip")
	makeZip(t, archive, map[string]string{
		"Foo/":            "",
		"Foo/Foo.toc":     "## Title: Foo\n",
		"Foo/core.lua":    "-- core",
		"Foo/Libs/L.lua":  "-- lib",
		"Other/Other.toc": "## Title: Other\n",
	})

	addons := filepath.Join(dir, "AddOns")
	// Pre-existing version of the addon should be replaced.
	if err := os.MkdirAll(filepath.Join(addons, "Foo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(addons, "Foo", "stale.lua"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Extract(archive, addons, []string{"Foo"}); err != nil {
		t.Fatal(err)
	}

	body, err := os.ReadFile(filepath.Join(addons, "Foo", "core.lua"))
	if err != nil || string(body) != "-- core" {
		t.Fatalf("core.lua = %q, %v", body, err)
	}
	if _, err := os.Stat(filepath.Join(addons, "Foo", "Libs", "L.lua")); err != nil {
		t.Errorf("nested file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(addons, "Foo", "stale.lua")); !os.IsNotExist(err) {
		t.Error("stale file should have been removed")
	}
	if _, err := os.Stat(filepath.Join(addons, "Other")); !os.IsNotExist(err) {
		t.Error("unselected addon should not be extracted")
	}

	// No temp directories left behind.
	entries, _ := os.ReadDir(addons)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".cure-") {
			t.Errorf("leftover staging dir %q", entry.Name())
		}
	}
}

func TestExtractSkipsTraversal(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "addon.zip")
	makeZip(t, archive, map[string]string{
		"Foo/Foo.toc":          "## Title: Foo\n",
		"Foo/../../escape.txt": "pwned",
	})

	addons := filepath.Join(dir, "AddOns")
	if err := Extract(archive, addons, []string{"Foo"}); err != nil {
		t.Fatal(err)
	}
	// The unsafe entry is skipped; the safe ones still extract.
	if _, statErr := os.Stat(filepath.Join(addons, "Foo", "Foo.toc")); statErr != nil {
		t.Errorf("safe entry missing: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "escape.txt")); !os.IsNotExist(statErr) {
		t.Fatal("path traversal escaped the destination")
	}
}

func TestExtractSkipsBackslashTraversal(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "addon.zip")
	makeZip(t, archive, map[string]string{
		"Foo/Foo.toc":       "## Title: Foo\n",
		`Foo/..\escape.txt`: "pwned",
	})

	addons := filepath.Join(dir, "AddOns")
	if err := Extract(archive, addons, []string{"Foo"}); err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(filepath.Join(addons, "Foo", "Foo.toc")); statErr != nil {
		t.Errorf("safe entry missing: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(addons, "Foo", `..\escape.txt`)); !os.IsNotExist(statErr) {
		t.Fatal("backslash path traversal was extracted")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "escape.txt")); !os.IsNotExist(statErr) {
		t.Fatal("backslash path traversal escaped the destination")
	}
}

func TestExtractRejectsUnsafeFolder(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "addon.zip")
	makeZip(t, archive, map[string]string{"Foo/Foo.toc": "## Title: Foo\n"})

	err := Extract(archive, t.TempDir(), []string{"../Foo"})
	if err == nil || !strings.Contains(err.Error(), "invalid addon folder") {
		t.Fatalf("err = %v, want invalid-folder error", err)
	}
}

func TestRemoveAddon(t *testing.T) {
	dir := t.TempDir()
	addon := filepath.Join(dir, "Foo")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, bad := range []string{"", ".", "..", "a/b", `a\b`} {
		if err := RemoveAddon(dir, bad); err == nil {
			t.Errorf("RemoveAddon(%q) should fail", bad)
		}
	}
	if err := RemoveAddon(dir, "Foo"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(addon); !os.IsNotExist(err) {
		t.Error("addon not removed")
	}
}

func TestCDNURL(t *testing.T) {
	file := CFFile{ID: 9952540, Name: "LFG-How-It-Should-Be-1.9.4.zip"}
	want := "https://mediafilez.forgecdn.net/files/9952/540/LFG-How-It-Should-Be-1.9.4.zip"
	if got := file.CDNURL(); got != want {
		t.Errorf("CDNURL = %q, want %q", got, want)
	}
}

func TestLatestGitHubRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/releases/latest" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{
			"tag_name": "v4.2.0",
			"assets": [
				{"name": "notes.txt", "browser_download_url": "https://example.com/notes.txt"},
				{"name": "Addon-4.2.0.zip", "browser_download_url": "https://example.com/Addon-4.2.0.zip", "size": 123}
			]
		}`))
	}))
	defer server.Close()

	old := GitHubEndpoint
	GitHubEndpoint = server.URL
	defer func() { GitHubEndpoint = old }()

	release, err := LatestGitHubRelease(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if release.Tag != "v4.2.0" || release.Version != "4.2.0" || release.Name != "Addon-4.2.0.zip" {
		t.Errorf("release = %+v", release)
	}
}

func TestDownload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("zip-bytes"))
	}))
	defer server.Close()

	archive, err := Download(context.Background(), server.URL+"/addon.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()

	data, err := os.ReadFile(archive.Path)
	if err != nil || string(data) != "zip-bytes" {
		t.Fatalf("downloaded %q, %v", data, err)
	}
}
