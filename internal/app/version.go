package app

import "strings"

// Version defaults to "dev", so a local build skips the release check, which
// compares against published tags. Every real build sets it from
// build/config.yml in main.go; CURE_VERSION simulates an older build for
// testing the update flow.
var Version = "dev"

// OverrideVersion lets a local build report an older version than the one it
// was compiled with, so a published release looks like an update. It is for
// testing the update flow; release builds never set CURE_VERSION.
func OverrideVersion(version string) {
	if version = strings.TrimSpace(version); version != "" {
		Version = version
	}
}

// GetVersion returns the version shown in Settings.
func (a *App) GetVersion() string {
	return Version
}
