import { FolderOpen, Package, Users } from "@lucide/solid"
import { For, Show } from "solid-js"

import type { InstallInfo } from "@/bindings/github.com/alexferl/cure/internal/app"
import { Button } from "@/components/ui/button"
import { useI18n } from "../i18n"
import { BrandMark } from "./BrandMark"

type Props = {
  installs: InstallInfo[]
  busy: boolean
  onChooseInstall: () => void
  onSelectInstall: (install: InstallInfo) => void
}

export function Welcome(props: Props) {
  const { t } = useI18n()

  return (
    <div class="flex min-h-0 flex-1 items-start justify-center overflow-y-auto px-6 py-8 [--wails-draggable:no-drag]">
      <div class="w-full max-w-[560px]">
        <div class="flex flex-col items-center text-center">
          <BrandMark class="size-16 flex-none rounded-[15px] shadow-[0_16px_40px_oklch(0.45_0.16_255/0.28)]" />
          <h3 class="mt-4 mb-0 text-[1.45rem] font-semibold tracking-[-0.02em]">{t("welcome.title")}</h3>
          <p class="mt-1.5 mb-0 max-w-[430px] text-[0.87rem] leading-relaxed text-muted-foreground">
            {t("welcome.body")}
          </p>
          <Button size="lg" class="mt-4" onClick={props.onChooseInstall} disabled={props.busy}>
            <FolderOpen class="flex-none" size={16} aria-hidden="true" />
            {t("welcome.chooseFolder")}
          </Button>
        </div>

        <div class="mt-7 grid gap-2.5 sm:grid-cols-2">
          <div class="rounded-xl border border-[var(--glass-hairline)] bg-[var(--glass-card)] p-3.5 shadow-[var(--glass-shadow)] backdrop-blur-xl">
            <div class="flex size-8 items-center justify-center rounded-[9px] bg-[var(--selection-bg)] text-[var(--selection-fg)]">
              <Package class="flex-none" size={16} aria-hidden="true" />
            </div>
            <p class="mt-2.5 mb-0 text-[0.82rem] font-semibold">{t("welcome.sharedTitle")}</p>
            <p class="mt-1 mb-0 text-[0.76rem] leading-relaxed text-muted-foreground">{t("welcome.sharedBody")}</p>
          </div>
          <div class="rounded-xl border border-[var(--glass-hairline)] bg-[var(--glass-card)] p-3.5 shadow-[var(--glass-shadow)] backdrop-blur-xl">
            <div class="flex size-8 items-center justify-center rounded-[9px] bg-[var(--selection-bg)] text-[var(--selection-fg)]">
              <Users class="flex-none" size={16} aria-hidden="true" />
            </div>
            <p class="mt-2.5 mb-0 text-[0.82rem] font-semibold">{t("welcome.characterTitle")}</p>
            <p class="mt-1 mb-0 text-[0.76rem] leading-relaxed text-muted-foreground">{t("welcome.characterBody")}</p>
          </div>
        </div>

        <Show when={props.installs.length > 0}>
          <div class="mt-6 flex flex-col items-center gap-2">
            <p class="m-0 text-[0.72rem] font-medium tracking-[0.06em] text-muted-foreground uppercase">
              {t("welcome.detected")}
            </p>
            <div class="flex flex-wrap justify-center gap-1.5">
              <For each={props.installs}>
                {(install) => (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => props.onSelectInstall(install)}
                    disabled={props.busy}
                    aria-label={t("welcome.useInstall", { name: install.name })}
                  >
                    {install.name}
                  </Button>
                )}
              </For>
            </div>
          </div>
        </Show>

        <p class="mt-5 mb-0 text-center text-[0.74rem] text-muted-foreground">{t("welcome.later")}</p>
      </div>
    </div>
  )
}
