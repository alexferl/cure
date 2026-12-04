package app

import (
	"fmt"
	"strings"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

const maxSimilarAddons = 6

// GetSimilarAddons suggests CurseForge projects from the same category as the
// selected project, falling back to a title search when category metadata is
// unavailable. Suggestions are filtered to the selected game flavor.
func (a *App) GetSimilarAddons(slug string) ([]catalog.SearchResult, error) {
	install := a.currentInstall()
	if install == nil {
		return nil, wow.ErrNoInstall
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, fmt.Errorf("choose an addon first")
	}
	ctx := a.currentContext()
	project, err := catalog.GetCurseForgeMod(ctx, slug)
	if err != nil {
		return nil, err
	}
	gameVersion := catalog.GameVersion(install.Interface)

	categoryID := 0
	if categories, err := catalog.GetCurseForgeCategories(ctx); err == nil {
		for _, wanted := range project.Categories {
			for _, category := range categories {
				if strings.EqualFold(category.Name, wanted) {
					categoryID = category.ID
					break
				}
			}
			if categoryID != 0 {
				break
			}
		}
	}

	results := []catalog.SearchResult{}
	seen := map[string]bool{strings.ToLower(slug): true}
	appendResults := func(found []catalog.SearchResult) {
		for _, result := range found {
			key := strings.ToLower(result.Slug)
			if result.Source != "curseforge" || key == "" || seen[key] {
				continue
			}
			seen[key] = true
			results = append(results, result)
			if len(results) >= maxSimilarAddons {
				return
			}
		}
	}

	var categoryErr error
	if categoryID != 0 {
		found, err := catalog.SearchCurseForge(ctx, "", gameVersion, categoryID)
		if err != nil {
			categoryErr = err
		} else {
			appendResults(found)
		}
	}
	if len(results) < maxSimilarAddons {
		found, err := catalog.SearchCurseForge(ctx, project.Title, gameVersion, 0)
		if err != nil {
			if len(results) == 0 && categoryErr != nil {
				return nil, categoryErr
			}
			if len(results) == 0 {
				return nil, err
			}
		} else {
			appendResults(found)
		}
	}
	return results, nil
}
