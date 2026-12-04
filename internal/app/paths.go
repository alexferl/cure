package app

import (
	"os"
	"path/filepath"
)

// appConfigDir returns Cure's configuration directory:
//
//	$XDG_CONFIG_HOME/cure, or ~/.config/cure
//
// On macOS the platform-native location (Application Support) is deliberately
// not used, so Cure's state lives in one predictable place (the XDG path).
func appConfigDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "cure")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "cure")
}

// appCacheDir returns Cure's cache directory:
//
//	$XDG_CACHE_HOME/cure, or ~/.cache/cure
//
// Catalog responses live here so search and update checks keep working when
// the network is unavailable.
func appCacheDir() string {
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "cure")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".cache", "cure")
}

// appDataDir returns Cure's user-data directory:
//
//	$XDG_DATA_HOME/cure, or ~/.local/share/cure
//
// Backups and profiles live here, so clearing caches never loses them.
func appDataDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "cure")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "cure")
}
