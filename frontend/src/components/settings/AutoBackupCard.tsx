import { For, Show } from "solid-js"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"

const localRetentionOptions = [1, 3, 5, 10, 25, 50, 100].map((limit) => ({
  value: String(limit),
  label: String(limit),
}))

export function AutoBackupCard() {
  const { t } = useI18n()
  const m = useSettings()
  const selectDisabled = () => !m.autoBackup() || m.savingAutoBackup()
  const cloudSwitchDisabled = () =>
    m.savingAutoBackup() || (!m.autoBackup()?.cloud && (!m.cloud()?.signedIn || !m.cloud()?.repo))
  const cloudSwitchTitle = () => (!m.cloud()?.signedIn || !m.cloud()?.repo ? t("settings.auto.signInTitle") : undefined)
  const localSwitchDisabled = () => m.savingAutoBackup() || (!m.props.install?.detected && !m.autoBackup()?.local)
  const localSwitchTitle = () => (!m.props.install?.detected ? t("settings.auto.chooseFolderTitle") : undefined)

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.auto.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.auto.description")}</CardDescription>
      </CardHeader>

      <CardContent class="flex flex-col gap-2">
        <Show
          when={m.autoBackup()}
          fallback={<p class="text-[0.85em] text-muted-foreground">{t("settings.auto.loading")}</p>}
        >
          <Item variant="muted">
            <Switch
              checked={m.autoBackup()?.cloud ?? false}
              onCheckedChange={m.toggleAutoCloudBackup}
              aria-label={t("settings.auto.cloudToggle")}
              disabled={cloudSwitchDisabled()}
              title={cloudSwitchTitle()}
            />
            <ItemContent>
              <ItemTitle>{t("settings.auto.cloudHeading")}</ItemTitle>
              <ItemDescription>{m.autoCloudDescription()}</ItemDescription>
            </ItemContent>
          </Item>

          <Item variant="muted">
            <Switch
              checked={m.autoBackup()?.local ?? false}
              onCheckedChange={m.toggleAutoLocalBackup}
              aria-label={t("settings.auto.localToggle")}
              disabled={localSwitchDisabled()}
              title={localSwitchTitle()}
            />
            <ItemContent>
              <ItemTitle>{t("settings.auto.localHeading")}</ItemTitle>
              <ItemDescription>{m.autoLocalDescription()}</ItemDescription>
            </ItemContent>
          </Item>

          <Item variant="muted">
            <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
              <strong>{t("settings.auto.interval")}</strong>
              <span class="text-[0.78em] text-muted-foreground">{t("settings.auto.intervalHint")}</span>
            </div>
            <Select
              value={`${m.autoBackup()?.intervalHours ?? 24}`}
              onValueChange={(value) => {
                if (value != null) m.setAutoBackupInterval(Number(value))
              }}
              items={m.autoBackupIntervalOptions()}
              disabled={selectDisabled()}
            >
              <SelectTrigger
                class="w-[150px]"
                aria-label={t("settings.auto.intervalLabel")}
                disabled={selectDisabled()}
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <For each={m.autoBackupIntervalOptions()}>
                  {(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}
                </For>
              </SelectContent>
            </Select>
          </Item>
          <Item variant="muted">
            <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
              <strong>{t("settings.auto.retention")}</strong>
              <span class="text-[0.78em] text-muted-foreground">{t("settings.auto.retentionHint")}</span>
            </div>
            <Select
              value={`${m.autoBackup()?.localRetention ?? 10}`}
              onValueChange={(value) => {
                if (value != null) m.setAutoLocalRetention(Number(value))
              }}
              items={localRetentionOptions}
              disabled={selectDisabled()}
            >
              <SelectTrigger
                class="w-[68px]"
                aria-label={t("settings.auto.retentionLabel")}
                disabled={selectDisabled()}
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <For each={localRetentionOptions}>
                  {(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}
                </For>
              </SelectContent>
            </Select>
          </Item>
        </Show>
        <CardStatusLine status={m.statuses.autoBackup} />
      </CardContent>
    </Card>
  )
}
