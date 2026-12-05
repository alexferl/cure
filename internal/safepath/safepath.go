// Package safepath validates paths that come from archives or other untrusted
// input before they are joined to a filesystem root.
package safepath

import (
	"path"
	"path/filepath"
	"strings"
)

// Archive returns a cleaned slash-separated archive path and reports whether it
// is safe to use below an extraction root. Backslashes are rejected because
// they are path separators on Windows even though the zip format uses slashes.
func Archive(name string) (string, bool) {
	if name == "" || strings.ContainsRune(name, 0) || strings.ContainsRune(name, '\\') {
		return "", false
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || path.IsAbs(clean) || strings.HasPrefix(clean, "../") {
		return "", false
	}
	if !filepath.IsLocal(filepath.FromSlash(clean)) {
		return "", false
	}
	return clean, true
}

// Name reports whether name is a single path component safe to use as a file
// or directory name below a root. It rejects separators, drive prefixes, and
// Windows reserved names.
func Name(name string) bool {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\:`) || strings.ContainsRune(name, 0) {
		return false
	}
	if reserved(name) {
		return false
	}
	return filepath.IsLocal(name)
}

func reserved(name string) bool {
	base := strings.ToUpper(name)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}
