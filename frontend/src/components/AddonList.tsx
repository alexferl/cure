import { Download, FolderOpen, Package, Search as SearchIcon, Users } from "@lucide/solid"
import { createMemo, createSignal, For } from "solid-js"

import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "../i18n"
import { AddonRow } from "./addon-list/AddonRow"
import { type FilterKey, filters, type Props, type SortKey } from "./addon-list/types"
import { EmptyState } from "./EmptyState"

function matchesAddon(addon: AddonView, term: string, filter: FilterKey, updates: Record<string, UpdateInfo>): boolean {
  if (term) {
    const haystack = `${addon.title} ${addon.folder} ${addon.author ?? ""}`.toLowerCase()
    if (!haystack.includes(term)) return false
  }
  if (filter === "updates") return !!updates[addon.folder]?.available
  if (filter === "outdated") return addon.outOfDate
  if (filter === "disabled") return !addon.enabled
  return true
}

function compareAddons(a: AddonView, b: AddonView, sort: SortKey, updates: Record<string, UpdateInfo>): number {
  if (sort === "updates") {
    const availA = updates[a.folder]?.available ? 1 : 0
    const availB = updates[b.folder]?.available ? 1 : 0
    if (availA !== availB) return availB - availA
  }
  const byName = a.title.localeCompare(b.title)
  return sort === "name-desc" ? -byName : byName
}

// No early returns here: props are reactive getters in Solid 2, so an early
// return in the component body would be evaluated once and never update.
export function AddonList(props: Props) {
  const { t } = useI18n()
  const [query, setQuery] = createSignal("")
  const [sort, setSort] = createSignal<SortKey>("name")
  const [filter, setFilter] = createSignal<FilterKey>("all")

  const sortOptions = () => [
    { value: "name", label: t("addons.sortName") },
    { value: "name-desc", label: t("addons.sortNameDesc") },
    { value: "updates", label: t("addons.sortUpdates") },
  ]

  const updateCount = createMemo(() => props.addons.filter((addon) => props.updates[addon.folder]?.available).length)
  const selectedUpdateCount = createMemo(
    () =>
      props.addons.filter((addon) => props.checked.has(addon.folder) && props.updates[addon.folder]?.available).length,
  )

  function updateAllLabel(): string {
    if (props.updatingAll) return t("addons.updating")
    if (updateCount()) return t("addons.updateAllCount", { count: updateCount() })
    return t("addons.updateAll")
  }

  const visible = createMemo(() => {
    const term = query().trim().toLowerCase()
    const matched = props.addons.filter((addon) => matchesAddon(addon, term, filter(), props.updates))
    return matched.slice().sort((a, b) => compareAddons(a, b, sort(), props.updates))
  })

  return (
    <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
      {props.hasInstall && props.addons.length > 0 && (
        <div class="flex flex-none items-center gap-1.5 px-5 pt-0.5 pb-1.5 text-[0.76rem] text-muted-foreground [--wails-draggable:no-drag]">
          <Users class="size-3.5 flex-none opacity-70" aria-hidden="true" />
          <p class="m-0">
            {props.character
              ? t("addons.scopeCharacter", {
                  character: props.character.displayName || props.character.name,
                })
              : t("addons.scopeNoCharacter")}
          </p>
        </div>
      )}
      {props.hasInstall && props.addons.length > 0 && (
        <div class="flex flex-none flex-wrap items-center gap-2 px-5 pt-1 pb-2.5 [--wails-draggable:no-drag]">
          <div class="relative min-w-[150px] flex-1">
            <SearchIcon
              class="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              id="installed-search"
              type="search"
              class="pl-8"
              value={query()}
              onValueChange={(value) => setQuery(value)}
              placeholder={t("addons.searchPlaceholder")}
              aria-label={t("addons.searchPlaceholder")}
            />
          </div>
          <Select
            value={sort()}
            onValueChange={(value) => {
              if (value != null) setSort(value as SortKey)
            }}
            items={sortOptions()}
          >
            <SelectTrigger class="w-[138px]" aria-label={t("addons.sortLabel")}>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <For each={sortOptions()}>{(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}</For>
            </SelectContent>
          </Select>
          <ToggleGroup
            value={[filter()]}
            onValueChange={(values) => {
              const next = values[0] as FilterKey | undefined
              if (next) setFilter(next)
            }}
            size="sm"
            deselectable={false}
            aria-label={t("addons.filterGroup")}
            class="segmented"
          >
            <For each={filters}>
              {(option) => <ToggleGroupItem value={option.key}>{t(option.label)}</ToggleGroupItem>}
            </For>
          </ToggleGroup>
          {props.checked.size > 0 && (
            <>
              <Button
                size="xs"
                disabled={selectedUpdateCount() === 0 || props.updatingAll || props.updating !== ""}
                onClick={() => props.onUpdateSelected()}
              >
                <Download class="flex-none" size={14} aria-hidden="true" />
                {t("addons.updateSelected", { count: selectedUpdateCount() })}
              </Button>
              <Button
                variant="outline"
                size="xs"
                disabled={props.batchUpdating || props.locked || !props.character}
                onClick={() => props.onEnableSelected()}
                title={!props.character ? t("detail.chooseCharacterToToggle") : undefined}
              >
                {t("addons.enableSelected", { count: props.checked.size })}
              </Button>
              <Button
                variant="outline"
                size="xs"
                disabled={props.batchUpdating || props.locked || !props.character}
                onClick={() => props.onDisableSelected()}
                title={!props.character ? t("detail.chooseCharacterToToggle") : undefined}
              >
                {t("addons.disableSelected", { count: props.checked.size })}
              </Button>
            </>
          )}
          <Button
            size="xs"
            disabled={updateCount() === 0 || props.updatingAll || props.updating !== ""}
            onClick={() => props.onUpdateAll()}
          >
            <Download class="flex-none" size={14} aria-hidden="true" />
            {updateAllLabel()}
          </Button>
        </div>
      )}

      {!props.hasInstall && (
        <div class="flex flex-1 items-center justify-center">
          <EmptyState icon={<FolderOpen />} title={t("addons.noFolder")} />
        </div>
      )}
      {props.hasInstall && props.addons.length === 0 && (
        <div class="flex flex-1 items-center justify-center">
          <EmptyState icon={<Package />} title={t("addons.noAddons")} />
        </div>
      )}
      {props.hasInstall && props.addons.length > 0 && visible().length === 0 && (
        <div class="flex flex-1 items-center justify-center">
          <EmptyState icon={<SearchIcon />} title={t("addons.noMatches")} />
        </div>
      )}
      {/* overflow-x-hidden: overflow-y-auto makes the cross axis auto too, so
          a sub-pixel row rounding would otherwise grow a horizontal scrollbar
          on the Installed page. Rows always fit their track. */}
      {props.hasInstall && visible().length > 0 && (
        <ul class="m-0 mx-3 mb-3 flex min-h-0 flex-1 list-none flex-col gap-0.5 overflow-x-hidden overflow-y-auto rounded-xl border border-[var(--glass-hairline)] bg-[var(--glass-card)] p-1.5 shadow-[var(--glass-shadow)] backdrop-blur-xl [--wails-draggable:no-drag]">
          <For each={visible()}>
            {(addon) => (
              <AddonRow
                addon={addon}
                update={props.updates[addon.folder] ?? null}
                checked={props.checked.has(addon.folder)}
                selected={props.selected?.folder === addon.folder}
                updating={props.updating === addon.folder}
                updatingAll={props.updatingAll}
                locked={!!props.locked}
                onCheck={(checked) => props.onCheck(addon.folder, checked)}
                onSelect={() => props.onSelect(addon)}
                onUpdate={() => props.onUpdate(addon)}
                onToggle={() => props.onToggle(addon)}
              />
            )}
          </For>
        </ul>
      )}
    </div>
  )
}
