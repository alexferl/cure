# Changelog

All notable changes to Cure are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and Cure adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The `v*` release workflow publishes the section matching the tag as the GitHub
release notes, and Cure shows those notes as the in-app changelog. Add a
section here before tagging.

## [Unreleased]

### Added

- Update checks for Cure itself: the app checks GitHub releases alongside
  addon checks, notifies once per version, and shows the new release's
  changelog in Settings.
- **Update to `<version>`** in Settings downloads the installer, verifies it
  against the release's `SHA256SUMS.txt`, and opens it. macOS mounts the
  `.dmg`; Windows starts the signed NSIS installer.
- **Check now** in Settings, and the menu bar's **Check for updates**, cover
  both addon updates and Cure updates.
- `cure/app-update.json` remembers the last version the user was notified
  about, so each release notifies once across launches.

### Changed

- App update results are broadcast to the frontend through the
  `cure:app-update` event.

## [0.1.0] - 2026-12-04

Initial release.

### Added

- Install detection for retail, Classic, and custom flavors such as
  `_forever_`, with a folder picker that overrides detection.
- Per-character addon switches written to `WTF/.../AddOns.txt`, locked while
  World of Warcraft is running.
- TOC metadata, addon health checks, dependency awareness, and untracked addon
  adoption.
- Four keyless addon sources: CurseForge, GitHub, Wago, and WoWInterface.
- Browse, starter packs, project details, releases, and cached offline
  browsing.
- Update checks with stable, beta, and alpha channels, auto/notify/hold/pin
  policies, update previews, and queued changes.
- Profiles, local WTF backups, checkpoints with rollback, and a SavedVariables
  explorer.
- Shareable packs (`cure1:` codes) and GitHub cloud backup with automatic
  backups.
- Menu bar tray, desktop notifications, launch at login, deep links, and the
  `cure update` command line.
