import { Switch as ControlSwitch, Match, Show } from "solid-js"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Item } from "@/components/ui/item"
import { useI18n } from "../../i18n"
import { StatusAlert } from "../StatusAlert"
import { CloudSignedIn } from "./CloudSignedIn"
import { useSettings } from "./context"

export function CloudCard() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("settings.cloud.title")}</CardTitle>
        <CardDescription class="max-w-[560px]">{t("settings.cloud.description")}</CardDescription>
        {m.cloud()?.repo && (
          <CardAction>
            <Button variant="outline" onClick={m.openCloudRepoPage}>
              {t("settings.cloud.openRepository")}
            </Button>
          </CardAction>
        )}
      </CardHeader>
      <CardContent class="flex flex-col gap-2">
        <ControlSwitch>
          <Match when={m.cloud() === null}>
            <p class="text-[0.85em] text-muted-foreground">{t("settings.cloud.loading")}</p>
          </Match>
          <Match when={m.cloud()?.available === false}>
            <p class="text-[0.85em] text-muted-foreground">{t("settings.cloud.unavailable")}</p>
          </Match>
          <Match when={m.cloud()?.signedIn === false && m.cloud()?.browserSignIn}>
            <CloudDeviceSignIn />
            <p class="text-[0.78em] text-muted-foreground">{t("settings.cloud.keychainHint")}</p>
          </Match>
          <Match when={m.cloud()?.signedIn === false}>
            <CloudTokenForm />
          </Match>
          <Match when={m.cloud()?.signedIn}>
            <CloudSignedIn />
          </Match>
        </ControlSwitch>

        {m.cloudStatus() && (
          <StatusAlert
            message={m.cloudStatus()}
            error={m.cloudStatusError()}
            tone={m.cloudStatusTone()}
            class="mt-2.5"
            onCopy={
              m.cloudStatusError() ? () => m.copyCloudText(m.cloudStatus(), t("common.labels.message")) : undefined
            }
          />
        )}
      </CardContent>
    </Card>
  )
}

export function CloudDeviceSignIn() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <Show
      when={m.deviceSignIn()}
      fallback={
        <div class="flex flex-none flex-wrap gap-1.5">
          <Button onClick={m.startDeviceSignIn} disabled={m.cloudBusy()}>
            {m.cloudBusy() ? t("settings.cloud.starting") : t("settings.cloud.signIn")}
          </Button>
        </div>
      }
    >
      {(signIn) => (
        <Item variant="muted">
          <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
            <strong>
              {t("settings.cloud.enterCode")}{" "}
              <code class="rounded bg-white/[0.08] px-1.5 py-px font-mono select-all">{signIn().userCode}</code>
            </strong>
            <span class="text-[0.78em] text-muted-foreground">{t("settings.cloud.approveHint")}</span>
          </div>
          <div class="flex flex-none flex-wrap gap-1.5">
            <Button
              variant="outline"
              size="sm"
              onClick={() => m.copyCloudText(signIn().userCode ?? "", t("common.labels.code"))}
            >
              {t("settings.cloud.copyCode")}
            </Button>
            <Button variant="outline" size="sm" onClick={m.openDevicePage}>
              {t("settings.cloud.openGitHub")}
            </Button>
            <Button variant="outline" size="sm" onClick={m.cancelDeviceSignIn}>
              {t("common.cancel")}
            </Button>
          </div>
        </Item>
      )}
    </Show>
  )
}

export function CloudTokenForm() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <>
      <p class="text-[0.78em] text-muted-foreground">{t("settings.cloud.tokenFallback")}</p>
      <form class="mt-1 mb-0.5 flex items-end gap-2" onSubmit={m.signInGitHub}>
        <Field class="max-w-[300px] flex-1">
          <FieldLabel for="cloud-token">{t("settings.cloud.tokenPlaceholder")}</FieldLabel>
          <Input
            id="cloud-token"
            type="password"
            value={m.cloudToken()}
            onValueChange={(value) => m.setCloudToken(value)}
            placeholder={t("settings.cloud.tokenPlaceholder")}
            autocomplete="off"
            maxlength={4096}
          />
        </Field>
        <Button type="submit" disabled={m.cloudBusy() || !m.cloudToken().trim()}>
          {t("settings.cloud.signInLabel")}
        </Button>
      </form>
      <p class="text-[0.78em] text-muted-foreground">{t("settings.cloud.tokenStored")}</p>
      <div class="flex flex-none flex-wrap gap-1.5">
        <Button variant="outline" size="sm" onClick={m.openGitHubTokenPage}>
          {t("settings.cloud.createToken")}
        </Button>
      </div>
    </>
  )
}
