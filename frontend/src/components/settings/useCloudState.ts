import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type {
  CloudBackupContents,
  CloudBackupInfo,
  CloudBackupRevision,
  GitHubDeviceSignIn,
} from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { CardStatus } from "./cardStatus"

export function useCloudState(status: CardStatus) {
  const [cloud, setCloud] = createSignal<CloudBackupInfo | null>(null)
  const [cloudToken, setCloudToken] = createSignal("")
  const [cloudRepo, setCloudRepo] = createSignal("")
  const [cloudBusy, setCloudBusy] = createSignal(false)
  const [cloudHistory, setCloudHistory] = createSignal<CloudBackupRevision[]>([])
  const [cloudHistoryOpen, setCloudHistoryOpen] = createSignal(false)
  const [cloudHistoryLoading, setCloudHistoryLoading] = createSignal(false)
  const [cloudHistoryError, setCloudHistoryError] = createSignal("")
  const [cloudPreview, setCloudPreview] = createSignal<CloudBackupContents | null>(null)
  const [cloudPreviewSHA, setCloudPreviewSHA] = createSignal("")
  const [cloudPreviewBusy, setCloudPreviewBusy] = createSignal(false)
  const [cloudPreviewError, setCloudPreviewError] = createSignal("")
  const [deviceSignIn, setDeviceSignIn] = createSignal<GitHubDeviceSignIn | null>(null)

  function setCloudMessage(message: string, isError = false, tone: "info" | "success" = "success") {
    status.set(message, isError, tone)
  }

  function clearCloudPreview() {
    setCloudPreview(null)
    setCloudPreviewSHA("")
    setCloudPreviewError("")
    setCloudPreviewBusy(false)
  }

  async function refreshCloud() {
    try {
      const info = await AppService.GetCloudBackup()
      setCloud(info ?? null)
      setCloudRepo(info?.repo ?? "")
      if (!info?.signedIn) {
        setCloudHistory([])
        setCloudHistoryOpen(false)
        setCloudHistoryError("")
        clearCloudPreview()
      }
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  async function refreshCloudHistory() {
    if (!cloud()?.repo) {
      setCloudHistory([])
      return
    }
    setCloudHistoryLoading(true)
    setCloudHistoryError("")
    try {
      setCloudHistory((await AppService.ListCloudBackups()) ?? [])
    } catch (err) {
      setCloudHistory([])
      setCloudHistoryError(String(err))
    } finally {
      setCloudHistoryLoading(false)
    }
  }

  return {
    cloud,
    setCloud,
    cloudToken,
    setCloudToken,
    cloudRepo,
    setCloudRepo,
    cloudBusy,
    setCloudBusy,
    cloudHistory,
    setCloudHistory,
    cloudHistoryOpen,
    setCloudHistoryOpen,
    cloudHistoryLoading,
    cloudHistoryError,
    setCloudHistoryError,
    cloudPreview,
    setCloudPreview,
    cloudPreviewSHA,
    setCloudPreviewSHA,
    cloudPreviewBusy,
    setCloudPreviewBusy,
    cloudPreviewError,
    setCloudPreviewError,
    deviceSignIn,
    setDeviceSignIn,
    setCloudMessage,
    clearCloudPreview,
    refreshCloud,
    refreshCloudHistory,
  }
}

export type CloudState = ReturnType<typeof useCloudState>
