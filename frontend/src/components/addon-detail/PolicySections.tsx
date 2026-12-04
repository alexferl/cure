import { For, Show } from "solid-js"
import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "../../i18n"
import { sectionLabelClass } from "./styles"

export function ChannelSection(props: {
  addon: () => AddonView
  onChannel: (addon: AddonView, channel: string) => void
}) {
  const { t } = useI18n()

  return (
    <Show when={props.addon().channel}>
      {(channel) => (
        <div class="my-3.5 flex flex-col gap-1.5">
          <span class={sectionLabelClass}>{t("detail.releaseChannel")}</span>
          <ToggleGroup
            value={[channel()]}
            onValueChange={(values) => {
              const next = values[0]
              if (next) props.onChannel(props.addon(), next)
            }}
            size="sm"
            deselectable={false}
            aria-label={t("detail.releaseChannel")}
            class="segmented w-full"
          >
            <For each={["stable", "beta", "alpha"] as const}>
              {(value) => (
                <ToggleGroupItem value={value} class="flex-1">
                  {value}
                </ToggleGroupItem>
              )}
            </For>
          </ToggleGroup>
        </div>
      )}
    </Show>
  )
}

export function PolicySection(props: { addon: () => AddonView; onPolicy: (addon: AddonView, policy: string) => void }) {
  const { t } = useI18n()

  return (
    <Show when={props.addon().tracked}>
      <div class="my-3.5 flex flex-col gap-1.5">
        <span class={sectionLabelClass}>{t("detail.updatePolicy")}</span>
        <ToggleGroup
          value={[props.addon().policy]}
          onValueChange={(values) => {
            const next = values[0]
            if (next) props.onPolicy(props.addon(), next)
          }}
          size="sm"
          deselectable={false}
          aria-label={t("detail.updatePolicy")}
          class="segmented w-full"
        >
          <For each={["auto", "notify", "hold", "pin"] as const}>
            {(value) => (
              <ToggleGroupItem value={value} class="flex-1">
                {value}
              </ToggleGroupItem>
            )}
          </For>
        </ToggleGroup>
        {props.addon().policy === "pin" && (
          <p class="text-[0.78em] text-muted-foreground">
            {t("detail.pinnedTo", { version: props.addon().version || t("addons.installedVersion") })}
          </p>
        )}
        {props.addon().policy === "hold" && <p class="text-[0.78em] text-muted-foreground">{t("detail.holdNote")}</p>}
      </div>
    </Show>
  )
}
