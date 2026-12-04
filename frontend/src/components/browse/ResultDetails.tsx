import { LoaderCircle } from "@lucide/solid"
import { For, Show } from "solid-js"

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { ProjectDetails, SearchResult } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { Item, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"
import { projectHeadingClass } from "./helpers"

export function ResultDetails(props: {
  result: SearchResult
  details: ProjectDetails | null
  loadingDetails: boolean
  loadingSimilar: boolean
  similar: SearchResult[]
  isInstalled: (item: { source: string; slug: string }) => boolean
  onDiscoverSimilar: (result: SearchResult) => void
}) {
  const { t } = useI18n()

  return (
    <div class="flex flex-col gap-3 border-t pt-2.5">
      {props.loadingDetails && (
        <p class="flex items-center gap-1.5 text-[0.78em] text-muted-foreground">
          <LoaderCircle class="flex-none animate-spin" size={12} aria-hidden="true" />
          {t("browse.loadingDetails")}
        </p>
      )}
      <Show when={!props.loadingDetails && props.details}>
        {(details) => (
          <ProjectDetailsBody
            details={details()}
            result={props.result}
            loadingSimilar={props.loadingSimilar}
            similar={props.similar}
            isInstalled={props.isInstalled}
            onDiscoverSimilar={props.onDiscoverSimilar}
          />
        )}
      </Show>
    </div>
  )
}

function ProjectDetailsBody(props: {
  details: ProjectDetails
  result: SearchResult
  loadingSimilar: boolean
  similar: SearchResult[]
  isInstalled: (item: { source: string; slug: string }) => boolean
  onDiscoverSimilar: (result: SearchResult) => void
}) {
  const { t } = useI18n()

  return (
    <>
      {(props.details.categories?.length ?? 0) > 0 && (
        <div class="flex flex-wrap gap-1.5">
          <For each={props.details.categories ?? []}>{(name) => <ToneBadge>{name}</ToneBadge>}</For>
        </div>
      )}
      {(props.details.screenshots?.length ?? 0) > 0 && (
        <div class="flex gap-2 overflow-x-auto pb-1">
          <For each={props.details.screenshots ?? []}>
            {(shot) => (
              <button
                type="button"
                class="group/shot flex-none cursor-pointer overflow-hidden rounded-lg border-0 bg-transparent p-0"
                title={shot.title}
                onClick={() => AppService.OpenProject(shot.url)}
              >
                <img
                  src={shot.thumbnailUrl}
                  alt={shot.title}
                  loading="lazy"
                  class="block h-[84px] w-[150px] object-cover group-hover/shot:opacity-[0.85]"
                />
              </button>
            )}
          </For>
        </div>
      )}
      {props.result.source === "curseforge" && (props.loadingSimilar || props.similar.length > 0) && (
        <section>
          <h4 class={projectHeadingClass}>{t("browse.similarAddons")}</h4>
          {props.loadingSimilar && <p class="text-[0.78em] text-muted-foreground">{t("browse.lookingSimilar")}</p>}
          {!props.loadingSimilar && props.similar.length > 0 && (
            <div class="grid grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-1.5">
              <For each={props.similar}>
                {(item) => (
                  <Item
                    as="button"
                    type="button"
                    variant="outline"
                    size="xs"
                    onClick={() => props.onDiscoverSimilar(item)}
                    aria-label={t("browse.findSimilar", { name: item.name })}
                    class="flex-col items-start gap-1 text-left"
                  >
                    <ItemContent class="w-full">
                      <ItemTitle>
                        {item.name}
                        {props.isInstalled(item) && <ToneBadge tone="accent">{t("browse.installed")}</ToneBadge>}
                      </ItemTitle>
                      <ItemDescription>{item.summary}</ItemDescription>
                    </ItemContent>
                  </Item>
                )}
              </For>
            </div>
          )}
        </section>
      )}
      {props.details.description && (
        <section>
          <h4 class={projectHeadingClass}>{t("browse.about")}</h4>
          <p class="m-0 max-h-[220px] overflow-y-auto text-[0.86em] leading-[1.45] whitespace-pre-wrap">
            {props.details.description}
          </p>
        </section>
      )}
      {props.details.changelog && (
        <section>
          <h4 class={projectHeadingClass}>
            {t("browse.changelog")}
            {props.details.changelogVersion ? ` · ${props.details.changelogVersion}` : ""}
          </h4>
          <p class="m-0 max-h-[220px] overflow-y-auto text-[0.86em] leading-[1.45] whitespace-pre-wrap">
            {props.details.changelog}
          </p>
        </section>
      )}
      {!props.details.description && !props.details.changelog && (props.details.screenshots?.length ?? 0) === 0 && (
        <p class="text-[0.78em] text-muted-foreground">{t("browse.noDescription")}</p>
      )}
    </>
  )
}
