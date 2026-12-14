import { LoaderCircle, Search as SearchIcon, Sparkles } from "@lucide/solid"
import { For } from "solid-js"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

import { richText, useI18n } from "../i18n"
import { BrowseResultCard } from "./browse/BrowseResultCard"
import { resultKey } from "./browse/helpers"
import type { Props } from "./browse/types"
import { useBrowse } from "./browse/useBrowse"
import { EmptyState } from "./EmptyState"
import { StatusAlert } from "./StatusAlert"
import { ToneBadge } from "./ToneBadge"

export function Browse(props: Props) {
  const { t } = useI18n()
  const {
    query,
    setQuery,
    results,
    searching,
    status,
    statusError,
    statusTone,
    clearStatus,
    installing,
    searched,
    versionsFor,
    versions,
    loadingVersions,
    category,
    detailsFor,
    details,
    loadingDetails,
    similar,
    loadingSimilar,
    starterPacks,
    installingPack,
    categoryOptions,
    isInstalled,
    search,
    selectCategory,
    install,
    toggleDetails,
    toggleVersions,
    discoverSimilar,
    installPack,
    installFile,
  } = useBrowse(props)

  return (
    <div class="overflow-y-auto px-5 pt-1 pb-6 [--wails-draggable:no-drag]">
      <div class="sticky top-0 z-20 -mx-1 mb-1 rounded-2xl border border-[var(--glass-hairline)] bg-[var(--glass-card)] p-2 shadow-[var(--glass-shadow)] backdrop-blur-2xl">
        <form class="flex gap-2" onSubmit={search}>
          <div class="relative min-w-0 flex-1">
            <SearchIcon
              class="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              id="browse-search"
              type="search"
              class="pl-8"
              value={query()}
              onValueChange={(value) => setQuery(value)}
              placeholder={t("browse.searchPlaceholder")}
              aria-label={t("browse.searchLabel")}
            />
          </div>
          <Select
            value={String(category())}
            onValueChange={(value) => {
              if (value != null) selectCategory(Number(value))
            }}
            items={categoryOptions()}
          >
            <SelectTrigger class="w-[210px]" aria-label={t("browse.category")}>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <For each={categoryOptions()}>
                {(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}
              </For>
            </SelectContent>
          </Select>
          <Button
            type="submit"
            size="sm"
            disabled={searching() || props.disabled || (!query().trim() && category() === 0)}
          >
            {searching() ? (
              <LoaderCircle class="flex-none animate-spin" size={14} aria-hidden="true" />
            ) : (
              <SearchIcon class="flex-none" size={14} aria-hidden="true" />
            )}
            {searching() ? t("browse.searching") : t("browse.search")}
          </Button>
        </form>
      </div>

      <p class="text-[0.78em] text-muted-foreground">
        {richText(t("browse.searchHint", { flavor: props.flavor || t("common.yourGameFlavor") }), {
          code: (children) => <code>{children}</code>,
        })}
      </p>

      {starterPacks().length > 0 && !searching() && results().length === 0 && (
        <section class="mt-4.5 mb-2">
          <h3 class="m-0 mb-1 flex items-center gap-1.5 text-base font-semibold tracking-[-0.01em]">
            <Sparkles class="flex-none text-primary" size={15} aria-hidden="true" />
            {t("browse.starterPacks")}
          </h3>
          <p class="text-[0.78em] text-muted-foreground">{t("browse.starterPacksHint")}</p>
          <div class="mt-2.5 grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-2.5">
            <For each={starterPacks()}>
              {(pack) => (
                <Card
                  size="sm"
                  class="transition-[transform,box-shadow] duration-150 hover:-translate-y-px hover:shadow-[var(--glass-shadow-lg)]"
                >
                  <CardHeader>
                    <CardTitle>{pack.name}</CardTitle>
                    <CardDescription>{pack.description}</CardDescription>
                  </CardHeader>
                  <CardContent class="flex-1">
                    <ul class="m-0 flex list-none flex-col gap-[3px] p-0 text-[0.85rem]">
                      <For each={pack.addons ?? []}>
                        {(addon) => (
                          <li class="flex items-center gap-1.5">
                            <span>{addon.name}</span>
                            {isInstalled({ source: "curseforge", slug: addon.slug }) && (
                              <ToneBadge tone="accent">{t("browse.installed")}</ToneBadge>
                            )}
                          </li>
                        )}
                      </For>
                    </ul>
                  </CardContent>
                  <CardFooter>
                    <Button
                      onClick={() => installPack(pack)}
                      disabled={!!installingPack() || props.disabled}
                      aria-label={t("browse.installPackLabel", { name: pack.name })}
                    >
                      {installingPack() === pack.id ? t("browse.installing") : t("browse.installPack")}
                    </Button>
                  </CardFooter>
                </Card>
              )}
            </For>
          </div>
        </section>
      )}

      {status() && (
        <StatusAlert
          message={status()}
          error={statusError()}
          tone={statusTone()}
          class="mt-3.5"
          onDismiss={clearStatus}
        />
      )}
      {results().length === 0 && !searching() && searched() && !status() && (
        <EmptyState
          icon={<SearchIcon />}
          title={
            query().trim()
              ? t("browse.noMatchesSearch", { flavor: props.flavor || t("common.thisGameFlavor") })
              : t("browse.noMatchesCategory", { flavor: props.flavor || t("common.thisGameFlavor") })
          }
        />
      )}

      {searching() && (
        <div class="mt-3.5 flex flex-col gap-1.5" role="status" aria-live="polite">
          <span class="sr-only">{t("browse.searching")}</span>
          <For each={[0, 1, 2]}>
            {() => (
              <div class="flex items-start justify-between gap-4 rounded-xl border border-[var(--glass-hairline)] bg-[var(--glass-card)] p-3 shadow-[var(--glass-shadow)] backdrop-blur-xl">
                <div class="flex min-w-0 flex-1 flex-col gap-2">
                  <div class="h-[15px] w-[42%] animate-pulse rounded-full bg-foreground/10" />
                  <div class="h-[11px] w-[86%] animate-pulse rounded-full bg-foreground/[0.055]" />
                  <div class="h-[11px] w-[64%] animate-pulse rounded-full bg-foreground/[0.055]" />
                </div>
                <div class="h-7 w-[92px] flex-none animate-pulse rounded-[9px] bg-foreground/10" />
              </div>
            )}
          </For>
        </div>
      )}

      <ul class="m-0 mt-3.5 flex list-none flex-col gap-1.5 p-0">
        <For each={results()}>
          {(result) => (
            <BrowseResultCard
              result={result}
              flavor={props.flavor}
              disabled={!!props.disabled}
              installing={installing()}
              installed={isInstalled(result)}
              isInstalled={isInstalled}
              detailsOpen={detailsFor() === resultKey(result)}
              versionsOpen={versionsFor() === resultKey(result)}
              details={details()}
              loadingDetails={loadingDetails()}
              loadingSimilar={loadingSimilar()}
              similar={similar()}
              loadingVersions={loadingVersions()}
              versions={versions()}
              onInstall={() => install(result)}
              onToggleDetails={() => toggleDetails(result)}
              onToggleVersions={() => toggleVersions(result)}
              onDiscoverSimilar={discoverSimilar}
              onInstallFile={(file) => installFile(result, file)}
            />
          )}
        </For>
      </ul>
    </div>
  )
}
