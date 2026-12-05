import { For, Show } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item } from "@/components/ui/item"
import { useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatDate } from "./shared"

export function QueuedCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.queued.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.queued.description")}</CardDescription>
        <CardAction>
          <div class="flex flex-none flex-wrap gap-1.5">
            <Button
              onClick={m.applyQueue}
              disabled={m.queued().length === 0 || m.busy() || m.props.gameRunning}
              title={m.props.gameRunning ? t("settings.queued.applyTitle") : undefined}
            >
              {t("settings.queued.applyNow")}
            </Button>
            <Button variant="outline" onClick={m.clearQueue} disabled={m.queued().length === 0 || m.busy()}>
              {t("settings.queued.clear")}
            </Button>
          </div>
        </CardAction>
      </CardHeader>
      <CardContent>
        <Show
          when={m.queued().length > 0}
          fallback={<p class="text-[0.85em] text-muted-foreground">{t("settings.queued.empty")}</p>}
        >
          <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
            <For each={m.queued()}>
              {(change) => (
                <Item as="li" variant="muted">
                  <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                    <strong>{change.description}</strong>
                    <span class="text-[0.78em] text-muted-foreground">
                      {formatDate(change.createdAt)}
                      {change.installName ? ` · ${change.installName}` : ""}
                    </span>
                  </div>
                  <div class="flex flex-none flex-wrap gap-1.5">
                    <Button variant="outline" size="sm" onClick={() => m.removeQueued(change.id)} disabled={m.busy()}>
                      {t("settings.queued.remove")}
                    </Button>
                  </div>
                </Item>
              )}
            </For>
          </ul>
        </Show>
        <CardStatusLine status={m.statuses.queued} />
      </CardContent>
    </Card>
  )
}
