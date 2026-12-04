package catalog

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// CurseForge computes an addon fingerprint from the files referenced by its
// TOC (plus the TOC and Bindings.xml themselves): each file is hashed with a
// MurmurHash2 variant that removes whitespace bytes and uses seed 1. The file
// hashes are sorted, joined as decimal strings, and that ASCII string is
// hashed the same way. The result identifies an installed addon's exact
// version, including for addons that were installed by another manager.
//
// The rules below mirror the behaviour verified against CurseForge's file
// metadata: only root TOCs matching the folder name (with an optional client
// suffix) are used, includes are followed through TOC and XML files, and
// case-insensitive file names are resolved because the game is.

var (
	tocCommentRE = regexp.MustCompile(`(?m)\s*#.*$`)
	xmlCommentRE = regexp.MustCompile(`(?s)<!--.*?-->`)
	xmlIncludeRE = regexp.MustCompile(`(?is)<(?:Include|Script)\s+file\s*=\s*["']([^"']+)["']\s*/>`)
)

var tocSuffixes = []string{
	"mainline", "bcc", "tbc", "classic", "vanilla", "wrath", "wotlkc", "cata",
	"mists", "camelot", "standard", "forever",
}

// Fingerprint computes the CurseForge fingerprint of an addon directory. It
// reports false when the directory has no TOC named after its folder.
func Fingerprint(addonDir string) (uint32, bool) {
	paths, ok := fingerprintInputs(addonDir)
	if !ok {
		return 0, false
	}
	hashes := make([]uint32, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		hashes = append(hashes, fingerprintHash(data))
	}
	sort.Slice(hashes, func(i, j int) bool { return hashes[i] < hashes[j] })

	var combined strings.Builder
	for _, hash := range hashes {
		combined.WriteString(strconv.FormatUint(uint64(hash), 10))
	}
	return fingerprintHash([]byte(combined.String())), true
}

// fingerprintInputs returns the files CurseForge hashes for an addon folder,
// in discovery order, and whether the folder has a usable TOC.
func fingerprintInputs(addonDir string) ([]string, bool) {
	addonDir = filepath.Clean(addonDir)
	folder := strings.ToLower(filepath.Base(addonDir))

	files := make(map[string]string)
	var all []string
	err := filepath.WalkDir(addonDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		all = append(all, path)
		files[strings.ToLower(path)] = path
		return nil
	})
	if err != nil {
		return nil, false
	}

	var tocs []string
	var bindings string
	for _, path := range all {
		rel, err := filepath.Rel(addonDir, path)
		if err != nil || strings.ContainsRune(rel, filepath.Separator) {
			continue // only files directly in the addon folder matter here
		}
		lower := strings.ToLower(rel)
		switch {
		case lower == "bindings.xml":
			bindings = path
		case tocMatchesFolder(lower, folder):
			tocs = append(tocs, path)
		}
	}
	if len(tocs) == 0 {
		return nil, false
	}

	seen := make(map[string]bool)
	included := make([]string, 0, len(all))
	var add func(path string)
	add = func(path string) {
		key := strings.ToLower(path)
		if seen[key] {
			return
		}
		real, ok := files[key]
		if !ok {
			return
		}
		seen[key] = true
		included = append(included, real)
		for _, include := range includesOf(real) {
			joined := filepath.Join(filepath.Dir(real), filepath.FromSlash(strings.ReplaceAll(include, `\`, "/")))
			add(joined)
		}
	}
	if bindings != "" {
		add(bindings)
	}
	for _, toc := range tocs {
		add(toc)
	}
	return included, true
}

// tocMatchesFolder reports whether a root-level file name is a TOC for the
// addon folder, e.g. Detail.toc, Detail_Mainline.toc, Detail-Cata.toc.
func tocMatchesFolder(name, folder string) bool {
	if !strings.HasSuffix(name, ".toc") {
		return false
	}
	base := strings.TrimSuffix(name, ".toc")
	if base == folder {
		return true
	}
	for _, suffix := range tocSuffixes {
		for _, sep := range []string{"-", "_", "|"} {
			if base == folder+sep+suffix {
				return true
			}
		}
	}
	return false
}

// includesOf returns the files a TOC or XML file includes, in file order.
func includesOf(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	content := string(data)

	switch strings.ToLower(filepath.Ext(path)) {
	case ".toc":
		content = tocCommentRE.ReplaceAllString(content, "")
		var includes []string
		for _, line := range strings.Split(content, "\n") {
			line = strings.TrimSpace(line)
			lower := strings.ToLower(line)
			if line == "" || !validIncludePath(line) {
				continue
			}
			if strings.HasSuffix(lower, ".lua") || strings.HasSuffix(lower, ".xml") {
				includes = append(includes, line)
			}
		}
		return includes
	case ".xml":
		content = xmlCommentRE.ReplaceAllString(content, "")
		var includes []string
		for _, match := range xmlIncludeRE.FindAllStringSubmatch(content, -1) {
			if validIncludePath(match[1]) {
				includes = append(includes, match[1])
			}
		}
		return includes
	}
	return nil
}

func validIncludePath(path string) bool {
	if strings.Contains(path, "..") || strings.Contains(path, "|") {
		return false
	}
	for _, r := range path {
		if r < 32 {
			return false
		}
	}
	return true
}

const murmurMultiplier uint32 = 1540483477

// murmurHash2 is MurmurHash2 (32-bit) over data with the given seed.
func murmurHash2(data []byte, seed uint32) uint32 {
	hash := seed ^ uint32(len(data))

	i := 0
	for ; i+4 <= len(data); i += 4 {
		k := uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		k *= murmurMultiplier
		k ^= k >> 24
		k *= murmurMultiplier
		hash = hash*murmurMultiplier ^ k
	}

	if rest := len(data) - i; rest > 0 {
		var k uint32
		for j := 0; j < rest; j++ {
			k |= uint32(data[i+j]) << (8 * j)
		}
		hash ^= k
		hash *= murmurMultiplier
	}

	hash ^= hash >> 13
	hash *= murmurMultiplier
	hash ^= hash >> 15
	return hash
}

// fingerprintHash is CurseForge's modified MurmurHash2: whitespace bytes
// (tab, newline, carriage return, space) are removed before hashing, seed 1.
func fingerprintHash(data []byte) uint32 {
	stripped := make([]byte, 0, len(data))
	for _, b := range data {
		if b != 9 && b != 10 && b != 13 && b != 32 {
			stripped = append(stripped, b)
		}
	}
	return murmurHash2(stripped, 1)
}
