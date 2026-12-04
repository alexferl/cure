package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/cloud"
	"github.com/alexferl/cure/internal/secrets"
)

// loadCloudTokenLocked reads the token at most once per process. Several cloud
// calls run when Settings opens; each uncached credential-store read would
// prompt for access again on macOS.
func (a *App) loadCloudTokenLocked() (cloudTokenState, error) {
	if a.tokenCached {
		return a.tokenCache, a.tokenCacheErr
	}
	state, err := a.cloudTokens().Load()
	// Cache definitive answers only; a transient credential-store error may
	// succeed if the user retries after unlocking it.
	if err == nil || errors.Is(err, secrets.ErrNotFound) || errors.Is(err, secrets.ErrUnsupported) {
		a.tokenCache, a.tokenCacheErr, a.tokenCached = state, err, true
	}
	return state, err
}

func (a *App) loadCloudToken() (cloudTokenState, error) {
	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()
	return a.loadCloudTokenLocked()
}

func (a *App) saveCloudTokenLocked(state cloudTokenState) error {
	if err := a.cloudTokens().Save(state); err != nil {
		return err
	}
	a.tokenCache, a.tokenCacheErr, a.tokenCached = state, nil, true
	return nil
}

func (a *App) deleteCloudTokenLocked() error {
	err := a.cloudTokens().Delete()
	a.tokenCache, a.tokenCacheErr, a.tokenCached = cloudTokenState{}, secrets.ErrNotFound, true
	return err
}

func (a *App) deleteCloudToken() error {
	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()
	return a.deleteCloudTokenLocked()
}

// currentCloudToken returns a usable access token, refreshing it when needed.
// The environment override is for headless runs and tests.
func (a *App) currentCloudToken(ctx context.Context) (string, error) {
	if token := strings.TrimSpace(os.Getenv(cloudTokenEnv)); token != "" {
		return token, nil
	}

	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()
	state, err := a.loadCloudTokenLocked()
	if errors.Is(err, secrets.ErrNotFound) || errors.Is(err, secrets.ErrUnsupported) {
		return "", errCloudSignInRequired
	}
	if err != nil {
		return "", err
	}

	now := time.Now().UTC()
	// Refresh a little early so an in-flight request cannot expire.
	if state.accessValid(now.Add(time.Minute)) {
		return state.AccessToken, nil
	}
	return a.refreshCloudTokenLocked(ctx, state)
}

// forceRefreshCloudToken handles a 401 from GitHub even though the stored
// access token looked valid. If GitHub rejects the refresh too, the dead token
// is removed so the UI can ask for a fresh sign-in.
func (a *App) forceRefreshCloudToken(ctx context.Context) (string, error) {
	if strings.TrimSpace(os.Getenv(cloudTokenEnv)) != "" {
		return "", errCloudSignInRequired
	}
	a.tokenMu.Lock()
	defer a.tokenMu.Unlock()
	state, err := a.loadCloudTokenLocked()
	if errors.Is(err, secrets.ErrNotFound) || errors.Is(err, secrets.ErrUnsupported) {
		return "", errCloudSignInRequired
	}
	if err != nil {
		return "", err
	}
	return a.refreshCloudTokenLocked(ctx, state)
}

func (a *App) refreshCloudTokenLocked(ctx context.Context, state cloudTokenState) (string, error) {
	now := time.Now().UTC()
	if !state.canRefresh(now) || githubOAuthClientID() == "" {
		if !state.canRefresh(now) {
			_ = a.deleteCloudTokenLocked()
		}
		return "", errCloudSignInRequired
	}

	token, err := cloud.RefreshOAuthToken(ctx, githubOAuthClientID(), state.RefreshToken)
	if errors.Is(err, cloud.ErrRefreshRejected) {
		_ = a.deleteCloudTokenLocked()
		return "", errCloudSignInRequired
	}
	if err != nil {
		return "", fmt.Errorf("refresh GitHub sign-in: %w", err)
	}

	next := tokenStateFromOAuth(token)
	if next.RefreshToken == "" {
		// OAuth apps without expiring tokens do not return a new refresh
		// token; keep the existing one in case the setting is enabled later.
		next.RefreshToken = state.RefreshToken
		next.RefreshTokenExpiresAt = state.RefreshTokenExpiresAt
	}
	if err := a.saveCloudTokenLocked(next); err != nil {
		return "", fmt.Errorf("save refreshed GitHub token: %w", err)
	}
	return next.AccessToken, nil
}

// cloudWithClient runs fn with the current token and retries once after an
// unauthorized response so an expired or rotated token does not surface as a
// dead-end "Bad credentials" error.
func cloudWithClient[T any](a *App, ctx context.Context, fn func(*cloud.Client) (T, error)) (T, error) {
	var zero T
	token, err := a.currentCloudToken(ctx)
	if err != nil {
		return zero, err
	}
	result, err := fn(cloudClient(token))
	if !errors.Is(err, cloud.ErrUnauthorized) {
		return result, err
	}
	token, err = a.forceRefreshCloudToken(ctx)
	if err != nil {
		return zero, err
	}
	return fn(cloudClient(token))
}

// storeCloudToken verifies the token, saves it, and updates the account and
// default repository in cloud.json.
func (a *App) storeCloudToken(ctx context.Context, token cloud.OAuthToken) (CloudBackupInfo, error) {
	if token.AccessToken == "" {
		return CloudBackupInfo{}, fmt.Errorf("GitHub returned an empty access token")
	}
	user, err := cloudClient(token.AccessToken).User(ctx)
	if err != nil {
		return CloudBackupInfo{}, err
	}
	a.tokenMu.Lock()
	err = a.saveCloudTokenLocked(tokenStateFromOAuth(token))
	a.tokenMu.Unlock()
	if err != nil {
		return CloudBackupInfo{}, fmt.Errorf("store GitHub token: %w", err)
	}

	config := readCloudConfig()
	config.Login = user.Login
	if strings.TrimSpace(config.Repo) == "" {
		config.Repo = user.Login + "/cure-backup"
	} else if repo, err := normalizeCloudRepo(config.Repo, user.Login); err == nil {
		config.Repo = repo
	} else {
		config.Repo = user.Login + "/cure-backup"
	}
	if err := writeCloudConfig(config); err != nil {
		return CloudBackupInfo{}, err
	}
	return a.cloudInfo(config), nil
}
