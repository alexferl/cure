package catalog

import (
	"fmt"
	"strconv"
	"strings"
)

// GameVersion converts a WoW interface number (e.g. "16001") to the CurseForge
// game version string (e.g. "1.60.1"). Anything unrecognised is returned
// unchanged, which also makes an empty interface mean "no flavor filter".
func GameVersion(iface string) string {
	iface = strings.TrimSpace(iface)
	if len(iface) != 5 && len(iface) != 6 {
		return iface
	}
	if _, err := strconv.Atoi(iface); err != nil {
		return iface
	}

	major := iface[:len(iface)-4]
	minor := iface[len(iface)-4 : len(iface)-2]
	patch := iface[len(iface)-2:]
	return fmt.Sprintf("%s.%s.%s", trimZeros(major), trimZeros(minor), trimZeros(patch))
}

func trimZeros(s string) string {
	trimmed := strings.TrimLeft(s, "0")
	if trimmed == "" {
		return "0"
	}
	return trimmed
}
