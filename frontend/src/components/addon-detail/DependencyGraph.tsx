import { Show } from "solid-js"

import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"
import { factListClass, sectionLabelClass } from "./styles"

export function DependencyGraph(props: { addon: () => AddonView }) {
  const { t } = useI18n()
  const dependencies = () => props.addon().dependencies ?? []
  const optionalDeps = () => props.addon().optionalDeps ?? []
  const missingDeps = () => props.addon().missingDependencies ?? []
  const embedded = () => props.addon().embeddedLibraries ?? []
  const requiredBy = () => props.addon().requiredBy ?? []

  return (
    <Show
      when={
        dependencies().length + optionalDeps().length + missingDeps().length + embedded().length + requiredBy().length >
        0
      }
    >
      <div class="my-3.5 flex flex-col gap-1.5">
        <span class={sectionLabelClass}>{t("detail.dependencyGraph")}</span>
        <dl class={factListClass}>
          <Show when={dependencies().length > 0}>
            <dt>{t("detail.requires")}</dt>
            <dd>{dependencies().join(", ")}</dd>
          </Show>
          <Show when={optionalDeps().length > 0}>
            <dt>{t("detail.optional")}</dt>
            <dd>{optionalDeps().join(", ")}</dd>
          </Show>
          <Show when={missingDeps().length > 0}>
            <dt>{t("detail.missing")}</dt>
            <dd>
              {missingDeps().join(", ")} <ToneBadge tone="warn">{t("detail.missingBadge")}</ToneBadge>
            </dd>
          </Show>
          <Show when={embedded().length > 0}>
            <dt>{t("detail.embedded")}</dt>
            <dd>{embedded().join(", ")}</dd>
          </Show>
          <Show when={requiredBy().length > 0}>
            <dt>{t("detail.requiredBy")}</dt>
            <dd>
              {requiredBy()
                .map((ref) => ref.title || ref.folder)
                .join(", ")}
            </dd>
          </Show>
        </dl>
      </div>
    </Show>
  )
}
