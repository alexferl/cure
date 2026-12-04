package app

import (
	"strings"
	"testing"
)

func TestParseDeepLink(t *testing.T) {
	cases := []struct {
		raw    string
		slug   string
		source string
		ok     bool
	}{
		{"cure://install/weakauras-2", "weakauras-2", "curseforge", true},
		{"CURE://INSTALL/WeakAuras-2", "WeakAuras-2", "curseforge", true},
		{"cure://install/owner/repo", "owner/repo", "github", true},
		{"cure://install/owner/repo/", "owner/repo", "github", true},
		{"cure://install/", "", "", false},
		{"cure://install/owner/repo/extra", "", "", false},
		{"cure://update/all", "", "", false},
		{"https://install/weakauras-2", "", "", false},
		{"cure://install/../evil", "", "", false},
		{"cure://install/bad slug", "", "", false},
		{"", "", "", false},
	}
	for _, tc := range cases {
		link, err := parseDeepLink(tc.raw)
		if tc.ok {
			if err != nil {
				t.Errorf("parseDeepLink(%q): %v", tc.raw, err)
				continue
			}
			if link.Kind != "install" || link.Slug != tc.slug || link.Source != tc.source {
				t.Errorf("parseDeepLink(%q) = %+v", tc.raw, link)
			}
			continue
		}
		if err == nil {
			t.Errorf("parseDeepLink(%q) succeeded: %+v", tc.raw, link)
		}
	}
}

func TestDeepLinkLifecycle(t *testing.T) {
	var emitted []DeepLink
	old := emitDeepLinkEvent
	emitDeepLinkEvent = func(link DeepLink) { emitted = append(emitted, link) }
	t.Cleanup(func() { emitDeepLinkEvent = old })

	app := &App{}
	if err := app.handleDeepLink("cure://install/weakauras-2"); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 0 {
		t.Errorf("emitted before frontend ready: %+v", emitted)
	}

	link := app.FrontendReady()
	if link == nil || link.Slug != "weakauras-2" || link.Source != "curseforge" {
		t.Fatalf("FrontendReady = %+v", link)
	}
	if again := app.FrontendReady(); again != nil {
		t.Errorf("second FrontendReady = %+v", again)
	}

	if err := app.handleDeepLink("cure://install/owner/repo"); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 1 || emitted[0].Slug != "owner/repo" || emitted[0].Source != "github" {
		t.Errorf("emitted = %+v", emitted)
	}

	if err := app.handleDeepLink("cure://install/"); err == nil || !strings.Contains(err.Error(), "no addon") {
		t.Errorf("invalid link err = %v", err)
	}
}
