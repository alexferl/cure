package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/alexferl/cure/internal/cloud"
	"github.com/alexferl/cure/internal/secrets"
)

func cloudConfigPath() string {
	dir := appConfigDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "cloud.json")
}

func readCloudConfig() cloudConfig {
	path := cloudConfigPath()
	if path == "" {
		return cloudConfig{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cloudConfig{}
	}
	var config cloudConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return cloudConfig{}
	}
	return config
}

func writeCloudConfig(config cloudConfig) error {
	path := cloudConfigPath()
	if path == "" {
		return fmt.Errorf("no config directory available")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), ".cure-cloud-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// cloudToken returns the saved token. An environment token takes precedence so
// headless runs and tests can bypass the platform credential store.
func cloudClient(token string) *cloud.Client {
	client := cloud.NewClient(token)
	if base := strings.TrimSpace(os.Getenv(cloudAPIEnv)); base != "" {
		client.BaseURL = base
	}
	return client
}

func (a *App) cloudInfo(config cloudConfig) CloudBackupInfo {
	info := CloudBackupInfo{
		Login:         config.Login,
		Repo:          config.Repo,
		LastBackup:    config.LastBackup,
		LastCommitURL: config.LastCommitURL,
		BrowserSignIn: browserGitHubSignInAvailable(),
	}
	if config.Repo != "" {
		info.RepoURL = "https://github.com/" + config.Repo
	}
	if strings.TrimSpace(os.Getenv(cloudTokenEnv)) != "" {
		info.Available = true
		info.SignedIn = true
		return info
	}
	// Do not read the credential store just to paint the cloud panel: on macOS
	// each read can prompt. Login is written only after a token was verified,
	// and cleared on sign-out, so it is enough for this view.
	info.SignedIn = strings.TrimSpace(config.Login) != ""
	info.Available = secrets.Available()
	return info
}

// GetCloudBackup returns the current cloud backup configuration.
func (a *App) GetCloudBackup() CloudBackupInfo {
	return a.cloudInfo(readCloudConfig())
}

// SignInGitHub verifies a personal token and stores it in the platform
// credential store.
func (a *App) SignInGitHub(token string) (CloudBackupInfo, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return CloudBackupInfo{}, fmt.Errorf("paste a GitHub token first")
	}
	if len(token) > 4096 {
		return CloudBackupInfo{}, fmt.Errorf("GitHub token is too long")
	}
	return a.storeCloudToken(a.currentContext(), cloud.OAuthToken{AccessToken: token})
}

// SignOutGitHub removes the saved token. The repository choice is kept so the
// next sign-in can reuse it.
func (a *App) SignOutGitHub() (CloudBackupInfo, error) {
	err := a.deleteCloudToken()
	if err != nil {
		return CloudBackupInfo{}, err
	}
	config := readCloudConfig()
	config.Login = ""
	if err := writeCloudConfig(config); err != nil {
		return CloudBackupInfo{}, err
	}
	return a.cloudInfo(config), nil
}

// SaveCloudBackupConfig stores the repository target. A bare repository name
// is resolved against the signed-in account; GitHub URLs are accepted too.
func (a *App) SaveCloudBackupConfig(repo string) (CloudBackupInfo, error) {
	config := readCloudConfig()
	repo, err := normalizeCloudRepo(repo, config.Login)
	if err != nil {
		return CloudBackupInfo{}, err
	}
	config.Repo = repo
	if err := writeCloudConfig(config); err != nil {
		return CloudBackupInfo{}, err
	}
	return a.cloudInfo(config), nil
}

func normalizeCloudRepo(repo, login string) (string, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return "", nil
	}
	for _, prefix := range []string{"https://github.com/", "http://github.com/", "github.com/", "git@github.com:"} {
		repo = strings.TrimPrefix(repo, prefix)
	}
	repo = strings.TrimSuffix(strings.TrimSuffix(repo, "/"), ".git")
	repo = strings.TrimSuffix(repo, "/")
	if repo == "" {
		return "", nil
	}
	if !strings.Contains(repo, "/") {
		if login == "" {
			return "", fmt.Errorf("sign in to GitHub before using a short repository name")
		}
		repo = login + "/" + repo
	}
	if _, _, err := cloud.SplitRepo(repo); err != nil {
		return "", err
	}
	return repo, nil
}

// OpenGitHubTokenPage opens GitHub's token settings in the browser.
func (a *App) OpenGitHubTokenPage() error {
	return application.Get().Browser.OpenURL("https://github.com/settings/tokens")
}

// OpenCloudRepoPage opens the configured backup repository in the browser.
func (a *App) OpenCloudRepoPage() error {
	config := readCloudConfig()
	if config.Repo == "" {
		return fmt.Errorf("no backup repository configured")
	}
	return application.Get().Browser.OpenURL("https://github.com/" + config.Repo)
}

func (a *App) onSettingsChangedLocked() func(Settings) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.onSettingsChanged
}
