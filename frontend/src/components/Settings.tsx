import { createEffect, createSignal, onSettled } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { CheckpointInfo, ProfileInfo, QueuedChange } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { Info as BackupInfo } from "@/bindings/github.com/alexferl/cure/internal/backup/models"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { useI18n } from "../i18n"
import { AppearanceCard } from "./settings/AppearanceCard"
import { ApplicationCard } from "./settings/ApplicationCard"
import { AutoBackupCard } from "./settings/AutoBackupCard"
import { BackupsCard } from "./settings/BackupsCard"
import { CheckpointsCard } from "./settings/CheckpointsCard"
import { CloudCard } from "./settings/CloudCard"
import { createCards } from "./settings/cardStatus"
import { SettingsContext } from "./settings/context"
import { HealthCard } from "./settings/HealthCard"
import { PacksCard } from "./settings/PacksCard"
import { ProfilesCard } from "./settings/ProfilesCard"
import { QueuedCard } from "./settings/QueuedCard"
import { SavedVariablesCard } from "./settings/SavedVariablesCard"
import type { SettingsServices } from "./settings/services"
import type { PendingConfirmation, Props, SettingsModel } from "./settings/types"
import { UpdatesCard } from "./settings/UpdatesCard"
import { useAppUpdate } from "./settings/useAppUpdate"
import { useAutoBackup } from "./settings/useAutoBackup"
import { useBackups } from "./settings/useBackups"
import { useCheckpoints } from "./settings/useCheckpoints"
import { useCloudAuth } from "./settings/useCloudAuth"
import { useCloudBackups } from "./settings/useCloudBackups"
import { useCloudState } from "./settings/useCloudState"
import { useHealth } from "./settings/useHealth"
import { usePacks } from "./settings/usePacks"
import { useProfiles } from "./settings/useProfiles"
import { useQueue } from "./settings/useQueue"
import { useSavedVariables } from "./settings/useSavedVariables"
import { useSettingsToggles } from "./settings/useSettingsToggles"

export function Settings(props: Props) {
  const { t } = useI18n()
  const [backups, setBackups] = createSignal<BackupInfo[]>([])
  const [profiles, setProfiles] = createSignal<ProfileInfo[]>([])
  const [checkpoints, setCheckpoints] = createSignal<CheckpointInfo[]>([])
  const [queued, setQueued] = createSignal<QueuedChange[]>([])
  const [busy, setBusy] = createSignal(false)
  const [pendingConfirm, setPendingConfirm] = createSignal<PendingConfirmation | null>(null)

  // Each card owns the result line for the actions it hosts. A card's hook
  // receives that card's setter, so a result can never appear on another
  // card, however long the page gets.
  const cards = createCards()

  function askConfirmation(confirmation: PendingConfirmation) {
    setPendingConfirm(confirmation)
  }

  async function runConfirmation() {
    const confirmation = pendingConfirm()
    if (!confirmation) return
    setPendingConfirm(null)
    await confirmation.run()
  }

  // refreshLists backs every card's list, so a failure is reported on each
  // card still waiting for its data rather than in one place.
  async function refreshLists() {
    try {
      const [backupList, profileList, checkpointList, queueList] = await Promise.all([
        AppService.ListBackups(),
        AppService.ListProfiles(),
        AppService.ListCheckpoints(),
        AppService.ListQueuedChanges(),
      ])
      setBackups(backupList ?? [])
      setProfiles(profileList ?? [])
      setCheckpoints(checkpointList ?? [])
      setQueued(queueList ?? [])
    } catch (err) {
      for (const card of [cards.backups, cards.profiles, cards.checkpoints, cards.queued]) {
        card.set(String(err), true)
      }
    }
  }

  const services: SettingsServices = { props, setBusy, askConfirmation, refreshLists }

  const settingsToggles = useSettingsToggles(services, cards.application.set)
  const appUpdateApi = useAppUpdate(services, cards.application.set)
  const packApi = usePacks(services, cards.packs.set)
  const cloudState = useCloudState(cards.cloud)
  const cloudAuth = useCloudAuth(cloudState)
  const cloudBackupsApi = useCloudBackups(services, cloudState, packApi)
  const autoBackupApi = useAutoBackup(services, cards.autoBackup.set, cloudState)
  const healthApi = useHealth(services, cards.health.set)
  const savedApi = useSavedVariables(services, cards.savedVariables.set)
  const queueApi = useQueue(services, cards.queued.set)
  const checkpointApi = useCheckpoints(services, cards.checkpoints.set)
  const backupApi = useBackups(services, cards.backups.set)
  const profileApi = useProfiles(services, cards.profiles.set)

  onSettled(() => {
    void refreshLists()
    void settingsToggles.refreshLaunchAtLogin()
    void cloudState.refreshCloud()
    void autoBackupApi.refreshAutoBackup()
    void appUpdateApi.refreshAppUpdate()
  })

  // The install can finish loading after Settings mounts, and switching
  // flavors should rescan the selected install.
  createEffect(
    () => props.install?.path ?? "",
    (path) => {
      if (path) void healthApi.refreshHealth()
    },
  )

  createEffect(
    () => `${props.install?.path ?? ""}|${props.character?.path ?? ""}`,
    () => {
      void savedApi.refreshSavedVariables()
      savedApi.setSavedVariablesDiff(null)
    },
  )

  createEffect(
    () => props.character?.path ?? "",
    () => {
      savedApi.setCompareCharacter("")
    },
  )

  const model: SettingsModel = {
    props,
    busy,
    pendingConfirm,
    setPendingConfirm,
    runConfirmation,
    ...settingsToggles,
    ...appUpdateApi,
    ...cloudState,
    ...cloudAuth,
    ...cloudBackupsApi,
    ...autoBackupApi,
    ...savedApi,
    ...healthApi,
    ...queueApi,
    ...checkpointApi,
    ...backupApi,
    ...profileApi,
    ...packApi,
    backups,
    profiles,
    checkpoints,
    queued,
    statuses: cards,
  }

  return (
    <SettingsContext value={model}>
      <div class="min-h-0 flex-1 overflow-y-auto [--wails-draggable:no-drag]">
        <div class="mx-auto flex w-full max-w-[840px] flex-col gap-4 px-5 pt-2 pb-10 *:shrink-0">
          <ApplicationCard />
          <UpdatesCard />
          <QueuedCard />
          <ProfilesCard />
          <BackupsCard />
          <CheckpointsCard />
          <CloudCard />
          <AutoBackupCard />
          <SavedVariablesCard />
          <HealthCard />
          <PacksCard />
          <AppearanceCard />
        </div>

        <Dialog
          open={pendingConfirm() !== null}
          onOpenChange={(open) => {
            if (!open) setPendingConfirm(null)
          }}
        >
          <DialogContent showCloseButton={false} class="sm:max-w-md">
            <DialogHeader>
              <DialogTitle>{pendingConfirm()?.title ?? ""}</DialogTitle>
              <DialogDescription>{pendingConfirm()?.description ?? ""}</DialogDescription>
            </DialogHeader>
            <DialogFooter>
              <DialogClose
                render={(partProps) => (
                  <Button {...partProps} variant="outline" size="sm">
                    {t("common.cancel")}
                  </Button>
                )}
              />
              <Button
                variant={pendingConfirm()?.destructive ? "destructive" : "default"}
                size="sm"
                onClick={() => void runConfirmation()}
              >
                {pendingConfirm()?.confirmLabel ?? t("common.confirm")}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>
    </SettingsContext>
  )
}
