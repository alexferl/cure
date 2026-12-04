package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestHealthReport(t *testing.T) {
	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")

	writeAddonTOC(t, addons, "Good", "## Interface: 16001\n## Title: Good\n")
	writeAddonTOC(t, addons, "Outdated", "## Interface: 120107\n## Title: Outdated\n")
	writeAddonTOC(t, addons, "NoIface", "## Title: No Interface\n")
	writeAddonTOC(t, addons, "Plain", "## Interface: 16001\n## Title: Plain\n")
	writeAddonTOC(t, addons, "LibOrphan", "## Interface: 16001\n## Title: Orphan Lib\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "LibDup", "## Interface: 16001\n## Title: Duplicate Lib\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "Other", "## Interface: 16001\n## Title: Other Addon\n")
	if err := os.MkdirAll(filepath.Join(addons, "Other", "Libs", "LibDup"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeBrokenTOCManifest(t, addons, "Good", catalog.Manifest{
		Source: "curseforge", Slug: "good", FileID: 1, Version: "1.0", Interface: "16001",
	})
	writeBrokenTOCManifest(t, addons, "Outdated", catalog.Manifest{
		Source: "curseforge", Slug: "outdated", FileID: 2, Version: "1.0", Interface: "120107",
	})

	// Built-in addons and folders without a TOC should not be reported.
	if err := os.MkdirAll(filepath.Join(addons, "Blizzard_Builtin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(addons, "NoTOC"), 0o755); err != nil {
		t.Fatal(err)
	}

	savedVariables := filepath.Join(flavor, "WTF", "Account", "ACCOUNT", "SavedVariables", "Big.lua")
	if err := os.MkdirAll(filepath.Dir(savedVariables), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(savedVariables, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(savedVariables, oversizedSavedVariablesBytes+1); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{
		Path:       flavor,
		AddOnsPath: addons,
		Interface:  "16001",
	}}
	report, err := app.GetHealthReport()
	if err != nil {
		t.Fatal(err)
	}

	if report.Scanned != 7 {
		t.Errorf("scanned = %d, want 7", report.Scanned)
	}
	if findHealthIssue(report, "broken-toc", "NoTOC") == nil {
		t.Errorf("NoTOC not reported: %+v", report.Issues)
	}
	if findHealthIssue(report, "broken-toc", "NoIface") == nil {
		t.Errorf("NoIface not reported: %+v", report.Issues)
	}
	if findHealthIssue(report, "interface", "Outdated") == nil {
		t.Errorf("Outdated not reported: %+v", report.Issues)
	}
	if findHealthIssue(report, "interface", "Good") != nil {
		t.Errorf("Good reported as outdated: %+v", report.Issues)
	}
	if findHealthIssue(report, "untracked", "Plain") == nil {
		t.Errorf("Plain not reported as untracked: %+v", report.Issues)
	}
	if findHealthIssue(report, "orphan-library", "LibOrphan") == nil {
		t.Errorf("LibOrphan not reported: %+v", report.Issues)
	}
	duplicate := findHealthIssue(report, "duplicate-library", "LibDup")
	if duplicate == nil || !strings.Contains(duplicate.Detail, "Other Addon") {
		t.Errorf("LibDup duplicate = %+v", duplicate)
	}
	saved := findHealthIssue(report, "saved-variables", "")
	if saved == nil || saved.Size <= oversizedSavedVariablesBytes || saved.Title != "Big.lua" {
		t.Errorf("saved variables = %+v", saved)
	}
	if findHealthIssue(report, "broken-toc", "Blizzard_Builtin") != nil ||
		findHealthIssue(report, "untracked", "Blizzard_Builtin") != nil {
		t.Errorf("Blizzard folder reported: %+v", report.Issues)
	}
}

func TestDuplicateFolderIssues(t *testing.T) {
	issues := duplicateFolderIssues([]string{"Foo", "foo", "Bar"})
	if len(issues) != 2 {
		t.Fatalf("issues = %+v", issues)
	}
	for _, issue := range issues {
		if issue.Kind != "duplicate-folder" || !strings.Contains(issue.Detail, "collides") {
			t.Errorf("issue = %+v", issue)
		}
	}
}

func TestHealthReportNoInstall(t *testing.T) {
	if _, err := (&App{}).GetHealthReport(); !errors.Is(err, wow.ErrNoInstall) {
		t.Errorf("err = %v, want no-install", err)
	}
}

func writeBrokenTOCManifest(t *testing.T, addons, folder string, manifest catalog.Manifest) {
	t.Helper()
	if err := catalog.WriteManifest(filepath.Join(addons, folder), manifest); err != nil {
		t.Fatal(err)
	}
}

func findHealthIssue(report HealthReport, kind, folder string) *HealthIssue {
	for i := range report.Issues {
		if report.Issues[i].Kind == kind && report.Issues[i].Folder == folder {
			return &report.Issues[i]
		}
	}
	return nil
}
