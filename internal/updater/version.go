package updater

import (
	"strconv"
	"strings"
)

// normalizeVersion strips a leading "v" and everything after a build or
// prerelease marker ("1.2.3-rc1" -> "1.2.3").
func normalizeVersion(version string) string {
	version = strings.TrimSpace(version)
	version = strings.TrimPrefix(version, "v")
	version, _, _ = strings.Cut(version, "+")
	version, _, _ = strings.Cut(version, "-")
	return version
}

// CompareVersions compares two dotted numeric versions. It returns -1 when a
// is older, 0 when they are equal, and 1 when a is newer. Unparsable versions
// compare as equal so a development build never claims an update.
func CompareVersions(a, b string) int {
	as, aok := parseVersion(a)
	bs, bok := parseVersion(b)
	if !aok || !bok {
		return 0
	}
	for i := 0; i < max(len(as), len(bs)); i++ {
		var av, bv int
		if i < len(as) {
			av = as[i]
		}
		if i < len(bs) {
			bv = bs[i]
		}
		switch {
		case av < bv:
			return -1
		case av > bv:
			return 1
		}
	}
	return 0
}

// IsNewer reports whether latest is strictly newer than current.
func IsNewer(current, latest string) bool {
	return CompareVersions(latest, current) > 0
}

func parseVersion(version string) ([]int, bool) {
	version = normalizeVersion(version)
	if version == "" {
		return nil, false
	}
	parts := strings.Split(version, ".")
	segments := make([]int, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			return nil, false
		}
		value, err := strconv.Atoi(part)
		if err != nil || value < 0 {
			return nil, false
		}
		segments = append(segments, value)
	}
	return segments, true
}
