import { CircleAlert, CircleCheck, Info, X } from "@lucide/solid"
import { createEffect, createSignal, Match, onCleanup, Switch } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { useI18n } from "../i18n"

export type StatusTone = "info" | "success"

// Results clear themselves after a few seconds so a banner never lingers
// after the action that produced it. Errors stay until the player dismisses
// them or acts again.
const AUTO_DISMISS_MS = 6000

type Props = {
  message: string
  error?: boolean
  tone?: StatusTone
  class?: string
  onCopy?: () => void
  onDismiss?: () => void
}

function alertVariant(error: boolean | undefined, tone: StatusTone): "default" | "destructive" | "success" {
  if (error) return "destructive"
  if (tone === "success") return "success"
  return "default"
}

export function StatusAlert(props: Props) {
  const { t } = useI18n()
  const [copied, setCopied] = createSignal(false)
  let resetTimer: ReturnType<typeof setTimeout> | undefined

  onCleanup(() => {
    if (resetTimer) clearTimeout(resetTimer)
  })

  createEffect(
    () => [props.message, props.error, props.onDismiss] as const,
    ([message, isError, onDismiss]) => {
      if (!message || isError || !onDismiss) return
      const timer = setTimeout(onDismiss, AUTO_DISMISS_MS)
      return () => clearTimeout(timer)
    },
  )

  async function copy() {
    if (props.onCopy) {
      props.onCopy()
      return
    }
    try {
      await AppService.CopyToClipboard(props.message)
      setCopied(true)
      if (resetTimer) clearTimeout(resetTimer)
      resetTimer = setTimeout(() => setCopied(false), 1600)
    } catch {
      // Keep the original error visible if the clipboard is unavailable.
    }
  }

  const canCopy = () => props.onCopy !== undefined || props.error
  // The Alert variant reserves room for a single action; copying and
  // dismissing need two, so widen it or the message slides underneath.
  const twoActions = () => canCopy() && props.onDismiss !== undefined

  return (
    <Alert
      variant={alertVariant(props.error, props.tone ?? "info")}
      class={twoActions() ? `${props.class ?? ""} pr-26` : props.class}
      role="status"
      aria-live="polite"
      aria-atomic="true"
    >
      <Switch>
        <Match when={props.error}>
          <CircleAlert class="text-destructive" aria-hidden="true" />
        </Match>
        <Match when={props.tone === "success"}>
          <CircleCheck class="text-[var(--success)]" aria-hidden="true" />
        </Match>
        <Match when={!props.error && props.tone !== "success"}>
          <Info class="text-primary" aria-hidden="true" />
        </Match>
      </Switch>
      <AlertDescription class={props.error ? "text-destructive/90" : undefined}>{props.message}</AlertDescription>
      {(canCopy() || props.onDismiss) && (
        <AlertAction class="flex items-center gap-1">
          {canCopy() && (
            <Button variant="ghost" size="xs" onClick={copy} class="text-foreground">
              {copied() ? t("common.copiedShort") : t("common.copy")}
            </Button>
          )}
          {props.onDismiss && (
            <Button
              variant="ghost"
              size="icon-xs"
              onClick={props.onDismiss}
              aria-label={t("common.dismiss")}
              class="text-foreground"
            >
              <X aria-hidden="true" />
            </Button>
          )}
        </AlertAction>
      )}
    </Alert>
  )
}
