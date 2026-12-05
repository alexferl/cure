import { For } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item } from "@/components/ui/item"
import { useCount, useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatBytes } from "./shared"

const healthGroups = [
  { kind: "broken-toc", label: "settings.health.groups.brokenToc" },
  { kind: "duplicate-folder", label: "settings.health.groups.duplicateFolder" },
  { kind: "interface", label: "settings.health.groups.interface" },
  { kind: "orphan-library", label: "settings.health.groups.orphanLibrary" },
  { kind: "duplicate-library", label: "settings.health.groups.duplicateLibrary" },
  { kind: "untracked", label: "settings.health.groups.untracked" },
  { kind: "saved-variables", label: "settings.health.groups.savedVariables" },
] as const

export function HealthCard() {
  const { t } = useI18n()
  const countNoun = useCount()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.health.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.health.description")}</CardDescription>
        <CardAction>
          <Button onClick={m.refreshHealth} disabled={!m.props.install?.detected || m.scanningHealth()}>
            {m.scanningHealth() ? t("settings.health.scanning") : t("settings.health.rescan")}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        {!m.props.install?.detected && (
          <p class="text-[0.85em] text-muted-foreground">{t("settings.health.chooseFolder")}</p>
        )}
        {m.props.install?.detected && (m.healthReport()?.issues?.length ?? 0) === 0 && (
          <p class="text-[0.85em] text-muted-foreground">
            {t("settings.health.noIssues", { addons: countNoun("addon", m.healthReport()?.scanned ?? 0) })}
          </p>
        )}
        {m.props.install?.detected &&
          (m.healthReport()?.issues?.length ?? 0) > 0 &&
          healthGroups.map((group) => {
            const issues = m.healthReport()?.issues?.filter((issue) => issue.kind === group.kind) ?? []
            if (issues.length === 0) return null
            return (
              <div class="mt-2.5 flex flex-col gap-1.5">
                <p class="text-[0.85em] text-muted-foreground">
                  <strong>{t(group.label)}</strong>
                </p>
                <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
                  <For each={issues}>
                    {(issue) => {
                      const folder = issue.folder
                      return (
                        <Item as="li" variant="muted">
                          <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                            <strong>{issue.title || issue.folder || issue.path || t("settings.health.issue")}</strong>
                            <span class="text-[0.78em] text-muted-foreground">
                              {issue.detail}
                              {issue.size ? ` · ${formatBytes(issue.size)}` : ""}
                            </span>
                          </div>
                          {issue.kind === "orphan-library" && folder && (
                            <div class="flex flex-none flex-wrap gap-1.5">
                              <Button
                                variant="outline"
                                size="sm"
                                onClick={() => m.removeLibrary(folder)}
                                disabled={m.busy()}
                              >
                                {t("settings.health.removeLibrary")}
                              </Button>
                            </div>
                          )}
                        </Item>
                      )
                    }}
                  </For>
                </ul>
              </div>
            )
          })}
        <CardStatusLine status={m.statuses.health} />
      </CardContent>
    </Card>
  )
}
