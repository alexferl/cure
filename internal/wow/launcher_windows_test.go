//go:build windows

package wow

import "testing"

func TestParseRegQueryOutput(t *testing.T) {
	out := "\r\nHKEY_LOCAL_MACHINE\\SOFTWARE\\WOW6432Node\\Blizzard Entertainment\\World of Warcraft\r\n" +
		"    InstallPath    REG_SZ    D:\\Games\\World of Warcraft\r\n" +
		"    Other    REG_SZ    ignore\r\n"
	if got := parseRegQueryOutput(out); got != `D:\Games\World of Warcraft` {
		t.Errorf("path = %q", got)
	}

	if got := parseRegQueryOutput("    InstallLocation    REG_SZ    X\r\n"); got != "" {
		t.Errorf("path = %q, want empty for a missing value", got)
	}
}
