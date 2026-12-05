//go:build devcmd

// This file is compiled only with -tags devcmd. It installs the development
// CLI commands and their help text into the app package.
package app

import "github.com/alexferl/cure/internal/devcmd"

func init() {
	runDevCommand = devcmd.Run
	devUsage = devcmd.Usage
}
