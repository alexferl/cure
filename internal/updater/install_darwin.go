//go:build darwin

package updater

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// installInstaller replaces the running Cure.app with the signed bundle inside
// the downloaded disk image, then relaunches it. The DMG is read-only, so this
// copy is the step a player would otherwise do by hand in Finder.
//
// The bundle comes from a Developer ID signed, notarized release, so the copy
// carries that signature with it; Gatekeeper evaluates it exactly as it would
// have after a manual drag, and no signing step is skipped.
func installInstaller(dmg string) error {
	if DryRun {
		return installInstallerDryRun(dmg)
	}
	if !strings.HasSuffix(strings.ToLower(dmg), ".dmg") {
		return openPath(dmg)
	}

	// A running app cannot replace its own bundle in one step: the source and
	// the target resolve to the same path. Copy the new bundle beside the old
	// one and hand the swap to a small detached shell that waits for this
	// process to exit.
	mounted, err := mountDMG(dmg)
	if err != nil {
		return err
	}
	detach := func() { _ = hdiutil("detach", mounted, "-quiet") }

	source, err := FindAppBundle(mounted)
	if err != nil {
		detach()
		return err
	}
	target, err := BundlePath()
	if err != nil {
		detach()
		return err
	}
	if target == "" {
		detach()
		return fmt.Errorf("cure is not running from an app bundle; open the disk image to update by hand")
	}

	staging := target + ".cure-update"
	_ = os.RemoveAll(staging)
	if err := CopyDir(source, staging); err != nil {
		_ = os.RemoveAll(staging)
		detach()
		return err
	}
	if err := verifyBundle(staging); err != nil {
		_ = os.RemoveAll(staging)
		detach()
		return err
	}
	if err := detachNow(mounted); err != nil {
		_ = os.RemoveAll(staging)
		return err
	}

	helper, err := writeSwapScript(os.Getpid(), target, staging)
	if err != nil {
		_ = os.RemoveAll(staging)
		return err
	}
	cmd := exec.CommandContext(context.Background(), "/bin/sh", helper)
	// Detach from Cure's session so the helper survives its exit.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = os.Remove(helper)
		_ = os.RemoveAll(staging)
		return err
	}
	_ = cmd.Process.Release()

	// Quit so the helper's wait for this PID finishes and the new bundle can
	// launch.
	quitApp()
	return nil
}

// openPath hands a non-DMG download to the desktop.
func openPath(path string) error {
	cmd := exec.CommandContext(context.Background(), "open", path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	return nil
}

// writeSwapScript writes the detached shell that swaps the bundles after the
// caller exits, then removes itself. It forwards this process's environment to
// the relaunched app so dev-only markers survive the relaunch.
func writeSwapScript(pid int, target, staging string) (string, error) {
	script := fmt.Sprintf(`#!/bin/sh
while kill -0 %d 2>/dev/null; do sleep 0.2; done
rm -rf %q
mv %q %q
open %q
rm -f "$0"
`, pid, target, staging, target, target)

	if pid := os.Getenv("CURE_E2E_PID"); pid != "" {
		script = strings.Replace(script, "open ", "CURE_E2E_PID="+pid+" open ", 1)
	}

	f, err := os.CreateTemp("", "cure-swap-*.sh")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if _, err := f.WriteString(script); err != nil {
		_ = f.Close()
		_ = os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	if err := os.Chmod(name, 0o700); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

// mountDMG attaches the disk image and returns its mount point.
func mountDMG(dmg string) (string, error) {
	cmd := exec.CommandContext(context.Background(), "hdiutil", "attach", dmg, "-nobrowse", "-readonly", "-plist")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("mount disk image: %w", err)
	}
	return plistMountPoint(out)
}

// plistMountPoint pulls the first mount point out of hdiutil's -plist output
// without a plist dependency: the output is a small XML document and the first
// mount-point string is the image's.
func plistMountPoint(out []byte) (string, error) {
	const key = "<key>mount-point</key>"
	s := string(out)
	i := strings.Index(s, key)
	if i < 0 {
		return "", fmt.Errorf("disk image has no mount point")
	}
	rest := s[i+len(key):]
	start := strings.Index(rest, "<string>")
	end := strings.Index(rest, "</string>")
	if start < 0 || end < start {
		return "", fmt.Errorf("disk image has no mount point")
	}
	mount := strings.TrimSpace(rest[start+len("<string>") : end])
	if mount == "" {
		return "", fmt.Errorf("disk image has no mount point")
	}
	return mount, nil
}

// verifyBundle checks the staged copy's signature before it replaces anything,
// so a broken download can never leave Cure unlaunchable.
func verifyBundle(path string) error {
	cmd := exec.CommandContext(context.Background(), "codesign", "--verify", "--deep", "--strict", path)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("the new app bundle failed signature verification: %w", err)
	}
	return nil
}

// detachNow detaches the mounted image, returning a wrapped error.
func detachNow(mount string) error {
	return hdiutil("detach", mount, "-quiet")
}

// hdiutil runs hdiutil with args and wraps any failure with its output.
func hdiutil(args ...string) error {
	cmd := exec.CommandContext(context.Background(), "hdiutil", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("hdiutil %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return nil
}
