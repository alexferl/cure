//go:build live

package catalog

import (
	"context"
	"testing"
)

// These tests hit the real keyless CurseForge API and are excluded from
// normal test runs. Run them with:
//
//	go test -tags live ./internal/catalog -run TestLive -v

func TestLiveSearchCurseForge(t *testing.T) {
	// LFG publishes a file tagged for the Forever flavor (1.60.1), so a
	// flavor-filtered search must find it.
	results, err := SearchCurseForge(context.Background(), "lfg", "1.60.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 {
		t.Fatal("no results")
	}
	found := false
	for _, result := range results {
		if result.Name == "LFG - How It Should Be" {
			found = true
		}
	}
	if !found {
		t.Errorf("LFG not in %d Forever-filtered results", len(results))
	}
}

func TestLiveGetCurseForgeMod(t *testing.T) {
	project, err := GetCurseForgeMod(context.Background(), "details")
	if err != nil {
		t.Fatal(err)
	}
	if project.ID != 61284 || project.Title == "" {
		t.Errorf("project = %+v", project)
	}
	if project.Download == nil || project.Download.DownloadURL == "" {
		t.Errorf("download = %+v", project.Download)
	}
	if len(project.Files) == 0 {
		t.Error("no files")
	}
}
