import { ArrowUpCircle } from "@lucide/solid"
import type { Accessor } from "solid-js"

import { Button } from "@/components/ui/button"
import { useI18n } from "../../i18n"

type Props = {
  // Accessors rather than values: the version loads asynchronously after
  // first render, and Solid children do not re-run for a changed by-value
  // prop.
  version: Accessor<string>
  updateVersion: Accessor<string>
  onOpenCureUpdate: () => void
}

// HomeFooter keeps the running version visible in every screenshot, and puts
// the Cure update action here instead of beside the page actions. On Windows
// the native title bar owns the top right corner, so nothing sits beneath the
// minimize and close buttons either.
export function HomeFooter(props: Props) {
  const { t } = useI18n()

  return (
    <footer class="col-start-2 col-end-4 row-start-2 flex flex-none items-center justify-end gap-2 px-5 pt-3 pb-3 [--wails-draggable:no-drag]">
      {props.updateVersion() !== "" && (
        <Button variant="secondary" size="sm" onClick={props.onOpenCureUpdate}>
          <ArrowUpCircle class="flex-none" size={15} aria-hidden="true" />
          {t("home.cureUpdate", { version: props.updateVersion() })}
        </Button>
      )}
      <span class="flex-none select-none text-[0.72rem] text-muted-foreground [font-variant-numeric:tabular-nums]">
        {t("home.cureVersion", { version: props.version() || "dev" })}
      </span>
    </footer>
  )
}
