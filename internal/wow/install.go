// Package wow provides read and write access to a World of Warcraft
// installation: discovering installs, scanning the AddOns folder, parsing TOC
// files, and reading/writing per-character addon enable state.
package wow

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Flavor is a WoW game flavor (retail, classic era, mists, etc.).
type Flavor string

// Known flavors. The on-disk directory for each flavor is the install path
// joined with the flavor's folder name (e.g. "_retail_", "_classic_era_").
const (
	FlavorRetail  Flavor = "retail"
	FlavorClassic Flavor = "classic"
	FlavorMists   Flavor = "mists"
	FlavorCata    Flavor = "cata"
	FlavorWrath   Flavor = "wrath"
	FlavorTBC     Flavor = "tbc"
	FlavorVanilla Flavor = "vanilla"
	FlavorForever Flavor = "forever"
)

// flavorFolders maps a flavor to its directory name inside a WoW install.
var flavorFolders = map[Flavor]string{
	FlavorRetail:  "_retail_",
	FlavorClassic: "_classic_",
	FlavorMists:   "_mists_",
	FlavorCata:    "_cata_",
	FlavorWrath:   "_wrath_",
	FlavorTBC:     "_tbc_",
	FlavorVanilla: "_vanilla_",
	FlavorForever: "_forever_",
}

// flavorProducts maps the product code in .flavor.info to a flavor.
var flavorProducts = map[string]Flavor{
	"wow":             FlavorRetail,
	"wow_classic":     FlavorClassic,
	"wow_classic_era": FlavorVanilla,
	"wow_mists":       FlavorMists,
	"wow_cata":        FlavorCata,
	"wow_wrath":       FlavorWrath,
	"wow_tbc":         FlavorTBC,
	"wowf":            FlavorForever,
}

// DisplayName returns a human readable name for the flavor.
func (f Flavor) DisplayName() string {
	switch f {
	case FlavorRetail:
		return "Retail"
	case FlavorClassic:
		return "Classic"
	case FlavorMists:
		return "Mists of Pandaria"
	case FlavorCata:
		return "Cataclysm"
	case FlavorWrath:
		return "Wrath of the Lich King"
	case FlavorTBC:
		return "The Burning Crusade"
	case FlavorVanilla:
		return "Classic Era"
	case FlavorForever:
		return "Forever"
	}
	return string(f)
}

// Install is a single game flavor installation inside a WoW folder.
type Install struct {
	// Root is the install root (e.g. /Applications/World of Warcraft).
	Root string `json:"root"`
	// Flavor is the game flavor.
	Flavor Flavor `json:"flavor"`
	// FlavorName is the human readable flavor name.
	FlavorName string `json:"flavorName"`
	// Path is the flavor folder (e.g. <root>/_retail_).
	Path string `json:"path"`
	// Interface is the interface version for this flavor, e.g. "16001".
	Interface string `json:"interface"`
	// AddOnsPath is <path>/Interface/AddOns.
	AddOnsPath string `json:"addonsPath"`
}

// InterfaceVersion returns the interface version as an integer, or 0.
func (i Install) InterfaceVersion() int {
	v, _ := strconv.Atoi(i.Interface)
	return v
}

// ErrNoInstall is returned when no WoW installation could be found.
var ErrNoInstall = errors.New("no World of Warcraft installation found")

// Detect finds every flavor installation under the given root directories.
func Detect(roots ...string) ([]Install, error) {
	var installs []Install
	for _, root := range roots {
		installs = append(installs, detectRoot(root)...)
	}
	if len(installs) == 0 {
		return nil, ErrNoInstall
	}
	return installs, nil
}

// DefaultRoots returns the conventional WoW install locations for the current
// platform, including the location the Blizzard launcher records so an install
// on another drive is still found.
func DefaultRoots() []string {
	var roots []string
	// The launcher's own record comes first: it is the only source that knows
	// about installs outside the conventional folders.
	if root := strings.TrimSpace(blizzardInstallPath()); root != "" {
		roots = append(roots, root)
	}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots,
			filepath.Join(home, "Applications", "World of Warcraft"),
			filepath.Join(home, "Games", "World of Warcraft"),
			filepath.Join(home, ".wine", "drive_c", "Program Files (x86)", "World of Warcraft"),
			filepath.Join(home, "AppData", "Local", "World of Warcraft"),
		)
	}
	roots = append(roots,
		"/Applications/World of Warcraft",
		"C:\\Program Files (x86)\\World of Warcraft",
		"C:\\Program Files\\World of Warcraft",
		"D:\\Games\\World of Warcraft",
		"D:\\World of Warcraft",
		"E:\\Games\\World of Warcraft",
	)
	return roots
}

func detectRoot(root string) []Install {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var installs []Install
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "_") {
			continue
		}
		path := filepath.Join(root, name)
		inst, ok := loadInstall(root, path, name)
		if ok {
			installs = append(installs, inst)
		}
	}
	return installs
}

// loadInstall validates a flavor folder and reads its interface version.
func loadInstall(root, path, folder string) (Install, bool) {
	addonsPath := filepath.Join(path, "Interface", "AddOns")
	if info, err := os.Stat(addonsPath); err != nil || !info.IsDir() {
		return Install{}, false
	}

	flavor := flavorFromFolder(folder)
	if flavor == "" {
		flavor = flavorFromProduct(path)
	}
	if flavor == "" {
		return Install{}, false
	}

	return Install{
		Root:       root,
		Flavor:     flavor,
		FlavorName: flavor.DisplayName(),
		Path:       path,
		Interface:  readInterfaceVersion(addonsPath),
		AddOnsPath: addonsPath,
	}, true
}

func flavorFromFolder(folder string) Flavor {
	for flavor, dir := range flavorFolders {
		if dir == folder {
			return flavor
		}
	}
	return ""
}

func flavorFromProduct(path string) Flavor {
	data, err := os.ReadFile(filepath.Join(path, ".flavor.info"))
	if err != nil {
		return ""
	}
	// The file is a pipe-delimited table; the product code is the last field
	// on the first data line.
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(line, "|")
		for i := len(fields) - 1; i >= 0; i-- {
			if flavor, ok := flavorProducts[strings.TrimSpace(fields[i])]; ok {
				return flavor
			}
		}
	}
	return ""
}

// interfaceVersions maps a flavor to the current interface version.
var interfaceVersions = map[Flavor]string{
	FlavorRetail:  "120107",
	FlavorClassic: "16001",
	FlavorMists:   "50504",
	FlavorCata:    "40402",
	FlavorWrath:   "30405",
	FlavorTBC:     "20506",
	FlavorVanilla: "11509",
	FlavorForever: "16001",
}

// readInterfaceVersion determines the interface version for an AddOns folder.
// It uses the client build where possible (via a bundled TOC) and falls back to
// a static table.
func readInterfaceVersion(addonsPath string) string {
	// Blizzard ships TOCs for its own addons; their Interface value is the
	// authoritative client version.
	names := []string{
		"Blizzard_UIConfig", "Blizzard_APIDocumentation", "Blizzard_SharedXML",
		"Blizzard_FrameXML", "Blizzard_Settings",
	}
	for _, name := range names {
		if v := readTOCInterface(filepath.Join(addonsPath, name, name+".toc")); v != "" {
			return v
		}
	}
	if flavor := flavorFromFolder(filepath.Base(filepath.Dir(filepath.Dir(addonsPath)))); flavor != "" {
		return interfaceVersions[flavor]
	}
	return ""
}

// readTOCInterface reads the Interface directive from a TOC file.
func readTOCInterface(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if value, ok := directiveValue(line, "Interface"); ok {
			return value
		}
	}
	return ""
}

// directiveValue returns the value of a "## Key: Value" TOC directive.
func directiveValue(line, key string) (string, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "##") {
		return "", false
	}
	line = strings.TrimPrefix(line, "##")
	name, value, ok := strings.Cut(line, ":")
	if !ok {
		return "", false
	}
	if !strings.EqualFold(strings.TrimSpace(name), key) {
		return "", false
	}
	return strings.TrimSpace(value), true
}

// Addon is an addon folder found on disk.
type Addon struct {
	// Folder is the directory name inside Interface/AddOns.
	Folder string `json:"folder"`
	// Title is the TOC Title (or folder name if missing).
	Title string `json:"title"`
	// Version is the TOC Version.
	Version string `json:"version"`
	// Author is the TOC Author.
	Author string `json:"author"`
	// Notes is the TOC Notes.
	Notes string `json:"notes"`
	// Interface is the TOC Interface value (may be a comma list).
	Interface string `json:"interface"`
	// Dependencies are the TOC Dependencies.
	Dependencies []string `json:"dependencies"`
	// OptionalDeps are the TOC OptionalDeps.
	OptionalDeps []string `json:"optionalDeps"`
	// SavedVariables from the TOC.
	SavedVariables []string `json:"savedVariables"`
	// Group is the TOC Group.
	Group string `json:"group"`
	// Category is the TOC Category.
	Category string `json:"category"`
	// IsLibrary reports the TOC IsLibrary directive.
	IsLibrary bool `json:"isLibrary"`
	// IconTexture is the TOC IconTexture (relative to the install).
	IconTexture string `json:"iconTexture"`
	// Enabled reports whether the addon is enabled for the given character.
	Enabled bool `json:"enabled"`
	// Path is the absolute addon directory.
	Path string `json:"path"`
	// FileCount is the number of files in the addon folder.
	FileCount int `json:"fileCount"`
	// SizeBytes is the total size of the addon folder.
	SizeBytes int64 `json:"sizeBytes"`
}

// OutOfDate reports whether the addon's Interface does not match the client's.
// An empty or unparseable Interface counts as unknown, not out of date.
func (a Addon) OutOfDate(clientInterface string) bool {
	client, err := strconv.Atoi(clientInterface)
	if err != nil || client == 0 {
		return false
	}
	numeric := false
	for _, raw := range strings.Split(a.Interface, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			continue
		}
		numeric = true
		if v == client {
			return false
		}
	}
	return numeric
}

// ScanAddons lists all addons in the install's AddOns folder.
func ScanAddons(install Install) ([]Addon, error) {
	entries, err := os.ReadDir(install.AddOnsPath)
	if err != nil {
		return nil, fmt.Errorf("read addons directory: %w", err)
	}

	addons := make([]Addon, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		path := filepath.Join(install.AddOnsPath, name)
		meta, ok := readTOC(path, name)
		if !ok {
			continue
		}
		meta.Folder = name
		meta.Path = path
		meta.FileCount, meta.SizeBytes = dirStats(path)
		addons = append(addons, meta)
	}
	sort.Slice(addons, func(i, j int) bool {
		return strings.ToLower(addons[i].Title) < strings.ToLower(addons[j].Title)
	})
	return addons, nil
}

// readTOC finds and parses the main TOC of an addon folder. The main TOC is
// the one whose base name matches the folder, ignoring client suffixes
// (e.g. Foo_Forever.toc for folder Foo). If no exact match exists, the first
// TOC file is used.
func readTOC(dir, folder string) (Addon, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Addon{}, false
	}

	var tocs []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".toc") {
			continue
		}
		tocs = append(tocs, entry.Name())
	}
	if len(tocs) == 0 {
		return Addon{}, false
	}

	chosen := chooseTOC(tocs, folder)
	meta, err := parseTOC(filepath.Join(dir, chosen))
	if err != nil {
		return Addon{}, false
	}
	return meta, true
}

var tocSuffix = regexp.MustCompile(`_(Standard|Forever|Camelot|Mists|Cata|Wrath|TBC|Vanilla|Mainline|Classic)$`)

// tocColorCode matches a WoW color escape: |c followed by eight hex digits.
var tocColorCode = regexp.MustCompile(`\|c[0-9a-fA-F]{8}`)

// stripTOCMarkup removes the UI escape sequences TOC text may contain, such as
// Grid2's "|cd0ff7d0aOptions|r" title, so the app shows plain text.
func stripTOCMarkup(s string) string {
	if !strings.ContainsRune(s, '|') {
		return s
	}
	s = tocColorCode.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, "|r", "")
}

// chooseTOC picks the TOC matching the folder name, prefering the plain
// (unsuffixed) file, then a client suffix.
func chooseTOC(tocs []string, folder string) string {
	var exact, suffixed string
	for _, name := range tocs {
		base := strings.TrimSuffix(name, filepath.Ext(name))
		base = tocSuffix.ReplaceAllString(base, "")
		if !strings.EqualFold(base, folder) {
			continue
		}
		if base == strings.TrimSuffix(name, filepath.Ext(name)) {
			exact = name
		} else if suffixed == "" {
			suffixed = name
		}
	}
	if exact != "" {
		return exact
	}
	if suffixed != "" {
		return suffixed
	}
	return tocs[0]
}

// parseTOC parses the directives of a TOC file.
func parseTOC(path string) (Addon, error) {
	f, err := os.Open(path)
	if err != nil {
		return Addon{}, err
	}
	defer f.Close()

	meta := Addon{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "##") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(line, "##"), ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if strings.HasPrefix(key, "Title-") || strings.HasPrefix(key, "Notes-") {
			continue // localized variants; ignored for now
		}
		switch strings.ToLower(key) {
		case "title":
			meta.Title = stripTOCMarkup(value)
		case "version":
			meta.Version = value
		case "author":
			meta.Author = value
		case "notes":
			meta.Notes = stripTOCMarkup(value)
		case "interface":
			meta.Interface = value
		case "dependencies", "requireddeps":
			meta.Dependencies = append(meta.Dependencies, splitList(value)...)
		case "optionaldeps":
			meta.OptionalDeps = append(meta.OptionalDeps, splitList(value)...)
		case "savedvariables":
			meta.SavedVariables = append(meta.SavedVariables, splitList(value)...)
		case "savedvariablespercharacter":
			meta.SavedVariables = append(meta.SavedVariables, splitList(value)...)
		case "group":
			meta.Group = value
		case "category":
			meta.Category = value
		case "islibrary":
			meta.IsLibrary = strings.EqualFold(value, "1") ||
				strings.EqualFold(value, "true") || strings.EqualFold(value, "yes")
		case "icontexture":
			meta.IconTexture = value
		}
	}
	if meta.Title == "" {
		meta.Title = filepath.Base(filepath.Dir(path))
	}
	return meta, nil
}

func splitList(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func dirStats(dir string) (files int, size int64) {
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			files++
			size += info.Size()
		}
		return nil
	})
	return files, size
}
