//go:build windows

package updater

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
)

// The NSIS installer is a console program. Cure is a GUI process, so it must
// tell Windows not to open a console window for the installer it starts.
const createNoWindow = 0x08000000

// installInstaller runs the downloaded NSIS installer silently and relaunches
// Cure. The installer was signed by the release workflow, and NSIS replaces
// the installed copy in place; /S installs with the recorded options without
// any prompts.
func installInstaller(path string) error {
	if DryRun {
		return installInstallerDryRun(path)
	}
	// The installer removes and rewrites the running executable, so start it
	// detached and quit immediately: it waits for Cure to exit before it
	// touches the install directory.
	cmd := exec.CommandContext(context.Background(), path, "/S")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("run installer: %w", err)
	}
	_ = cmd.Process.Release()
	quitApp()
	return nil
}
