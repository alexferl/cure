package catalog

import (
	"archive/zip"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ErrNoAddonInArchive means the downloaded archive did not contain any addon
// folder (a directory with a matching .toc).
var ErrNoAddonInArchive = errors.New("archive contains no addon")

// Archive is a downloaded addon archive.
type Archive struct {
	// Path is the local file path.
	Path string
	// TempDir is the scratch directory the archive lives in; remove it when
	// done.
	TempDir string
}

// Close removes the scratch directory.
func (a Archive) Close() {
	if a.TempDir != "" {
		_ = os.RemoveAll(a.TempDir)
	}
}

// Download fetches an archive into a fresh temp directory.
func Download(ctx context.Context, rawURL string) (Archive, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return Archive{}, err
	}
	req.Header.Set("User-Agent", "cure/0.1 (+https://github.com/alexferl/cure)")

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return Archive{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Archive{}, fmt.Errorf("%s: %s", rawURL, resp.Status)
	}

	dir, err := os.MkdirTemp("", "cure-download-*")
	if err != nil {
		return Archive{}, err
	}
	name := path.Base(req.URL.Path)
	if name == "" || name == "." || name == "/" {
		name = "addon.zip"
	}
	dst := filepath.Join(dir, name)

	out, err := os.Create(dst)
	if err != nil {
		_ = os.RemoveAll(dir)
		return Archive{}, err
	}
	if _, err := io.Copy(out, resp.Body); err != nil {
		_ = out.Close()
		_ = os.RemoveAll(dir)
		return Archive{}, fmt.Errorf("download %s: %w", rawURL, err)
	}
	if err := out.Close(); err != nil {
		_ = os.RemoveAll(dir)
		return Archive{}, err
	}
	return Archive{Path: dst, TempDir: dir}, nil
}

// AddonDir is an addon folder discovered inside an archive.
type AddonDir struct {
	// Folder is the addon's folder name (also the TOC base name).
	Folder string
	// TOC is the parsed metadata from the addon's TOC.
	TOC AddonTOC
}

// AddonTOC is the subset of TOC metadata Cure needs from an archive.
type AddonTOC struct {
	Title     string
	Version   string
	Interface string
}

// Inspect lists the addon folders in a zip archive. A directory is considered
// an addon when it directly contains a .toc file whose base name matches the
// directory name (ignoring client suffixes).
func Inspect(archivePath string) ([]AddonDir, error) {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	type found struct {
		base  string // possibly suffixed toc base name
		entry *zip.File
	}
	byDir := map[string][]found{}

	for _, file := range r.File {
		dir, name := path.Split(file.Name)
		dir = path.Clean(strings.TrimSuffix(dir, "/"))
		if dir == "." || dir == "" {
			continue // archives must be rooted in an addon folder
		}
		if !strings.EqualFold(path.Ext(name), ".toc") {
			continue
		}
		byDir[path.Base(dir)] = append(byDir[path.Base(dir)], found{
			base:  strings.TrimSuffix(name, path.Ext(name)),
			entry: file,
		})
	}

	var dirs []AddonDir
	for dir, tocs := range byDir {
		for _, toc := range tocs {
			if !matchesFolder(toc.base, dir) {
				continue
			}
			meta, err := parseTOCEntry(toc.entry)
			if err != nil {
				continue
			}
			dirs = append(dirs, AddonDir{Folder: dir, TOC: meta})
			break
		}
	}
	if len(dirs) == 0 {
		return nil, ErrNoAddonInArchive
	}
	return dirs, nil
}

// matchesFolder reports whether a TOC base name belongs to the given folder,
// allowing client suffixes such as WeakAuras_Forever.
func matchesFolder(base, folder string) bool {
	if strings.EqualFold(base, folder) {
		return true
	}
	for _, suffix := range []string{"_Standard", "_Forever", "_Camelot", "_Mists", "_Cata", "_Wrath", "_TBC", "_Vanilla", "_Mainline", "_Classic"} {
		if strings.EqualFold(base, folder+suffix) {
			return true
		}
	}
	return false
}

func parseTOCEntry(file *zip.File) (AddonTOC, error) {
	rc, err := file.Open()
	if err != nil {
		return AddonTOC{}, err
	}
	defer rc.Close()

	var meta AddonTOC
	scanner := bufio.NewScanner(rc)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "##") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, "##"), ":")
		if !ok {
			continue
		}
		if strings.Contains(key, "-") {
			continue // localized
		}
		value = strings.TrimSpace(value)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "title":
			meta.Title = value
		case "version":
			meta.Version = value
		case "interface":
			meta.Interface = value
		}
	}
	return meta, scanner.Err()
}

// Extract unpacks the addon folders named in folders from the archive into
// the destination AddOns directory. Existing folders are replaced atomically:
// each is extracted to a sibling temp directory and renamed into place.
func Extract(archivePath, addonsDir string, folders []string) error {
	wanted := make(map[string]bool, len(folders))
	for _, folder := range folders {
		wanted[folder] = true
	}

	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(addonsDir, 0o755); err != nil {
		return err
	}

	// Extract each addon to a temp dir first.
	staged := make(map[string]string)
	cleanup := func() {
		for _, dir := range staged {
			_ = os.RemoveAll(dir)
		}
	}
	defer cleanup()

	for _, file := range r.File {
		addon, rel, ok := addonPath(file.Name, wanted)
		if !ok || rel == "" {
			continue
		}
		dest, ok := staged[addon]
		if !ok {
			if dest, err = os.MkdirTemp(addonsDir, ".cure-"+addon+"-*"); err != nil {
				return err
			}
			staged[addon] = dest
		}
		if err := extractEntry(file, dest, rel); err != nil {
			return fmt.Errorf("%s: %w", file.Name, err)
		}
	}

	// Swap the staged folders into place.
	for addon, dir := range staged {
		target := filepath.Join(addonsDir, addon)
		if err := os.RemoveAll(target); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.Rename(dir, target); err != nil {
			return err
		}
		delete(staged, addon)
	}
	return nil
}

// addonPath maps an archive entry to (addon folder, path inside it). The
// second return is empty for the folder's root entry. Entries that try to
// escape the addon folder (../ or absolute paths) are rejected.
func addonPath(name string, wanted map[string]bool) (string, string, bool) {
	clean := path.Clean(name)
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", "", false
	}
	parts := strings.SplitN(clean, "/", 2)
	if len(parts) < 1 {
		return "", "", false
	}
	folder := parts[0]
	if !wanted[folder] {
		return "", "", false
	}
	if len(parts) == 1 {
		return folder, "", true
	}
	rel := path.Clean(parts[1])
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", "", false
	}
	return folder, rel, true
}

// extractEntry writes a single zip entry, refusing paths that escape the
// destination directory.
func extractEntry(file *zip.File, dest, rel string) error {
	target := filepath.Join(dest, filepath.FromSlash(rel))
	if !within(dest, target) {
		return fmt.Errorf("unsafe path %q", file.Name)
	}

	if file.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	mode := file.Mode().Perm()
	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// within reports whether target is inside dir.
func within(dir, target string) bool {
	relPath, err := filepath.Rel(dir, target)
	if err != nil {
		return false
	}
	return relPath != ".." && !strings.HasPrefix(relPath, ".."+string(filepath.Separator))
}

// RemoveAddon deletes an addon folder from the AddOns directory.
func RemoveAddon(addonsDir, folder string) error {
	if folder == "" || strings.ContainsAny(folder, `/\`) || folder == "." || folder == ".." {
		return fmt.Errorf("invalid addon folder %q", folder)
	}
	return os.RemoveAll(filepath.Join(addonsDir, folder))
}

// RemoveAddons deletes several addon folders, collecting errors.
func RemoveAddons(addonsDir string, folders []string) error {
	var errs []error
	for _, folder := range folders {
		if err := RemoveAddon(addonsDir, folder); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
