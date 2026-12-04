import { CircleAlert, CircleCheck, Info } from "@lucide/solid"
import { createSignal, Match, onCleanup, Switch } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { useI18n } from "../i18n"

export type StatusTone = "info" | "success"

type Props = {
  message: string
  error?: boolean
  tone?: StatusTone
  class?: string
  onCopy?: () => void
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

  return (
    <Alert
      variant={alertVariant(props.error, props.tone ?? "info")}
      class={props.class}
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
      {canCopy() && (
        <AlertAction>
          <Button variant="ghost" size="xs" onClick={copy} class="text-foreground">
            {copied() ? t("common.copiedShort") : t("common.copy")}
          </Button>
        </AlertAction>
      )}
    </Alert>
  )
}
