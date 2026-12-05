# Cure

A World of Warcraft addon manager for macOS and Windows, built with
[Wails v3](https://v3.wails.io), Go, and [Solid](https://www.solidjs.com) (TypeScript).
The frontend uses [Solid UI](https://www.solid-ui.com) with Tailwind CSS 4,
[Lucide](https://lucide.dev) icons, and typed i18n dictionaries.

Cure detects your WoW installs, lists the addons in `Interface/AddOns`, reads
TOC metadata, and toggles addons per character. It can install addons from
several keyless sources and remove them again.

[![Cure's Installed tab, with the addon list and detail panel](docs/screenshots/installed-light.png)](docs/screenshots/installed-light.png)

## Features

Cure covers the full addon lifecycle: discovery, installation, updates, per-character control, and recovery.

### Library and addons

- **Install detection**: finds retail, Classic, and custom flavors such as `_forever_` under the standard WoW locations. Choosing a flavor switches the addon list, characters, and update checks. A folder picker overrides detection, and the choice is remembered.
- **Per-character switches**: reads and writes `WTF/Account/<account>/<gameVersion>/<name>-<realm>/AddOns.txt` without disturbing other entries. Toggles are locked while WoW is running because the game owns that file.
- **Metadata and health**: parses each TOC for title, version, author, interface, dependencies, notes, and category, and flags interface mismatches. Settings also reports broken TOCs, folder collisions, untracked addons, orphaned or duplicate libraries, and SavedVariables files over 10 MB.
- **Dependency awareness**: installs required catalog dependencies recursively, skips embedded libraries, flags missing TOC dependencies, and shows required-by relationships. Removing an addon is blocked while another addon still needs it.

### Browse and install

- **Four keyless sources**: search four addon sources from one box, or paste a supported addon URL or slug. The primary catalog can also be browsed by category, filtered to the selected game flavor.
- **Details and releases**: expand a result for screenshots, categories, description, and the latest changelog. Versions lists stable, beta, alpha, older files, and GitHub prereleases.
- **Starter packs and discovery**: curated raid, interface, and quality-of-life packs, installed badges, and similar-addon suggestions.
- **Adopt existing addons**: match addons installed by another manager to catalog projects using folder fingerprints, so they gain update tracking without being reinstalled.
- **Offline catalog**: searches, project details, releases, categories, and changelogs are cached for 30 days. Browsing and update checks keep working when a source is unreachable.

### Updates

- **Installed list**: filter by name, sort by name or updates first, and narrow to updates, outdated, or disabled. Checkboxes drive **Update selected**, **Enable selected**, **Disable selected**, and **Update all**.
- **Provenance and refresh**: Cure records source, project, file or tag, and version in `.cure.json`. Refresh checks the sources and badges newer releases; periodic checks run while Cure is open. The same check looks for a newer Cure itself and shows its changelog in Settings.
- **Release channels and policies**: follow stable, beta, or alpha per addon. Choose **auto**, **notify**, **hold**, or **pin** to control automatic and manual updates.
- **Cure itself**: Cure also checks its own GitHub releases on the same schedule. The header pill, sidebar dot, and menu bar entry point to the update, which is installed from Settings → Application.
- **Update preview**: inspect version range, download size, publication date, changelog, and dependency changes before installing.
- **Auto-update and queueing**: optionally update on launch within each addon's release channel. Changes requested while WoW is running are queued and applied when the game closes.

### Backups and recovery

- **Profiles**: save the selected character's enabled addon set, apply it later, and import or export it as JSON.
- **Backups**: snapshot and restore the WTF folder, including addon state and SavedVariables.
- **Checkpoints and rollback**: Cure snapshots exact versions and WTF before updates. Roll back in one click, restore SavedVariables and enabled state, and see which addons were installed after the checkpoint.
- **SavedVariables explorer**: view account and character sizes per addon, export a zip, import with an automatic WTF backup, and compare two characters or an export.

### Sharing and cloud

- **Shareable packs**: export an addon set as versioned JSON or a short `cure1:` code with exact file IDs, versions, channels, and enabled state. Importing one installs missing addons and saves the set as a profile.
- **Cloud backup**: sign in with GitHub device flow or a personal token, then back up profiles, preferences, checkpoint metadata, and pack metadata to a private repository. WTF archives and addon files stay local. Every backup is a Git commit with browsable history, and can restore profiles and settings or the recorded addon set. Tokens live in the macOS Keychain or Windows Credential Manager.
- **Automatic backups**: schedule daily, weekly, or 30-day cloud and/or local WTF backups. Manual backups reset the timer, local archives keep a configurable retention, and cloud automation stores metadata only.

### Desktop integration

- **Menu bar and notifications**: closing the window leaves Cure in the menu bar. The tray reopens the window, checks for updates, updates all addons, or quits. Update results post desktop notifications. Launch at login is available in Settings.
- **Command line and Cure links**: `cure update --check`, `cure update --all`, and `cure update <folder>` work without the GUI. `cure://install/<slug>` and `cure://install/<owner>/<repo>` open Cure and install an addon; a second link focuses the existing window.
- **Appearance**: light, dark, or system theme.

### Updating Cure

Cure updates itself from its [GitHub releases](https://github.com/alexferl/cure/releases):

- **Checks and notifications**: the release check runs at launch and on the same interval as addon checks, or on demand with **Check now** under Settings → Application and the menu bar's **Check for updates**. Each release notifies once.
- **Finding out without opening Settings**: a **Cure `<version>` available** pill appears in the header on every tab and opens Settings, the Settings button in the sidebar gets an update dot, and the menu bar gains a **Cure update available** entry.
- **Changelog**: the Application card shows the new release's notes, which come from the matching `CHANGELOG.md` section, plus the installer size and publication date.
- **Install**: **Update to `<version>`** downloads the release installer and verifies it against the release's `SHA256SUMS.txt`, then replaces Cure in place and reopens it: no Finder drag, no quit-and-reopen. On macOS Cure mounts the disk image, checks the bundled `Cure.app` signature, copies it over the running app, and relaunches; on Windows it runs the signed NSIS installer silently. Addons, settings, and backups are untouched. Development builds (`cure version` reports `dev`) skip the check.

The in-app changelog is only as good as the release notes. Add the release's section to [`CHANGELOG.md`](CHANGELOG.md) before tagging; `.github/workflows/release.yaml` extracts that section into the GitHub release.

## Screenshots

Click any screenshot to open it at full size.

### Installed

The addon list and detail panel, with updates, policies, and per-character switches.

| Light | Dark |
| --- | --- |
| [![Installed tab with the addon list and detail panel](docs/screenshots/installed-light.png)](docs/screenshots/installed-light.png) | [![Installed tab in dark mode](docs/screenshots/installed-dark.png)](docs/screenshots/installed-dark.png) |

### Browse

Search all four sources at once. Installed projects are marked, and every result can be installed without leaving Cure.

| Search results, light | Search results, dark |
| --- | --- |
| [![Browse search results](docs/screenshots/browse-light.png)](docs/screenshots/browse-light.png) | [![Browse search results in dark mode](docs/screenshots/browse-dark.png)](docs/screenshots/browse-dark.png) |

Starter packs bundle the addons commonly used for a play style.

| Starter packs, light | Starter packs, dark |
| --- | --- |
| [![Browse starter packs](docs/screenshots/browse-packs-light.png)](docs/screenshots/browse-packs-light.png) | [![Browse starter packs in dark mode](docs/screenshots/browse-packs-dark.png)](docs/screenshots/browse-packs-dark.png) |

### Update preview

See the changelog, download size, and dependency changes before updating.

[![Update preview with changelog and dependency changes](docs/screenshots/update-preview-light.png)](docs/screenshots/update-preview-light.png)

### Settings

Profiles, local backups, checkpoints, cloud backups, SavedVariables, addon health, and shareable packs all live in one place.

| Application, updates, and queued changes | Profiles, backups, and checkpoints |
| --- | --- |
| [![Settings for the application, updates, and queued changes](docs/screenshots/settings-overview-light.png)](docs/screenshots/settings-overview-light.png) | [![Settings for profiles, backups, and checkpoints](docs/screenshots/settings-light.png)](docs/screenshots/settings-light.png) |

[![Addon health and shareable packs in dark mode](docs/screenshots/settings-dark.png)](docs/screenshots/settings-dark.png)

### First run

When no installation is found, Cure asks for a folder and explains how the shared addon library works.

| Light | Dark |
| --- | --- |
| [![First-run welcome screen](docs/screenshots/welcome-light.png)](docs/screenshots/welcome-light.png) | [![First-run welcome screen in dark mode](docs/screenshots/welcome-dark.png)](docs/screenshots/welcome-dark.png) |

## Addon sources

Cure uses four keyless sources:

| Source | Metadata | Downloads |
| --- | --- | --- |
| CurseForge | [api.curse.tools](https://api.curse.tools), a keyless public mirror of the official v1 API (no API key or separate launcher needed) | the `downloadUrl` the API returns |
| GitHub | GitHub REST API (`topic:wow-addon` search, releases) | release zip assets, including prereleases and pinned tags |
| Wago | [addons.wago.io](https://addons.wago.io), whose Inertia page data is read directly; search is flavor-aware and release lists cover stable, beta, and alpha | Wago's signed release download links |
| WoWInterface | [wowinterface.com](https://www.wowinterface.com) search and addon pages, including the file's compatibility list | the current file served by the WoWInterface CDN |

The primary catalog client lives in `internal/catalog/cf_client.go`. `CURE_CF_API`
overrides the base URL, and `CURE_CF_MIRRORS` is a comma-separated list of
fallback base URLs tried in order when the primary fails. No API key is
required. Wago and WoWInterface are read from their public pages; downloads are
resolved just before installing because Wago's links are time-limited.

Cure is an independent project and is not affiliated with or endorsed by
CurseForge, Wago, or WoWInterface. All trademarks belong to their respective
owners.

## Command line

The Cure binary can update addons without opening the app:

```sh
cure update --check      # list available updates
cure update --all        # update every outdated addon
cure update SomeAddon    # update one addon folder
cure help
```

While World of Warcraft is running, updates are queued and applied when the
game closes, matching the app's behavior.

Cure registers the `cure` URL scheme. `cure://install/<slug>` installs a
project from the catalog, and `cure://install/<owner>/<repo>` installs a GitHub
release. Links open the app if needed, focus an existing window, and reuse the
normal queued-install and update behavior.

## Cloud backup OAuth

Browser sign-in uses GitHub's device flow with a GitHub App. The public Client
ID is embedded in `internal/app/cloud_token.go`; device flow needs no client
secret. The app requests `offline_access`, so GitHub issues a short-lived access
token plus a rotating refresh token even when the app's optional expiring-token
setting is off. Both tokens are kept in the platform credential store and the
access token is refreshed before it expires.

The GitHub App must have **Device flow** enabled and these repository
permissions:

- **Metadata**: read-only (required by GitHub)
- **Contents**: read and write
- **Repository creation**: read and write, only if Cure should create the backup
  repository for you

The app must also be installed on the account or repositories Cure should back
up. **Manage app access...** in Settings opens GitHub's installation page. If the
repository permissions are left at **No access**, sign-in succeeds but reading
or writing the backup file fails with a 403; grant **Contents: Read and write**
and install the app on the repository.

For development, `CURE_GITHUB_CLIENT_ID` overrides the embedded Client ID.
Without a Client ID, Cure falls back to a pasted personal access token.

## Configuration

Cure keeps its state out of the platform-native application directories:

- `~/.config/cure/install` (or `$XDG_CONFIG_HOME/cure/install`) remembers the
  WoW install you picked.
- `~/.config/cure/settings.json` stores preferences such as auto-update on
  launch, periodic update checks, and the check interval.
- `~/.config/cure/app-update.json` remembers the last Cure release the user
  was notified about, so each release notifies once.
- `~/.config/cure/cloud.json` stores the cloud backup repository, GitHub
  account, and last successful commit. OAuth access and refresh tokens are kept
  in the system credential store, not in this file.
- `~/.config/cure/auto-backup.json` stores machine-local automatic backup rules
  and the cloud history limit. These are not restored from cloud settings.- `~/.local/share/cure/backups` (or `$XDG_DATA_HOME/cure/backups`) keeps `WTF`
  backups as `cure-backup-<timestamp>.zip`.
- `~/.local/share/cure/profiles` keeps addon-set profiles as JSON.
- `~/.local/share/cure/checkpoints` keeps rollback checkpoints as JSON plus a
  WTF zip.
- `~/.config/cure/queue.json` keeps installs and updates queued while the game
  is running.
- `~/.cache/cure/catalog` (or `$XDG_CACHE_HOME/cure/catalog`) caches catalog
  responses for instant and offline browsing. It can be cleared at any time.
- Downloads are staged in the system temp directory and deleted after the
  addon is installed.

## Requirements

- Go 1.26+
- Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`)
- Node 26+ / npm 11+

## Development

```shell
make dev
```

This installs frontend dependencies, generates the Go↔JS bindings, and starts
the app with hot reload (Vite dev server on `127.0.0.1:9245`).

A local build has no release version, so Cure skips its own update check. To
see the update flow, give the app an older version with `CURE_VERSION`; any
published release newer than it then shows up as an update:

```shell
CURE_VERSION=0.0.1 make dev
```

`CURE_GITHUB_API` points the release check at a different GitHub API base, and
`CURE_UPDATE_REPO` at a different repository. `CURE_UPDATE_DRY_RUN=1` stops
after downloading and verifying the installer, before the in-place replace, so
a test never overwrites your copy of Cure or relaunches it.

To exercise check, download, checksum verification, and the install step
without any network access, build with the `devcmd` tag:

```shell
go run -tags devcmd . dev update-check
```

That stands up an in-process stand-in for the GitHub release API (the same
`httptest` servers the tests use) and drives the real updater against it. The
`dev` command does not exist in release builds.

The Settings cards are covered by the frontend tests (`make frontend-test`),
and the update plumbing by the Go tests (`make test`).

Add another vendored Solid UI component with:

```shell
cd frontend
npx solidui-cli@latest add dialog
```

The generated source lives in `frontend/components/ui` and may be customized.

## Build

```shell
make build
```

The build is written to `bin/` and embeds the built frontend from
`frontend/dist`. On Windows, run `wails3 build` if `make` is not available.

## Checks

```shell
make test               # Go tests
make frontend-test      # frontend tests (vitest)
make frontend-lint      # biome
make frontend-typecheck # tsc --noEmit
```

## Localization

All user-facing chrome goes through `src/i18n`. `en.ts` is the typed source
dictionary, `useI18n()` returns the translator, and `useCount()` renders
counted nouns ("1 addon", "2 addons"). Templates use `{{name}}` placeholders,
and rich text tags such as `<code>` can wrap translated fragments. To add a
locale, add its flattened dictionary to `dictionaries` in
`src/i18n/index.tsx`.

## Layout

```text
main.go                 Wails app entry point, window, tray, and Dock behavior
internal/app/           Wails service: addons, profiles, checkpoints, settings,
                        cloud backup, updates, CLI, and SavedVariables
internal/cloud/         authenticated GitHub file API for cloud backup
internal/secrets/       platform credential storage (Keychain, Credential Manager)
internal/updater/       GitHub release check, checksum verification, installer launch
internal/wow/           install detection, TOC parsing, AddOns.txt state
internal/catalog/       keyless addon sources, zip install/remove
internal/backup/        WTF zip creation and safe restore
frontend/               Solid + TypeScript frontend
  components/ui/        vendored Solid UI components (safe to customize)
  src/components/       sidebar, addon list, detail panel, browse
  src/i18n/             typed translation dictionaries and provider
  src/pages/Home/       the addon manager screen
  src/solid-ui.css      generated Solid UI theme (do not edit)
  components.json       Solid UI CLI configuration
  bindings/             generated Wails bindings (do not edit)
build/                  per-platform build assets
Taskfile.yml            build tasks used by the Wails CLI
```

## License

[MIT](LICENSE)
