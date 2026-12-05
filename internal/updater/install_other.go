//go:build !darwin && !windows

package updater

import (
	"context"
	"fmt"
	"os/exec"
)

// installInstaller hands the installer to the platform's file handler. Cure's
// releases do not ship a Linux package, so there is nothing to replace in
// place.
func installInstaller(path string) error {
	if DryRun {
		return installInstallerDryRun(path)
	}
	cmd := exec.CommandContext(context.Background(), "xdg-open", path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	go cmd.Wait() //nolint:errcheck // the handler runs independently
	return nil
}
