package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/wow"
)

func TestListAddonsDependencyGraphAndRemovalGuard(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "LibThing", "## Interface: 16001\n## Title: Lib Thing\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "Parent", "## Interface: 16001\n## Title: Parent Addon\n## Dependencies: LibThing\n")
	writeAddonTOC(t, addons, "Child", "## Interface: 16001\n## Title: Child Addon\n## Dependencies: Parent\n")

	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}
	list, err := app.ListAddons("")
	if err != nil {
		t.Fatal(err)
	}

	byFolder := make(map[string]AddonView, len(list.Addons))
	for _, addon := range list.Addons {
		byFolder[addon.Folder] = addon
	}

	if !hasRef(byFolder["Parent"].RequiredBy, "Child") {
		t.Errorf("Parent requiredBy = %+v", byFolder["Parent"].RequiredBy)
	}
	if !hasRef(byFolder["LibThing"].RequiredBy, "Parent") {
		t.Errorf("LibThing requiredBy = %+v", byFolder["LibThing"].RequiredBy)
	}
	if len(byFolder["Child"].RequiredBy) != 0 {
		t.Errorf("Child requiredBy = %+v", byFolder["Child"].RequiredBy)
	}

	if err := app.RemoveAddon("Parent"); err == nil || !strings.Contains(err.Error(), "Child Addon") {
		t.Errorf("remove Parent err = %v", err)
	}
	if err := app.RemoveAddon("LibThing"); err == nil || !strings.Contains(err.Error(), "Parent Addon") {
		t.Errorf("remove LibThing err = %v", err)
	}
	if err := app.RemoveAddon("Child"); err != nil {
		t.Errorf("remove Child: %v", err)
	}
	if _, err := os.Stat(filepath.Join(addons, "Child")); !os.IsNotExist(err) {
		t.Errorf("Child folder still exists: %v", err)
	}
}

func TestRemoveGuardForEmbeddedLibrary(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "Bundle", "## Interface: 16001\n## Title: Bundle\n")
	writeAddonTOC(t, addons, "Consumer", "## Interface: 16001\n## Title: Consumer\n## Dependencies: SharedLib\n")
	if err := os.MkdirAll(filepath.Join(addons, "Bundle", "Libs", "SharedLib"), 0o755); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}
	if err := app.RemoveAddon("Bundle"); err == nil || !strings.Contains(err.Error(), "Consumer") {
		t.Errorf("remove Bundle err = %v", err)
	}
}

func TestDependencyReport(t *testing.T) {
	addons := filepath.Join(t.TempDir(), "Interface", "AddOns")
	writeAddonTOC(t, addons, "LibOrphan", "## Interface: 16001\n## Title: Orphan Lib\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "LibUsed", "## Interface: 16001\n## Title: Used Lib\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "User", "## Interface: 16001\n## Title: User\n## Dependencies: LibUsed\n")
	writeAddonTOC(t, addons, "LibDup", "## Interface: 16001\n## Title: Duplicate Lib\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "Other", "## Interface: 16001\n## Title: Other Addon\n")
	writeAddonTOC(t, addons, "Ace3", "## Interface: 16001\n## Title: Ace3\n## Category: Libraries\n")
	writeAddonTOC(t, addons, "LibOptional", "## Interface: 16001\n## Title: Optional Lib\n## IsLibrary: 1\n")
	writeAddonTOC(t, addons, "OptionalUser", "## Interface: 16001\n## Title: Optional User\n## OptionalDeps: LibOptional\n")
	if err := os.MkdirAll(filepath.Join(addons, "Other", "Libs", "LibDup"), 0o755); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{AddOnsPath: addons, Interface: "16001"}}
	report, err := app.GetDependencyReport()
	if err != nil {
		t.Fatal(err)
	}

	if findIssue(report.OrphanedLibraries, "LibOrphan") == nil {
		t.Errorf("LibOrphan not reported: %+v", report.OrphanedLibraries)
	}
	if findIssue(report.OrphanedLibraries, "Ace3") == nil {
		t.Errorf("Ace3 not reported: %+v", report.OrphanedLibraries)
	}
	if findIssue(report.OrphanedLibraries, "LibUsed") != nil {
		t.Errorf("LibUsed reported as orphan: %+v", report.OrphanedLibraries)
	}
	if findIssue(report.OrphanedLibraries, "LibOptional") != nil {
		t.Errorf("LibOptional reported as orphan: %+v", report.OrphanedLibraries)
	}
	duplicate := findIssue(report.DuplicateLibraries, "LibDup")
	if duplicate == nil {
		t.Fatalf("LibDup not reported as duplicate: %+v", report.DuplicateLibraries)
	}
	if !strings.Contains(duplicate.Detail, "Other Addon") {
		t.Errorf("duplicate detail = %q", duplicate.Detail)
	}
}

func hasRef(refs []AddonRef, folder string) bool {
	for _, ref := range refs {
		if ref.Folder == folder {
			return true
		}
	}
	return false
}

func findIssue(issues []DependencyIssue, folder string) *DependencyIssue {
	for i := range issues {
		if issues[i].Folder == folder {
			return &issues[i]
		}
	}
	return nil
}
