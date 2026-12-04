package catalog

import (
	"errors"
	"os"
	"strings"
)

// CurseForgeAPI is the keyless CurseForge mirror used by default. It serves
// the official v1 API shape without requiring an x-api-key. (The mirror used
// to live under /v1/cf; it now redirects that prefix away, so use /v1.)
//
// CURE_CF_API overrides it, and CURE_CF_MIRRORS adds comma-separated fallback
// base URLs that are tried when the primary fails.
var CurseForgeAPI = envDefault("CURE_CF_API", "https://api.curse.tools/v1")

// CurseForgeMirrors are fallback CurseForge API base URLs.
var CurseForgeMirrors = splitEndpoints(os.Getenv("CURE_CF_MIRRORS"))

func envDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func splitEndpoints(raw string) []string {
	var endpoints []string
	for _, value := range strings.Split(raw, ",") {
		if value = strings.TrimSpace(value); value != "" {
			endpoints = append(endpoints, value)
		}
	}
	return endpoints
}

func curseForgeEndpoints() []string {
	endpoints := make([]string, 0, 1+len(CurseForgeMirrors))
	seen := make(map[string]bool, 1+len(CurseForgeMirrors))
	add := func(endpoint string) {
		endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
		if endpoint == "" || seen[endpoint] {
			return
		}
		seen[endpoint] = true
		endpoints = append(endpoints, endpoint)
	}
	add(CurseForgeAPI)
	for _, mirror := range CurseForgeMirrors {
		add(mirror)
	}
	return endpoints
}

// cfGameID is the WoW game ID in the CurseForge API.
const cfGameID = 1

// ErrAPIUnavailable means the CurseForge mirror did not respond usefully.
var ErrAPIUnavailable = errors.New("curseforge api unavailable")

// ErrNoCompatibleFile means a project exists but publishes no file for the
// game version Cure asked for.
var ErrNoCompatibleFile = errors.New("no file for this game version")
