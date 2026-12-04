package wow

import (
	"runtime"
	"testing"
)

func TestHasWowProcess(t *testing.T) {
	tests := []struct {
		name string
		list string
		want bool
	}{
		{"empty", "", false},
		{"blank lines", "\n \n", false},
		{"game", "/Applications/World of Warcraft/_forever_/World of Warcraft.app/Contents/MacOS/World of Warcraft\n", true},
		{"game with voice proxy", "World of Warcraft\n/Applications/World of Warcraft/_retail_/World of Warcraft.app/Contents/Helpers/WowVoiceProxy.app/Contents/MacOS/WowVoiceProxy\n", true},
		{"windows client", "C:\\Program Files (x86)\\World of Warcraft\\_retail_\\World of Warcraft.exe\n", true},
		{"launcher only", "/Applications/World of Warcraft/World of Warcraft Launcher.app/Contents/MacOS/World of Warcraft Launcher\n", false},
		{"voice proxy only", "WowVoiceProxy\n", false},
		{"battle.net", "/Applications/Battle.net.app/Contents/MacOS/Battle.net\n", false},
		{"unrelated", "/usr/bin/sleep\n/usr/bin/bash\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasWowProcess(tt.list); got != tt.want {
				t.Errorf("hasWowProcess(%q) = %v, want %v", tt.list, got, tt.want)
			}
		})
	}
}

func TestRunningGame(t *testing.T) {
	old := processList
	defer func() { processList = old }()

	processList = func(string, ...string) string {
		return "/Applications/World of Warcraft/_retail_/World of Warcraft.app/Contents/MacOS/World of Warcraft\n"
	}
	if !RunningGame() {
		t.Error("expected the client to be detected")
	}

	processList = func(string, ...string) string { return "" }
	if RunningGame() {
		t.Error("expected no client")
	}
}

// Guard against the platform dispatch accidentally returning true with an
// empty process listing.
func TestRunningGameEmptyIsFalse(t *testing.T) {
	old := processList
	defer func() { processList = old }()
	processList = func(string, ...string) string { return "" }

	if RunningGame() {
		t.Fatalf("RunningGame() = true on %s with no processes", runtime.GOOS)
	}
}
