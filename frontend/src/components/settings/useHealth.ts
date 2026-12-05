import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { HealthReport } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

export function useHealth(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy } = services
  const { t } = useI18n()
  const [healthReport, setHealthReport] = createSignal<HealthReport | null>(null)
  const [scanningHealth, setScanningHealth] = createSignal(false)

  async function refreshHealth() {
    if (!props.install?.detected) {
      setHealthReport(null)
      return
    }
    setScanningHealth(true)
    try {
      setHealthReport(await AppService.GetHealthReport())
    } catch {
      setHealthReport(null)
    } finally {
      setScanningHealth(false)
    }
  }

  async function removeLibrary(folder: string) {
    setBusy(true)
    setStatus("")
    try {
      await AppService.RemoveAddon(folder)
      await refreshHealth()
      await props.onApplied()
      setStatus(t("settings.health.removed", { folder }), false, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  return { healthReport, scanningHealth, refreshHealth, removeLibrary }
}
