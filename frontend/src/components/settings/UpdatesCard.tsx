import { For } from "solid-js"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"

export function UpdatesCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.updates.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.updates.description")}</CardDescription>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        <Item variant="muted">
          <Switch
            checked={m.autoUpdate()}
            onCheckedChange={m.toggleAutoUpdate}
            aria-label={t("settings.updates.autoUpdate")}
            disabled={!m.props.install?.detected || !m.props.settings || m.savingSettings()}
            title={m.settingsToggleTitle(t("settings.updates.autoUpdateDisabledTitle"))}
          />
          <ItemContent>
            <ItemTitle>{t("settings.updates.autoUpdate")}</ItemTitle>
            <ItemDescription>
              {m.autoUpdate() ? t("settings.updates.autoUpdateOn") : t("settings.updates.autoUpdateOff")}
            </ItemDescription>
          </ItemContent>
        </Item>

        <Item variant="muted">
          <Switch
            checked={m.periodicChecks()}
            onCheckedChange={m.togglePeriodicChecks}
            aria-label={t("settings.updates.periodic")}
            disabled={!m.props.install?.detected || !m.props.settings || m.savingSettings()}
            title={m.settingsToggleTitle(t("settings.updates.periodicDisabledTitle"))}
          />
          <ItemContent>
            <ItemTitle>{t("settings.updates.periodic")}</ItemTitle>
            <ItemDescription>
              {m.periodicChecks() ? t("settings.updates.periodicOn") : t("settings.updates.periodicOff")}
            </ItemDescription>
          </ItemContent>
          {m.props.settings && m.periodicChecks() ? (
            <Select
              value={String(m.checkInterval())}
              onValueChange={(value) => {
                if (value != null) m.setCheckInterval(Number(value))
              }}
              items={m.checkIntervalOptions()}
            >
              <SelectTrigger class="min-w-[150px]" aria-label={t("settings.updates.checkInterval")}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <For each={m.checkIntervalOptions()}>
                  {(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}
                </For>
              </SelectContent>
            </Select>
          ) : null}
        </Item>
        <CardStatusLine status={m.statuses.updates} />
      </CardContent>
    </Card>
  )
}
