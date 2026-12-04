import { Show } from "solid-js"

import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"
import { formatBytes } from "./format"
import { factListClass } from "./styles"

export function DetailFacts(props: { addon: () => AddonView }) {
  const { t } = useI18n()

  return (
    <>
      <dl class={factListClass}>
        <dt>{t("detail.version")}</dt>
        <dd>{props.addon().version || t("detail.versionUnknown")}</dd>
        <dt>{t("detail.author")}</dt>
        <dd>{props.addon().author || t("detail.authorUnknown")}</dd>
        <dt>{t("detail.folder")}</dt>
        <dd class="font-mono text-[0.85em]">{props.addon().folder}</dd>
        <dt>{t("detail.interface")}</dt>
        <dd>
          {props.addon().interface || t("detail.interfaceUnset")}
          {props.addon().outOfDate && <ToneBadge tone="warn">{t("detail.outdated")}</ToneBadge>}
        </dd>
        <dt>{t("detail.files")}</dt>
        <dd>{t("detail.filesLine", { count: props.addon().fileCount, size: formatBytes(props.addon().sizeBytes) })}</dd>
        <Show when={props.addon().category}>
          {(category) => (
            <>
              <dt>{t("detail.category")}</dt>
              <dd>{category()}</dd>
            </>
          )}
        </Show>
      </dl>

      <Show when={props.addon().notes}>
        {(notes) => <p class="text-[0.86em] text-muted-foreground whitespace-pre-wrap">{notes()}</p>}
      </Show>
    </>
  )
}
