package app

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// DeepLink is an action delivered by a cure:// URL.
type DeepLink struct {
	// Kind is the action to perform. Currently only "install".
	Kind string `json:"kind"`
	// Slug is a CurseForge project slug or an "owner/repo" GitHub slug.
	Slug string `json:"slug"`
	// Source is "curseforge" or "github".
	Source string `json:"source"`
}

// emitDeepLinkEvent is a seam so tests can observe event emission without a
// running Wails application.
var emitDeepLinkEvent = func(link DeepLink) {
	if app := application.Get(); app != nil {
		app.Event.Emit("cure:deep-link", link)
	}
}

// parseDeepLink accepts cure://install/<slug> for CurseForge projects and
// cure://install/<owner>/<repo> for GitHub addons.
func parseDeepLink(raw string) (DeepLink, error) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if err != nil {
		return DeepLink{}, fmt.Errorf("invalid Cure link: %w", err)
	}
	if !strings.EqualFold(parsed.Scheme, "cure") {
		return DeepLink{}, fmt.Errorf("invalid Cure link scheme %q", parsed.Scheme)
	}
	if !strings.EqualFold(parsed.Host, "install") {
		return DeepLink{}, fmt.Errorf("unsupported Cure link action %q", parsed.Host)
	}

	path := strings.Trim(strings.TrimSpace(parsed.Path), "/")
	if path == "" {
		return DeepLink{}, fmt.Errorf("Cure install link has no addon")
	}
	segments := strings.Split(path, "/")
	if len(segments) > 2 {
		return DeepLink{}, fmt.Errorf("invalid Cure install link")
	}
	for _, segment := range segments {
		if !validDeepLinkSegment(segment) {
			return DeepLink{}, fmt.Errorf("invalid Cure install link")
		}
	}

	link := DeepLink{Kind: "install", Slug: segments[0], Source: "curseforge"}
	if len(segments) == 2 {
		link.Source = "github"
		link.Slug = segments[0] + "/" + segments[1]
	}
	return link, nil
}

func validDeepLinkSegment(segment string) bool {
	if segment == "" || segment == "." || segment == ".." || len(segment) > 100 {
		return false
	}
	for _, r := range segment {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '.', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

// handleDeepLink parses a cure:// URL and either queues it for the frontend or
// emits it immediately when the frontend has announced it is ready.
func (a *App) handleDeepLink(raw string) error {
	link, err := parseDeepLink(raw)
	if err != nil {
		return err
	}

	a.linkMu.Lock()
	ready := a.frontendOpen
	if ready {
		a.pendingLink = nil
	} else {
		a.pendingLink = &link
	}
	a.linkMu.Unlock()

	if ready {
		emitDeepLinkEvent(link)
	}
	return nil
}

// FrontendReady marks the webview as ready to receive deep links and returns a
// link that arrived before the frontend finished loading. It returns at most
// one link; the latest link wins when several arrive during startup.
func (a *App) FrontendReady() *DeepLink {
	a.linkMu.Lock()
	defer a.linkMu.Unlock()
	a.frontendOpen = true
	link := a.pendingLink
	a.pendingLink = nil
	return link
}
