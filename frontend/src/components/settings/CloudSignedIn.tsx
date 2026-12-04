import { Switch as ControlSwitch, For, Match, Show } from "solid-js"
import { Button } from "@/components/ui/button"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Item } from "@/components/ui/item"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { richText, useCount, useI18n } from "../../i18n"
import { StatusAlert } from "../StatusAlert"
import { ToneBadge } from "../ToneBadge"
import { CloudBackupPreview } from "./CloudBackupPreview"
import { useSettings } from "./context"
import { formatDate } from "./shared"

const cloudHistoryLimitOptions = [5, 10, 25, 50, 100].map((limit) => ({
  value: String(limit),
  label: String(limit),
}))

export function CloudSignedIn() {
  const { t } = useI18n()
  const m = useSettings()

  return (
    <>
      <Item variant="muted">
        <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
          <strong>{t("settings.cloud.signedInAs", { login: m.cloud()?.login || "GitHub" })}</strong>
          <span class="text-[0.78em] text-muted-foreground">{t("settings.cloud.tokenStored")}</span>
        </div>
        <div class="flex flex-none flex-wrap gap-1.5">
          <Button variant="outline" size="sm" onClick={m.openGitHubAppAccessPage}>
            {t("settings.cloud.manageAccess")}
          </Button>
          <Button variant="outline" size="sm" onClick={m.signOutGitHub} disabled={m.cloudBusy()}>
            {t("settings.cloud.signOut")}
          </Button>
        </div>
      </Item>

      <form class="mt-1 mb-0.5 flex items-end gap-2" onSubmit={m.saveCloudRepo}>
        <Field class="max-w-[300px] flex-1">
          <FieldLabel for="cloud-repo">{t("settings.cloud.repoLabel")}</FieldLabel>
          <Input
            id="cloud-repo"
            type="text"
            value={m.cloudRepo()}
            onValueChange={(value) => m.setCloudRepo(value)}
            placeholder={t("settings.cloud.repoPlaceholder")}
            maxlength={201}
          />
        </Field>
        <Button type="submit" variant="outline" disabled={m.cloudBusy()}>
          {t("settings.cloud.saveRepository")}
        </Button>
      </form>
      <p class="text-[0.78em] text-muted-foreground">{t("settings.cloud.repoHint")}</p>

      <div class="flex flex-none flex-wrap gap-1.5">
        <Button onClick={m.backupToCloud} disabled={m.cloudBusy() || !m.cloud()?.repo}>
          {m.cloudBusy() ? t("common.working") : t("settings.cloud.backUpNow")}
        </Button>
        <Button variant="outline" onClick={m.restoreFromCloud} disabled={m.cloudBusy() || !m.cloud()?.repo}>
          {t("settings.cloud.restore")}
        </Button>
        <Button
          variant="outline"
          onClick={() => m.restoreAddonsFromCloud()}
          disabled={m.cloudBusy() || !m.cloud()?.repo || !m.props.character || m.props.gameRunning}
          title={m.props.gameRunning ? t("common.closeGameToRestoreAddons") : undefined}
        >
          {m.restoreAddonsLabel()}
        </Button>
      </div>
      <p class="text-[0.78em] text-muted-foreground">
        {richText(t("settings.cloud.backingUpHint"), {
          default: (children) => <strong>{children}</strong>,
        })}
        {!m.props.character ? ` ${t("settings.cloud.selectCharacterHint")}` : ""}
      </p>

      <div class="flex items-center justify-between gap-3">
        <p class="m-0 text-[0.78em] text-muted-foreground">
          {m.cloud()?.lastBackup
            ? t("settings.cloud.lastBackup", { date: formatDate(m.cloud()?.lastBackup ?? "") })
            : t("settings.cloud.noBackup")}
        </p>
        <Button
          variant="outline"
          size="sm"
          onClick={() => void m.toggleCloudHistory()}
          disabled={m.cloudBusy() || !m.cloud()?.repo}
        >
          {m.cloudHistoryOpen() ? t("settings.cloud.hideHistory") : t("settings.cloud.backupHistory")}
        </Button>
      </div>

      <Show when={m.cloudHistoryOpen()}>
        <CloudHistorySection />
      </Show>
    </>
  )
}

export function CloudHistorySection() {
  const { t } = useI18n()
  const countNoun = useCount()
  const m = useSettings()
  const historyLimitDisabled = () => !m.autoBackup() || m.savingAutoBackup()

  return (
    <div class="flex flex-col gap-1.5">
      <div class="flex items-center justify-between gap-3">
        <span class="text-[0.78em] text-muted-foreground">
          {t("settings.cloud.showingNewest", {
            revisions: countNoun("revision", m.autoBackup()?.historyLimit ?? 10),
          })}
        </span>
        <div class="flex flex-none flex-wrap gap-1.5">
          <span class="flex items-center gap-1.5 text-[0.78em] text-muted-foreground whitespace-nowrap">
            {t("settings.cloud.show")}
            <Select
              value={`${m.autoBackup()?.historyLimit ?? 10}`}
              onValueChange={(value) => {
                if (value != null) void m.setCloudHistoryLimit(Number(value))
              }}
              items={cloudHistoryLimitOptions}
              disabled={historyLimitDisabled()}
            >
              <SelectTrigger
                class="w-[68px]"
                size="sm"
                aria-label={t("settings.cloud.historyLimit")}
                disabled={historyLimitDisabled()}
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <For each={cloudHistoryLimitOptions}>
                  {(option) => <SelectItem value={option.value}>{option.label}</SelectItem>}
                </For>
              </SelectContent>
            </Select>
            {t("settings.cloud.newest")}
          </span>
          <Button
            variant="outline"
            size="sm"
            onClick={() => void m.refreshCloudHistory()}
            disabled={m.cloudHistoryLoading()}
          >
            {t("common.refresh")}
          </Button>
        </div>
      </div>
      <ControlSwitch>
        <Match when={m.cloudHistoryError()}>
          <StatusAlert
            message={m.cloudHistoryError()}
            error
            onCopy={() => m.copyCloudText(m.cloudHistoryError(), t("common.labels.message"))}
          />
        </Match>
        <Match when={m.cloudHistoryLoading()}>
          <p class="text-[0.85em] text-muted-foreground">{t("settings.cloud.loadingHistory")}</p>
        </Match>
        <Match when={m.cloudHistory().length === 0}>
          <p class="text-[0.85em] text-muted-foreground">{t("settings.cloud.noHistory")}</p>
        </Match>
        <Match when={m.cloudHistory().length > 0}>
          <ul class="m-0 flex max-h-[300px] list-none flex-col gap-1.5 overflow-y-auto p-0 pr-0.5">
            <For each={m.cloudHistory()}>
              {(revision) => (
                <Item as="li" variant="muted">
                  <div class="flex min-w-0 flex-1 flex-col gap-px [&_strong]:[overflow-wrap:anywhere]">
                    <strong>
                      {revision.message || t("settings.cloud.cureBackup")}
                      {revision.current ? (
                        <ToneBadge tone="accent" class="ml-1.5">
                          {t("settings.cloud.latest")}
                        </ToneBadge>
                      ) : null}
                    </strong>
                    <span class="text-[0.78em] text-muted-foreground">
                      {formatDate(revision.createdAt)}
                      {revision.author ? ` · ${revision.author}` : ""} ·{" "}
                      <code class="font-mono [font-size:inherit]">{shortRevision(revision.sha)}</code>
                    </span>
                  </div>
                  <div class="flex flex-none flex-wrap gap-1.5">
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.viewCloudRevision(revision)}
                      disabled={m.cloudPreviewBusy()}
                      aria-expanded={m.cloudPreviewSHA() === revision.sha ? "true" : "false"}
                    >
                      {m.cloudPreviewSHA() === revision.sha ? t("common.hide") : t("common.view")}
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.restoreFromCloudRevision(revision)}
                      disabled={m.cloudBusy()}
                    >
                      {t("common.restore")}
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => m.restoreAddonsFromCloud(revision)}
                      disabled={m.cloudBusy() || !m.props.character || m.props.gameRunning}
                      title={m.props.gameRunning ? t("common.closeGameToRestoreAddons") : undefined}
                    >
                      {t("settings.cloud.addons")}
                    </Button>
                  </div>
                </Item>
              )}
            </For>
          </ul>
        </Match>
      </ControlSwitch>

      <Show when={m.cloudPreviewSHA()}>
        <CloudBackupPreview />
      </Show>
    </div>
  )
}

function shortRevision(sha: string): string {
  return sha.slice(0, 7)
}
