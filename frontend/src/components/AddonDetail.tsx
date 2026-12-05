import { X } from "@lucide/solid"
import { createEffect, createSignal, Show } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdatePreview } from "@/bindings/github.com/alexferl/cure/internal/app/models"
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
import { Item } from "@/components/ui/item"
import { cn } from "@/lib/utils"
import { useI18n } from "../i18n"
import { DependencyGraph } from "./addon-detail/DependencyGraph"
import { DetailActions } from "./addon-detail/DetailActions"
import { DetailFacts } from "./addon-detail/DetailFacts"
import { ChannelSection, PolicySection } from "./addon-detail/PolicySections"
import type { Props } from "./addon-detail/types"
import { UpdatePreviewCard } from "./addon-detail/UpdatePreview"
import { StatusAlert } from "./StatusAlert"

export function AddonDetail(props: Props) {
  const { t } = useI18n()
  const [confirming, setConfirming] = createSignal(false)
  const [preview, setPreview] = createSignal<UpdatePreview | null>(null)
  const [previewError, setPreviewError] = createSignal("")
  const [previewing, setPreviewing] = createSignal(false)

  createEffect(
    () => `${props.addon?.folder ?? ""}|${props.update?.available ?? false}`,
    () => {
      setPreview(null)
      setPreviewError("")
      setConfirming(false)
    },
  )

  async function loadPreview() {
    const addon = props.addon
    if (!addon) return
    setPreviewing(true)
    setPreviewError("")
    try {
      setPreview(await AppService.PreviewUpdate(addon.folder))
    } catch (err) {
      setPreview(null)
      setPreviewError(String(err))
    } finally {
      setPreviewing(false)
    }
  }

  function close() {
    setConfirming(false)
    props.onClose()
  }

  function previewButtonLabel() {
    if (previewing()) return t("detail.loadingPreview")
    if (preview()) return t("detail.refreshPreview")
    return t("detail.previewUpdate")
  }

  function toggle() {
    if (props.addon) props.onToggle(props.addon)
  }

  function remove() {
    setConfirming(false)
    if (props.addon) props.onRemove(props.addon)
  }

  return (
    <aside
      class={cn(
        // The closed panel sits in a zero-width grid column. Its border and
        // padding would still paint 37px past the window edge, which gives the
        // Installed page a horizontal scrollbar, so they only exist when open.
        "detail detail-glass col-start-3 row-start-1 min-w-0 overflow-x-hidden overflow-y-auto [--wails-draggable:no-drag]",
        props.addon ? "open border-l border-[var(--glass-hairline)] px-[18px] pb-6" : "",
      )}
    >
      <Show when={props.addon}>
        {(addon) => (
          <>
            <header class="sticky top-0 z-10 -mx-[18px] flex items-center justify-between gap-2.5 border-b border-[var(--glass-hairline)] bg-[var(--glass-sidebar)] px-[18px] pt-3.5 pb-2 backdrop-blur-2xl">
              <h2 class="m-0 text-[1.05rem] tracking-[-0.01em] [overflow-wrap:anywhere]">{addon().title}</h2>
              <Button variant="ghost" size="icon-sm" onClick={close} aria-label={t("common.close")}>
                <X size={16} aria-hidden="true" />
              </Button>
            </header>

            <DetailFacts addon={addon} />
            <DependencyGraph addon={addon} />
            <ChannelSection addon={addon} onChannel={props.onChannel} />
            <PolicySection addon={addon} onPolicy={props.onPolicy} />

            {props.update?.available && (
              <Item variant="muted">
                <span class="min-w-0 flex-1">
                  {t("detail.updateAvailable", {
                    version: props.update.latestVersion,
                    source: props.update.source,
                  })}
                </span>
                <Button variant="outline" size="sm" onClick={loadPreview} disabled={previewing()}>
                  {previewButtonLabel()}
                </Button>
              </Item>
            )}

            {previewError() && <StatusAlert message={previewError()} error class="mt-2" />}

            <Show when={preview()}>
              {(current) => (
                <UpdatePreviewCard
                  preview={current()}
                  installedVersion={props.addon?.version ?? ""}
                  updating={props.updating}
                  previewing={previewing()}
                  onHide={() => setPreview(null)}
                  onUpdate={() => props.onUpdate(addon())}
                />
              )}
            </Show>

            <DetailActions
              addon={addon}
              character={props.character}
              update={props.update}
              updating={props.updating}
              previewing={previewing()}
              hasPreview={preview() !== null}
              locked={!!props.locked}
              onToggle={toggle}
              onUpdate={() => props.onUpdate(addon())}
              onDelete={() => setConfirming(true)}
            />
          </>
        )}
      </Show>

      <Dialog open={confirming()} onOpenChange={setConfirming}>
        <DialogContent showCloseButton={false} class="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{t("detail.deleteTitle")}</DialogTitle>
            <DialogDescription>
              {t("detail.deleteDescription", {
                title: props.addon?.title ?? t("detail.thisAddon"),
              })}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <DialogClose
              render={(partProps) => (
                <Button {...partProps} variant="outline" size="sm">
                  {t("common.cancel")}
                </Button>
              )}
            />
            <Button variant="destructive" size="sm" onClick={remove}>
              {t("detail.deleteConfirm")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </aside>
  )
}
