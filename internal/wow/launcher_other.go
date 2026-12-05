//go:build !windows

package wow

// launcherInstallPath has no launcher registry to read off Windows.
func launcherInstallPath() string {
	return ""
}
