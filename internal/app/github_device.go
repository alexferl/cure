package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/alexferl/cure/internal/cloud"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// GitHubDeviceSignIn describes the code the user must approve in GitHub.
type GitHubDeviceSignIn struct {
	UserCode        string `json:"userCode"`
	VerificationURL string `json:"verificationUrl"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
}

// GitHubSignInStatus reports one poll of a pending device sign-in.
type GitHubSignInStatus struct {
	Pending  bool            `json:"pending"`
	SlowDown bool            `json:"slowDown"`
	Cloud    CloudBackupInfo `json:"cloud"`
}

// StartGitHubDeviceSignIn begins OAuth device flow and opens GitHub.
func (a *App) StartGitHubDeviceSignIn() (GitHubDeviceSignIn, error) {
	clientID := githubOAuthClientID()
	if clientID == "" {
		return GitHubDeviceSignIn{}, fmt.Errorf(
			"browser sign-in is not configured; register a GitHub OAuth App and set CURE_GITHUB_CLIENT_ID")
	}
	code, err := cloud.StartDeviceFlow(a.currentContext(), clientID, "offline_access")
	if err != nil {
		return GitHubDeviceSignIn{}, err
	}

	a.cloudMu.Lock()
	a.deviceCode = code.DeviceCode
	a.deviceExpiresAt = time.Now().Add(time.Duration(code.ExpiresIn) * time.Second)
	a.cloudMu.Unlock()

	if app := application.Get(); app != nil && code.VerificationURI != "" {
		_ = app.Browser.OpenURL(code.VerificationURI)
	}
	return GitHubDeviceSignIn{
		UserCode:        code.UserCode,
		VerificationURL: code.VerificationURI,
		ExpiresIn:       code.ExpiresIn,
		Interval:        code.Interval,
	}, nil
}

// PollGitHubDeviceSignIn checks whether the pending device sign-in was
// approved. The frontend calls it at the interval returned by GitHub.
func (a *App) PollGitHubDeviceSignIn() (GitHubSignInStatus, error) {
	a.cloudMu.Lock()
	deviceCode := a.deviceCode
	expiresAt := a.deviceExpiresAt
	a.cloudMu.Unlock()
	if deviceCode == "" {
		return GitHubSignInStatus{}, fmt.Errorf("no GitHub sign-in is in progress")
	}
	clientID := githubOAuthClientID()
	if clientID == "" {
		a.CancelGitHubDeviceSignIn()
		return GitHubSignInStatus{}, fmt.Errorf("browser sign-in is not configured")
	}
	if !expiresAt.IsZero() && time.Now().After(expiresAt) {
		a.CancelGitHubDeviceSignIn()
		return GitHubSignInStatus{}, cloud.ErrDeviceCodeExpired
	}

	token, err := cloud.PollDeviceFlow(a.currentContext(), clientID, deviceCode)
	switch {
	case errors.Is(err, cloud.ErrAuthorizationPending):
		return GitHubSignInStatus{Pending: true}, nil
	case errors.Is(err, cloud.ErrSlowDown):
		return GitHubSignInStatus{Pending: true, SlowDown: true}, nil
	case errors.Is(err, cloud.ErrDeviceCodeExpired), errors.Is(err, cloud.ErrAccessDenied):
		a.CancelGitHubDeviceSignIn()
		return GitHubSignInStatus{}, err
	case err != nil:
		return GitHubSignInStatus{}, err
	}

	a.CancelGitHubDeviceSignIn()
	info, err := a.storeCloudToken(a.currentContext(), token)
	if err != nil {
		return GitHubSignInStatus{}, err
	}
	return GitHubSignInStatus{Cloud: info}, nil
}

// CancelGitHubDeviceSignIn forgets a pending device code.
func (a *App) CancelGitHubDeviceSignIn() {
	a.cloudMu.Lock()
	a.deviceCode = ""
	a.deviceExpiresAt = time.Time{}
	a.cloudMu.Unlock()
}

// OpenGitHubDevicePage opens the GitHub device approval page.
func (a *App) OpenGitHubDevicePage() error {
	return application.Get().Browser.OpenURL("https://github.com/login/device")
}

// OpenGitHubAppAccessPage opens GitHub's installed-app settings, where the
// user can give the Cure GitHub App access to the backup repository.
func (a *App) OpenGitHubAppAccessPage() error {
	return application.Get().Browser.OpenURL("https://github.com/settings/installations")
}
