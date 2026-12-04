package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DeviceFlowGrant is the grant type GitHub requires while polling.
	DeviceFlowGrant = "urn:ietf:params:oauth:grant-type:device_code"

	maxOAuthResponseBytes = 1 << 20
)

// OAuthBaseURL is the GitHub website used for OAuth. It is separate from the
// API host and overrideable in tests.
var OAuthBaseURL = "https://github.com"

var (
	// ErrAuthorizationPending means the user has not approved the device yet.
	ErrAuthorizationPending = errors.New("GitHub sign-in is still pending")
	// ErrSlowDown means Cure polled faster than GitHub's interval.
	ErrSlowDown = errors.New("GitHub asked Cure to poll more slowly")
	// ErrDeviceCodeExpired means the device code is no longer valid.
	ErrDeviceCodeExpired = errors.New("GitHub sign-in code expired")
	// ErrAccessDenied means the user declined the sign-in.
	ErrAccessDenied = errors.New("GitHub sign-in was denied")
	// ErrRefreshRejected means the refresh token is no longer valid.
	ErrRefreshRejected = errors.New("GitHub refresh token is no longer valid")
)

// DeviceCode starts an OAuth device-flow sign-in.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// OAuthToken is an access token, optionally paired with a rotating refresh
// token when the OAuth app expires user authorization tokens.
type OAuthToken struct {
	AccessToken           string `json:"access_token"`
	TokenType             string `json:"token_type"`
	Scope                 string `json:"scope"`
	RefreshToken          string `json:"refresh_token"`
	ExpiresIn             int    `json:"expires_in"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
}

// StartDeviceFlow asks GitHub for a user code and a device code.
func StartDeviceFlow(ctx context.Context, clientID, scope string) (DeviceCode, error) {
	form := url.Values{
		"client_id": {clientID},
	}
	if scope != "" {
		form.Set("scope", scope)
	}
	var result DeviceCode
	if err := postOAuthForm(ctx, "/login/device/code", form, &result); err != nil {
		return DeviceCode{}, err
	}
	if result.DeviceCode == "" || result.UserCode == "" {
		return DeviceCode{}, fmt.Errorf("GitHub returned an incomplete device code")
	}
	if result.VerificationURI == "" {
		result.VerificationURI = "https://github.com/login/device"
	}
	if result.ExpiresIn <= 0 {
		result.ExpiresIn = 900
	}
	if result.Interval <= 0 {
		result.Interval = 5
	}
	return result, nil
}

// PollDeviceFlow checks whether the user approved the device sign-in.
func PollDeviceFlow(ctx context.Context, clientID, deviceCode string) (OAuthToken, error) {
	form := url.Values{
		"client_id":   {clientID},
		"device_code": {deviceCode},
		"grant_type":  {DeviceFlowGrant},
	}
	var result OAuthToken
	if err := postOAuthForm(ctx, "/login/oauth/access_token", form, &result); err != nil {
		return OAuthToken{}, err
	}
	if result.AccessToken == "" {
		return OAuthToken{}, fmt.Errorf("GitHub returned an empty access token")
	}
	return result, nil
}

// RefreshOAuthToken exchanges a refresh token for a new access token. GitHub
// rotates the refresh token when it returns a new one.
func RefreshOAuthToken(ctx context.Context, clientID, refreshToken string) (OAuthToken, error) {
	form := url.Values{
		"client_id":     {clientID},
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	}
	var result OAuthToken
	if err := postOAuthForm(ctx, "/login/oauth/access_token", form, &result); err != nil {
		return OAuthToken{}, err
	}
	if result.AccessToken == "" {
		return OAuthToken{}, fmt.Errorf("GitHub returned an empty access token")
	}
	return result, nil
}

type oauthResponse struct {
	DeviceCode            string `json:"device_code"`
	UserCode              string `json:"user_code"`
	VerificationURI       string `json:"verification_uri"`
	ExpiresIn             int    `json:"expires_in"`
	Interval              int    `json:"interval"`
	AccessToken           string `json:"access_token"`
	TokenType             string `json:"token_type"`
	Scope                 string `json:"scope"`
	RefreshToken          string `json:"refresh_token"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
	Error                 string `json:"error"`
	ErrorDescription      string `json:"error_description"`
}

func postOAuthForm(ctx context.Context, path string, form url.Values, out any) error {
	base := strings.TrimSuffix(OAuthBaseURL, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "cure")

	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub sign-in request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxOAuthResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read GitHub sign-in response: %w", err)
	}
	if len(data) > maxOAuthResponseBytes {
		return fmt.Errorf("GitHub sign-in response is too large")
	}

	var payload oauthResponse
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("parse GitHub sign-in response: %w", err)
	}
	if payload.Error != "" {
		switch payload.Error {
		case "authorization_pending":
			return ErrAuthorizationPending
		case "slow_down":
			return ErrSlowDown
		case "expired_token":
			return ErrDeviceCodeExpired
		case "access_denied":
			return ErrAccessDenied
		case "invalid_grant":
			return ErrRefreshRejected
		case "incorrect_client_credentials":
			return fmt.Errorf("GitHub rejected the OAuth client ID")
		case "unsupported_grant_type":
			return fmt.Errorf("GitHub rejected the OAuth grant type")
		default:
			message := payload.ErrorDescription
			if message == "" {
				message = payload.Error
			}
			return fmt.Errorf("GitHub sign-in failed: %s", message)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("GitHub sign-in returned %d", resp.StatusCode)
	}

	switch value := out.(type) {
	case *DeviceCode:
		*value = DeviceCode{
			DeviceCode:      payload.DeviceCode,
			UserCode:        payload.UserCode,
			VerificationURI: payload.VerificationURI,
			ExpiresIn:       payload.ExpiresIn,
			Interval:        payload.Interval,
		}
	case *OAuthToken:
		*value = OAuthToken{
			AccessToken:           payload.AccessToken,
			TokenType:             payload.TokenType,
			Scope:                 payload.Scope,
			RefreshToken:          payload.RefreshToken,
			ExpiresIn:             payload.ExpiresIn,
			RefreshTokenExpiresIn: payload.RefreshTokenExpiresIn,
		}
	default:
		return fmt.Errorf("unsupported OAuth response target")
	}
	return nil
}
