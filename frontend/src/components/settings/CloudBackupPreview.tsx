import { Switch as ControlSwitch, For, Match, Show } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Item, ItemActions, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { useCount, useI18n } from "../../i18n"
import { StatusAlert } from "../StatusAlert"
import { ToneBadge } from "../ToneBadge"
import { useSettings } from "./context"
import { formatDate } from "./shared"

export function CloudBackupPreview() {
  const { t } = useI18n()
  const countNoun = useCount()
  const m = useSettings()

  function profileMeta(profile: { addons: number; enabled: number }): string {
    return t("settings.cloud.profileMeta", {
      addons: countNoun("addon", profile.addons),
      enabled: profile.enabled === profile.addons ? "" : t("settings.cloud.profileEnabled", { count: profile.enabled }),
    })
  }

  function addonMeta(addon: { version: string; source: string; channel: string }): string {
    const parts: string[] = []
    if (addon.version) parts.push(addon.version)
    if (addon.source) parts.push(cloudSourceLabel(addon.source))
    if (addon.channel && addon.channel !== "stable") parts.push(addon.channel)
    return parts.join(" · ") || t("settings.cloud.versionNotRecorded")
  }

  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle>{t("settings.cloud.backupContents")}</CardTitle>
        <CardAction>
          <Button variant="outline" size="sm" onClick={m.clearCloudPreview}>
            {t("common.hide")}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        <ControlSwitch>
          <Match when={m.cloudPreviewBusy()}>
            <p class="text-[0.85em] text-muted-foreground">{t("settings.cloud.loadingContents")}</p>
          </Match>
          <Match when={m.cloudPreviewError()}>
            <StatusAlert
              message={m.cloudPreviewError()}
              error
              onCopy={() => m.copyCloudText(m.cloudPreviewError(), t("common.labels.message"))}
            />
          </Match>
          <Match when={m.cloudPreview()}>
            <div class="flex flex-col gap-3">
              <p class="text-[0.78em] text-muted-foreground">
                {t("settings.cloud.previewSummary", {
                  date: formatDate(m.cloudPreview()?.createdAt ?? ""),
                  profiles: countNoun("profile", m.cloudPreview()?.profiles?.length ?? 0),
                  addons: countNoun("addon", m.cloudPreview()?.addons?.length ?? 0),
                  checkpoints: countNoun("checkpoint", m.cloudPreview()?.checkpoints?.length ?? 0),
                })}
              </p>
              <Show when={(m.cloudPreview()?.profiles?.length ?? 0) > 0}>
                <section class="flex flex-col gap-1">
                  <span class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                    {t("settings.cloud.profiles")}
                  </span>
                  <ul class="flex flex-col gap-1">
                    <For each={m.cloudPreview()?.profiles ?? []}>
                      {(profile) => (
                        <Item as="li" size="xs" variant="outline">
                          <ItemContent>
                            <ItemTitle>{profile.name}</ItemTitle>
                            <ItemDescription>{profileMeta(profile)}</ItemDescription>
                          </ItemContent>
                        </Item>
                      )}
                    </For>
                  </ul>
                </section>
              </Show>
              <section class="flex flex-col gap-1">
                <span class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  {t("settings.cloud.addons")}
                </span>
                <Show
                  when={(m.cloudPreview()?.addons?.length ?? 0) > 0}
                  fallback={<p class="text-[0.78em] text-muted-foreground">{t("settings.cloud.noAddonPack")}</p>}
                >
                  <ul class="flex max-h-[220px] flex-col gap-1 overflow-y-auto pr-0.5">
                    <For each={m.cloudPreview()?.addons ?? []}>
                      {(addon) => (
                        <Item as="li" size="xs" variant="outline">
                          <ItemContent>
                            <ItemTitle>{addon.title || addon.folder}</ItemTitle>
                            <ItemDescription>{addonMeta(addon)}</ItemDescription>
                          </ItemContent>
                          <ItemActions>
                            <ToneBadge tone={addon.enabled ? "accent" : "neutral"}>
                              {addon.enabled ? t("settings.cloud.enabled") : t("settings.cloud.disabled")}
                            </ToneBadge>
                          </ItemActions>
                        </Item>
                      )}
                    </For>
                  </ul>
                </Show>
              </section>
              <Show when={(m.cloudPreview()?.checkpoints?.length ?? 0) > 0}>
                <section class="flex flex-col gap-1">
                  <span class="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                    {t("settings.cloud.checkpoints")}
                  </span>
                  <ul class="flex flex-col gap-1">
                    <For each={m.cloudPreview()?.checkpoints ?? []}>
                      {(checkpoint) => (
                        <Item as="li" size="xs" variant="outline">
                          <ItemContent>
                            <ItemTitle>{formatDate(checkpoint.createdAt)}</ItemTitle>
                            <ItemDescription>
                              {t("settings.cloud.checkpointMeta", {
                                addons: countNoun("addon", checkpoint.addons),
                                automatic: checkpoint.auto ? t("settings.cloud.automatic") : "",
                              })}
                            </ItemDescription>
                          </ItemContent>
                        </Item>
                      )}
                    </For>
                  </ul>
                </section>
              </Show>
              <p class="text-[0.78em] text-muted-foreground">
                {m.cloudPreview()?.settings ? t("settings.cloud.settingsIncluded") : t("settings.cloud.noSettings")}
              </p>
            </div>
          </Match>
        </ControlSwitch>
      </CardContent>
    </Card>
  )
}

function cloudSourceLabel(source: string): string {
  switch (source) {
    case "wowinterface":
      return "WoWInterface"
    case "wago":
      return "Wago"
    case "github":
      return "GitHub"
    default:
      return "CurseForge"
  }
}
