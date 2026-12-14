# Changelog

All notable changes to Cure are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and Cure adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The `v*` release workflow publishes the section matching the tag as the GitHub
release notes, and Cure shows those notes as the in-app changelog. Add a
section here before tagging.

## [Unreleased]

## [0.3.1] - 2026-12-14

### Fixed

- Result banners on the installed list and Browse now clear themselves after a
  few seconds and can be dismissed with the close button, instead of staying
  until the next action.

## [0.3.0] - 2026-12-14

### Added

- Remove stale characters from the sidebar. WoW keeps a character's WTF folder
  after the character is deleted, so Cure now offers a confirmed action that
  deletes the folder and reloads the character list.

### Fixed

- Addons installed as multiple folders (for example Grid2, Grid2Options, and
  Grid2LDB) are now removed as one package in any order, report a single update
  instead of one per folder, and no longer list their own modules as required
  by the package.
- TOC titles and notes no longer show WoW color escape codes such as
  `|cd0ff7d0a...|r`.

## [0.2.1] - 2026-12-14

### Fixed

- Installing an addon that embeds libraries with their own TOCs (for example
  Grid2's bundled `LibCustomGlow-1.0`) no longer fails with a "record
  provenance" error. Embedded libraries are now treated as part of their
  parent addon instead of as separate addons.

## [0.2.0] - 2026-12-05

### Added

- Update checks for Cure itself: the app checks GitHub releases alongside
  addon checks, notifies once per version, and shows the new release's
  changelog in Settings.
- **Update to `<version>`** in Settings downloads the installer and verifies
  it against the release's `SHA256SUMS.txt`. On macOS the `.dmg` is mounted,
  the app is verified and replaced in place, and Cure relaunches; on Windows
  the signed NSIS installer runs silently.
- **Check now** in Settings, and the menu bar's **Check for updates**, cover
  both addon updates and Cure updates.
- The menu bar item reports whether a Cure update is available.
- The running version and an update button sit in the bottom-right footer on
  every tab, so screenshots identify the build.
- Settings results are scoped to the card that owns the action, instead of one
  page-level line at the bottom.
- `cure dev update-check` and `cure dev e2e-swap` exercise the update flow
  locally against a stand-in release.

### Changed

- The release workflow fills draft release notes from this changelog, which
  is also what the in-app changelog shows.
- App update results are broadcast to the frontend through the
  `cure:app-update` event.
- On Windows, the icon switch is labeled "system tray" and the Dock option is
  hidden, since Windows has no Dock.

### Fixed

- The closed detail panel painted past the window edge and gave the Installed
  page a horizontal scrollbar.
- The addon list grew a horizontal scrollbar from a sub-pixel row rounding.
- Windows opened a console window for the periodic game-process check, so a
  black terminal flashed over the app every few seconds. Helper processes now
  start hidden.
- Windows only looked in `C:\Program Files (x86)\World of Warcraft` for the
  game. Installs recorded by the Battle.net launcher, including ones on
  another drive, are now found automatically.
- A Dock icon alone no longer counts as a way to reopen Cure on platforms
  without a Dock.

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
