package catalog

import (
	"context"
	"net/url"
	"strconv"
	"sync"
)

// CFCategory is a CurseForge addon category.
type CFCategory struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	IsClass      bool   `json:"isClass"`
	ClassID      int    `json:"classId"`
	DisplayIndex int    `json:"displayIndex"`
}

// categoryCache keeps the category list for the current API endpoint, since
// it changes rarely and the picker needs it on every Browse visit.
var categoryCache struct {
	mu         sync.Mutex
	endpoint   string
	categories []CFCategory
}

// GetCurseForgeCategories returns the WoW addon categories in display order,
// excluding the top-level "Addons" class grouping.
func GetCurseForgeCategories(ctx context.Context) ([]CFCategory, error) {
	endpoint := CurseForgeAPI

	categoryCache.mu.Lock()
	if categoryCache.endpoint == endpoint && categoryCache.categories != nil {
		categories := categoryCache.categories
		categoryCache.mu.Unlock()
		return categories, nil
	}
	categoryCache.mu.Unlock()

	params := url.Values{}
	params.Set("gameId", strconv.Itoa(cfGameID))

	var response struct {
		Data []CFCategory `json:"data"`
	}
	if err := cfGet(ctx, "/categories", params, &response); err != nil {
		return nil, err
	}

	categories := make([]CFCategory, 0, len(response.Data))
	for _, category := range response.Data {
		if category.IsClass || category.Name == "" {
			continue
		}
		categories = append(categories, category)
	}

	categoryCache.mu.Lock()
	if CurseForgeAPI == endpoint {
		categoryCache.endpoint = endpoint
		categoryCache.categories = categories
	}
	categoryCache.mu.Unlock()
	return categories, nil
}
