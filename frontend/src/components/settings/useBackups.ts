import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"
import { formatBytes } from "./shared"

export function useBackups(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy, askConfirmation, refreshLists } = services
  const { t } = useI18n()

  async function createBackup() {
    setBusy(true)
    setStatus("")
    try {
      const info = await AppService.CreateBackup()
      await refreshLists()
      setStatus(
        t("settings.backups.statusCreated", { size: formatBytes(info.size), name: info.name }),
        false,
        "success",
      )
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  function restoreBackup(name: string) {
    askConfirmation({
      title: t("settings.backups.dialogRestoreTitle"),
      description: t("settings.backups.dialogRestoreDescription", { name }),
      confirmLabel: t("common.restore"),
      destructive: true,
      run: async () => {
        setBusy(true)
        setStatus("")
        try {
          await AppService.RestoreBackup(name)
          setStatus(t("settings.backups.statusRestored", { name }), false, "success")
          await props.onApplied()
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setBusy(false)
        }
      },
    })
  }

  function deleteBackup(name: string) {
    askConfirmation({
      title: t("settings.backups.dialogDeleteTitle"),
      description: t("settings.backups.dialogDeleteDescription", { name }),
      confirmLabel: t("common.delete"),
      destructive: true,
      run: async () => {
        setBusy(true)
        setStatus("")
        try {
          await AppService.DeleteBackup(name)
          await refreshLists()
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setBusy(false)
        }
      },
    })
  }

  return { createBackup, restoreBackup, deleteBackup }
}
