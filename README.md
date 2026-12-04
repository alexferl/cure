# Cure

A World of Warcraft addon manager for macOS, built with
[Wails v3](https://v3.wails.io), Go, and [Solid](https://www.solidjs.com) (TypeScript).
The frontend uses [Solid UI](https://www.solid-ui.com) with Tailwind CSS 4,
[Lucide](https://lucide.dev) icons, and typed i18n dictionaries.

Cure detects your WoW installs, lists the addons in `Interface/AddOns`, reads
TOC metadata, and toggles addons per character. It can install addons from
CurseForge, GitHub, Wago, and WoWInterface and remove them again.

[![Cure's Installed tab, with the addon list and detail panel](docs/screenshots/installed-light.png)](docs/screenshots/installed-light.png)

## Features

- **Installs**: auto-detects every installed flavor (retail, Classic family,
  and custom flavors such as `_forever_`) under the standard WoW locations.
  When several are present the sidebar lists them, and switching flavor swaps
  the addon list, characters, and update checks to that install. A folder
  picker overrides the choice; the selection is remembered.
- **Addons**: scans every addon folder, parses its TOC (title, version, author,
  interface, dependencies, notes, category), and flags addons whose Interface
  does not match the client.
- **Per-character enable state**: reads and writes `WTF/Account/<account>/
  <gameVersion>/<name>-<realm>/AddOns.txt`, preserving other entries.
- **Running-game guard**: while a WoW client is running it owns those files,
  so Cure disables its toggles (in the UI and in the backend) until the game is
  closed. The state is re-checked every few seconds.
- **Browse & install**: search CurseForge (filtered to the selected install's
  game flavor), GitHub addons tagged `wow-addon`, Wago, and WoWInterface;
  install from any source (or paste a CurseForge project URL/slug), and a
  category picker browses CurseForge categories without needing a search term.
  **Details** shows a project's screenshots, categories, description, and the
  latest changelog (catalog HTML is converted to plain text, never injected).
  **Versions** lists available releases for the selected flavor, including
  older files and GitHub prereleases, so a specific one can be installed.
  Downloads are inspected for addon folders and extracted with zip-slip
  protection, and installs only pick files published for the selected flavor.
- **Offline catalog cache**: search results, projects, files, categories,
  descriptions, changelogs, and GitHub releases are cached in
  `~/.cache/cure/catalog`. Fresh entries answer instantly; when a source is
  unreachable, the last response is used so previously fetched browsing and
  update checks keep working offline. Entries older than 30 days are pruned at
  startup.
- **Release channels**: each CurseForge or Wago addon follows stable, beta, or
  alpha; update checks and one-click updates honour the choice, which is stored
  in its `.cure.json`.
- **Per-addon update policy**: choose **auto** (included in automatic updates),
  **notify** (update badge only), **hold** (ignore updates), or **pin** (hold at
  the currently installed version). The automatic update pass only touches
  addons set to auto; manual updates still work for notify addons.
- **Installed list**: filter by name (title, folder, author), sort by name or
  updates-first, and narrow to updates, outdated addons, or disabled ones.
  Rows show the catalog project icon when known, with a generated letter avatar
  otherwise. Each row has a checkbox; **Update selected (N)** updates just the
  checked addons, **Update all** updates every outdated addon, and outdated
  rows have their own **Update** button.
- **Dependency intelligence**: required CurseForge dependencies are installed
  recursively with the addon (embedded libraries are skipped, already-installed
  projects aren't reinstalled), and TOC dependencies that nothing provides are
  flagged. The detail panel shows the dependency graph: requires, optional,
  embedded libraries, and which addons would break if the addon were removed.
  Removal is blocked for anything another addon still requires. Settings also
  scans for orphaned standalone libraries and libraries provided in more than
  one place; optional dependencies count as references so those libraries are
  not reported as orphans.
- **Update detection**: Cure records provenance in a `.cure.json` next to each
  addon it installs (source, project, file/tag, version). **Refresh** checks the
  sources for newer releases, badges what's outdated, and updates one addon or
  all of them. Cure also re-checks periodically while it stays open; the
  interval and whether to check at all are configurable under **Settings**.
- **Update preview**: an update-available addon's detail panel can preview the
  change before installing: current and latest versions, download size,
  publication date, changelog or release notes, and required dependencies that
  the update adds or no longer needs. CurseForge previews compare file
  dependency metadata; GitHub, Wago, and WoWInterface previews show release
  notes and size.
- **Adopt existing addons**: addons installed by another manager are matched
  to their CurseForge projects using CurseForge-compatible folder fingerprints
  (MurmurHash2). One click writes provenance for every match, so those addons
  gain update tracking without being reinstalled.
- **Auto-update on launch**: optionally install available updates when Cure
  starts, honoring each addon's release channel. The pass is skipped while the
  game is running. Toggle it under **Settings**.
- **Queued changes**: installs and updates requested while World of Warcraft
  is running are saved and listed under **Settings**. They apply automatically
  when the game closes and survive Cure restarts. Entries belonging to another
  flavor wait until that flavor is selected.
- **Addon health scan**: **Settings** scans for broken TOCs, folder name
  collisions, interface mismatches, untracked addons, orphaned or duplicated
  libraries, and SavedVariables files over 10 MB. Orphaned libraries can be
  removed in one click.
- **SavedVariables explorer**: **Settings** lists each addon's SavedVariables
  size, split between account-wide and per-character files. Export a
  character's files as a zip, import a shared archive with a WTF backup created
  first, and compare two characters or an export against the current character
  to see which addons changed.
- **Checkpoints and rollback**: before every update Cure snapshots the addon
  set (exact versions) and the WTF folder. One click rolls the addons back to
  the recorded versions, restores SavedVariables and enabled state, and reports
  addons that were installed after the checkpoint. Automatic checkpoints are
  pruned; manual ones are kept until deleted.
- **Backups & profiles**: back up a flavor's `WTF` folder (addon state and
  SavedVariables) and restore it with one click, or save the selected
  character's enabled addon set as a profile and apply it later. Profiles can
  be exported and imported, so an addon set can be shared between machines.
- **Cloud backup**: sign in with GitHub in the browser (OAuth device flow) or
  use a personal token, then back up profiles, preferences, checkpoint
  metadata, and the selected character's pack metadata (exact addon versions
  and sources) to a private repository. WTF archives, addon files, and
  SavedVariables stay local.
  OAuth tokens are stored in the platform credential store: the macOS
  Keychain on macOS and Windows Credential Manager on Windows. Expiring access
  tokens are refreshed automatically with a rotating refresh token. On the
  first backup Cure creates the private repository when it belongs to your
  account. The latest backup can be restored from the same screen, and a
  separate **Restore addons from cloud** action installs missing addons at the
  recorded versions and applies their enabled state. Every backup is a Git
  commit, so **Backup history** lists earlier revisions, shows what each one
  contains
  (profiles, addon versions, checkpoints, and settings), and restores either
  their profiles and settings or their addon set. The history list shows the
  newest 5-100 revisions, configurable in Settings.
- **Automatic backups**: opt in to daily, weekly, or 30-day cloud backups
  and/or local WTF backups. Cure runs them once at launch when the interval has
  passed; manual backups of the same kind reset the timer. Local zips are
  skipped while World of Warcraft is running. Automatic WTF archives are kept
  to a configurable retention (default 10); manual backups are never pruned.
  Cloud automation stores metadata only.
- **Shareable packs**: export the selected character's addon set as a
  versioned JSON pack or a short `cure1:` code. A pack records exact CurseForge
  file IDs, Wago release IDs, GitHub tags, versions, channels, and enabled
  state. Importing one installs missing addons at those versions, applies the
  enabled state, and saves the set as a profile, so a raid or leveling setup
  can be shared in one step.
- **Command line and Cure links**: the same binary runs `cure update --all`,
  `cure update <folder>`, and `cure update --check` without opening the GUI.
  `cure://install/<slug>` links open Cure and install a CurseForge addon;
  `cure://install/<owner>/<repo>` does the same for GitHub. A second link
  focuses the existing window instead of starting another copy.
- **Menu bar, notifications, and launch at login**: Cure stays in the menu bar
  after its window closes and, on macOS, leaves the Dock by default so it lives
  only in the menu bar. **Settings** can keep the Dock icon visible after
  closing, hide the menu bar icon, or both; at least one stays enabled so Cure
  can always be reopened. The tray can reopen the window (Cmd/Ctrl+N), check
  for updates, update all addons, or quit (Cmd/Ctrl+Q). Update passes and tray
  checks post desktop notifications, and **Settings** can register Cure to
  launch hidden at login.
- **Better discovery**: Browse marks projects that are already installed, project
  details suggest other addons from the same category, and curated starter
  packs install a ready-made set for raid, interface, or quality-of-life needs.
  Installed-list selections can be enabled or disabled in one batch.
- **Light / dark / system theme**, defaulting to the system appearance.

## Screenshots

Click any screenshot to open it at full size.

### Installed

The addon list and detail panel, with updates, policies, and per-character switches.

| Light | Dark |
| --- | --- |
| [![Installed tab with the addon list and detail panel](docs/screenshots/installed-light.png)](docs/screenshots/installed-light.png) | [![Installed tab in dark mode](docs/screenshots/installed-dark.png)](docs/screenshots/installed-dark.png) |

### Browse

Search CurseForge, GitHub, Wago, and WoWInterface at once. Installed projects are marked, and every result can be installed without leaving Cure.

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
| CurseForge | [api.curse.tools](https://api.curse.tools), a keyless public mirror of the official v1 API (no API key or CurseForge app needed) | the `downloadUrl` the API returns (Forge CDN) |
| GitHub | GitHub REST API (`topic:wow-addon` search, releases) | release zip assets, including prereleases and pinned tags |
| Wago | [addons.wago.io](https://addons.wago.io), whose Inertia page data is read directly; search is flavor-aware and release lists cover stable, beta, and alpha | Wago's signed release download links |
| WoWInterface | [wowinterface.com](https://www.wowinterface.com) search and addon pages, including the file's compatibility list | the current file served by the WoWInterface CDN |

The CurseForge client lives in `internal/catalog/cf_client.go`. `CURE_CF_API`
overrides the base URL, and `CURE_CF_MIRRORS` is a comma-separated list of
fallback base URLs tried in order when the primary fails. No API key is
required. Wago and WoWInterface are read from their public pages; downloads are
resolved just before installing because Wago's links are time-limited.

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
CurseForge project, and `cure://install/<owner>/<repo>` installs a GitHub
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
up. **Manage app access…** in Settings opens GitHub's installation page. If the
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

The app bundle is written to `bin/` and embeds the built frontend from
`frontend/dist`.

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
internal/wow/           install detection, TOC parsing, AddOns.txt state
internal/catalog/       keyless CurseForge, GitHub, Wago, and WoWInterface sources, zip install/remove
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
