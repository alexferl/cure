import { For, Show } from "solid-js"
import type { UpdatePreview } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"
import { formatBytes, formatDate } from "./format"

export function UpdatePreviewCard(props: {
  preview: UpdatePreview
  installedVersion: string
  updating: boolean
  previewing: boolean
  onHide: () => void
  onUpdate: () => void
}) {
  const { t } = useI18n()

  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle>
          {t("detail.versionRange", {
            current: props.preview.currentVersion || props.installedVersion || t("detail.installed"),
            latest: props.preview.latestVersion,
          })}
        </CardTitle>
        <CardDescription class="text-xs">
          {props.preview.downloadSize ? formatBytes(props.preview.downloadSize) : t("detail.sizeUnknown")}
          {props.preview.publishedAt ? ` · ${formatDate(props.preview.publishedAt)}` : ""}
          {props.preview.channel ? ` · ${props.preview.channel}` : ""}
        </CardDescription>
        <CardAction>
          <Button variant="outline" size="sm" onClick={props.onHide}>
            {t("common.hide")}
          </Button>
        </CardAction>
      </CardHeader>

      <CardContent class="flex flex-col gap-2.5">
        <div class="flex flex-col gap-1">
          <span class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            {t("detail.changelog")}
          </span>
          {props.preview.changelog ? (
            <pre class="m-0 max-h-[220px] overflow-y-auto rounded-lg bg-secondary px-2.5 py-2 text-[0.82rem] leading-[1.45] whitespace-pre-wrap [font-family:inherit] [overflow-wrap:anywhere]">
              {props.preview.changelog}
            </pre>
          ) : (
            <p class="text-[0.85em] text-muted-foreground">{t("detail.noChangelog")}</p>
          )}
        </div>

        <DependencyChanges preview={props.preview} />

        <Button onClick={props.onUpdate} disabled={props.updating || props.previewing || !props.preview.available}>
          {props.updating ? t("detail.updating") : t("detail.updateTo", { version: props.preview.latestVersion })}
        </Button>
      </CardContent>
    </Card>
  )
}

function DependencyChanges(props: { preview: UpdatePreview }) {
  const { t } = useI18n()
  const addedDeps = () => props.preview.addedDependencies ?? []
  const removedDeps = () => props.preview.removedDependencies ?? []

  return (
    <div class="flex flex-col gap-1">
      <span class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
        {t("detail.dependencies")}
      </span>
      <Show when={!props.preview.dependencyChangesKnown}>
        <p class="text-[0.85em] text-muted-foreground">{t("detail.dependencyChangesUnavailable")}</p>
      </Show>
      <Show when={props.preview.dependencyChangesKnown && addedDeps().length === 0 && removedDeps().length === 0}>
        <p class="text-[0.85em] text-muted-foreground">{t("detail.noDependencyChanges")}</p>
      </Show>
      <Show when={addedDeps().length > 0 || removedDeps().length > 0}>
        <ul class="m-0 flex list-none flex-col gap-1 p-0">
          <For each={addedDeps()}>
            {(dependency) => (
              <li class="flex flex-wrap items-center gap-1.5 text-[0.85rem]">
                <ToneBadge tone="accent">{t("detail.added")}</ToneBadge>
                <span>{dependency.name}</span>
                <span class="text-[0.78em] text-muted-foreground">
                  {dependency.installed ? t("detail.alreadyInstalled") : t("detail.willBeInstalled")}
                </span>
              </li>
            )}
          </For>
          <For each={removedDeps()}>
            {(dependency) => (
              <li class="flex flex-wrap items-center gap-1.5 text-[0.85rem]">
                <ToneBadge tone="danger">{t("detail.removed")}</ToneBadge>
                <span>{dependency.name}</span>
                <span class="text-[0.78em] text-muted-foreground">{t("detail.noLongerRequired")}</span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </div>
  )
}
