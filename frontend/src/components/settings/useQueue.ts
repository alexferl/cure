import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { QueuedApplyResult } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

export function useQueue(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy, refreshLists } = services
  const { t } = useI18n()

  async function applyQueue() {
    if (props.gameRunning) {
      setStatus(t("common.queuedWhileRunning"))
      return
    }
    setBusy(true)
    setStatus("")
    try {
      const result = await AppService.ApplyQueuedChanges()
      await refreshLists()
      await props.onApplied()
      if (result.skipped) {
        setStatus(result.reason)
        return
      }
      setStatus(queueSummary(result), (result.failed?.length ?? 0) > 0, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  function queueSummary(result: QueuedApplyResult): string {
    const parts = [
      result.applied && t("settings.queued.partApplied", { count: result.applied }),
      result.failed?.length && t("settings.queued.partFailed", { count: result.failed.length }),
      result.deferred && t("settings.queued.partDeferred", { count: result.deferred }),
    ].filter((part): part is string => !!part)
    return parts.length
      ? t("settings.queued.summary", { parts: parts.join(", ") })
      : t("settings.queued.nothingToApply")
  }

  async function clearQueue() {
    setBusy(true)
    setStatus("")
    try {
      await AppService.ClearQueuedChanges()
      await refreshLists()
      setStatus(t("settings.queued.cleared"), false, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function removeQueued(id: string) {
    try {
      await AppService.RemoveQueuedChange(id)
      await refreshLists()
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  return { applyQueue, clearQueue, removeQueued }
}
