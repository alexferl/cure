import { Download, RotateCw } from "@lucide/solid"
import { Show } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatBytes, formatDate } from "./shared"

// ApplicationCard collects the app-level preferences. The version row carries
// Cure's own release state, since that is where the version already appears.
export function ApplicationCard() {
  const { t } = useI18n()
  const m = useSettings()

  function versionLine(): string {
    if (m.props.version === "dev") return t("settings.application.versionDev")
    return t("settings.application.versionValue", { version: m.props.version })
  }

  // The Dock is a macOS concept. Windows has no Dock, and its tray icon is the
  // only way back to a closed window, so the row would be meaningless there.
  const isMac = () => (m.props.settings?.platform ?? "darwin") === "darwin"
  const menuBarLabel = () => (isMac() ? t("settings.application.showMenuBar") : t("settings.application.showTray"))
  const menuBarHint = () =>
    isMac() ? t("settings.application.showMenuBarHint") : t("settings.application.showTrayHint")
  function launchAtLoginHint(): string {
    if (!m.launchAtLoginSupported()) return t("settings.application.launchAtLoginOff")
    return isMac() ? t("settings.application.launchAtLoginOn") : t("settings.application.launchAtLoginOnTray")
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.application.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.application.description")}</CardDescription>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        <Item variant="muted">
          <Switch
            checked={m.launchAtLogin()}
            onCheckedChange={m.toggleLaunchAtLogin}
            aria-label={t("settings.application.launchAtLogin")}
            disabled={!m.launchAtLoginSupported() || m.launchAtLoginLoading()}
            title={m.launchAtLoginSupported() ? undefined : t("settings.application.launchAtLoginOff")}
          />
          <ItemContent>
            <ItemTitle>{t("settings.application.launchAtLogin")}</ItemTitle>
            <ItemDescription>{launchAtLoginHint()}</ItemDescription>
          </ItemContent>
        </Item>

        <Item variant="muted">
          <Switch
            checked={m.showMenuBarIcon()}
            onCheckedChange={m.toggleShowMenuBarIcon}
            aria-label={menuBarLabel()}
            disabled={!m.props.settings || m.savingSettings()}
          />
          <ItemContent>
            <ItemTitle>{menuBarLabel()}</ItemTitle>
            <ItemDescription>{menuBarHint()}</ItemDescription>
          </ItemContent>
        </Item>

        <Show when={isMac()}>
          <Item variant="muted">
            <Switch
              checked={m.showDockIcon()}
              onCheckedChange={m.toggleShowDockIcon}
              aria-label={t("settings.application.keepDock")}
              disabled={!m.props.settings || m.savingSettings()}
            />
            <ItemContent>
              <ItemTitle>{t("settings.application.keepDock")}</ItemTitle>
              <ItemDescription>{t("settings.application.keepDockHint")}</ItemDescription>
            </ItemContent>
          </Item>
        </Show>

        <Item variant={m.appUpdateAvailable() ? "outline" : "muted"}>
          <ItemContent>
            <ItemTitle>{versionLine()}</ItemTitle>
            <ItemDescription>{updateLine(m, t)}</ItemDescription>
          </ItemContent>
          <div class="flex flex-none flex-wrap gap-1.5">
            <Button
              variant="outline"
              onClick={m.checkAppUpdate}
              disabled={m.checkingAppUpdate() || m.installingAppUpdate()}
            >
              <RotateCw
                class={m.checkingAppUpdate() ? "flex-none animate-spin" : "flex-none"}
                size={15}
                aria-hidden="true"
              />
              {t("settings.cure.checkNow")}
            </Button>
            <Show when={m.appUpdateAvailable()}>
              <Button onClick={m.installAppUpdate} disabled={m.checkingAppUpdate() || m.installingAppUpdate()}>
                <Download class="flex-none" size={15} aria-hidden="true" />
                {t("settings.cure.install", { version: m.appUpdate()?.latestVersion ?? "" })}
              </Button>
            </Show>
          </div>
        </Item>

        <Show when={m.appUpdateAvailable()}>
          <ReleaseNotes />
        </Show>
        <CardStatusLine status={m.statuses.application} />
      </CardContent>
    </Card>
  )
}

function updateLine(m: ReturnType<typeof useSettings>, t: ReturnType<typeof useI18n>["t"]): string {
  if (m.installingAppUpdate()) return t("settings.cure.downloading")
  if (m.appUpdateAvailable()) {
    return t("settings.cure.available", {
      current: m.props.version,
      latest: m.appUpdate()?.latestVersion ?? "",
    })
  }
  if (m.appUpdate()?.latestVersion && m.appUpdate()?.checkedAt) {
    return t("settings.cure.upToDate", { version: m.props.version })
  }
  return t("settings.cure.versionCurrent", { version: m.props.version })
}

// ReleaseNotes shows the newest release's changelog, which comes from the
// GitHub release notes and therefore from CHANGELOG.md.
function ReleaseNotes() {
  const { t } = useI18n()
  const m = useSettings()
  const update = () => m.appUpdate()

  return (
    <div class="flex flex-col gap-1.5 rounded-[10px] border border-[var(--glass-hairline)] px-3 py-2.5">
      <div class="flex flex-wrap items-baseline justify-between gap-2">
        <strong class="text-sm">{update()?.latestName || `Cure ${update()?.latestVersion ?? ""}`}</strong>
        <span class="flex flex-wrap items-center gap-2 text-[0.78em] text-muted-foreground">
          <Show when={update()?.publishedAt}>
            <span>{t("settings.cure.released", { date: formatDate(update()?.publishedAt ?? "") })}</span>
          </Show>
          <Show when={update()?.downloadSize}>
            <span>{t("settings.cure.downloadSize", { size: formatBytes(update()?.downloadSize ?? 0) })}</span>
          </Show>
          <Show when={update()?.latestUrl}>
            <Button variant="ghost" size="xs" onClick={() => void m.openRelease(update()?.latestUrl ?? "")}>
              {t("settings.cure.openRelease")}
            </Button>
          </Show>
        </span>
      </div>
      <h4 class="m-0 text-[0.82em] font-semibold tracking-[0.02em] text-muted-foreground">
        {t("settings.cure.changelog")}
      </h4>
      <div class="max-h-[260px] overflow-y-auto whitespace-pre-wrap text-[0.82em] leading-relaxed text-muted-foreground [overflow-wrap:anywhere]">
        {update()?.notes || t("settings.cure.noChangelog")}
      </div>
    </div>
  )
}
