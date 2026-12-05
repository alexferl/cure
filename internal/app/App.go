package app

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/updater"
	"github.com/alexferl/cure/internal/wow"
)

// App is the service exposed to the frontend.
type App struct {
	mu       sync.RWMutex
	queueMu  sync.Mutex
	linkMu   sync.Mutex
	cloudMu  sync.Mutex
	tokenMu  sync.Mutex
	autoMu   sync.Mutex
	ctx      context.Context
	install  *wow.Install
	notifier *notifications.NotificationService

	// updateMu guards the updater handle; updating keeps one install at a
	// time.
	updateMu sync.Mutex
	updater  *updater.Updater
	updating sync.Mutex

	// tokenStore holds the GitHub OAuth token. It is nil in normal builds and
	// tests can substitute an in-memory store.
	tokenStore cloudTokenStore
	// tokenCache keeps the credential-store read to one per process. Several
	// cloud calls run when Settings opens; without it each one prompts for
	// access on macOS. Guarded by tokenMu.
	tokenCache    cloudTokenState
	tokenCacheErr error
	tokenCached   bool
	// deviceCode is the pending GitHub device-flow code. The user code stays
	// in the UI; only the device code is needed for polling.
	deviceCode      string
	deviceExpiresAt time.Time

	// onSettingsChanged applies window and menu-bar preferences after a save.
	// It is set by main once the window and tray exist.
	onSettingsChanged func(Settings)

	// pendingLink holds a deep link that arrived before the frontend was ready.
	pendingLink  *DeepLink
	frontendOpen bool
}

// ServiceStartup is called by Wails at startup.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ctx = ctx
	initCatalogCache()
	a.install = a.defaultInstall()
	return nil
}

// initCatalogCache points the catalog client at Cure's cache directory and
// prunes entries older than a month.
func initCatalogCache() {
	dir := appCacheDir()
	if dir == "" {
		return
	}
	catalog.SetCacheDir(filepath.Join(dir, "catalog"))
	go func() {
		_ = catalog.PruneCache(30 * 24 * time.Hour)
	}()
}
