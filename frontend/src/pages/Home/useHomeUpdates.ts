import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { AutoUpdateResult } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { useCount, useI18n } from "../../i18n"
import type { HomeState } from "./useHomeState"

export function useHomeUpdates(state: HomeState) {
  const { t } = useI18n()
  const countNoun = useCount()
  const {
    install,
    character,
    addons,
    checked,
    setChecked,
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
    settings,
    setSettings,
    gameRunning,
    busy,
    adopting,
    refreshAddons,
    setStatus,
  } = state
  let autoUpdateRan = false
  let applyingQueue = false

  async function checkUpdates() {
    setChecking(true)
    try {
      const found = (await AppService.CheckUpdates()) ?? []
      const index: Record<string, UpdateInfo> = {}
      for (const info of found) {
        if (info.folder) index[info.folder] = info
      }
      setUpdates(index)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setChecking(false)
    }
  }

  async function updateAddon(addon: AddonView) {
    setUpdating(addon.folder)
    setStatus("")
    try {
      const result = await AppService.UpdateAddon(addon.folder)
      if (result.queued) {
        setStatus(t("home.status.queuedUpdate", { title: addon.title }))
        return
      }
      await refreshAddons()
      await checkUpdates()
      if (gameRunning()) {
        setStatus(
          result.version
            ? t("home.status.updatedReload", { title: addon.title, version: result.version })
            : t("home.status.updatedReloadNoVersion", { title: addon.title }),
          false,
          "success",
        )
      } else {
        setStatus(
          result.version
            ? t("home.status.updatedNextStart", { title: addon.title, version: result.version })
            : t("home.status.updatedNextStartNoVersion", { title: addon.title }),
          false,
          "success",
        )
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setUpdating("")
    }
  }

  async function updatePending(pending: AddonView[]) {
    if (pending.length === 0 || updatingAll() || updating() !== "") return
    setUpdatingAll(true)
    try {
      for (const addon of pending) {
        await updateAddon(addon)
      }
    } finally {
      setUpdatingAll(false)
    }
  }

  async function updateAll() {
    await updatePending(addons().filter((addon) => updates()[addon.folder]?.available))
  }

  async function updateSelected() {
    const chosen = checked()
    await updatePending(addons().filter((addon) => chosen.has(addon.folder) && updates()[addon.folder]?.available))
    setChecked(new Set<string>())
  }

  async function setSelectedEnabled(enabled: boolean) {
    const chosen = checked()
    const folders = addons()
      .filter((addon) => chosen.has(addon.folder))
      .map((addon) => addon.folder)
    if (folders.length === 0) return
    setBatchUpdating(true)
    setStatus("")
    try {
      const result = await AppService.SetAddonsEnabled(character()?.path ?? "", folders, enabled)
      await refreshAddons()
      const changed = result.changed ?? 0
      const missing = result.missing?.length ?? 0
      let message = enabled
        ? t("home.status.enabledAddons", { addons: countNoun("addon", changed) })
        : t("home.status.disabledAddons", { addons: countNoun("addon", changed) })
      if (missing) {
        message += t("home.status.missingFolders", { folders: countNoun("folder", missing) })
      }
      setStatus(message, false, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBatchUpdating(false)
    }
  }

  // applyQueuedChanges runs work that was deferred while the game was open.
  // The backend enforces the same guard, so a false signal can never write.
  async function applyQueuedChanges(running = gameRunning()) {
    if (applyingQueue || running || !install()?.detected) return
    applyingQueue = true
    try {
      const result = await AppService.ApplyQueuedChanges()
      if (!result || result.skipped) return

      const applied = result.applied ?? 0
      const failed = result.failed?.length ?? 0
      const deferred = result.deferred ?? 0
      if (applied === 0 && failed === 0 && deferred === 0) return

      await refreshAddons()
      await checkUpdates()
      setStatus(t("home.status.queuedChanges", { parts: queueParts(applied, failed, deferred) }), failed > 0)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      applyingQueue = false
    }
  }

  function queueParts(applied: number, failed: number, deferred: number): string {
    const parts: string[] = []
    if (applied) parts.push(t("home.status.partApplied", { count: applied }))
    if (failed) parts.push(t("home.status.partFailed", { count: failed }))
    if (deferred) parts.push(t("home.status.partDeferred", { count: deferred }))
    return parts.join(", ")
  }

  async function refreshSettings() {
    try {
      setSettings((await AppService.GetSettings()) ?? null)
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  // runAutoBackups is fire-and-forget so a large WTF zip or a GitHub request
  // cannot delay the initial screen.
  async function runAutoBackups() {
    try {
      const result = await AppService.RunAutoBackups(character()?.path ?? "")
      const errors: string[] = []
      if (result.localError) errors.push(t("home.status.autoWtfFailed", { error: result.localError }))
      if (result.cloudError) errors.push(t("home.status.autoCloudFailed", { error: result.cloudError }))
      if (errors.length) setStatus(errors.join("; "), true)
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  // maybeAutoUpdate applies updates once at launch when the preference is on.
  // The backend also checks the preference and the running-game guard, so a
  // manual call can never install updates while the game owns the files.
  async function maybeAutoUpdate() {
    if (autoUpdateRan || !install()?.detected) return
    autoUpdateRan = true
    if (!settings()?.autoUpdate) return
    try {
      setStatus(t("home.status.checkingAutoUpdates"))
      const result = await AppService.AutoUpdateAddons()
      await reportAutoUpdate(result)
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  async function reportAutoUpdate(result: AutoUpdateResult) {
    if (!result || result.skipped) {
      setStatus("")
      return
    }

    const updated = result.updated?.length ?? 0
    const failed = result.failed?.length ?? 0
    if (updated === 0 && failed === 0) {
      setStatus("")
      return
    }

    await refreshAddons()
    await checkUpdates()
    let message = updated
      ? t("home.status.autoUpdated", { addons: countNoun("addon", updated) })
      : t("home.status.autoUpdateFailed")
    if (failed) {
      message += t("home.status.autoUpdateFailedAddons", { addons: countNoun("addon", failed) })
    }
    setStatus(message, failed > 0, "success")
  }

  // periodicCheck refreshes update badges while Cure stays open. It is
  // read-only; updates are never installed without the player's action unless
  // the launch-time auto-update preference is on.
  async function periodicCheck() {
    if (!install()?.detected || busy() || checking() || updating() || adopting()) return
    await checkUpdates()
  }

  // checkAppUpdate looks for a newer Cure release. It is silent: the backend
  // persists the last notified version and only notifies once per release,
  // and the result is broadcast to Settings through cure:app-update. It runs
  // on the same timer as periodicCheck, but never depends on a WoW install.
  async function checkAppUpdate() {
    try {
      await AppService.CheckAppUpdate()
    } catch {
      // An offline check is retried on the next interval.
    }
  }

  // checkForUpdates is the header and tray entry point: addon updates plus
  // Cure's own release.
  async function checkForUpdates() {
    await checkUpdates()
    await checkAppUpdate()
  }

  return {
    updates,
    checking,
    updating,
    updatingAll,
    batchUpdating,
    checkUpdates,
    checkAppUpdate,
    checkForUpdates,
    updateAddon,
    updateAll,
    updateSelected,
    setSelectedEnabled,
    applyQueuedChanges,
    refreshSettings,
    runAutoBackups,
    maybeAutoUpdate,
    periodicCheck,
  }
}
