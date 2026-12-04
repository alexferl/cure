import { LoaderCircle } from "@lucide/solid"
import { For } from "solid-js"

import type { Release, SearchResult } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { Button } from "@/components/ui/button"
import { Item } from "@/components/ui/item"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"
import { channelTone, resultKey, versionMeta } from "./helpers"

export function ResultVersions(props: {
  result: SearchResult
  flavor: string
  versions: Release[]
  loadingVersions: boolean
  installing: string
  disabled: boolean
  onInstallFile: (file: Release) => void
}) {
  const { t } = useI18n()

  return (
    <div class="border-t pt-2">
      {props.loadingVersions && (
        <p class="flex items-center gap-1.5 text-[0.78em] text-muted-foreground">
          <LoaderCircle class="flex-none animate-spin" size={12} aria-hidden="true" />
          {t("browse.loadingVersions")}
        </p>
      )}
      {!props.loadingVersions && props.versions.length === 0 && (
        <p class="text-[0.78em] text-muted-foreground">
          {t("browse.noReleases", { flavor: props.flavor || t("common.thisGameFlavor") })}
        </p>
      )}
      {!props.loadingVersions && props.versions.length > 0 && (
        <ul class="m-0 flex max-h-[230px] list-none flex-col gap-0.5 overflow-y-auto p-0">
          <For each={props.versions}>
            {(file) => (
              <Item as="li" size="xs" class="px-1.5 py-1">
                <span class="min-w-0 flex-1 text-[0.86em] [overflow-wrap:anywhere]">
                  {file.display || file.version || file.name}
                </span>
                <ToneBadge tone={channelTone(file)}>{file.channel}</ToneBadge>
                <span class="flex-none text-[0.78em] text-muted-foreground whitespace-nowrap">{versionMeta(file)}</span>
                <Button
                  variant="outline"
                  size="xs"
                  class="flex-none"
                  onClick={() => props.onInstallFile(file)}
                  disabled={props.installing !== "" || props.disabled}
                  aria-label={t("browse.installVersionLabel", { name: file.display || file.version })}
                >
                  {props.installing === `${resultKey(props.result)}:${file.id}`
                    ? t("browse.installing")
                    : t("browse.install")}
                </Button>
              </Item>
            )}
          </For>
        </ul>
      )}
    </div>
  )
}
