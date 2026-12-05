import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"

export function PacksCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.packs.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.packs.description")}</CardDescription>
        <CardAction>
          <Button
            variant="outline"
            onClick={m.importPackFile}
            disabled={m.busy() || m.props.gameRunning || !m.props.character || !m.props.install?.detected}
            title={m.props.gameRunning ? t("common.closeGameToImportPack") : undefined}
          >
            {t("settings.packs.importFile")}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        <form
          class="mt-1 mb-0.5 flex items-end gap-2"
          onSubmit={(event) => {
            event.preventDefault()
            void m.exportPack()
          }}
        >
          <Field class="max-w-[300px] flex-1">
            <FieldLabel for="pack-name">{t("settings.packs.nameLabel")}</FieldLabel>
            <Input
              id="pack-name"
              type="text"
              value={m.packName()}
              onValueChange={(value) => m.setPackName(value)}
              placeholder={t("settings.packs.namePlaceholder")}
              maxlength={64}
            />
          </Field>
          <Button
            type="submit"
            variant="outline"
            disabled={m.busy() || !m.props.character || !m.props.install?.detected}
          >
            {t("settings.packs.exportFile")}
          </Button>
          <Button
            type="button"
            onClick={m.exportPackCode}
            disabled={m.busy() || !m.props.character || !m.props.install?.detected}
          >
            {t("settings.packs.exportCode")}
          </Button>
        </form>
        {!m.props.character && m.props.install?.detected && (
          <p class="text-[0.78em] text-muted-foreground">{t("settings.packs.chooseCharacter")}</p>
        )}

        {m.packCode() && (
          <div class="my-0.5 flex flex-col gap-1.5">
            <Field>
              <FieldLabel for="pack-code">{t("settings.packs.codeLabel")}</FieldLabel>
              <Textarea
                id="pack-code"
                readonly
                rows={3}
                value={m.packCode()}
                class="font-mono text-xs md:text-xs"
                onFocus={(event) => event.currentTarget.select()}
              />
            </Field>
            <div class="flex flex-none flex-wrap gap-1.5">
              <Button variant="outline" size="sm" onClick={m.copyPackCode}>
                {t("settings.packs.copyCode")}
              </Button>
              <Button variant="outline" size="sm" onClick={() => m.setPackCode("")}>
                {t("settings.packs.clear")}
              </Button>
            </div>
          </div>
        )}

        <div class="my-0.5 flex items-end gap-2">
          <Field class="flex-1">
            <FieldLabel for="pack-import-code">{t("settings.packs.importLabel")}</FieldLabel>
            <Textarea
              id="pack-import-code"
              rows={2}
              value={m.importCode()}
              onInput={(event) => m.setImportCode(event.currentTarget.value)}
              placeholder={t("settings.packs.importPlaceholder")}
              class="font-mono text-xs md:text-xs"
            />
          </Field>
          <Button
            variant="outline"
            onClick={m.importPackCode}
            disabled={m.busy() || m.props.gameRunning || !m.props.character || !m.importCode().trim()}
            title={m.props.gameRunning ? t("common.closeGameToImportPack") : undefined}
          >
            {t("settings.packs.importCode")}
          </Button>
        </div>
        <CardStatusLine status={m.statuses.packs} />
      </CardContent>
    </Card>
  )
}
