import { createSignal } from "solid-js"
import type { AddonView, InstallInfo } from "@/bindings/github.com/alexferl/cure/internal/app"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { Settings as AppSettings, UpdateState } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"
import type { Tab } from "../../components/Sidebar"
import { useI18n } from "../../i18n"

export function useHomeState() {
  const { t } = useI18n()
  const [tab, setTab] = createSignal<Tab>("installed")
  const [install, setInstall] = createSignal<InstallInfo | null>(null)
  const [installs, setInstalls] = createSignal<InstallInfo[]>([])
  const [characters, setCharacters] = createSignal<Character[]>([])
  const [character, setCharacter] = createSignal<Character | null>(null)
  const [addons, setAddons] = createSignal<AddonView[]>([])
  const [selected, setSelected] = createSignal<AddonView | null>(null)
  const [status, setStatusMessage] = createSignal("")
  const [statusError, setStatusError] = createSignal(false)
  const [statusTone, setStatusTone] = createSignal<"info" | "success">("info")
  const [busy, setBusy] = createSignal(false)
  const [gameRunning, setGameRunning] = createSignal(false)
  const [updates, setUpdates] = createSignal<Record<string, UpdateInfo>>({})
  const [checking, setChecking] = createSignal(false)
  const [updating, setUpdating] = createSignal("")
  const [updatingAll, setUpdatingAll] = createSignal(false)
  const [batchUpdating, setBatchUpdating] = createSignal(false)
  const [adopting, setAdopting] = createSignal(false)
  const [settings, setSettings] = createSignal<AppSettings | null>(null)
  const [version, setVersion] = createSignal("")
  const [appUpdate, setAppUpdate] = createSignal<UpdateState | null>(null)
  const [checked, setChecked] = createSignal<Set<string>>(new Set())

  const heading = () => {
    if (tab() === "installed") return t("nav.installed")
    if (tab() === "browse") return t("nav.browse")
    return t("nav.settings")
  }

  function setStatus(message: string, isError = false, tone: "info" | "success" = "info") {
    setStatusMessage(message)
    setStatusError(isError)
    setStatusTone(isError ? "info" : tone)
  }

  function clearStatus() {
    setStatusMessage("")
    setStatusError(false)
    setStatusTone("info")
  }

  async function refreshAddons(characterPath = character()?.path ?? "") {
    const list = await AppService.ListAddons(characterPath)
    const fresh = list.addons ?? []
    setAddons(fresh)
    // Drop checks for addons that disappeared.
    const folders = new Set(fresh.map((addon) => addon.folder))
    setChecked((previous) => {
      const next = new Set<string>([...previous].filter((folder) => folders.has(folder)))
      return next.size === previous.size ? previous : next
    })
    // Keep the selected addon in sync after a refresh.
    const current = selected()
    if (current) {
      setSelected(fresh.find((addon) => addon.folder === current.folder) ?? null)
    }
  }

  // refreshInstalls rebuilds the flavor switcher from the auto-detected
  // installs, keeping the current one in the list if it lives elsewhere (a
  // folder the player picked by hand).
  async function refreshInstalls(current: InstallInfo | null) {
    let detected: InstallInfo[] = []
    try {
      detected = (await AppService.DetectInstalls()) ?? []
    } catch {
      // Only custom installs exist; the current one below still gets listed.
    }
    if (current?.detected && !detected.some((option) => option.path === current.path)) {
      detected = [current, ...detected]
    }
    setInstalls(detected)
  }

  async function selectCharacter(char: Character) {
    setCharacter(char)
    await refreshAddons(char.path)
  }

  function checkAddon(folder: string, value: boolean) {
    setChecked((previous) => {
      const next = new Set(previous)
      if (value) next.add(folder)
      else next.delete(folder)
      return next
    })
  }

  async function toggleEnabled(addon: AddonView) {
    const char = character()
    if (!char) {
      setStatus(t("home.status.chooseCharacterToggle"))
      return
    }
    if (gameRunning()) {
      setStatus(t("common.gameRunning"))
      return
    }
    const next = !addon.enabled
    try {
      await AppService.SetAddonEnabled(char.path, addon.folder, next)
    } catch (err) {
      setStatus(String(err), true)
      return
    }
    setAddons((list) => list.map((item) => (item.folder === addon.folder ? { ...item, enabled: next } : item)))
    setSelected((current) => (current?.folder === addon.folder ? { ...current, enabled: next } : current))
  }

  async function remove(addon: AddonView) {
    try {
      await AppService.RemoveAddon(addon.folder)
    } catch (err) {
      setStatus(String(err), true)
      return
    }
    setSelected(null)
    await refreshAddons()
  }

  const untrackedCount = () => addons().filter((addon) => !addon.tracked).length

  return {
    tab,
    setTab,
    appUpdate,
    setAppUpdate,
    install,
    setInstall,
    installs,
    setInstalls,
    characters,
    setCharacters,
    character,
    setCharacter,
    addons,
    setAddons,
    selected,
    setSelected,
    status,
    statusError,
    statusTone,
    setStatus,
    clearStatus,
    busy,
    setBusy,
    gameRunning,
    setGameRunning,
    updates,
    setUpdates,
    checking,
    setChecking,
    updating,
    setUpdating,
    updatingAll,
    setUpdatingAll,
    batchUpdating,
    setBatchUpdating,
    adopting,
    setAdopting,
    settings,
    setSettings,
    version,
    setVersion,
    checked,
    setChecked,
    heading,
    refreshAddons,
    refreshInstalls,
    selectCharacter,
    checkAddon,
    toggleEnabled,
    remove,
    untrackedCount,
  }
}

export type HomeState = ReturnType<typeof useHomeState>
