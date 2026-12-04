import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type {
  InstallResult,
  StarterPack,
  StarterPackResult,
} from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { Release, SearchResult } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { useCount, useI18n } from "../../i18n"
import { resultKey } from "./helpers"
import type { Props } from "./types"
import { useBrowseSearch } from "./useBrowseSearch"
import { useBrowseState } from "./useBrowseState"

export function useBrowse(props: Props) {
  const { t } = useI18n()
  const countNoun = useCount()
  const state = useBrowseState(props)
  const searchApi = useBrowseSearch(state)
  const {
    setInstalling,
    setStatus,
    setQuery,
    setCategory,
    setDetailsFor,
    setDetails,
    setSimilar,
    versionsFor,
    setVersionsFor,
    setVersions,
    setLoadingVersions,
    setInstallingPack,
  } = state
  const { runSearch } = searchApi

  async function install(result: SearchResult) {
    const key = resultKey(result)
    setInstalling(key)
    setStatus("")
    try {
      let installed: InstallResult
      switch (result.source) {
        case "wago":
          installed = await AppService.InstallWago(result.slug)
          break
        case "wowinterface":
          installed = await AppService.InstallWoWInterface(result.slug)
          break
        case "github":
          installed = await AppService.InstallGitHub(result.slug)
          break
        default:
          installed = await AppService.InstallCurseForge(result.slug, "", "")
      }
      setStatus(installMessage(result.name, installed), false, "success")
      void props.onInstalled(!!installed.queued)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setInstalling("")
    }
  }

  function discoverSimilar(result: SearchResult) {
    setDetailsFor("")
    setDetails(null)
    setSimilar([])
    setQuery(result.name)
    setCategory(0)
    void runSearch(0, result.name)
  }

  async function installPack(pack: StarterPack) {
    setInstallingPack(pack.id)
    setStatus("")
    try {
      const result = await AppService.InstallStarterPack(pack.id)
      setStatus(starterPackMessage(result))
      const queuedOnly = (result.installed?.length ?? 0) === 0 && (result.queued?.length ?? 0) > 0
      void props.onInstalled(queuedOnly)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setInstallingPack("")
    }
  }

  async function toggleVersions(result: SearchResult) {
    const key = resultKey(result)
    if (versionsFor() === key) {
      setVersionsFor("")
      setVersions([])
      return
    }

    setVersionsFor(key)
    setVersions([])
    setLoadingVersions(true)
    setStatus("")
    try {
      const files = (await AppService.GetAddonReleases(result.source, result.slug)) ?? []
      // Ignore a response that arrived after the user moved on.
      if (versionsFor() === key) setVersions(files)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setLoadingVersions(false)
    }
  }

  async function installFile(result: SearchResult, file: Release) {
    const key = `${resultKey(result)}:${file.id}`
    setInstalling(key)
    setStatus("")
    try {
      const installed = await AppService.InstallRelease(result.source, result.slug, file.id, file.channel)
      setStatus(installMessage(`${result.name} ${file.display || file.version}`, installed), false, "success")
      void props.onInstalled(!!installed.queued)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setInstalling("")
    }
  }

  function installMessage(name: string, installed: InstallResult): string {
    if (installed.queued) {
      return installed.version
        ? t("browse.queuedWithVersion", { name, version: installed.version })
        : t("browse.queued", { name })
    }
    const dependencies = installed.dependencies?.length ?? 0
    const missing = installed.missingDependencies ?? []
    return t("browse.installedMessage", {
      name,
      version: installed.version || t("common.latest"),
      dependencies:
        dependencies > 0 ? t("browse.dependenciesAdded", { dependencies: countNoun("dependency", dependencies) }) : "",
      missing: missing.length > 0 ? t("browse.missingDependencies", { names: missing.join(", ") }) : "",
    })
  }

  function starterPackMessage(result: StarterPackResult): string {
    const parts: string[] = []
    if (result.installed?.length) parts.push(t("browse.countInstalled", { count: result.installed.length }))
    if (result.alreadyInstalled?.length) {
      parts.push(t("browse.countAlreadyInstalled", { count: result.alreadyInstalled.length }))
    }
    if (result.queued?.length) parts.push(t("browse.countQueued", { count: result.queued.length }))
    if (result.failed?.length) parts.push(t("browse.countFailed", { count: result.failed.length }))
    return t("browse.starterPackMessage", {
      pack: result.pack || t("browse.starterPackFallback"),
      summary: parts.length > 0 ? parts.join(", ") : t("common.nothingChanged"),
      failed: result.failed?.length ? t("browse.starterPackFailed", { names: result.failed.join("; ") }) : "",
    })
  }

  return {
    ...state,
    ...searchApi,
    install,
    toggleVersions,
    discoverSimilar,
    installPack,
    installFile,
  }
}
