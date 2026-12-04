package app

import (
	"github.com/alexferl/cure/internal/wow"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// defaultInstall returns the remembered install, or the first detected one.
func (a *App) defaultInstall() *wow.Install {
	if saved := a.savedInstallPath(); saved != "" {
		if install, ok := describeInstall(saved); ok {
			return &install
		}
	}
	if installs, err := wow.Detect(wow.DefaultRoots()...); err == nil && len(installs) > 0 {
		return &installs[0]
	}
	return nil
}

// InstallInfo is the frontend view of the selected installation.
type InstallInfo struct {
	Detected bool   `json:"detected"`
	Root     string `json:"root"`
	Flavor   string `json:"flavor"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	AddOns   string `json:"addonsPath"`
	Version  string `json:"interface"`
	// GameRunning reports whether a WoW client is running. While it is, the
	// client owns the per-character addon state and Cure refuses to write it.
	GameRunning bool `json:"gameRunning"`
}

// GetInstall returns the currently selected installation.
func (a *App) GetInstall() InstallInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return installInfo(a.install)
}

// DetectInstalls scans the conventional install locations and returns every
// flavor it finds (Retail, Classic, Forever, ...). The frontend lists them so
// the player can switch between them.
func (a *App) DetectInstalls() ([]InstallInfo, error) {
	installs, err := wow.Detect(wow.DefaultRoots()...)
	if err != nil {
		return nil, err
	}
	infos := make([]InstallInfo, 0, len(installs))
	for i := range installs {
		infos = append(infos, installInfo(&installs[i]))
	}
	return infos, nil
}

// ChooseInstall opens a folder picker and selects the chosen WoW root or
// flavor folder. Returns the selected installation.
func (a *App) ChooseInstall() (InstallInfo, error) {
	app := application.Get()
	dir, err := app.Dialog.OpenFile().
		CanChooseFiles(false).
		CanChooseDirectories(true).
		SetTitle("Choose your World of Warcraft folder").
		PromptForSingleSelection()
	if err != nil {
		return InstallInfo{}, err
	}
	if dir == "" {
		return InstallInfo{}, nil // cancelled
	}

	install, ok := describeInstall(dir)
	if !ok {
		return InstallInfo{}, wow.ErrNoInstall
	}

	a.mu.Lock()
	a.install = &install
	a.mu.Unlock()
	a.persistInstallPath(install.Path)
	return installInfo(&install), nil
}

// SelectInstall switches to one of the detected installations, for players
// who have more than one game flavor (Retail, Classic, Forever, ...). The
// choice is remembered across launches.
func (a *App) SelectInstall(path string) (InstallInfo, error) {
	install, ok := describeInstall(path)
	if !ok {
		return InstallInfo{}, wow.ErrNoInstall
	}

	a.mu.Lock()
	a.install = &install
	a.mu.Unlock()
	a.persistInstallPath(install.Path)
	return installInfo(&install), nil
}
