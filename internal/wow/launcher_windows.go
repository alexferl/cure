//go:build windows

package wow

import (
	"strings"
)

// launcherInstallPath reads the "InstallPath" value the Battle.net launcher
// writes for World of Warcraft. No console is shown: Cure is a GUI process,
// and reg.exe is a console program.
func launcherInstallPath() string {
	// The launcher writes the 32-bit view of either machine-wide or per-user
	// settings, depending on whether it installed elevated.
	const base = `SOFTWARE\WOW6432Node\Blizzard Entertainment\World of Warcraft`
	for _, key := range []string{`HKLM\` + base, `HKCU\` + base} {
		cmd := command("reg", "query", key, "/v", "InstallPath")
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		if path := parseRegQueryOutput(string(out)); path != "" {
			return path
		}
	}
	return ""
}

// parseRegQueryOutput pulls the InstallPath value out of reg.exe output:
//
//	HKEY_LOCAL_MACHINE\...\World of Warcraft
//	    InstallPath    REG_SZ    D:\Games\World of Warcraft
//
// It returns "" when the value is missing.
func parseRegQueryOutput(out string) string {
	for line := range strings.SplitSeq(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !strings.EqualFold(fields[0], "InstallPath") {
			continue
		}
		// The path keeps any spaces, so rejoin the remaining columns.
		return strings.Join(fields[2:], " ")
	}
	return ""
}
