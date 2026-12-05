package updater

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// errNoAppBundle means a disk image or directory holds no .app bundle.
var errNoAppBundle = errors.New("no app bundle found")

// BundlePath returns the .app bundle the running executable lives in, or ""
// when it is not inside one.
func BundlePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return bundleUnder(exe)
}

// BundleAt returns the .app bundle containing path, or "" when it is not
// inside one.
func BundleAt(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return bundleUnder(resolved)
}

func bundleUnder(path string) (string, error) {
	parts := strings.Split(filepath.Clean(path), string(os.PathSeparator))
	for i, part := range parts {
		if strings.HasSuffix(part, ".app") {
			return string(os.PathSeparator) + filepath.Join(parts[1:i+1]...), nil
		}
	}
	return "", nil
}

// FindAppBundle returns the .app bundle at dir's root.
func FindAppBundle(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.HasSuffix(entry.Name(), ".app") {
			return filepath.Join(dir, entry.Name()), nil
		}
	}
	return "", errNoAppBundle
}

// CopyDir copies a directory tree preserving symlinks and modes, which is what
// a bundle's signature covers.
func CopyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		from := filepath.Join(src, entry.Name())
		to := filepath.Join(dst, entry.Name())
		info, err := entry.Info()
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(from)
			if err != nil {
				return err
			}
			if err := os.Symlink(link, to); err != nil {
				return err
			}
		case entry.IsDir():
			if err := CopyDir(from, to); err != nil {
				return err
			}
			if err := os.Chmod(to, info.Mode().Perm()); err != nil {
				return err
			}
		default:
			if err := CopyFile(from, to, info.Mode().Perm()); err != nil {
				return err
			}
		}
	}
	return nil
}

// CopyFile copies src to dst with mode.
func CopyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
