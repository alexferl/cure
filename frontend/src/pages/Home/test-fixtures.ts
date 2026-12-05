import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app/models"

export const install = {
  detected: true,
  root: "/Applications/World of Warcraft",
  flavor: "forever",
  name: "Forever",
  path: "/Applications/World of Warcraft/_forever_",
  addonsPath: "/Applications/World of Warcraft/_forever_/Interface/AddOns",
  interface: "16001",
  gameRunning: false,
}

export const retailInstall = {
  detected: true,
  root: "/Applications/World of Warcraft",
  flavor: "retail",
  name: "Retail",
  path: "/Applications/World of Warcraft/_retail_",
  addonsPath: "/Applications/World of Warcraft/_retail_/Interface/AddOns",
  interface: "120107",
  gameRunning: false,
}

export const character = {
  name: "Yabika",
  realm: "Earthshield",
  account: "ACCOUNT",
  gameVersion: "91",
  displayName: "Yabika-Earthshield",
  path: "/wtf/Yabika-Earthshield",
}

export const addon: AddonView = {
  folder: "SomeAddon",
  title: "Some Addon",
  version: "1.9.4",
  author: "Always Fourth",
  notes: "Does things",
  interface: "16001",
  dependencies: [],
  optionalDeps: [],
  missingDependencies: [],
  savedVariables: [],
  group: "",
  category: "",
  isLibrary: false,
  iconTexture: "",
  path: "/addons/SomeAddon",
  fileCount: 3,
  sizeBytes: 2048,
  enabled: true,
  outOfDate: false,
  tracked: false,
  source: "curseforge",
  slug: "some",
  channel: "",
  iconUrl: "",
  policy: "auto",
  requiredBy: [],
  embeddedLibraries: [],
  installedAt: "/addons",
}

export const otherAddon = {
  ...addon,
  folder: "OtherAddon",
  title: "Other Addon",
  version: "2.0.0",
  author: "Someone Else",
  path: "/addons/OtherAddon",
}

export const otherCharacter = {
  ...character,
  name: "Alt",
  displayName: "Alt-Earthshield",
  path: "/wtf/Alt-Earthshield",
}

export const savedVariablesReport = {
  character: "Yabika-Earthshield",
  addons: [
    {
      name: "WeakAuras",
      title: "Weak Auras",
      accountSize: 2048,
      characterSize: 0,
      total: 2048,
      files: [
        {
          scope: "account",
          path: "WTF/Account/ACCOUNT/SavedVariables/WeakAuras.lua",
          size: 2048,
          modified: "2026-01-01T12:00:00Z",
        },
      ],
    },
    {
      name: "SomeAddon",
      title: "Some Addon",
      accountSize: 0,
      characterSize: 1024,
      total: 1024,
      files: [
        {
          scope: "character",
          path: "WTF/Account/ACCOUNT/91/Yabika-Earthshield/SavedVariables/SomeAddon.lua",
          size: 1024,
          modified: "2026-01-01T12:00:00Z",
        },
      ],
    },
  ],
  total: 3072,
  accountTotal: 2048,
  characterTotal: 1024,
}

export const updatePreview = {
  folder: "SomeAddon",
  title: "Some Addon",
  source: "curseforge",
  currentVersion: "1.9.4",
  latestVersion: "2.0.0",
  available: true,
  downloadSize: 4096,
  publishedAt: "2026-02-01T00:00:00Z",
  channel: "stable",
  changelog: "• Fixed a thing\n• Added another",
  dependencyChangesKnown: true,
  addedDependencies: [{ name: "NewLib", slug: "newlib", installed: false }],
  removedDependencies: [{ name: "OldLib", slug: "oldlib", installed: true }],
}

export const savedVariablesDiff = {
  from: "Alt-Earthshield",
  to: "Yabika-Earthshield",
  added: 1,
  removed: 1,
  changed: 1,
  same: 2,
  entries: [
    {
      addon: "WeakAuras",
      scope: "account",
      path: "SavedVariables/WeakAuras.lua",
      status: "changed",
      beforeSize: 1024,
      afterSize: 2048,
      delta: 1024,
    },
    {
      addon: "AddedAddon",
      scope: "character",
      path: "SavedVariables/AddedAddon.lua",
      status: "added",
      beforeSize: 0,
      afterSize: 512,
      delta: 512,
    },
    {
      addon: "RemovedAddon",
      scope: "character",
      path: "SavedVariables/RemovedAddon.lua",
      status: "removed",
      beforeSize: 256,
      afterSize: 0,
      delta: -256,
    },
  ],
}

export const checkpoint = {
  id: "checkpoint-20260101-120000",
  createdAt: "2026-01-01T12:00:00Z",
  auto: true,
  flavor: "forever",
  flavorName: "Forever",
  interface: "16001",
  addons: 1,
  hasWtf: true,
  size: 2048,
}

export const searchResult = {
  source: "curseforge",
  slug: "lfg-how-it-should-be",
  id: 1811732,
  name: "LFG - How It Should Be",
  summary: "Group finder",
  author: "Author",
  thumbnail: "",
  downloads: 1000,
  url: "https://www.curseforge.com/wow/addons/lfg-how-it-should-be",
}

export const installedSearchResult = {
  ...searchResult,
  slug: "some",
  name: "Some Addon",
}

export const similarResult = {
  ...searchResult,
  slug: "other",
  name: "Similar Addon",
  summary: "Another addon",
}

export const starterPacksMock = [
  {
    id: "raid-ready",
    name: "Raid ready",
    description: "Boss timers and auras.",
    addons: [
      { slug: "weakauras-2", name: "WeakAuras" },
      { slug: "details-damage-meter", name: "Details! Damage Meter" },
    ],
  },
  {
    id: "quality-of-life",
    name: "Quality of life",
    description: "Better bags and mail.",
    addons: [{ slug: "bagnon", name: "Bagnon" }],
  },
]

export const projectDetails = {
  id: 1811732,
  name: "LFG - How It Should Be",
  slug: "lfg-how-it-should-be",
  summary: "Group finder",
  author: "Author",
  thumbnail: "",
  url: "https://www.curseforge.com/wow/addons/lfg-how-it-should-be",
  downloads: 1000,
  categories: ["Chat & Communication"],
  screenshots: [
    {
      title: "Shot",
      thumbnailUrl: "https://example.com/shot.jpg",
      url: "https://example.com/full.jpg",
    },
  ],
  description: "A test description",
  changelogVersion: "1.9.1",
  changelog: "• Fixed a thing",
}

export const versionFile = {
  id: "9919926",
  display: "LFG - How It Should Be-1.9.1.zip",
  name: "LFG-How-It-Should-Be-1.9.1.zip",
  version: "1.9.1",
  channel: "stable",
  size: 508789,
  publishedAt: "2026-01-01T00:00:00Z",
  prerelease: false,
}

export const appUpdate = {
  currentVersion: "0.1.0",
  latestVersion: "0.2.0",
  latestName: "Cure 0.2.0",
  latestUrl: "https://github.com/alexferl/cure/releases/tag/v0.2.0",
  notes: "## Changelog\n\n- Fixed the thing\n- Added another thing",
  publishedAt: "2026-12-01T00:00:00Z",
  prerelease: false,
  updateAvailable: true,
  downloadSize: 18 * 1024 * 1024,
  checkedAt: "2026-12-04T12:00:00Z",
  dryRun: false,
  error: "",
  downloading: false,
  installing: false,
}
