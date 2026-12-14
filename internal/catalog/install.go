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

	"github.com/alexferl/cure/internal/safepath"
)

// ErrNoAddonInArchive means the downloaded archive did not contain any addon
// folder (a directory with a matching .toc).
var ErrNoAddonInArchive = errors.New("archive contains no addon")

// maxAddonEntryBytes caps a single extracted file so a malicious archive
// cannot exhaust memory or disk during unpacking.
const maxAddonEntryBytes = 512 << 20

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
	out, err := os.CreateTemp(dir, "addon-*.zip")
	if err != nil {
		_ = os.RemoveAll(dir)
		return Archive{}, err
	}
	dst := out.Name()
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

// Inspect lists the addon folders in a zip archive. A top-level directory is
// considered an addon when it directly contains a .toc file whose base name
// matches the directory name (ignoring client suffixes). TOCs nested deeper
// belong to embedded libraries (Addon/Libs/LibFoo-1.0) and are extracted with
// their parent addon, so they are not listed.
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
		clean, ok := safepath.Archive(file.Name)
		if !ok {
			continue
		}
		dir, name := path.Split(clean)
		dir = path.Clean(strings.TrimSuffix(dir, "/"))
		if dir == "." || dir == "" {
			continue // archives must be rooted in an addon folder
		}
		if strings.Contains(dir, "/") {
			// Only top-level directories are addon folders. Anything deeper is
			// an embedded library that gets extracted with its parent addon.
			continue
		}
		folder := dir
		if !safepath.Name(folder) {
			continue
		}
		if !strings.EqualFold(path.Ext(name), ".toc") {
			continue
		}
		byDir[folder] = append(byDir[folder], found{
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
		if !safepath.Name(folder) {
			return fmt.Errorf("invalid addon folder %q", folder)
		}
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
	dirRoot, err := os.OpenRoot(addonsDir)
	if err != nil {
		return err
	}
	defer dirRoot.Close()

	// Extract each addon to a temp dir first.
	type stagedAddon struct {
		dir  string
		root *os.Root
	}
	staged := make(map[string]*stagedAddon)
	cleanup := func() {
		for _, stagedDir := range staged {
			_ = stagedDir.root.Close()
			_ = os.RemoveAll(stagedDir.dir)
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
			dir, err := os.MkdirTemp(addonsDir, ".cure-*")
			if err != nil {
				return err
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				_ = os.RemoveAll(dir)
				return err
			}
			dest = &stagedAddon{dir: dir, root: root}
			staged[addon] = dest
		}
		if err := extractEntry(dest.root, file, rel); err != nil {
			return fmt.Errorf("%s: %w", file.Name, err)
		}
	}

	// Every requested folder must have staged content. A missing folder means
	// the caller asked for something Inspect never saw; failing here beats
	// installing nothing and failing later when provenance is written.
	for folder := range wanted {
		if _, ok := staged[folder]; !ok {
			return fmt.Errorf("addon folder %q not found in archive", folder)
		}
	}

	// Swap the staged folders into place. The staging root must be closed
	// before the rename: Windows does not allow renaming a directory that is
	// still open.
	for addon, stagedDir := range staged {
		if err := stagedDir.root.Close(); err != nil {
			return err
		}
		if err := dirRoot.RemoveAll(addon); err != nil {
			return err
		}
		if err := dirRoot.Rename(filepath.Base(stagedDir.dir), addon); err != nil {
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
	clean, ok := safepath.Archive(name)
	if !ok {
		return "", "", false
	}
	parts := strings.SplitN(clean, "/", 2)
	folder := parts[0]
	if !safepath.Name(folder) || !wanted[folder] {
		return "", "", false
	}
	if len(parts) == 1 {
		return folder, "", true
	}
	rel := parts[1]
	if _, ok := safepath.Archive(rel); !ok {
		return "", "", false
	}
	return folder, rel, true
}

// extractEntry writes a single zip entry below a staged addon root. os.Root
// guarantees that the entry cannot escape that directory.
func extractEntry(root *os.Root, file *zip.File, rel string) error {
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return fmt.Errorf("unsafe path %q", file.Name)
	}

	if file.FileInfo().IsDir() {
		return root.MkdirAll(local, 0o755)
	}
	if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return err
	}

	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	if file.UncompressedSize64 > uint64(maxAddonEntryBytes) {
		return fmt.Errorf("addon entry is too large")
	}
	mode := file.Mode().Perm()
	if mode == 0 {
		mode = 0o644
	}
	out, err := root.OpenFile(local, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	written, err := io.Copy(out, io.LimitReader(rc, maxAddonEntryBytes+1))
	if err != nil {
		_ = out.Close()
		return err
	}
	if written > maxAddonEntryBytes {
		_ = out.Close()
		return fmt.Errorf("addon entry is too large")
	}
	return out.Close()
}

// RemoveAddon deletes an addon folder from the AddOns directory.
func RemoveAddon(addonsDir, folder string) error {
	if !safepath.Name(folder) {
		return fmt.Errorf("invalid addon folder %q", folder)
	}
	root, err := os.OpenRoot(addonsDir)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.RemoveAll(folder)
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
