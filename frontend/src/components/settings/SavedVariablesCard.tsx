import { For, Show } from "solid-js"
import type { SavedVariablesDiffEntry } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item } from "@/components/ui/item"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { useCount, useI18n } from "../../i18n"
import { type BadgeTone, ToneBadge } from "../ToneBadge"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatBytes } from "./shared"

export function SavedVariablesCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.savedVariables.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.savedVariables.description")}</CardDescription>
        <CardAction>
          <div class="flex flex-none flex-wrap gap-1.5">
            <Button
              variant="outline"
              onClick={m.refreshSavedVariables}
              disabled={!m.props.character || m.savedVariablesLoading()}
            >
              {m.savedVariablesLoading() ? t("settings.savedVariables.loading") : t("common.refresh")}
            </Button>
            <Button variant="outline" onClick={m.exportSavedVariables} disabled={m.busy() || !m.props.character}>
              {t("settings.savedVariables.export")}
            </Button>
            <Button
              variant="outline"
              onClick={m.importSavedVariables}
              disabled={m.busy() || m.props.gameRunning || !m.props.character || !m.props.install?.detected}
              title={m.props.gameRunning ? t("common.closeGameToImportSavedVariables") : undefined}
            >
              {t("settings.savedVariables.import")}
            </Button>
          </div>
        </CardAction>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        <SavedVariablesList />
        <CardStatusLine status={m.statuses.savedVariables} />

        <div class="mt-1 flex flex-wrap gap-2">
          <Select
            value={m.compareCharacter()}
            onValueChange={(value) => {
              if (value != null) m.setCompareCharacter(value)
            }}
            items={m.compareCharacterOptions()}
            disabled={m.otherCharacters().length === 0}
          >
            <SelectTrigger
              class="min-w-[180px]"
              aria-label={t("settings.savedVariables.compareLabel")}
              disabled={m.otherCharacters().length === 0}
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <For each={m.compareCharacterOptions()}>
                {(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}
              </For>
            </SelectContent>
          </Select>
          <Button variant="outline" onClick={m.compareSavedVariables} disabled={!m.compareCharacter()}>
            {t("settings.savedVariables.compare")}
          </Button>
          <Button variant="outline" onClick={m.compareSavedVariablesFile} disabled={m.busy() || !m.props.character}>
            {t("settings.savedVariables.compareFile")}
          </Button>
        </div>

        <SavedVariablesDiffCard />
      </CardContent>
    </Card>
  )
}

export function SavedVariablesList() {
  const { t } = useI18n()
  const countNoun = useCount()
  const m = useSettings()

  return (
    <>
      {!m.props.character && (
        <p class="text-[0.85em] text-muted-foreground">{t("settings.savedVariables.chooseCharacter")}</p>
      )}
      {m.props.character && m.savedVariableAddons().length === 0 && !m.savedVariablesLoading() && (
        <p class="text-[0.85em] text-muted-foreground">{t("settings.savedVariables.noFiles")}</p>
      )}
      {m.savedVariableAddons().length > 0 && (
        <>
          <p class="text-[0.85em] text-muted-foreground">
            {t("settings.savedVariables.summary", {
              addons: countNoun("addon", m.savedVariableAddons().length),
              total: formatBytes(m.savedVariables()?.total ?? 0),
              account: formatBytes(m.savedVariables()?.accountTotal ?? 0),
              character: formatBytes(m.savedVariables()?.characterTotal ?? 0),
            })}
          </p>
          <ul class="m-0 flex max-h-[280px] list-none flex-col gap-1.5 overflow-y-auto p-0">
            <For each={m.savedVariableAddons()}>
              {(addon) => (
                <Item as="li" variant="muted">
                  <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                    <strong>{addon.title || addon.name}</strong>
                    <span class="text-[0.78em] text-muted-foreground">
                      {addon.title && addon.title !== addon.name ? `${addon.name} · ` : ""}
                      {[
                        addon.accountSize
                          ? t("settings.savedVariables.accountSize", { size: formatBytes(addon.accountSize) })
                          : "",
                        addon.characterSize
                          ? t("settings.savedVariables.characterSize", { size: formatBytes(addon.characterSize) })
                          : "",
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </span>
                  </div>
                  <span class="flex-none text-[0.82rem] text-muted-foreground [font-variant-numeric:tabular-nums]">
                    {formatBytes(addon.total)}
                  </span>
                </Item>
              )}
            </For>
          </ul>
        </>
      )}
    </>
  )
}

export function SavedVariablesDiffCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Show when={m.savedVariablesDiff()}>
      {(diff) => (
        <Card size="sm">
          <CardHeader>
            <CardTitle>
              {t("settings.savedVariables.diffTitle", {
                from: diff().from,
                to: diff().to,
              })}
            </CardTitle>
            <CardDescription>
              {t("settings.savedVariables.diffSummary", {
                changed: diff().changed,
                added: diff().added,
                removed: diff().removed,
                same: diff().same,
              })}
            </CardDescription>
            <CardAction>
              <Button variant="outline" size="sm" onClick={() => m.setSavedVariablesDiff(null)}>
                {t("common.clear")}
              </Button>
            </CardAction>
          </CardHeader>
          <CardContent>
            {m.savedVariableDiffEntries().length === 0 ? (
              <p class="text-[0.85em] text-muted-foreground">{t("settings.savedVariables.noDifferences")}</p>
            ) : (
              <ul class="m-0 flex max-h-[280px] list-none flex-col gap-1.5 overflow-y-auto p-0">
                <For each={m.savedVariableDiffEntries()}>
                  {(entry) => (
                    <Item as="li" variant="muted">
                      <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                        <strong>{entry.addon}</strong>
                        <span class="text-[0.78em] text-muted-foreground">
                          {entry.scope} · {entry.path}
                        </span>
                      </div>
                      <div class="flex flex-none flex-wrap gap-1.5">
                        <ToneBadge tone={diffTone(entry.status)}>{entry.status}</ToneBadge>
                        <span class="flex-none text-[0.82rem] text-muted-foreground [font-variant-numeric:tabular-nums]">
                          {savedVariablesDiffSize(entry)}
                        </span>
                      </div>
                    </Item>
                  )}
                </For>
              </ul>
            )}
          </CardContent>
        </Card>
      )}
    </Show>
  )
}

function diffTone(status: string): BadgeTone {
  if (status === "added") return "accent"
  if (status === "removed") return "danger"
  if (status === "changed") return "warn"
  return "neutral"
}

function savedVariablesDiffSize(entry: SavedVariablesDiffEntry): string {
  if (entry.status === "added") return formatBytes(entry.afterSize)
  if (entry.status === "removed") return formatBytes(entry.beforeSize)
  return `${formatBytes(entry.beforeSize)} to ${formatBytes(entry.afterSize)}`
}
