//go:build live

package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// Run with:
//
//	go test -tags live . -run TestLive -v

func TestLiveAppSearch(t *testing.T) {
	app := &App{}

	results, err := app.Search("details", 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, result := range results {
		if result.Source == "curseforge" && result.Name == "Details! Damage Meter" {
			found = true
		}
	}
	if !found {
		t.Errorf("Details! Damage Meter not in %d results", len(results))
	}

	// An explicit slug resolves to the project directly, first in the list.
	results, err = app.Search("addon:details", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 {
		t.Fatal("no results for explicit slug")
	}
	if results[0].Source != "curseforge" || results[0].Slug != "details" || results[0].ID != 61284 {
		t.Errorf("first result = %+v", results[0])
	}

	// A pasted project URL does the same.
	results, err = app.Search("https://www.curseforge.com/wow/addons/details", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 || results[0].Slug != "details" {
		t.Errorf("pasted URL result = %+v", results)
	}

	// A category can be browsed without a search term.
	results, err = app.Search("", 1001)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 {
		t.Error("no addons returned for category 1001")
	}

	// With a selected flavor, search is restricted to that game version.
	app.install = &wow.Install{Flavor: wow.FlavorForever, FlavorName: "Forever", Interface: "16001"}
	results, err = app.Search("lfg", 0)
	if err != nil {
		t.Fatal(err)
	}
	found = false
	for _, result := range results {
		if result.Slug == "lfg-how-it-should-be" {
			found = true
		}
	}
	if !found {
		t.Errorf("LFG not in Forever-filtered results: %d results", len(results))
	}
}

func TestLiveAppGetCurseForgeProject(t *testing.T) {
	app := &App{}
	project, err := app.GetCurseForgeProject("details")
	if err != nil {
		t.Fatal(err)
	}
	if project.ID != 61284 {
		t.Errorf("id = %d", project.ID)
	}
	if project.Download == nil || project.Download.DownloadURL == "" {
		t.Errorf("download = %+v", project.Download)
	}
}

func TestLiveAppInstallCurseForge(t *testing.T) {
	root := t.TempDir()
	flavorDir := filepath.Join(root, "_retail_")
	addons := filepath.Join(flavorDir, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{
		Root:       root,
		Flavor:     wow.FlavorRetail,
		FlavorName: "Retail",
		Path:       flavorDir,
		Interface:  "16001", // Forever; LFG's files are tagged 1.60.1
		AddOnsPath: addons,
	}}

	result, err := app.InstallCurseForge("lfg-how-it-should-be", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Folder == "" || result.Files == 0 {
		t.Errorf("result = %+v", result)
	}

	dir := filepath.Join(addons, result.Folder)
	manifest, err := catalog.ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != "curseforge" || manifest.FileID == 0 || manifest.Version == "" {
		t.Errorf("manifest = %+v", manifest)
	}
	if manifest.Interface != "16001" {
		t.Errorf("manifest interface = %q", manifest.Interface)
	}

	// A freshly installed addon is not out of date.
	info, err := catalog.CheckForUpdate(context.Background(), result.Folder, dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if info.Available {
		t.Errorf("fresh install reported out of date: %+v", info)
	}

	// Make the addon look like it was installed by another tool, then adopt
	// it back using its fingerprint.
	if err := os.Remove(filepath.Join(dir, catalog.ManifestName)); err != nil {
		t.Fatal(err)
	}
	adopted, err := app.AdoptAddons()
	if err != nil {
		t.Fatal(err)
	}
	if adopted.Scanned != 1 || adopted.Matched != 1 || adopted.Unmatched != 0 {
		t.Errorf("adopt result = %+v", adopted)
	}
	manifest, err = catalog.ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Source != "curseforge" || manifest.Slug != "lfg-how-it-should-be" ||
		manifest.ProjectID != 1811732 || manifest.FileID != 9952540 {
		t.Errorf("adopted manifest = %+v", manifest)
	}

	// The same project has no Retail file, so installing it into a Retail
	// install must fail rather than silently pick another flavor's file.
	app.install.Interface = "120107"
	_, err = app.InstallCurseForge("lfg-how-it-should-be", "", "")
	if !errors.Is(err, catalog.ErrNoCompatibleFile) {
		t.Errorf("retail install err = %v, want ErrNoCompatibleFile", err)
	}
}

func TestLiveAppVersionAndChannel(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	root := t.TempDir()
	flavorDir := filepath.Join(root, "_forever_")
	addons := filepath.Join(flavorDir, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{
		Root:       root,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Path:       flavorDir,
		Interface:  "16001",
		AddOnsPath: addons,
	}}

	// Pick an older file explicitly: LFG 1.9.1.
	result, err := app.InstallCurseForgeFile("lfg-how-it-should-be", 9919926, "stable")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(addons, result.Folder)
	manifest, err := catalog.ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 9919926 || manifest.Channel != "stable" {
		t.Errorf("manifest = %+v", manifest)
	}

	// The newer stable file is offered as an update.
	info, err := catalog.CheckForUpdate(context.Background(), result.Folder, dir, "1.60.1")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.LatestVersion == manifest.Version {
		t.Errorf("update info = %+v", info)
	}

	// Updating moves to the latest stable file and keeps the channel.
	if _, err := app.UpdateAddon(result.Folder); err != nil {
		t.Fatal(err)
	}
	manifest, err = catalog.ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.FileID != 9952540 || manifest.Channel != "stable" {
		t.Errorf("updated manifest = %+v", manifest)
	}

	// The channel preference is remembered.
	if err := app.SetAddonChannel(result.Folder, "beta"); err != nil {
		t.Fatal(err)
	}
	manifest, err = catalog.ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Channel != "beta" {
		t.Errorf("channel = %q", manifest.Channel)
	}
}

func TestLiveAppProjectDetails(t *testing.T) {
	app := &App{}
	details, err := app.GetProjectDetails("", "details")
	if err != nil {
		t.Fatal(err)
	}
	if details.Description == "" {
		t.Error("no description")
	}
	if len(details.Screenshots) == 0 {
		t.Error("no screenshots")
	}
	if details.Changelog == "" || details.ChangelogVersion == "" {
		t.Errorf("changelog = %q (%q)", details.ChangelogVersion, details.Changelog)
	}
}
