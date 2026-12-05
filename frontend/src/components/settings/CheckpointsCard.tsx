import { For } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item } from "@/components/ui/item"
import { useCount, useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatBytes, formatDate } from "./shared"

export function CheckpointsCard() {
  const { t } = useI18n()
  const countNoun = useCount()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.checkpoints.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.checkpoints.description")}</CardDescription>
        <CardAction>
          <Button onClick={m.createCheckpoint} disabled={!m.props.install?.detected || m.busy()}>
            {m.busy() ? t("common.working") : t("settings.checkpoints.create")}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        {m.checkpoints().length === 0 ? (
          <p class="text-[0.85em] text-muted-foreground">{t("settings.checkpoints.empty")}</p>
        ) : (
          <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
            <For each={m.checkpoints()}>
              {(checkpoint) => (
                <Item as="li" variant="muted">
                  <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                    <strong>
                      {formatDate(checkpoint.createdAt)}
                      {checkpoint.auto ? t("settings.checkpoints.automatic") : ""}
                    </strong>
                    <span class="text-[0.78em] text-muted-foreground">
                      {t("settings.checkpoints.meta", {
                        flavor: checkpoint.flavorName || checkpoint.flavor,
                        addons: countNoun("addon", checkpoint.addons),
                        wtf: checkpoint.hasWtf
                          ? t("settings.checkpoints.wtfSize", { size: formatBytes(checkpoint.size) })
                          : t("settings.checkpoints.noWtf"),
                      })}
                    </span>
                  </div>
                  <div class="flex flex-none flex-wrap gap-1.5">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.restoreCheckpoint(checkpoint)}
                      disabled={m.busy() || m.props.gameRunning || !m.props.install?.detected}
                      title={m.props.gameRunning ? t("common.closeGameToRollBack") : undefined}
                    >
                      {t("settings.checkpoints.rollBack")}
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.deleteCheckpoint(checkpoint.id)}
                      disabled={m.busy()}
                    >
                      {t("settings.checkpoints.delete")}
                    </Button>
                  </div>
                </Item>
              )}
            </For>
          </ul>
        )}
        <CardStatusLine status={m.statuses.checkpoints} />
      </CardContent>
    </Card>
  )
}
