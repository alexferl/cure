import { TriangleAlert } from "@lucide/solid"
import { Loading, lazy } from "solid-js"

import { Alert, AlertDescription } from "@/components/ui/alert"
import { AddonDetail } from "../../components/AddonDetail"
import { AddonList } from "../../components/AddonList"
import { Sidebar } from "../../components/Sidebar"
import { StatusAlert } from "../../components/StatusAlert"
import { Welcome } from "../../components/Welcome"
import { useI18n } from "../../i18n"
import { HomeFooter } from "./HomeFooter"
import { HomeHeader } from "./HomeHeader"
import { useHome } from "./useHome"
import { useHomeShortcuts } from "./useHomeShortcuts"

const Browse = lazy(() => import("../../components/Browse"), { export: "Browse" })
const Settings = lazy(() => import("../../components/Settings"), { export: "Settings" })

export function Home() {
  const { t } = useI18n()
  const {
    tab,
    setTab,
    install,
    installs,
    characters,
    character,
    busy,
    heading,
    untrackedCount,
    adoptAddons,
    adopting,
    refreshAddons,
    checkUpdates,
    checkForUpdates,
    checking,
    gameRunning,
    status,
    statusError,
    statusTone,
    clearStatus,
    addons,
    selected,
    updates,
    updating,
    updatingAll,
    batchUpdating,
    checked,
    checkAddon,
    setSelected,
    toggleEnabled,
    updateAddon,
    updateAll,
    updateSelected,
    setSelectedEnabled,
    remove,
    setChannel,
    setPolicy,
    settings,
    setSettings,
    version,
    appUpdate,
    selectCharacter,
    selectInstall,
    removeCharacter,
    chooseInstall,
  } = useHome()

  useHomeShortcuts(
    tab,
    () => selected() !== null,
    () => setSelected(null),
  )

  const showWelcome = () => {
    if (tab() !== "installed") return false
    const current = install()
    return current ? !current.detected : !busy()
  }
  const showAddonList = () => tab() === "installed" && !!install()?.detected

  // Every child is placed explicitly. With the footer in the grid, the
  // auto-placement cursor would otherwise drop the detail panel into a new row
  // under the sidebar and squash the main column.
  return (
    <div class="grid h-screen grid-cols-[240px_1fr_0] grid-rows-[1fr_auto] overflow-x-clip transition-[grid-template-columns] duration-[180ms] ease-[ease] has-[.detail.open]:grid-cols-[240px_1fr_320px]">
      <Sidebar
        install={install()}
        installs={installs()}
        characters={characters()}
        character={character()}
        tab={tab()}
        cureUpdate={!!appUpdate()?.updateAvailable}
        onTab={setTab}
        onCharacter={selectCharacter}
        onRemoveCharacter={removeCharacter}
        onSelectInstall={selectInstall}
        onChooseInstall={chooseInstall}
        busy={busy()}
      />

      <section class="col-start-2 row-start-1 flex min-w-0 flex-col overflow-hidden">
        <HomeHeader
          tab={tab()}
          heading={heading()}
          untrackedCount={untrackedCount()}
          adopting={adopting()}
          checking={checking()}
          busy={busy()}
          detected={!!install()?.detected}
          onAdopt={adoptAddons}
          onRefresh={async () => {
            await refreshAddons()
            await checkForUpdates()
          }}
        />

        {gameRunning() && (
          <Alert class="mx-5 mb-3 border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-400">
            <TriangleAlert aria-hidden="true" />
            <AlertDescription class="text-current">{t("home.banner")}</AlertDescription>
          </Alert>
        )}

        {status() && (
          <StatusAlert
            message={status()}
            error={statusError()}
            tone={statusTone()}
            class="mx-5 mt-2.5"
            onDismiss={clearStatus}
          />
        )}

        {showWelcome() && (
          <Welcome
            installs={installs()}
            busy={busy()}
            onChooseInstall={chooseInstall}
            onSelectInstall={selectInstall}
          />
        )}

        {showAddonList() && (
          <AddonList
            addons={addons()}
            selected={selected()}
            updates={updates()}
            checking={checking()}
            updating={updating()}
            updatingAll={updatingAll()}
            batchUpdating={batchUpdating()}
            checked={checked()}
            onCheck={checkAddon}
            onSelect={setSelected}
            onToggle={toggleEnabled}
            onUpdate={updateAddon}
            onUpdateAll={updateAll}
            onUpdateSelected={updateSelected}
            onEnableSelected={() => setSelectedEnabled(true)}
            onDisableSelected={() => setSelectedEnabled(false)}
            hasInstall={!!install()?.detected}
            character={character()}
            locked={gameRunning()}
          />
        )}
        {tab() === "browse" && (
          <Loading fallback={<p class="mx-auto my-10 text-muted-foreground">{t("common.loading")}</p>}>
            <Browse
              onInstalled={async (queued) => {
                if (queued) return
                await refreshAddons()
                setTab("installed")
              }}
              addons={addons()}
              disabled={!install()?.detected}
              flavor={install()?.name ?? ""}
            />
          </Loading>
        )}
        {tab() === "settings" && (
          <Loading fallback={<p class="mx-auto my-10 text-muted-foreground">{t("common.loading")}</p>}>
            <Settings
              install={install()}
              character={character()}
              characters={characters()}
              settings={settings()}
              version={version()}
              onSettingsChange={setSettings}
              gameRunning={gameRunning()}
              onApplied={async () => {
                await refreshAddons()
                await checkUpdates()
              }}
            />
          </Loading>
        )}
      </section>

      {/* The footer spans the main column and the detail panel's column, so
          it stays in the bottom right of the window on every tab. */}
      <HomeFooter
        version={version}
        updateVersion={() => (appUpdate()?.updateAvailable ? (appUpdate()?.latestVersion ?? "") : "")}
        onOpenCureUpdate={() => setTab("settings")}
      />

      <AddonDetail
        addon={selected()}
        character={character()}
        update={selected() ? (updates()[selected()?.folder ?? ""] ?? null) : null}
        updating={updating() === selected()?.folder}
        onClose={() => setSelected(null)}
        onToggle={toggleEnabled}
        onUpdate={updateAddon}
        onRemove={remove}
        onChannel={setChannel}
        onPolicy={setPolicy}
        locked={gameRunning()}
      />
    </div>
  )
}
