import { Download } from "@lucide/solid"
import { createSignal } from "solid-js"

import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Item, ItemContent, ItemDescription, ItemMedia, ItemTitle } from "@/components/ui/item"
import { Switch } from "@/components/ui/switch"
import { cn } from "@/lib/utils"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"

type AddonRowProps = {
  addon: AddonView
  update: UpdateInfo | null
  checked: boolean
  selected: boolean
  updating: boolean
  updatingAll: boolean
  locked: boolean
  onCheck: (checked: boolean) => void
  onSelect: () => void
  onUpdate: () => void
  onToggle: () => void
}

export function AddonRow(props: AddonRowProps) {
  const { t } = useI18n()

  return (
    <li
      class={cn(
        "group/row flex items-center gap-2 rounded-[10px] pr-1 transition-colors duration-150",
        props.selected ? "bg-[var(--selection-bg)]" : "hover:bg-foreground/[0.045]",
      )}
    >
      <Checkbox
        checked={props.checked}
        onCheckedChange={(checked) => props.onCheck(checked === true)}
        aria-label={t("addons.select", { title: props.addon.title })}
        title={t("addons.select", { title: props.addon.title })}
        class="ml-1.5 opacity-80 transition-opacity group-hover/row:opacity-100 data-checked:opacity-100"
      />
      <Item
        as="button"
        type="button"
        onClick={props.onSelect}
        class={cn(
          "min-w-0 flex-1 flex-nowrap gap-2.5 rounded-[9px] px-2.5 py-2 text-left",
          !props.addon.enabled && "opacity-55",
        )}
      >
        <AddonIcon addon={props.addon} update={props.update} />
        <ItemContent class="min-w-0 gap-0.5">
          <ItemTitle class="w-full gap-2 line-clamp-none">
            {props.addon.title}
            <AddonBadges addon={props.addon} update={props.update} />
          </ItemTitle>
          <ItemDescription class="text-xs line-clamp-none">
            {props.addon.version ? `v${props.addon.version}` : ""}
            {props.addon.author ? ` · ${props.addon.author}` : ""}
            {props.update?.available ? ` → ${props.update.latestVersion}` : ""}
          </ItemDescription>
        </ItemContent>
      </Item>
      {props.update?.available && (
        <Button size="xs" disabled={props.updatingAll || props.updating} onClick={props.onUpdate}>
          <Download class="flex-none" size={13} aria-hidden="true" />
          {props.updating ? t("addons.updating") : t("addons.update")}
        </Button>
      )}
      <Switch
        checked={props.addon.enabled}
        onCheckedChange={props.onToggle}
        aria-label={t("addons.enableAddon", { title: props.addon.title })}
        disabled={props.locked}
        title={props.locked ? t("common.closeGameToChange") : undefined}
      />
    </li>
  )
}

function AddonBadges(props: { addon: AddonView; update: UpdateInfo | null }) {
  const { t } = useI18n()

  return (
    <>
      {props.addon.outOfDate && (
        <ToneBadge tone="warn" title={t("addons.badgeOutdatedTitle")}>
          {t("addons.badgeOutdated")}
        </ToneBadge>
      )}
      {(props.addon.missingDependencies?.length ?? 0) > 0 && (
        <ToneBadge
          tone="warn"
          title={t("addons.badgeMissingDepsTitle", {
            names: props.addon.missingDependencies?.join(", ") ?? "",
          })}
        >
          {t("addons.badgeMissingDeps")}
        </ToneBadge>
      )}
      {props.addon.tracked && props.addon.policy === "hold" && (
        <ToneBadge title={t("addons.badgeHeldTitle")}>{t("addons.badgeHeld")}</ToneBadge>
      )}
      {props.addon.tracked && props.addon.policy === "pin" && (
        <ToneBadge
          title={t("addons.badgePinnedTitle", { version: props.addon.version || t("addons.installedVersion") })}
        >
          {t("addons.badgePinned")}
        </ToneBadge>
      )}
      {props.update?.available && (
        <ToneBadge tone="accent" title={t("addons.badgeUpdateTitle", { version: props.update.latestVersion })}>
          {t("addons.badgeUpdate")}
        </ToneBadge>
      )}
    </>
  )
}

function AddonIcon(props: { addon: AddonView; update: UpdateInfo | null }) {
  const [failed, setFailed] = createSignal(false)
  const url = () => props.addon.iconUrl || props.update?.iconUrl || ""

  return (
    <ItemMedia
      variant="image"
      class="size-8 rounded-[8px] shadow-[0_1px_2px_oklch(0.2_0.03_260/0.18)] ring-1 ring-foreground/10"
      aria-hidden="true"
    >
      {url() && !failed() ? (
        <img src={url()} alt="" loading="lazy" onError={() => setFailed(true)} />
      ) : (
        <span
          class="flex size-full items-center justify-center text-[0.9rem] font-semibold text-white"
          style={{ background: monogramColor(props.addon.title) }}
        >
          {monogram(props.addon.title)}
        </span>
      )}
    </ItemMedia>
  )
}

function monogram(title: string): string {
  const letter = title.trim().charAt(0)
  return letter ? letter.toUpperCase() : "?"
}

function monogramColor(name: string): string {
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) >>> 0
  }
  return `hsl(${hash % 360} 42% 42%)`
}
