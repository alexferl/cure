import { Events } from "@wailsio/runtime"
import { createEffect, onSettled } from "solid-js"
import type { AddonView, DeepLink, InstallInfo } from "@/bindings/github.com/alexferl/cure/internal/app"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateState } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"
import { useCount, useI18n } from "../../i18n"
import { useHomeState } from "./useHomeState"
import { useHomeUpdates } from "./useHomeUpdates"

export function useHome() {
  const { t } = useI18n()
  const countNoun = useCount()
  const state = useHomeState()
  const updatesApi = useHomeUpdates(state)
  const {
    install,
    setInstall,
    setCharacters,
    character,
    setCharacter,
    setAddons,
    setSelected,
    setChecked,
    setUpdates,
    refreshAddons,
    refreshInstalls,
    setBusy,
    setGameRunning,
    gameRunning,
    setTab,
    settings,
    setVersion,
    setStatus,
    setAdopting,
    setAppUpdate,
  } = state
  const {
    checkUpdates,
    checkAppUpdate,
    checkForUpdates,
    applyQueuedChanges,
    maybeAutoUpdate,
    periodicCheck,
    runAutoBackups,
    refreshSettings,
  } = updatesApi
  let queuedDeepLink: DeepLink | null = null

  // applyInstall switches the whole screen over to an install: characters,
  // addons, and update badges all belong to its flavor folder.
  async function applyInstall(info: InstallInfo) {
    setInstall(info)
    setGameRunning(info.gameRunning)
    setCharacters([])
    setCharacter(null)
    setAddons([])
    setSelected(null)
    setChecked(new Set<string>())
    setUpdates({})
    if (!info.detected) return

    const chars = (await AppService.GetCharacters()) ?? []
    setCharacters(chars)
    if (chars.length) setCharacter(chars[0])
    // Pass the character explicitly: signal writes batch per microtask, so
    // character() would still read the old value inside this frame.
    await refreshAddons(chars[0]?.path ?? "")
    await checkUpdates()
  }

  async function load() {
    setBusy(true)
    void AppService.GetVersion()
      .then(setVersion)
      .catch(() => {})
    try {
      // Start loading settings in parallel; the install and addon list should
      // not wait on it.
      const settingsReady = refreshSettings()
      const info = await AppService.GetInstall()
      await refreshInstalls(info)
      await applyInstall(info)
      await settingsReady
      await maybeAutoUpdate()
      await applyQueuedChanges(info.gameRunning)
      await processQueuedDeepLink()
      // Cure's own release check runs at launch as well; Settings picks up
      // the result through cure:app-update.
      void checkAppUpdate()
      void runAutoBackups()
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function applyDeepLink(link: DeepLink) {
    if (link?.kind !== "install" || !link.slug) return
    if (!install()?.detected) {
      queuedDeepLink = link
      setStatus(t("home.status.chooseFolderForLinks"))
      return
    }

    setStatus(t("home.status.installingLink", { slug: link.slug }))
    try {
      const result =
        link.source === "github"
          ? await AppService.InstallGitHub(link.slug)
          : await AppService.InstallCurseForge(link.slug, "", "")
      if (result?.queued) {
        setStatus(t("home.status.queuedLink", { slug: link.slug }))
        return
      }
      await refreshAddons()
      await checkUpdates()
      setTab("installed")
      const folder = result?.folder || link.slug
      setStatus(
        result?.version
          ? t("home.status.installedLink", { folder, version: result.version })
          : t("home.status.installedLinkNoVersion", { folder }),
        false,
        "success",
      )
    } catch (err) {
      setStatus(t("home.status.installLinkFailed", { slug: link.slug, error: String(err) }), true)
    }
  }

  async function processQueuedDeepLink() {
    const link = queuedDeepLink
    queuedDeepLink = null
    if (link) await applyDeepLink(link)
  }

  async function chooseInstall() {
    setBusy(true)
    try {
      const info = await AppService.ChooseInstall()
      if (info.detected) {
        await refreshInstalls(info)
        await applyInstall(info)
        await processQueuedDeepLink()
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function selectInstall(target: InstallInfo) {
    if (target.path === install()?.path) return
    setBusy(true)
    try {
      const info = await AppService.SelectInstall(target.path)
      await applyInstall(info)
      await processQueuedDeepLink()
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  // removeCharacter deletes a stale character's WTF folder, then reloads the
  // character list so the sidebar drops it.
  async function removeCharacter(target: Character) {
    try {
      await AppService.RemoveCharacter(target.path)
      const chars = (await AppService.GetCharacters()) ?? []
      setCharacters(chars)
      const current = character()
      const next = current?.path === target.path ? (chars[0] ?? null) : current
      setCharacter(next)
      await refreshAddons(next?.path ?? "")
      setStatus(t("home.status.characterRemoved", { name: target.displayName || target.name }))
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  async function setPolicy(addon: AddonView, policy: string) {
    if (addon.policy === policy) return
    try {
      await AppService.SetAddonPolicy(addon.folder, policy)
      setAddons((list) => list.map((item) => (item.folder === addon.folder ? { ...item, policy } : item)))
      setSelected((current) => (current?.folder === addon.folder ? { ...current, policy } : current))
      await checkUpdates()
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  async function setChannel(addon: AddonView, channel: string) {
    if (addon.channel === channel) return
    try {
      await AppService.SetAddonChannel(addon.folder, channel)
      setAddons((list) => list.map((item) => (item.folder === addon.folder ? { ...item, channel } : item)))
      setSelected((current) => (current?.folder === addon.folder ? { ...current, channel } : current))
      await checkUpdates()
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  async function adoptAddons() {
    setAdopting(true)
    setStatus("")
    try {
      const result = await AppService.AdoptAddons()
      await refreshAddons()
      await checkUpdates()
      if (!result.matched) {
        setStatus(t("home.status.noMatches", { addons: countNoun("untrackedAddon", result.scanned) }))
      } else {
        const extra = result.unmatched ? t("home.status.adoptedExtra", { count: result.unmatched }) : ""
        setStatus(t("home.status.adopted", { addons: countNoun("addon", result.matched), extra }), false, "success")
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setAdopting(false)
    }
  }

  // Initial load. In Solid 2, onSettled is the post-mount hook (replacing
  // 1.x's onMount) and is a legal place to write state.
  onSettled(() => {
    const offDeepLink = Events.On("cure:deep-link", (event) => {
      void applyDeepLink(event.data as DeepLink)
    })
    const offRefresh = Events.On("cure:refresh", () => {
      void refreshAddons().then(checkForUpdates)
    })
    // The tray opens Settings and the release state from wherever a check
    // ran. Both the tray and the periodic timer feed the header indicator.
    const offOpenSettings = Events.On("cure:open-settings", () => {
      setTab("settings")
    })
    const offAppUpdate = Events.On("cure:app-update", (event) => {
      setAppUpdate((event.data as UpdateState | null) ?? null)
    })
    void AppService.GetAppUpdate()
      .then((state) => setAppUpdate(state ?? null))
      .catch(() => {})
    void AppService.FrontendReady().then((link) => {
      if (link) void applyDeepLink(link)
    })

    load()

    // The client can start or stop at any time, so re-check periodically.
    const gameTimer = setInterval(async () => {
      const running = await AppService.GetGameRunning()
      const previous = gameRunning()
      setGameRunning(running)
      if (previous && !running) void applyQueuedChanges(false)
    }, 5000)

    return () => {
      clearInterval(gameTimer)
      offDeepLink()
      offRefresh()
      offOpenSettings()
      offAppUpdate()
    }
  })

  // Reschedule the update check whenever the preference or interval changes.
  // Cure's own release check rides the same tick, independent of the install.
  createEffect(
    () => settings(),
    (current) => {
      if (!current?.periodicChecks) return
      const minutes = current.checkIntervalMinutes > 0 ? current.checkIntervalMinutes : 180
      const timer = setInterval(
        () => {
          void checkAppUpdate()
          void periodicCheck()
        },
        minutes * 60 * 1000,
      )
      return () => clearInterval(timer)
    },
  )

  return {
    ...state,
    ...updatesApi,
    applyInstall,
    load,
    applyDeepLink,
    processQueuedDeepLink,
    chooseInstall,
    selectInstall,
    removeCharacter,
    setPolicy,
    setChannel,
    adoptAddons,
    checkForUpdates,
  }
}
