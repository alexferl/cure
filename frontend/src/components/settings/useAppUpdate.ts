import { Events } from "@wailsio/runtime"
import { createSignal, onSettled } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateState } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

// useAppUpdate loads Cure's own release status and drives the install flow.
// The check itself runs from the periodic update check in useHomeUpdates, so
// it shares the addon check interval and never blocks Settings on GitHub.
export function useAppUpdate(services: SettingsServices, setStatus: CardStatusSetter) {
  const { askConfirmation } = services
  const { t } = useI18n()
  const [appUpdate, setAppUpdate] = createSignal<UpdateState | null>(null)
  const [checkingAppUpdate, setCheckingAppUpdate] = createSignal(false)
  const [installingAppUpdate, setInstallingAppUpdate] = createSignal(false)

  // Checks run from the tray and the periodic timer too; follow both.
  onSettled(() => {
    const off = Events.On("cure:app-update", (event) => {
      setAppUpdate((event.data as UpdateState | null) ?? null)
    })
    return off
  })

  async function refreshAppUpdate() {
    try {
      setAppUpdate((await AppService.GetAppUpdate()) ?? null)
    } catch {
      // The version row simply shows nothing until the first check succeeds.
    }
  }

  // checkAppUpdate refreshes the release state. The row itself already shows
  // the outcome, so a successful check stays quiet; failures land in the
  // Application card's result line.
  async function checkAppUpdate() {
    setCheckingAppUpdate(true)
    try {
      setAppUpdate((await AppService.CheckAppUpdate()) ?? null)
    } catch (err) {
      setStatus(t("settings.cure.failure", { error: String(err) }), true)
    } finally {
      setCheckingAppUpdate(false)
    }
  }

  function installAppUpdate() {
    const latest = appUpdate()?.latestVersion ?? ""
    askConfirmation({
      title: t("settings.cure.dialogTitle", { version: latest }),
      description: t("settings.cure.dialogDescription"),
      confirmLabel: t("settings.cure.dialogConfirm"),
      run: async () => {
        setInstallingAppUpdate(true)
        try {
          await AppService.InstallAppUpdate()
          // Re-read the state: a dry run reports itself only after install.
          await refreshAppUpdate()
          if (appUpdate()?.dryRun) {
            setStatus(t("settings.cure.installerDryRun"), false, "success")
          } else {
            setStatus(t("settings.cure.installerOpen"), false, "success")
          }
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setInstallingAppUpdate(false)
        }
      },
    })
  }

  const appUpdateAvailable = () => appUpdate()?.updateAvailable ?? false

  async function openRelease(url: string) {
    if (!url) return
    try {
      await AppService.OpenProject(url)
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  return {
    appUpdate,
    appUpdateAvailable,
    checkingAppUpdate,
    installingAppUpdate,
    refreshAppUpdate,
    checkAppUpdate,
    installAppUpdate,
    openRelease,
  }
}
