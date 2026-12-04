package cloud

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func withOAuthServer(t *testing.T, handler http.Handler) {
	t.Helper()
	server := httptest.NewServer(handler)
	old := OAuthBaseURL
	OAuthBaseURL = server.URL
	t.Cleanup(func() {
		OAuthBaseURL = old
		server.Close()
	})
}

func TestStartDeviceFlow(t *testing.T) {
	withOAuthServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/login/device/code" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("client_id") != "client-1" || r.Form.Get("scope") != "offline_access" {
			t.Errorf("form = %v", r.Form)
		}
		writeJSON(t, w, map[string]any{
			"device_code":      "device-1",
			"user_code":        "ABCD-1234",
			"verification_uri": "https://github.com/login/device",
			"expires_in":       900,
			"interval":         5,
		})
	}))

	code, err := StartDeviceFlow(t.Context(), "client-1", "offline_access")
	if err != nil {
		t.Fatal(err)
	}
	if code.DeviceCode != "device-1" || code.UserCode != "ABCD-1234" || code.Interval != 5 {
		t.Errorf("code = %+v", code)
	}
}

func TestPollDeviceFlow(t *testing.T) {
	tests := []struct {
		name     string
		response map[string]any
		wantErr  error
	}{
		{
			name:     "pending",
			response: map[string]any{"error": "authorization_pending"},
			wantErr:  ErrAuthorizationPending,
		},
		{
			name:     "slow down",
			response: map[string]any{"error": "slow_down"},
			wantErr:  ErrSlowDown,
		},
		{
			name:     "expired",
			response: map[string]any{"error": "expired_token"},
			wantErr:  ErrDeviceCodeExpired,
		},
		{
			name:     "denied",
			response: map[string]any{"error": "access_denied"},
			wantErr:  ErrAccessDenied,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			withOAuthServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/login/oauth/access_token" {
					http.NotFound(w, r)
					return
				}
				if err := r.ParseForm(); err != nil {
					t.Fatal(err)
				}
				if r.Form.Get("grant_type") != DeviceFlowGrant || r.Form.Get("device_code") != "device-1" {
					t.Errorf("form = %v", r.Form)
				}
				writeJSON(t, w, test.response)
			}))
			_, err := PollDeviceFlow(t.Context(), "client-1", "device-1")
			if !errors.Is(err, test.wantErr) {
				t.Errorf("error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestPollDeviceFlowReturnsTokens(t *testing.T) {
	withOAuthServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"access_token":             "access-1",
			"token_type":               "bearer",
			"scope":                    "repo",
			"refresh_token":            "refresh-1",
			"expires_in":               28800,
			"refresh_token_expires_in": 15811200,
		})
	}))
	token, err := PollDeviceFlow(t.Context(), "client-1", "device-1")
	if err != nil {
		t.Fatal(err)
	}
	if token.AccessToken != "access-1" || token.RefreshToken != "refresh-1" || token.ExpiresIn != 28800 {
		t.Errorf("token = %+v", token)
	}
}

func TestRefreshOAuthToken(t *testing.T) {
	withOAuthServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "refresh-1" {
			t.Errorf("form = %v", r.Form)
		}
		writeJSON(t, w, map[string]any{
			"access_token":  "access-2",
			"refresh_token": "refresh-2",
			"expires_in":    28800,
		})
	}))
	token, err := RefreshOAuthToken(t.Context(), "client-1", "refresh-1")
	if err != nil {
		t.Fatal(err)
	}
	if token.AccessToken != "access-2" || token.RefreshToken != "refresh-2" {
		t.Errorf("token = %+v", token)
	}
}

func TestRefreshOAuthTokenRejected(t *testing.T) {
	withOAuthServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"error":             "invalid_grant",
			"error_description": "The refresh token is invalid.",
		})
	}))
	if _, err := RefreshOAuthToken(t.Context(), "client-1", "bad"); !errors.Is(err, ErrRefreshRejected) {
		t.Errorf("error = %v", err)
	}
}
