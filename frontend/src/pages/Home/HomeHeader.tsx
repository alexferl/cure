import { RefreshCw, Sparkles } from "@lucide/solid"

import { Button } from "@/components/ui/button"
import type { Tab } from "../../components/Sidebar"
import { useI18n } from "../../i18n"

type Props = {
  tab: Tab
  heading: string
  untrackedCount: number
  adopting: boolean
  checking: boolean
  busy: boolean
  detected: boolean
  onAdopt: () => void
  onRefresh: () => void
}

function refreshIconClass(checking: boolean): string {
  return checking ? "flex-none animate-spin" : "flex-none"
}

export function HomeHeader(props: Props) {
  const { t } = useI18n()

  return (
    <header class="flex h-[52px] flex-none items-center justify-between px-5 [--wails-draggable:drag]">
      <h2 class="m-0 text-[1.18rem] font-semibold tracking-[-0.015em]">{props.heading}</h2>
      <div class="flex items-center gap-2 [--wails-draggable:no-drag]">
        {props.tab === "installed" && props.untrackedCount > 0 && (
          <Button
            variant="outline"
            size="sm"
            onClick={props.onAdopt}
            disabled={props.adopting || props.busy || props.checking}
          >
            <Sparkles class="flex-none" size={15} aria-hidden="true" />
            {props.adopting ? t("home.adopting") : t("home.adoptAddonsCount", { count: props.untrackedCount })}
          </Button>
        )}
        {props.tab === "installed" && (
          <Button variant="outline" size="sm" onClick={props.onRefresh} disabled={!props.detected || props.checking}>
            <RefreshCw class={refreshIconClass(props.checking)} size={15} aria-hidden="true" />
            {props.checking ? t("home.checking") : t("home.refresh")}
          </Button>
        )}
      </div>
    </header>
  )
}
