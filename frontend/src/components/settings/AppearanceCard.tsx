import { For } from "solid-js"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "../../i18n"
import { applyTheme, type Theme, theme, themes } from "../../theme"

export function AppearanceCard() {
  const { t } = useI18n()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.appearance.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.appearance.description")}</CardDescription>
      </CardHeader>
      <CardContent>
        <ToggleGroup
          value={[theme()]}
          onValueChange={(values) => {
            const next = values[0] as Theme | undefined
            if (next) applyTheme(next)
          }}
          size="sm"
          deselectable={false}
          aria-label={t("settings.appearance.theme")}
          class="segmented mt-1 w-full max-w-[320px]"
        >
          <For each={themes}>
            {(value) => (
              <ToggleGroupItem value={value} class="flex-1 capitalize">
                {value}
              </ToggleGroupItem>
            )}
          </For>
        </ToggleGroup>
      </CardContent>
    </Card>
  )
}
