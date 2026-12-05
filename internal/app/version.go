package app

// Version is set through -ldflags by the build tasks. Direct go builds report
// "dev".
var Version = "dev"

// GetVersion returns the version shown in Settings.
func (a *App) GetVersion() string {
	return Version
}
