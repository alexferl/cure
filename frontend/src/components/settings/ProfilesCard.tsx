import { For } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Item } from "@/components/ui/item"
import { useCount, useI18n } from "../../i18n"
import { CardStatusLine } from "./CardStatusLine"
import { useSettings } from "./context"
import { formatDate } from "./shared"

export function ProfilesCard() {
  const { t } = useI18n()
  const countNoun = useCount()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.profiles.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.profiles.description")}</CardDescription>
        <CardAction>
          <Button variant="outline" onClick={m.importProfile} disabled={m.busy()}>
            {t("settings.profiles.import")}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        <form class="mt-1 mb-0.5 flex items-end gap-2" onSubmit={m.saveProfile}>
          <Field class="max-w-[300px] flex-1">
            <FieldLabel for="profile-name">{t("settings.profiles.nameLabel")}</FieldLabel>
            <Input
              id="profile-name"
              type="text"
              value={m.profileName()}
              onValueChange={(value) => m.setProfileName(value)}
              placeholder={t("settings.profiles.namePlaceholder")}
              maxlength={64}
            />
          </Field>
          <Button type="submit" disabled={m.busy() || !m.props.character || !m.props.install?.detected}>
            {t("settings.profiles.save")}
          </Button>
        </form>
        {!m.props.character && m.props.install?.detected && (
          <p class="text-[0.78em] text-muted-foreground">{t("settings.profiles.chooseCharacter")}</p>
        )}

        {m.profiles().length === 0 ? (
          <p class="text-[0.85em] text-muted-foreground">{t("settings.profiles.empty")}</p>
        ) : (
          <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
            <For each={m.profiles()}>
              {(profile) => (
                <Item as="li" variant="muted">
                  <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                    <strong>{profile.name}</strong>
                    <span class="text-[0.78em] text-muted-foreground">
                      {t("settings.profiles.meta", {
                        addons: countNoun("addon", profile.addons),
                        date: formatDate(profile.createdAt),
                      })}
                    </span>
                  </div>
                  <div class="flex flex-none flex-wrap gap-1.5">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.applyProfile(profile.name)}
                      disabled={m.busy() || m.props.gameRunning || !m.props.character}
                      title={m.props.gameRunning ? t("common.closeGameToApply") : undefined}
                    >
                      {t("settings.profiles.apply")}
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.exportProfile(profile.name)}
                      disabled={m.busy()}
                    >
                      {t("settings.profiles.export")}
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.deleteProfile(profile.name)}
                      disabled={m.busy()}
                    >
                      {t("settings.profiles.delete")}
                    </Button>
                  </div>
                </Item>
              )}
            </For>
          </ul>
        )}
        <CardStatusLine status={m.statuses.profiles} />
      </CardContent>
    </Card>
  )
}
