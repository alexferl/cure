import { Compass, Gamepad2, Package, Settings as SettingsIcon, UserRound, X } from "@lucide/solid"
import { createSignal, For } from "solid-js"
import type { InstallInfo } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"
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
import { Item, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { cn } from "@/lib/utils"
import { useI18n } from "../i18n"
import { BrandMark } from "./BrandMark"

export type Tab = "installed" | "browse" | "settings"

type Props = {
  install: InstallInfo | null
  installs: InstallInfo[]
  characters: Character[]
  character: Character | null
  tab: Tab
  busy: boolean
  cureUpdate: boolean
  onTab: (tab: Tab) => void
  onCharacter: (char: Character) => void
  onRemoveCharacter: (char: Character) => void
  onSelectInstall: (install: InstallInfo) => void
  onChooseInstall: () => void
}

const selectedRowClass =
  "bg-[var(--selection-bg)] text-[var(--selection-fg)] shadow-[inset_0_0_0_1px_color-mix(in_oklab,var(--primary)_16%,transparent)]"

export function Sidebar(props: Props) {
  const { t } = useI18n()
  const [pendingRemoval, setPendingRemoval] = createSignal<Character | null>(null)

  return (
    <aside class="sidebar-glass col-start-1 row-span-2 flex flex-col overflow-y-auto border-r border-[var(--glass-hairline)] px-3 pb-4 [--wails-draggable:drag]">
      <div class="flex h-[52px] flex-none items-center gap-2 pl-[72px]">
        <BrandMark class="size-[22px] flex-none rounded-[6px] shadow-[0_1px_2px_oklch(0.2_0.05_260/0.3)]" />
        <span class="text-[13px] font-semibold tracking-[-0.01em]">Cure</span>
      </div>

      <nav class="flex [--wails-draggable:no-drag]">
        <ToggleGroup
          value={props.tab === "settings" ? [] : [props.tab]}
          onValueChange={(values) => {
            const next = values[0] as Tab | undefined
            if (next && next !== "settings") props.onTab(next)
          }}
          orientation="vertical"
          deselectable={false}
          spacing={2}
          aria-label={t("sidebar.navigation")}
          class="sidebar-nav"
        >
          <ToggleGroupItem value="installed">
            <Package class="flex-none" size={15} aria-hidden="true" />
            {t("nav.installed")}
          </ToggleGroupItem>
          <ToggleGroupItem value="browse">
            <Compass class="flex-none" size={15} aria-hidden="true" />
            {t("nav.browse")}
          </ToggleGroupItem>
        </ToggleGroup>
      </nav>

      <section class="mt-5">
        <h3 class="m-0 mb-1.5 flex items-center gap-1.5 px-1.5 text-[0.68rem] font-semibold tracking-[0.1em] text-muted-foreground uppercase">
          <Gamepad2 class="flex-none" size={12} aria-hidden="true" />
          {t("sidebar.game")}
        </h3>
        {props.installs.length > 0 ? (
          <ul class="m-0 flex list-none flex-col gap-0.5 p-0">
            <For each={props.installs}>
              {(option) => {
                const selected = () => props.install?.path === option.path
                return (
                  <li>
                    <Item
                      as="button"
                      type="button"
                      size="xs"
                      onClick={() => props.onSelectInstall(option)}
                      disabled={props.busy}
                      title={option.addonsPath}
                      class={cn(
                        "flex-col items-start gap-0.5 rounded-[8px] px-2.5 py-1.5 text-left hover:bg-foreground/[0.045]",
                        selected() && selectedRowClass,
                      )}
                    >
                      <ItemContent class="w-full gap-0">
                        <ItemTitle class="w-full">{option.name}</ItemTitle>
                        <ItemDescription class="text-xs">
                          {option.interface
                            ? t("sidebar.interface", { version: option.interface })
                            : t("sidebar.unknownInterface")}
                        </ItemDescription>
                      </ItemContent>
                    </Item>
                  </li>
                )
              }}
            </For>
          </ul>
        ) : (
          <p class="px-1.5 text-[0.82em] text-muted-foreground">{t("sidebar.noInstall")}</p>
        )}
        <Button variant="outline" size="sm" class="mt-1.5 w-full" onClick={props.onChooseInstall} disabled={props.busy}>
          {props.installs.length > 0 ? t("sidebar.changeFolder") : t("sidebar.chooseFolder")}
        </Button>
      </section>

      <section class="mt-5">
        <h3 class="m-0 mb-1.5 flex items-center gap-1.5 px-1.5 text-[0.68rem] font-semibold tracking-[0.1em] text-muted-foreground uppercase">
          <UserRound class="flex-none" size={12} aria-hidden="true" />
          {t("sidebar.character")}
        </h3>
        {props.characters.length === 0 && (
          <p class="px-1.5 text-[0.82em] text-muted-foreground">{t("sidebar.noCharacters")}</p>
        )}
        <ul class="m-0 flex list-none flex-col gap-0.5 p-0">
          <For each={props.characters}>
            {(char) => {
              const selected = () => props.character?.path === char.path
              return (
                <li class="group/character relative">
                  <Item
                    as="button"
                    type="button"
                    size="xs"
                    onClick={() => props.onCharacter(char)}
                    class={cn(
                      "w-full rounded-[8px] px-2.5 py-1.5 pr-8 text-left hover:bg-foreground/[0.045]",
                      selected() && selectedRowClass,
                    )}
                  >
                    <ItemContent class="flex-row items-center justify-between gap-2">
                      <ItemTitle>{char.name}</ItemTitle>
                      <ItemDescription class="text-xs">{char.realm}</ItemDescription>
                    </ItemContent>
                  </Item>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="absolute top-1/2 right-1 -translate-y-1/2 opacity-0 transition-opacity group-hover/character:opacity-100 focus-visible:opacity-100"
                    aria-label={t("sidebar.removeCharacter", { name: char.displayName || char.name })}
                    title={t("sidebar.removeCharacter", { name: char.displayName || char.name })}
                    onClick={() => setPendingRemoval(char)}
                  >
                    <X size={13} aria-hidden="true" />
                  </Button>
                </li>
              )
            }}
          </For>
        </ul>
        <p class="mt-1.5 px-1.5 text-[0.76em] text-muted-foreground">{t("sidebar.characterHint")}</p>
      </section>

      <div class="mt-auto border-t border-[var(--glass-hairline)] pt-3 [--wails-draggable:no-drag]">
        <Button
          variant={props.tab === "settings" ? "secondary" : "ghost"}
          class="relative w-full justify-start"
          onClick={() => props.onTab("settings")}
          aria-current={props.tab === "settings" ? "page" : undefined}
        >
          <SettingsIcon class="flex-none" size={15} aria-hidden="true" />
          {t("nav.settings")}
          {props.cureUpdate && (
            <span
              class="ml-auto size-1.5 flex-none rounded-full bg-[var(--primary)] shadow-[0_0_0_2px_var(--glass-card)]"
              aria-label={t("nav.updateAvailable")}
              role="img"
            />
          )}
        </Button>
      </div>
      <Dialog
        open={pendingRemoval() !== null}
        onOpenChange={(open) => {
          if (!open) setPendingRemoval(null)
        }}
      >
        <DialogContent showCloseButton={false} class="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{t("sidebar.removeCharacterTitle")}</DialogTitle>
            <DialogDescription>
              {t("sidebar.removeCharacterDescription", {
                name: pendingRemoval()?.displayName || pendingRemoval()?.name || "",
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
            <Button
              variant="destructive"
              size="sm"
              onClick={() => {
                const char = pendingRemoval()
                setPendingRemoval(null)
                if (char) props.onRemoveCharacter(char)
              }}
            >
              {t("sidebar.removeCharacterConfirm")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </aside>
  )
}
