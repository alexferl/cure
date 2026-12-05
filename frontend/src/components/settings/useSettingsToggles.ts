import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { Settings as AppSettings } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

export function useSettingsToggles(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props } = services
  const { t } = useI18n()
  const [savingSettings, setSavingSettings] = createSignal(false)
  const [launchAtLogin, setLaunchAtLogin] = createSignal(false)
  const [launchAtLoginLoading, setLaunchAtLoginLoading] = createSignal(false)
  const [launchAtLoginSupported, setLaunchAtLoginSupported] = createSignal(true)

  async function refreshLaunchAtLogin() {
    try {
      setLaunchAtLogin(await AppService.GetLaunchAtLogin())
      setLaunchAtLoginSupported(true)
    } catch {
      setLaunchAtLoginSupported(false)
    }
  }

  async function toggleLaunchAtLogin(enabled: boolean) {
    setLaunchAtLoginLoading(true)
    setStatus("")
    try {
      await AppService.SetLaunchAtLogin(enabled)
      setLaunchAtLogin(enabled)
      setStatus(
        enabled ? t("settings.application.launchAtLoginEnabled") : t("settings.application.launchAtLoginDisabled"),
        false,
        "success",
      )
    } catch (err) {
      setStatus(String(err), true)
      await refreshLaunchAtLogin()
    } finally {
      setLaunchAtLoginLoading(false)
    }
  }

  function checkIntervalOptions() {
    return [
      ...(![30, 60, 180, 360, 720].includes(checkInterval())
        ? [
            {
              value: String(checkInterval()),
              label: t("settings.updates.everyMinutes", { minutes: checkInterval() }),
            },
          ]
        : []),
      { value: "30", label: t("settings.updates.every30") },
      { value: "60", label: t("settings.updates.everyHour") },
      { value: "180", label: t("settings.updates.every3") },
      { value: "360", label: t("settings.updates.every6") },
      { value: "720", label: t("settings.updates.every12") },
    ]
  }

  const autoUpdate = () => props.settings?.autoUpdate ?? false
  const periodicChecks = () => props.settings?.periodicChecks ?? false
  const checkInterval = () => props.settings?.checkIntervalMinutes ?? 180
  const showDockIcon = () => props.settings?.showDockIcon ?? false
  const showMenuBarIcon = () => props.settings?.showMenuBarIcon ?? true

  async function saveSettings(next: AppSettings) {
    if (savingSettings()) return
    setSavingSettings(true)
    setStatus("")
    try {
      await AppService.SaveSettings(next)
      props.onSettingsChange(next)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setSavingSettings(false)
    }
  }

  function settingsToggleTitle(reason: string): string | undefined {
    if (savingSettings()) return t("common.savingSettings")
    if (!props.install?.detected || !props.settings) return reason
    return undefined
  }

  function toggleAutoUpdate(enabled: boolean) {
    const current = props.settings
    if (!current) return
    void saveSettings({ ...current, autoUpdate: enabled })
  }

  function togglePeriodicChecks(enabled: boolean) {
    const current = props.settings
    if (!current) return
    void saveSettings({ ...current, periodicChecks: enabled })
  }

  function setCheckInterval(minutes: number) {
    const current = props.settings
    if (!current) return
    void saveSettings({ ...current, checkIntervalMinutes: minutes })
  }

  function toggleShowDockIcon(enabled: boolean) {
    const current = props.settings
    if (!current) return
    // Keep at least one way to reopen Cure after its window closes.
    const showMenuBar = enabled ? current.showMenuBarIcon : true
    void saveSettings({ ...current, showDockIcon: enabled, showMenuBarIcon: showMenuBar })
  }

  function toggleShowMenuBarIcon(enabled: boolean) {
    const current = props.settings
    if (!current) return
    const showDock = enabled ? current.showDockIcon : true
    void saveSettings({ ...current, showMenuBarIcon: enabled, showDockIcon: showDock })
  }

  return {
    autoUpdate,
    periodicChecks,
    checkInterval,
    showDockIcon,
    showMenuBarIcon,
    savingSettings,
    toggleAutoUpdate,
    togglePeriodicChecks,
    setCheckInterval,
    toggleShowDockIcon,
    toggleShowMenuBarIcon,
    settingsToggleTitle,
    checkIntervalOptions,
    launchAtLogin,
    launchAtLoginLoading,
    launchAtLoginSupported,
    toggleLaunchAtLogin,
    refreshLaunchAtLogin,
  }
}
