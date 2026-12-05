package wow

import (
	"os"
	"strings"
)

// blizzardInstallPath reads the WoW install path the Blizzard launcher
// records. It is a variable so tests can substitute a fixture.
var blizzardInstallPath = launcherInstallPath

// DetectBlizzardInstall asks the Blizzard launcher where World of Warcraft
// lives. Players can install the game anywhere, so the conventional folders
// miss a copy on another drive, which is common on Windows (for example
// D:\Games\World of Warcraft).
func DetectBlizzardInstall() []Install {
	root := strings.TrimSpace(blizzardInstallPath())
	if root == "" {
		return nil
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return nil
	}
	return detectRoot(root)
}
