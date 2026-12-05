import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { CheckpointInfo, CheckpointRestoreResult } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useCount, useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"
import { formatDate } from "./shared"

export function useCheckpoints(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy, askConfirmation, refreshLists } = services
  const { t } = useI18n()
  const countNoun = useCount()

  function rollbackMessage(info: CheckpointInfo, result: CheckpointRestoreResult): string {
    const parts = [t("settings.checkpoints.rollback.title", { date: formatDate(info.createdAt) })]
    const additions = [
      result.reinstalled && t("settings.checkpoints.rollback.reinstalled", { count: result.reinstalled }),
      result.alreadyCurrent && t("settings.checkpoints.rollback.alreadyCurrent", { count: result.alreadyCurrent }),
      result.extra?.length && t("settings.checkpoints.rollback.newerLeft", { count: result.extra.length }),
      result.unrestorable?.length &&
        t("settings.checkpoints.rollback.unrestorable", { count: result.unrestorable.length }),
      result.failed?.length && t("settings.checkpoints.rollback.failed", { count: result.failed.length }),
    ].filter((part): part is string => !!part)
    parts.push(...additions)
    if (!info.hasWtf) {
      parts.push(t("settings.checkpoints.rollback.noWtf"))
    } else {
      parts.push(
        result.wtf ? t("settings.checkpoints.rollback.wtfRestored") : t("settings.checkpoints.rollback.wtfNotRestored"),
      )
    }
    return `${parts.join("; ")}${t("settings.checkpoints.rollback.suffix")}`
  }

  async function createCheckpoint() {
    setBusy(true)
    setStatus("")
    try {
      const info = await AppService.CreateCheckpoint()
      await refreshLists()
      setStatus(
        t("settings.checkpoints.statusCreated", {
          addons: countNoun("addon", info.addons),
          wtf: info.hasWtf ? t("settings.checkpoints.wtfSnapshot") : "",
        }),
        false,
        "success",
      )
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  function restoreCheckpoint(info: CheckpointInfo) {
    askConfirmation({
      title: t("settings.checkpoints.dialogRollBackTitle"),
      description: t("settings.checkpoints.dialogRollBackDescription"),
      confirmLabel: t("settings.checkpoints.dialogRollBackConfirm"),
      run: async () => {
        setBusy(true)
        setStatus("")
        try {
          const result = await AppService.RestoreCheckpoint(info.id)
          await refreshLists()
          await props.onApplied()
          setStatus(rollbackMessage(info, result), false, "success")
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setBusy(false)
        }
      },
    })
  }

  function deleteCheckpoint(id: string) {
    askConfirmation({
      title: t("settings.checkpoints.dialogDeleteTitle"),
      description: t("settings.checkpoints.dialogDeleteDescription"),
      confirmLabel: t("common.delete"),
      destructive: true,
      run: async () => {
        setBusy(true)
        setStatus("")
        try {
          await AppService.DeleteCheckpoint(id)
          await refreshLists()
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setBusy(false)
        }
      },
    })
  }

  return { createCheckpoint, restoreCheckpoint, deleteCheckpoint }
}
