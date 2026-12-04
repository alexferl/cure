package app

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/alexferl/cure/internal/cloud"
	"github.com/alexferl/cure/internal/secrets"
)

const (
	cloudTokenService = "com.alexferl.cure"
	cloudTokenAccount = "github"
	cloudTokenEnv     = "CURE_GITHUB_TOKEN"
	cloudClientIDEnv  = "CURE_GITHUB_CLIENT_ID"
)

var (
	embeddedGitHubOAuthClientID = "Iv23lis8dwGtIDzz1zx3"
	errCloudSignInRequired      = errors.New("GitHub sign-in is required")
)

// cloudTokenState is stored as one credential-store item. Access tokens may
// expire; the refresh token is rotated by GitHub on every refresh.
type cloudTokenState struct {
	AccessToken           string    `json:"accessToken"`
	RefreshToken          string    `json:"refreshToken,omitempty"`
	ExpiresAt             time.Time `json:"expiresAt,omitzero"`
	RefreshTokenExpiresAt time.Time `json:"refreshTokenExpiresAt,omitzero"`
}

func (s cloudTokenState) accessValid(now time.Time) bool {
	if s.AccessToken == "" {
		return false
	}
	return s.ExpiresAt.IsZero() || s.ExpiresAt.After(now)
}

func (s cloudTokenState) canRefresh(now time.Time) bool {
	if s.RefreshToken == "" {
		return false
	}
	return s.RefreshTokenExpiresAt.IsZero() || s.RefreshTokenExpiresAt.After(now)
}

// cloudTokenStore persists the OAuth token. Tests replace it with a memory
// store so they never touch the real platform credential store.
type cloudTokenStore interface {
	Load() (cloudTokenState, error)
	Save(cloudTokenState) error
	Delete() error
}

type credentialCloudTokenStore struct{}

func (credentialCloudTokenStore) Load() (cloudTokenState, error) {
	raw, err := secrets.Get(cloudTokenService, cloudTokenAccount)
	if err != nil {
		return cloudTokenState{}, err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return cloudTokenState{}, secrets.ErrNotFound
	}
	var state cloudTokenState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		// A token saved by an earlier Cure build was stored as a raw string.
		return cloudTokenState{AccessToken: raw}, nil
	}
	if state.AccessToken == "" {
		return cloudTokenState{}, secrets.ErrNotFound
	}
	return state, nil
}

func (credentialCloudTokenStore) Save(state cloudTokenState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return secrets.Set(cloudTokenService, cloudTokenAccount, string(data))
}

func (credentialCloudTokenStore) Delete() error {
	return secrets.Delete(cloudTokenService, cloudTokenAccount)
}

func (a *App) cloudTokens() cloudTokenStore {
	if a.tokenStore != nil {
		return a.tokenStore
	}
	return credentialCloudTokenStore{}
}

func githubOAuthClientID() string {
	if clientID := strings.TrimSpace(os.Getenv(cloudClientIDEnv)); clientID != "" {
		return clientID
	}
	return strings.TrimSpace(embeddedGitHubOAuthClientID)
}

func browserGitHubSignInAvailable() bool {
	return githubOAuthClientID() != ""
}

func tokenStateFromOAuth(token cloud.OAuthToken) cloudTokenState {
	now := time.Now().UTC()
	state := cloudTokenState{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}
	if token.ExpiresIn > 0 {
		state.ExpiresAt = now.Add(time.Duration(token.ExpiresIn) * time.Second)
	}
	if token.RefreshTokenExpiresIn > 0 {
		state.RefreshTokenExpiresAt = now.Add(time.Duration(token.RefreshTokenExpiresIn) * time.Second)
	}
	return state
}
