//go:build e2eswap

// Package devcmd runs the macOS in-place replacement end to end from inside a
// throwaway app bundle, so the full update path can be exercised without
// touching an installed Cure.
package devcmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/alexferl/cure/internal/updater"
)

// RunEndToEnd is `cure dev e2e-swap <dmg>`. It replaces the bundle containing
// this binary with the one in dmg and relaunches it.
//
// The first run is the staged old build: it performs the replace and exits.
// The swap script then moves the new bundle into place and opens it; that copy
// runs with CURE_E2E_RELAUNCHED set, finds the new bundle around itself, and
// writes a marker so the test can confirm the relaunch happened.
// swapTest runs the end-to-end swap when the binary was built with e2eswap.
func swapTest(args []string, stdout, stderr io.Writer) (bool, int) {
	return RunEndToEnd(args, stdout, stderr)
}

func init() {
	e2eCommand = swapTest
}

func RunEndToEnd(args []string, stdout, stderr io.Writer) (handled bool, code int) {
	if len(args) < 3 || args[1] != "e2e-swap" {
		return false, 0
	}
	dmg := args[2]

	bundle, err := updater.BundlePath()
	if err != nil || bundle == "" {
		fmt.Fprintf(stderr, "e2e: not running from an app bundle\n")
		return true, 1
	}
	marker := filepath.Join(bundle, "e2e-result.txt")

	// writeSwapScript reopens the new bundle with only CURE_E2E_PID set, so
	// this branch identifies the relaunch.
	if os.Getenv("CURE_E2E_PID") != "" {
		_ = os.WriteFile(marker, []byte("relaunched\n"), 0o600)
		fmt.Fprintln(stdout, "e2e: relaunched from the replaced bundle")
		return true, 0
	}

	// First run: clear any marker from a previous run, replace, and exit so
	// the swap script, which waits for this PID, can proceed.
	_ = os.Remove(marker)
	fmt.Fprintf(stdout, "e2e: replacing %s from %s\n", bundle, dmg)
	if err := updater.Installer(dmg); err != nil {
		fmt.Fprintf(stderr, "e2e: install: %v\n", err)
		return true, 1
	}
	// Installer's quit step is a no-op here because this process is not a
	// Wails app.
	os.Exit(0)
	return true, 0
}
