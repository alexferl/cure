package wow

import (
	"os/exec"
	"runtime"
	"strings"
)

// command builds the process-listing command. The platform files adjust it so
// helper processes never flash a console window.
var command = exec.Command

// processList returns the output of a process listing command. It is a
// variable so tests can substitute canned output.
var processList = func(name string, args ...string) string {
	out, err := command(name, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// RunningGame reports whether a World of Warcraft client process is running.
//
// While the game is running, the client owns the per-character AddOns.txt
// files and rewrites them when it saves addon state (logout, /reload, or an
// in-game toggle), so writes made by Cure during a live session can be lost.
//
// Detection is best effort: it looks for the client executable by name.
func RunningGame() bool {
	switch runtime.GOOS {
	case "darwin":
		return runningGameDarwin()
	case "windows":
		return hasWowProcess(processList("tasklist"))
	case "linux":
		return runningGameLinux()
	}
	return false
}

// runningGameDarwin scans `ps -axo comm=` for the client binary. The launcher
// and the voice proxy helper have different names, so a prefix match on
// "World of Warcraft" only hits the game itself.
func runningGameDarwin() bool {
	return hasWowProcess(processList("ps", "-axo", "comm="))
}

// runningGameLinux uses pgrep against the full command line.
func runningGameLinux() bool {
	return processList("pgrep", "-f", "World of Warcraft") != ""
}

// hasWowProcess reports whether any line looks like the WoW client. The
// launcher, voice proxy, and Battle.net entries are explicitly excluded.
func hasWowProcess(listing string) bool {
	for line := range strings.SplitSeq(listing, "\n") {
		comm := strings.TrimSpace(line)
		if comm == "" {
			continue
		}
		// Split on both separators: macOS paths use "/", Windows uses "\\".
		base := comm[strings.LastIndexAny(comm, `/\`)+1:]
		base = strings.TrimSuffix(base, ".exe")
		if !strings.HasPrefix(base, "World of Warcraft") {
			continue
		}
		switch base {
		case "World of Warcraft Launcher", "WowVoiceProxy", "World of Warcraft Helper":
			continue
		}
		return true
	}
	return false
}
