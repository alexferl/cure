package app

import (
	"fmt"
	"path/filepath"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

// SetAddonPolicy controls automatic updates for one tracked addon. Policies
// are auto, notify, hold, and pin. Pinning holds the currently installed
// version; installing another version while pinned moves the pin with it.
func (a *App) SetAddonPolicy(folder, policy string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	if !catalog.ValidUpdatePolicy(policy) {
		return fmt.Errorf("unknown update policy %q", policy)
	}

	dir := filepath.Join(install.AddOnsPath, folder)
	manifest, err := catalog.ReadManifest(dir)
	if err != nil {
		return err
	}
	if !manifest.Valid() {
		return fmt.Errorf("%s isn't a tracked addon", folder)
	}
	manifest.Policy = policy
	return catalog.WriteManifest(dir, manifest)
}

// SetAddonChannel changes the release channel a tracked CurseForge or Wago
// addon follows when checking for updates.
func (a *App) SetAddonChannel(folder, channel string) error {
	install := a.currentInstall()
	if install == nil {
		return wow.ErrNoInstall
	}
	if !catalog.ValidChannel(channel) {
		return fmt.Errorf("unknown release channel %q", channel)
	}

	dir := filepath.Join(install.AddOnsPath, folder)
	manifest, err := catalog.ReadManifest(dir)
	if err != nil {
		return err
	}
	if !manifest.Valid() || (manifest.Source != catalog.SourceCurseForge && manifest.Source != catalog.SourceWago) {
		return fmt.Errorf("%s isn't a tracked addon with release channels", folder)
	}
	manifest.Channel = channel
	return catalog.WriteManifest(dir, manifest)
}
