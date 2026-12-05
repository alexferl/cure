import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Item, ItemContent, ItemDescription, ItemTitle } from "@/components/ui/item"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "../../i18n"
import { useSettings } from "./context"

export function ApplicationCard() {
  const { t } = useI18n()
  const m = useSettings()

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
            <ItemDescription>
              {m.launchAtLoginSupported()
                ? t("settings.application.launchAtLoginOn")
                : t("settings.application.launchAtLoginOff")}
            </ItemDescription>
          </ItemContent>
        </Item>

        <Item variant="muted">
          <Switch
            checked={m.showMenuBarIcon()}
            onCheckedChange={m.toggleShowMenuBarIcon}
            aria-label={t("settings.application.showMenuBar")}
            disabled={!m.props.settings || m.savingSettings()}
          />
          <ItemContent>
            <ItemTitle>{t("settings.application.showMenuBar")}</ItemTitle>
            <ItemDescription>{t("settings.application.showMenuBarHint")}</ItemDescription>
          </ItemContent>
        </Item>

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

        <Item variant="muted">
          <ItemContent>
            <ItemTitle>{t("settings.application.version")}</ItemTitle>
            <ItemDescription>
              {m.props.version
                ? t("settings.application.versionValue", { version: m.props.version })
                : t("settings.application.versionDev")}
            </ItemDescription>
          </ItemContent>
        </Item>
      </CardContent>
    </Card>
  )
}
