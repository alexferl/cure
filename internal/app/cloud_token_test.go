package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/alexferl/cure/internal/cloud"
)

type memoryTokenStore struct {
	mu      sync.Mutex
	state   cloudTokenState
	err     error
	deleted bool
	loads   int
}

func (m *memoryTokenStore) Load() (cloudTokenState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loads++
	if m.err != nil {
		return cloudTokenState{}, m.err
	}
	if m.deleted {
		return cloudTokenState{}, errors.New("deleted")
	}
	return m.state, nil
}

func (m *memoryTokenStore) Save(state cloudTokenState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = state
	m.deleted = false
	return nil
}

func (m *memoryTokenStore) Delete() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleted = true
	return nil
}

func (m *memoryTokenStore) saved() cloudTokenState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

func (m *memoryTokenStore) loadCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loads
}

func TestCloudInfoDoesNotReadCredentialStore(t *testing.T) {
	t.Setenv("CURE_GITHUB_TOKEN", "")
	store := &memoryTokenStore{state: cloudTokenState{AccessToken: "access-1"}}
	app := &App{tokenStore: store}

	info := app.cloudInfo(cloudConfig{Login: "alex", Repo: "alex/cure-backup"})
	if !info.SignedIn || !info.Available {
		t.Fatalf("info = %+v", info)
	}
	if got := store.loadCount(); got != 0 {
		t.Errorf("store loads = %d, want 0", got)
	}
}

func TestCloudTokenReadsStoreOnce(t *testing.T) {
	t.Setenv("CURE_GITHUB_TOKEN", "")
	store := &memoryTokenStore{state: cloudTokenState{
		AccessToken: "access-1",
		ExpiresAt:   time.Now().Add(time.Hour),
	}}
	app := &App{tokenStore: store}

	first, err := app.loadCloudToken()
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.loadCloudToken()
	if err != nil {
		t.Fatal(err)
	}
	if first.AccessToken != "access-1" || second.AccessToken != "access-1" {
		t.Fatalf("tokens = %q, %q", first.AccessToken, second.AccessToken)
	}
	if info := app.cloudInfo(cloudConfig{Login: "alex", Repo: "alex/cure-backup"}); !info.SignedIn {
		t.Fatalf("info = %+v", info)
	}
	if got := store.loadCount(); got != 1 {
		t.Errorf("store loads = %d, want 1", got)
	}
}

func TestCurrentCloudTokenUsesValidAccessToken(t *testing.T) {
	store := &memoryTokenStore{state: cloudTokenState{
		AccessToken: "access-1",
		ExpiresAt:   time.Now().Add(time.Hour),
	}}
	app := &App{tokenStore: store}
	token, err := app.currentCloudToken(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token != "access-1" {
		t.Errorf("token = %q", token)
	}
}

func TestCurrentCloudTokenRefreshesExpiredToken(t *testing.T) {
	t.Setenv("CURE_GITHUB_TOKEN", "")
	t.Setenv("CURE_GITHUB_CLIENT_ID", "client-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login/oauth/access_token" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "refresh-old" {
			t.Errorf("form = %v", r.Form)
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{
			"access_token":             "access-new",
			"refresh_token":            "refresh-new",
			"expires_in":               28800,
			"refresh_token_expires_in": 15811200,
		})
	}))
	defer server.Close()
	old := cloud.OAuthBaseURL
	cloud.OAuthBaseURL = server.URL
	t.Cleanup(func() { cloud.OAuthBaseURL = old })

	store := &memoryTokenStore{state: cloudTokenState{
		AccessToken:           "access-old",
		RefreshToken:          "refresh-old",
		ExpiresAt:             time.Now().Add(-time.Minute),
		RefreshTokenExpiresAt: time.Now().Add(time.Hour),
	}}
	app := &App{tokenStore: store}
	token, err := app.currentCloudToken(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token != "access-new" {
		t.Errorf("token = %q", token)
	}
	saved := store.saved()
	if saved.AccessToken != "access-new" || saved.RefreshToken != "refresh-new" {
		t.Errorf("saved = %+v", saved)
	}
	if saved.ExpiresAt.Before(time.Now().Add(7 * time.Hour)) {
		t.Errorf("expiry = %v", saved.ExpiresAt)
	}
	if !saved.RefreshTokenExpiresAt.After(time.Now().Add(24 * time.Hour)) {
		t.Errorf("refresh expiry = %v", saved.RefreshTokenExpiresAt)
	}
}

func TestCurrentCloudTokenRequiresSignInWhenExpired(t *testing.T) {
	t.Setenv("CURE_GITHUB_TOKEN", "")
	store := &memoryTokenStore{state: cloudTokenState{
		AccessToken: "access-old",
		ExpiresAt:   time.Now().Add(-time.Minute),
	}}
	app := &App{tokenStore: store}
	if _, err := app.currentCloudToken(t.Context()); !errors.Is(err, errCloudSignInRequired) {
		t.Errorf("error = %v", err)
	}
}

func TestCurrentCloudTokenDeletesRejectedRefreshToken(t *testing.T) {
	t.Setenv("CURE_GITHUB_TOKEN", "")
	t.Setenv("CURE_GITHUB_CLIENT_ID", "client-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSONResponse(w, http.StatusOK, map[string]any{"error": "invalid_grant"})
	}))
	defer server.Close()
	old := cloud.OAuthBaseURL
	cloud.OAuthBaseURL = server.URL
	t.Cleanup(func() { cloud.OAuthBaseURL = old })

	store := &memoryTokenStore{state: cloudTokenState{
		AccessToken:           "access-old",
		RefreshToken:          "refresh-old",
		ExpiresAt:             time.Now().Add(-time.Minute),
		RefreshTokenExpiresAt: time.Now().Add(time.Hour),
	}}
	app := &App{tokenStore: store}
	if _, err := app.currentCloudToken(t.Context()); !errors.Is(err, errCloudSignInRequired) {
		t.Errorf("error = %v", err)
	}
	if !store.deleted {
		t.Error("rejected refresh token was not removed")
	}
}

func TestGitHubDeviceSignInStoresRotatingToken(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CURE_GITHUB_TOKEN", "")
	t.Setenv("CURE_GITHUB_CLIENT_ID", "client-1")

	polls := 0
	oauth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/device/code":
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"device_code":      "device-1",
				"user_code":        "ABCD-1234",
				"verification_uri": "https://github.com/login/device",
				"expires_in":       900,
				"interval":         5,
			})
		case "/login/oauth/access_token":
			polls++
			if polls == 1 {
				writeJSONResponse(w, http.StatusOK, map[string]any{"error": "authorization_pending"})
				return
			}
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"access_token":             "access-1",
				"refresh_token":            "refresh-1",
				"expires_in":               28800,
				"refresh_token_expires_in": 15811200,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer oauth.Close()
	oldOAuth := cloud.OAuthBaseURL
	cloud.OAuthBaseURL = oauth.URL
	t.Cleanup(func() { cloud.OAuthBaseURL = oldOAuth })

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer access-1" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{"login": "alex"})
	}))
	defer api.Close()
	t.Setenv("CURE_GITHUB_API", api.URL)

	store := &memoryTokenStore{}
	app := &App{tokenStore: store}
	code, err := app.StartGitHubDeviceSignIn()
	if err != nil {
		t.Fatal(err)
	}
	if code.UserCode != "ABCD-1234" || code.Interval != 5 {
		t.Errorf("code = %+v", code)
	}

	status, err := app.PollGitHubDeviceSignIn()
	if err != nil {
		t.Fatal(err)
	}
	if !status.Pending {
		t.Error("the first poll should be pending")
	}
	status, err = app.PollGitHubDeviceSignIn()
	if err != nil {
		t.Fatal(err)
	}
	if !status.Cloud.SignedIn || status.Cloud.Login != "alex" {
		t.Errorf("status = %+v", status)
	}
	saved := store.saved()
	if saved.AccessToken != "access-1" || saved.RefreshToken != "refresh-1" || saved.ExpiresAt.IsZero() {
		t.Errorf("saved = %+v", saved)
	}
	if config := readCloudConfig(); config.Repo != "alex/cure-backup" {
		t.Errorf("config = %+v", config)
	}
}
