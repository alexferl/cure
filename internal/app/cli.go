package app

import (
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"strings"
)

// runCLI handles command-line invocations without starting the GUI. It
// returns handled=false when the arguments belong to a normal app launch.
func runCLI(args []string, stdout, stderr io.Writer) (bool, int) {
	if len(args) == 0 {
		return false, 0
	}
	switch args[0] {
	case "update":
		return true, runUpdateCommand(args[1:], stdout, stderr)
	case "dev":
		return runDevCommand(args, stdout, stderr)
	case "help", "--help", "-h":
		printCLIUsage(stdout)
		return true, 0
	case "version", "--version":
		printCLIVersion(stdout)
		return true, 0
	default:
		return false, 0
	}
}

// runDevCommand dispatches `cure dev`. Development-only commands live in a
// separate package compiled with -tags devcmd, so released binaries reject
// them; devcli.go replaces this seam when that tag is set.
var runDevCommand = func(args []string, _ io.Writer, stderr io.Writer) (bool, int) {
	if len(args) > 1 {
		fmt.Fprintf(stderr, "cure dev: development commands are not in this build\n")
		return true, 2
	}
	return false, 0
}

// devUsage is the extra help text development builds print after the normal
// usage. It is empty unless built with -tags devcmd.
var devUsage = func() string { return "" }

func runUpdateCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("update", flag.ContinueOnError)
	flags.SetOutput(stderr)
	all := flags.Bool("all", false, "update every outdated addon")
	check := flags.Bool("check", false, "list available updates without installing")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: cure update (--all | <folder> | --check)")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	positional := flags.Args()
	if *check {
		if *all || len(positional) > 0 {
			fmt.Fprintln(stderr, "cure update: --check cannot be combined with --all or an addon folder")
			return 2
		}
		return runUpdateCheck(stdout, stderr)
	}
	if !*all && len(positional) == 0 {
		flags.Usage()
		return 2
	}
	if *all && len(positional) > 0 {
		fmt.Fprintln(stderr, "cure update: --all does not take an addon folder")
		return 2
	}

	app, err := newCLIApp()
	if err != nil {
		fmt.Fprintf(stderr, "cure update: %v\n", err)
		return 1
	}
	if *all {
		result, err := app.UpdateAllAddons()
		if err != nil {
			fmt.Fprintf(stderr, "cure update: %v\n", err)
			return 1
		}
		printUpdateResult(stdout, result)
		return 0
	}

	folder := strings.TrimSpace(positional[0])
	result, err := app.UpdateAddon(folder)
	if err != nil {
		fmt.Fprintf(stderr, "cure update: %v\n", err)
		return 1
	}
	if result.Queued {
		fmt.Fprintf(stdout, "Queued update for %s until World of Warcraft closes.\n", folder)
		return 0
	}
	fmt.Fprintf(stdout, "Updated %s.\n", folder)
	return 0
}

func runUpdateCheck(stdout, stderr io.Writer) int {
	app, err := newCLIApp()
	if err != nil {
		fmt.Fprintf(stderr, "cure update: %v\n", err)
		return 1
	}
	updates, err := app.CheckUpdates()
	if err != nil {
		fmt.Fprintf(stderr, "cure update: %v\n", err)
		return 1
	}
	count := 0
	for _, update := range updates {
		if !update.Available {
			continue
		}
		count++
		fmt.Fprintf(stdout, "%s: %s -> %s\n", update.Folder, update.CurrentVersion, update.LatestVersion)
	}
	if count == 0 {
		fmt.Fprintln(stdout, "Everything is up to date.")
	}
	return 0
}

func newCLIApp() (*App, error) {
	initCatalogCache()
	app := &App{}
	app.install = app.defaultInstall()
	if app.install == nil {
		return nil, fmt.Errorf("no World of Warcraft installation found; choose one in Cure first")
	}
	return app, nil
}

func printUpdateResult(stdout io.Writer, result AutoUpdateResult) {
	if len(result.Updated) == 0 && len(result.Failed) == 0 {
		fmt.Fprintln(stdout, "Everything is up to date.")
		return
	}
	for _, item := range result.Updated {
		if item.Queued {
			fmt.Fprintf(stdout, "Queued %s %s until World of Warcraft closes.\n", item.Folder, item.Version)
			continue
		}
		fmt.Fprintf(stdout, "Updated %s to %s.\n", item.Folder, item.Version)
	}
	for _, failure := range result.Failed {
		fmt.Fprintf(stdout, "Failed: %s\n", failure)
	}
}

func printCLIUsage(w io.Writer) {
	fmt.Fprint(w, `Cure, a World of Warcraft addon manager.

Usage:
  cure update --all        Update every outdated addon
  cure update <folder>     Update one addon
  cure update --check      List available updates without installing
  cure help                Show this help
  cure version             Show the version

cure://install/<slug> links open Cure and install an addon from the catalog.
cure://install/<owner>/<repo> links install a GitHub addon.
`+devUsage())
}

func printCLIVersion(w io.Writer) {
	version := Version
	if version == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			version = info.Main.Version
		}
	}
	fmt.Fprintf(w, "Cure %s\n", version)
}
