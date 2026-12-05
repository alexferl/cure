import { For } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item } from "@/components/ui/item"
import { useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatBytes, formatDate } from "./shared"

export function BackupsCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.backups.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.backups.description")}</CardDescription>
        <CardAction>
          <Button onClick={m.createBackup} disabled={!m.props.install?.detected || m.busy()}>
            {m.busy() ? t("common.working") : t("settings.backups.create")}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        {m.backups().length === 0 ? (
          <p class="text-[0.85em] text-muted-foreground">{t("settings.backups.empty")}</p>
        ) : (
          <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
            <For each={m.backups()}>
              {(backup) => (
                <Item as="li" variant="muted">
                  <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                    <strong>{backup.name}</strong>
                    <span class="text-[0.78em] text-muted-foreground">
                      {formatDate(backup.createdAt)} · {formatBytes(backup.size)}
                    </span>
                  </div>
                  <div class="flex flex-none flex-wrap gap-1.5">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.restoreBackup(backup.name)}
                      disabled={m.busy() || m.props.gameRunning || !m.props.install?.detected}
                      title={m.props.gameRunning ? t("common.closeGameToRestore") : undefined}
                    >
                      {t("settings.backups.restore")}
                    </Button>
                    <Button variant="outline" size="sm" onClick={() => m.deleteBackup(backup.name)} disabled={m.busy()}>
                      {t("settings.backups.delete")}
                    </Button>
                  </div>
                </Item>
              )}
            </For>
          </ul>
        )}
        <CardStatusLine status={m.statuses.backups} />
      </CardContent>
    </Card>
  )
}
