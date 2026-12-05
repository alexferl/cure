import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { AutoBackupSettings, CloudBackupInfo } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useCount, useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

export function useAutoBackup(
  services: SettingsServices,
  setStatus: CardStatusSetter,
  cloudApi: {
    cloud: () => CloudBackupInfo | null
    cloudHistoryOpen: () => boolean
    refreshCloudHistory: () => Promise<void>
  },
) {
  const { props } = services
  const { cloud, cloudHistoryOpen, refreshCloudHistory } = cloudApi
  const { t } = useI18n()
  const countNoun = useCount()
  const [autoBackup, setAutoBackup] = createSignal<AutoBackupSettings | null>(null)
  const [savingAutoBackup, setSavingAutoBackup] = createSignal(false)

  async function refreshAutoBackup() {
    try {
      setAutoBackup(await AppService.GetAutoBackupSettings())
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  async function saveAutoBackup(next: AutoBackupSettings): Promise<boolean> {
    if (savingAutoBackup()) return false
    setSavingAutoBackup(true)
    setStatus("")
    try {
      setAutoBackup(await AppService.SaveAutoBackupSettings(next))
      return true
    } catch (err) {
      setStatus(String(err), true)
      return false
    } finally {
      setSavingAutoBackup(false)
    }
  }

  function toggleAutoCloudBackup(enabled: boolean) {
    const current = autoBackup()
    if (!current) return
    void saveAutoBackup({ ...current, cloud: enabled })
  }

  function toggleAutoLocalBackup(enabled: boolean) {
    const current = autoBackup()
    if (!current) return
    void saveAutoBackup({ ...current, local: enabled })
  }

  function setAutoBackupInterval(hours: number) {
    const current = autoBackup()
    if (!current) return
    void saveAutoBackup({ ...current, intervalHours: hours })
  }

  function setAutoLocalRetention(count: number) {
    const current = autoBackup()
    if (!current) return
    void saveAutoBackup({ ...current, localRetention: count })
  }

  async function setCloudHistoryLimit(limit: number) {
    const current = autoBackup()
    if (!current) return
    if (!Number.isFinite(limit)) return
    if ((await saveAutoBackup({ ...current, historyLimit: limit })) && cloudHistoryOpen()) {
      await refreshCloudHistory()
    }
  }

  function autoBackupIntervalLabel(hours: number): string {
    if (hours === 24) return t("settings.auto.daily")
    if (hours === 168) return t("settings.auto.weekly")
    if (hours === 720) return t("settings.auto.every30Days")
    return t("settings.auto.everyHours", { hours: countNoun("hour", hours) })
  }

  function autoBackupIntervalOptions() {
    return [
      { value: "24", label: t("settings.auto.daily") },
      { value: "168", label: t("settings.auto.weekly") },
      { value: "720", label: t("settings.auto.every30Days") },
    ]
  }
  function autoCloudDescription(): string {
    if (!cloud()?.signedIn || !cloud()?.repo) {
      return t("settings.auto.cloudSignInDescription")
    }
    if (!autoBackup()?.cloud) {
      return t("settings.auto.cloudOffDescription")
    }
    const interval = autoBackupIntervalLabel(autoBackup()?.intervalHours ?? 24)
    return t("settings.auto.cloudIntervalDescription", { interval: interval.toLowerCase() })
  }

  function autoLocalDescription(): string {
    if (!props.install?.detected) {
      return t("settings.auto.localFolderDescription")
    }
    if (!autoBackup()?.local) {
      return t("settings.auto.localOffDescription")
    }
    const interval = autoBackupIntervalLabel(autoBackup()?.intervalHours ?? 24)
    return t("settings.auto.localIntervalDescription", { interval: interval.toLowerCase() })
  }

  return {
    autoBackup,
    savingAutoBackup,
    autoBackupIntervalOptions,
    refreshAutoBackup,
    toggleAutoCloudBackup,
    toggleAutoLocalBackup,
    setAutoBackupInterval,
    setAutoLocalRetention,
    setCloudHistoryLimit,
    autoCloudDescription,
    autoLocalDescription,
  }
}
