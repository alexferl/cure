import { TriangleAlert } from "@lucide/solid"
import { Loading, lazy } from "solid-js"

import { Alert, AlertDescription } from "@/components/ui/alert"
import { AddonDetail } from "../../components/AddonDetail"
import { AddonList } from "../../components/AddonList"
import { Sidebar } from "../../components/Sidebar"
import { StatusAlert } from "../../components/StatusAlert"
import { Welcome } from "../../components/Welcome"
import { useI18n } from "../../i18n"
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
    checking,
    gameRunning,
    status,
    statusError,
    statusTone,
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
    selectCharacter,
    selectInstall,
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

  return (
    <div class="grid h-screen grid-cols-[240px_1fr_0] transition-[grid-template-columns] duration-[180ms] ease-[ease] has-[.detail.open]:grid-cols-[240px_1fr_320px]">
      <Sidebar
        install={install()}
        installs={installs()}
        characters={characters()}
        character={character()}
        tab={tab()}
        onTab={setTab}
        onCharacter={selectCharacter}
        onSelectInstall={selectInstall}
        onChooseInstall={chooseInstall}
        busy={busy()}
      />

      <section class="flex min-w-0 flex-col overflow-hidden">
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
            await checkUpdates()
          }}
        />

        {gameRunning() && (
          <Alert class="mx-5 mb-3 border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-400">
            <TriangleAlert aria-hidden="true" />
            <AlertDescription class="text-current">{t("home.banner")}</AlertDescription>
          </Alert>
        )}

        {status() && <StatusAlert message={status()} error={statusError()} tone={statusTone()} class="mx-5 mt-2.5" />}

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
