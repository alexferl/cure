import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { ProjectDetails, Release, SearchResult } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { useI18n } from "../../i18n"
import { ToneBadge } from "../ToneBadge"
import { resultKey, showVersions, sourceLabel } from "./helpers"
import { ResultDetails } from "./ResultDetails"
import { ResultVersions } from "./ResultVersions"

export type BrowseResultProps = {
  result: SearchResult
  flavor: string
  disabled: boolean
  installing: string
  installed: boolean
  isInstalled: (item: { source: string; slug: string }) => boolean
  detailsOpen: boolean
  versionsOpen: boolean
  details: ProjectDetails | null
  loadingDetails: boolean
  loadingSimilar: boolean
  similar: SearchResult[]
  loadingVersions: boolean
  versions: Release[]
  onInstall: () => void
  onToggleDetails: () => void
  onToggleVersions: () => void
  onDiscoverSimilar: (result: SearchResult) => void
  onInstallFile: (file: Release) => void
}

export function BrowseResultCard(props: BrowseResultProps) {
  const { t } = useI18n()
  const busy = () => props.installing !== ""

  return (
    <li>
      <Card
        size="sm"
        class="transition-[transform,box-shadow] duration-150 hover:-translate-y-px hover:shadow-[var(--glass-shadow-lg)]"
      >
        <CardHeader>
          <CardTitle>
            <span class="flex flex-wrap items-center gap-2">
              <strong class="text-[0.95rem] font-semibold tracking-[-0.01em]">{props.result.name}</strong>
              <ToneBadge>{sourceLabel(props.result.source)}</ToneBadge>
              {props.installed && <ToneBadge tone="accent">{t("browse.installed")}</ToneBadge>}
            </span>
          </CardTitle>
          <CardDescription>{props.result.summary}</CardDescription>
          <CardAction>
            <div class="flex flex-wrap justify-end gap-1.5">
              <Button onClick={props.onInstall} disabled={busy() || props.disabled}>
                {props.installing === resultKey(props.result) ? t("browse.installing") : t("browse.install")}
              </Button>
              {props.result.source !== "github" && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={props.onToggleDetails}
                  disabled={busy()}
                  aria-expanded={props.detailsOpen ? "true" : "false"}
                >
                  {props.detailsOpen ? t("browse.hideDetails") : t("browse.details")}
                </Button>
              )}
              {showVersions(props.result.source) && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={props.onToggleVersions}
                  disabled={busy()}
                  aria-expanded={props.versionsOpen ? "true" : "false"}
                >
                  {props.versionsOpen ? t("browse.hideVersions") : t("browse.versions")}
                </Button>
              )}
              {props.result.url && (
                <Button variant="outline" size="sm" onClick={() => AppService.OpenProject(props.result.url)}>
                  {t("browse.open")}
                </Button>
              )}
            </div>
          </CardAction>
        </CardHeader>
        <CardContent class="flex flex-col gap-3">
          <p class="text-[0.78em] text-muted-foreground">
            {props.result.author}
            {props.result.downloads ? ` · ${props.result.downloads.toLocaleString()} ★` : ""}
          </p>

          {props.detailsOpen && (
            <ResultDetails
              result={props.result}
              details={props.details}
              loadingDetails={props.loadingDetails}
              loadingSimilar={props.loadingSimilar}
              similar={props.similar}
              isInstalled={props.isInstalled}
              onDiscoverSimilar={props.onDiscoverSimilar}
            />
          )}

          {props.versionsOpen && (
            <ResultVersions
              result={props.result}
              flavor={props.flavor}
              versions={props.versions}
              loadingVersions={props.loadingVersions}
              installing={props.installing}
              disabled={props.disabled}
              onInstallFile={props.onInstallFile}
            />
          )}
        </CardContent>
      </Card>
    </li>
  )
}
