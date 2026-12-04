import { onCleanup } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { GitHubSignInStatus } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useI18n } from "../../i18n"
import type { CloudState } from "./useCloudState"

export function useCloudAuth(cloudState: CloudState) {
  const {
    cloudToken,
    setCloudToken,
    cloudRepo,
    setCloudRepo,
    setCloud,
    setCloudBusy,
    setCloudMessage,
    clearCloudPreview,
    setCloudHistory,
    setCloudHistoryOpen,
    setCloudHistoryError,
    deviceSignIn,
    setDeviceSignIn,
    refreshCloudHistory,
  } = cloudState
  const { t } = useI18n()
  let deviceTimer: ReturnType<typeof setTimeout> | undefined

  async function signInGitHub(event: Event) {
    event.preventDefault()
    const token = cloudToken().trim()
    if (!token) return
    setCloudBusy(true)
    setCloudMessage("")
    try {
      const info = await AppService.SignInGitHub(token)
      setCloud(info)
      setCloudRepo(info.repo ?? "")
      setCloudToken("")
      setCloudMessage(t("settings.cloud.status.signedIn", { login: info.login }))
    } catch (err) {
      setCloudMessage(String(err), true)
    } finally {
      setCloudBusy(false)
    }
  }

  function stopDevicePolling() {
    if (deviceTimer !== undefined) {
      clearTimeout(deviceTimer)
      deviceTimer = undefined
    }
  }

  async function pollDeviceSignIn() {
    try {
      const status: GitHubSignInStatus = await AppService.PollGitHubDeviceSignIn()
      if (!deviceSignIn()) return
      if (status.cloud?.signedIn) {
        stopDevicePolling()
        setDeviceSignIn(null)
        setCloud(status.cloud)
        setCloudRepo(status.cloud.repo ?? "")
        setCloudMessage(t("settings.cloud.status.signedIn", { login: status.cloud.login }))
        return
      }
      if (status.pending) {
        const seconds = Math.max(1, deviceSignIn()?.interval ?? 5) * (status.slowDown ? 2 : 1)
        deviceTimer = setTimeout(() => void pollDeviceSignIn(), seconds * 1000)
        return
      }
      stopDevicePolling()
      setDeviceSignIn(null)
      setCloudMessage(t("settings.cloud.status.signInIncomplete"), true)
    } catch (err) {
      stopDevicePolling()
      setDeviceSignIn(null)
      setCloudMessage(String(err), true)
    }
  }

  async function startDeviceSignIn() {
    setCloudBusy(true)
    setCloudMessage("")
    try {
      const code = await AppService.StartGitHubDeviceSignIn()
      setDeviceSignIn(code)
      setCloudMessage(t("settings.cloud.status.approveThenReturn"), false, "info")
      setCloudBusy(false)
      void pollDeviceSignIn()
    } catch (err) {
      setCloudBusy(false)
      setDeviceSignIn(null)
      setCloudMessage(String(err), true)
    }
  }

  async function cancelDeviceSignIn() {
    stopDevicePolling()
    setDeviceSignIn(null)
    setCloudMessage(t("settings.cloud.status.cancelled"), false, "info")
    try {
      await AppService.CancelGitHubDeviceSignIn()
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  async function openDevicePage() {
    try {
      await AppService.OpenGitHubDevicePage()
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  async function openGitHubAppAccessPage() {
    try {
      await AppService.OpenGitHubAppAccessPage()
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  async function copyCloudText(text: string, label: string) {
    try {
      await AppService.CopyToClipboard(text)
      setCloudMessage(t("common.copied", { label }))
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  onCleanup(() => {
    stopDevicePolling()
    if (deviceSignIn()) void AppService.CancelGitHubDeviceSignIn()
  })

  async function signOutGitHub() {
    setCloudBusy(true)
    setCloudMessage("")
    try {
      setCloud(await AppService.SignOutGitHub())
      setCloudHistory([])
      setCloudHistoryOpen(false)
      setCloudHistoryError("")
      clearCloudPreview()
      setCloudMessage(t("settings.cloud.status.signedOut"))
    } catch (err) {
      setCloudMessage(String(err), true)
    } finally {
      setCloudBusy(false)
    }
  }

  async function saveCloudRepo(event: Event) {
    event.preventDefault()
    setCloudBusy(true)
    setCloudMessage("")
    try {
      const info = await AppService.SaveCloudBackupConfig(cloudRepo().trim())
      setCloud(info)
      setCloudRepo(info.repo ?? "")
      clearCloudPreview()
      setCloudMessage(
        info.repo ? t("settings.cloud.status.repoSet", { repo: info.repo }) : t("settings.cloud.status.repoCleared"),
      )
      if (cloudState.cloudHistoryOpen()) await refreshCloudHistory()
    } catch (err) {
      setCloudMessage(String(err), true)
    } finally {
      setCloudBusy(false)
    }
  }

  async function openGitHubTokenPage() {
    try {
      await AppService.OpenGitHubTokenPage()
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  async function openCloudRepoPage() {
    try {
      await AppService.OpenCloudRepoPage()
    } catch (err) {
      setCloudMessage(String(err), true)
    }
  }

  return {
    copyCloudText,
    openCloudRepoPage,
    startDeviceSignIn,
    cancelDeviceSignIn,
    openDevicePage,
    signInGitHub,
    openGitHubTokenPage,
    openGitHubAppAccessPage,
    signOutGitHub,
    saveCloudRepo,
  }
}
