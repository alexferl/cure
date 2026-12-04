package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintHash(t *testing.T) {
	tests := map[string]uint32{
		"":              1540447798,
		"Hello, world!": 2173663876,
	}
	for input, want := range tests {
		if got := fingerprintHash([]byte(input)); got != want {
			t.Errorf("fingerprintHash(%q) = %d, want %d", input, got, want)
		}
	}

	// Whitespace bytes are removed before hashing.
	if a, b := fingerprintHash([]byte("a b\nc\td")), fingerprintHash([]byte("abcd")); a != b {
		t.Errorf("whitespace should not change the hash: %d != %d", a, b)
	}
}

func TestFingerprint(t *testing.T) {
	addon := filepath.Join(t.TempDir(), "TestAddon")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}

	writeAddonFile(t, addon, "TestAddon.toc", "## Interface: 16001\n\nCore.lua\nSub\\Extra.xml\n# Commented.lua\n")
	writeAddonFile(t, addon, "Core.lua", "print('core')\n")
	writeAddonFile(t, addon, "Sub/Extra.xml", "<Ui>\n  <!-- Ignored.lua -->\n  <Script file=\"More.lua\"/>\n</Ui>\n")
	writeAddonFile(t, addon, "Sub/More.lua", "print('more')\n")
	writeAddonFile(t, addon, "Bindings.xml", "<Bindings>\n  <Binding name=\"TEST\"/>\n</Bindings>\n")

	// Neither of these is referenced, so neither may affect the fingerprint.
	writeAddonFile(t, addon, "Unreferenced.lua", "print('nope')\n")
	writeAddonFile(t, addon, "logo.tga", "\x00\x01\x02")

	got, ok := Fingerprint(addon)
	if !ok {
		t.Fatal("expected a fingerprint")
	}
	if got != 1969687464 {
		t.Errorf("fingerprint = %d, want 1969687464", got)
	}
}

func TestFingerprintClientSuffix(t *testing.T) {
	addon := filepath.Join(t.TempDir(), "SuffixAddon")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonFile(t, addon, "SuffixAddon_Mainline.toc", "## Interface: 120107\n\nCore.lua\n")
	writeAddonFile(t, addon, "Core.lua", "print('core')\n")

	if _, ok := Fingerprint(addon); !ok {
		t.Error("a root TOC with a client suffix should be recognized")
	}
}

func TestFingerprintNoTOC(t *testing.T) {
	addon := filepath.Join(t.TempDir(), "NoTocAddon")
	if err := os.MkdirAll(addon, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonFile(t, addon, "Other.toc", "## Interface: 16001\n")
	writeAddonFile(t, addon, "Core.lua", "print('core')\n")

	if _, ok := Fingerprint(addon); ok {
		t.Error("a TOC named after another folder should not be used")
	}
}

func writeAddonFile(t *testing.T, addonDir, name, content string) {
	t.Helper()
	path := filepath.Join(addonDir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
