package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferl/cure/internal/catalog"
	"github.com/alexferl/cure/internal/wow"
)

func TestBuildPackAndCodeRoundTrip(t *testing.T) {
	flavor := filepath.Join(t.TempDir(), "_forever_")
	addons := filepath.Join(flavor, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	writeAddonTOC(t, addons, "Alpha", "## Interface: 16001\n## Title: Alpha\n## Version: 1.0\n")
	writeAddonTOC(t, addons, "Beta", "## Interface: 16001\n## Title: Beta\n## Version: 2.0\n")
	writeAddonTOC(t, addons, "Plain", "## Interface: 16001\n## Title: Plain\n## Version: 0.5\n")
	if err := catalog.WriteManifest(filepath.Join(addons, "Alpha"), catalog.Manifest{
		Source: "curseforge", Slug: "alpha", ProjectID: 1, FileID: 10,
		Version: "1.2", Channel: "beta", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.WriteManifest(filepath.Join(addons, "Beta"), catalog.Manifest{
		Source: "github", Slug: "owner/repo", Tag: "v2.0.0",
		Version: "2.0", Interface: "16001",
	}); err != nil {
		t.Fatal(err)
	}

	character := t.TempDir()
	if err := wow.SetEnabled(character, "Alpha", false); err != nil {
		t.Fatal(err)
	}
	if err := wow.SetEnabled(character, "Beta", true); err != nil {
		t.Fatal(err)
	}

	app := &App{install: &wow.Install{
		Path:       flavor,
		Flavor:     wow.FlavorForever,
		FlavorName: "Forever",
		Interface:  "16001",
		AddOnsPath: addons,
	}}
	pack, err := app.buildPack(character, " Raid ")
	if err != nil {
		t.Fatal(err)
	}
	if pack.Format != packFormat || pack.Version != packVersion || pack.Name != "Raid" {
		t.Errorf("pack header = %+v", pack)
	}
	if pack.Flavor != "forever" || pack.FlavorName != "Forever" || pack.Interface != "16001" {
		t.Errorf("pack install = %+v", pack)
	}
	if len(pack.Addons) != 3 {
		t.Fatalf("addons = %+v", pack.Addons)
	}

	byFolder := make(map[string]PackAddon, len(pack.Addons))
	for _, entry := range pack.Addons {
		byFolder[entry.Folder] = entry
	}
	alpha := byFolder["Alpha"]
	if alpha.Enabled || alpha.Source != "curseforge" || alpha.Slug != "alpha" ||
		alpha.FileID != 10 || alpha.Channel != "beta" || alpha.Version != "1.2" {
		t.Errorf("alpha = %+v", alpha)
	}
	beta := byFolder["Beta"]
	if !beta.Enabled || beta.Source != "github" || beta.Tag != "v2.0.0" || beta.Version != "2.0" {
		t.Errorf("beta = %+v", beta)
	}
	plain := byFolder["Plain"]
	if !plain.Enabled || plain.Source != "" || plain.Version != "0.5" {
		t.Errorf("plain = %+v", plain)
	}

	code, err := encodePack(pack)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := app.ExportPackCode(character, "Raid")
	if err != nil {
		t.Fatal(err)
	}
	// Codes are generated at export time, so compare the decoded set.
	fromExport, err := decodePack(shared)
	if err != nil {
		t.Fatal(err)
	}
	if len(fromExport.Addons) != 3 || fromExport.Name != "Raid" {
		t.Errorf("exported code = %+v", fromExport)
	}
	if !strings.HasPrefix(code, packPrefix) {
		t.Errorf("code = %q, want %q prefix", code, packPrefix)
	}
	decoded, err := decodePack(code)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Name != pack.Name || decoded.Format != pack.Format || len(decoded.Addons) != 3 {
		t.Errorf("decoded = %+v", decoded)
	}
	// Chat clients wrap long lines; whitespace inside a pasted code is ignored.
	wrapped := code[:12] + "\n  " + code[12:]
	if _, err := decodePack(wrapped); err != nil {
		t.Errorf("wrapped code: %v", err)
	}
	var decodedAlpha PackAddon
	for _, entry := range decoded.Addons {
		if entry.Folder == "Alpha" {
			decodedAlpha = entry
		}
	}
	if decodedAlpha.FileID != alpha.FileID || decodedAlpha.Channel != alpha.Channel {
		t.Errorf("decoded alpha = %+v", decodedAlpha)
	}

	if _, err := decodePack("cure1:not-base64!!"); err == nil {
		t.Error("invalid code decoded")
	}
	if _, err := decodePack(""); err == nil {
		t.Error("empty code decoded")
	}
	if err := validatePack(Pack{Format: "other"}); err == nil {
		t.Error("foreign pack accepted")
	}
	if err := validatePack(Pack{Format: packFormat, Version: 99}); err == nil {
		t.Error("future pack accepted")
	}
	if err := validatePack(Pack{Format: packFormat, Version: packVersion}); err == nil {
		t.Error("empty pack accepted")
	}
	if got := packFilename("A/B: C"); got != "A-B- C.json" {
		t.Errorf("packFilename = %q", got)
	}
}

func TestSafeProfileName(t *testing.T) {
	cases := map[string]string{
		"Raid night":            "Raid night",
		"../escape":             "..-escape",
		"..\\..\\escape":        "..-..-escape",
		"bad:name":              "bad-name",
		"":                      "Imported pack",
		strings.Repeat("x", 65): "Imported pack",
	}
	for input, want := range cases {
		if got := safeProfileName(input); got != want {
			t.Errorf("safeProfileName(%q) = %q, want %q", input, got, want)
		}
	}
}
