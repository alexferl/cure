import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type {
  CloudBackupResult,
  CloudBackupRevision,
  CloudRestoreResult,
  PackImportResult,
} from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useCount, useI18n } from "../../i18n"
import type { SettingsServices } from "./services"
import { formatDate } from "./shared"
import type { CloudState } from "./useCloudState"

export function useCloudBackups(
  services: SettingsServices,
  cloudState: CloudState,
  packApi: { packResultStatus: (action: string, result: PackImportResult) => string },
) {
  const { props, askConfirmation, refreshLists } = services
  const { packResultStatus } = packApi
  const {
    cloudBusy,
    setCloudBusy,
    cloudHistory,
    cloudHistoryOpen,
    cloudHistoryLoading,
    cloudHistoryError,
    cloudPreview,
    cloudPreviewSHA,
    cloudPreviewBusy,
    cloudPreviewError,
    setCloudPreview,
    setCloudPreviewSHA,
    setCloudPreviewBusy,
    setCloudPreviewError,
    setCloudHistoryOpen,
    setCloudMessage,
    clearCloudPreview,
    refreshCloud,
    refreshCloudHistory,
  } = cloudState
  const { t } = useI18n()
  const countNoun = useCount()

  async function toggleCloudHistory() {
    if (cloudHistoryOpen()) {
      setCloudHistoryOpen(false)
      clearCloudPreview()
      return
    }
    setCloudHistoryOpen(true)
    await refreshCloudHistory()
  }

  async function viewCloudRevision(revision: CloudBackupRevision) {
    if (cloudPreviewSHA() === revision.sha && cloudPreview()) {
      clearCloudPreview()
      return
    }
    setCloudPreviewSHA(revision.sha)
    setCloudPreview(null)
    setCloudPreviewError("")
    setCloudPreviewBusy(true)
    try {
      const contents = await AppService.GetCloudBackupContents(revision.sha)
      if (cloudPreviewSHA() !== revision.sha) return
      setCloudPreview(contents)
    } catch (err) {
      if (cloudPreviewSHA() !== revision.sha) return
      setCloudPreviewError(String(err))
    } finally {
      if (cloudPreviewSHA() === revision.sha) setCloudPreviewBusy(false)
    }
  }

  async function backupToCloud() {
    setCloudBusy(true)
    setCloudMessage("")
    try {
      const result: CloudBackupResult = await AppService.CreateCloudBackup(props.character?.path ?? "")
      const packNote =
        result.packAddons > 0
          ? t("settings.cloud.status.packNote", {
              records: countNoun("addonVersionRecord", result.packAddons),
            })
          : ""
      setCloudMessage(
        t("settings.cloud.status.backedUp", {
          profiles: countNoun("profile", result.profiles),
          checkpoints: countNoun("checkpoint", result.checkpoints),
          repo: result.repo,
          packNote,
        }),
      )
      await refreshCloud()
      if (cloudHistoryOpen()) await refreshCloudHistory()
    } catch (err) {
      setCloudMessage(String(err), true)
      await refreshCloud()
    } finally {
      setCloudBusy(false)
    }
  }

  function restoreFromCloud() {
    askConfirmation({
      title: t("settings.cloud.dialogs.restoreTitle"),
      description: t("settings.cloud.dialogs.restoreDescription"),
      confirmLabel: t("common.restore"),
      run: async () => {
        setCloudBusy(true)
        setCloudMessage("")
        try {
          const result: CloudRestoreResult = await AppService.RestoreCloudBackup()
          await refreshLists()
          await refreshCloud()
          const restoredSettings = await AppService.GetSettings()
          props.onSettingsChange(restoredSettings)
          const packNote =
            result.packAddons > 0
              ? t("settings.cloud.status.packNote", {
                  records: countNoun("addonVersionRecord", result.packAddons),
                })
              : ""
          setCloudMessage(
            t("settings.cloud.status.restored", {
              profiles: countNoun("profile", result.profiles),
              checkpoints: countNoun("checkpoint", result.checkpoints),
              repo: result.repo,
              packNote,
            }),
          )
        } catch (err) {
          setCloudMessage(String(err), true)
          await refreshCloud()
        } finally {
          setCloudBusy(false)
        }
      },
    })
  }

  function restoreFromCloudRevision(revision: CloudBackupRevision) {
    askConfirmation({
      title: t("settings.cloud.dialogs.restoreRevisionTitle", { date: formatDate(revision.createdAt) }),
      description: t("settings.cloud.dialogs.restoreRevisionDescription"),
      confirmLabel: t("common.restore"),
      run: async () => {
        setCloudBusy(true)
        setCloudMessage("")
        try {
          const result: CloudRestoreResult = await AppService.RestoreCloudBackupRevision(revision.sha)
          await refreshLists()
          await refreshCloud()
          const restoredSettings = await AppService.GetSettings()
          props.onSettingsChange(restoredSettings)
          setCloudMessage(
            t("settings.cloud.status.restoredRevision", {
              profiles: countNoun("profile", result.profiles),
              checkpoints: countNoun("checkpoint", result.checkpoints),
              date: formatDate(revision.createdAt),
            }),
          )
        } catch (err) {
          setCloudMessage(String(err), true)
          await refreshCloud()
        } finally {
          setCloudBusy(false)
        }
      },
    })
  }

  function restoreAddonsFromCloud(revision?: CloudBackupRevision) {
    const character = props.character
    if (!character) {
      setCloudMessage(t("common.chooseCharacterFirst"), true)
      return
    }
    if (props.gameRunning) {
      setCloudMessage(t("common.closeGameToRestoreAddonsMessage"), true)
      return
    }
    askConfirmation({
      title: t("settings.cloud.dialogs.restoreAddonsTitle"),
      description: revision
        ? t("settings.cloud.dialogs.restoreAddonsRevisionDescription", { date: formatDate(revision.createdAt) })
        : t("settings.cloud.dialogs.restoreAddonsDescription"),
      confirmLabel: t("settings.cloud.dialogs.restoreAddonsConfirm"),
      run: async () => {
        setCloudBusy(true)
        setCloudMessage("")
        try {
          const result = revision
            ? await AppService.RestoreCloudAddonsRevision(character.path, revision.sha)
            : await AppService.RestoreCloudAddons(character.path)
          await refreshLists()
          await props.onApplied()
          const failed = (result.failed?.length ?? 0) > 0
          setCloudMessage(
            packResultStatus(
              revision ? t("settings.packs.actionRestoredAddonsHistory") : t("settings.packs.actionRestoredAddons"),
              result,
            ),
            failed,
          )
        } catch (err) {
          setCloudMessage(String(err), true)
          await refreshCloud()
        } finally {
          setCloudBusy(false)
        }
      },
    })
  }

  function restoreAddonsLabel(): string {
    if (cloudBusy()) return t("common.working")
    return t("settings.cloud.restoreAddons")
  }

  return {
    cloudHistory,
    cloudHistoryOpen,
    cloudHistoryLoading,
    cloudHistoryError,
    cloudPreview,
    cloudPreviewSHA,
    cloudPreviewBusy,
    cloudPreviewError,
    backupToCloud,
    restoreFromCloud,
    restoreAddonsFromCloud,
    restoreFromCloudRevision,
    toggleCloudHistory,
    refreshCloudHistory,
    viewCloudRevision,
    restoreAddonsLabel,
  }
}
