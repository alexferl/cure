import { createSignal } from "solid-js"

export type StatusTone = "info" | "success"

// CardStatusSetter reports a result to the card that owns the control which
// produced it. Every settings card renders its own line, so a message is
// always shown next to the button that caused it.
export type CardStatusSetter = (message: string, isError?: boolean, tone?: StatusTone) => void

// CardStatus is one card's result line.
export type CardStatus = {
  message: () => string
  error: () => boolean
  tone: () => StatusTone
  set: CardStatusSetter
  clear: () => void
}

// createCardStatus returns a card-scoped result signal. Call it once per card
// in Settings and hand its setter to the hook that card drives.
export function createCardStatus(): CardStatus {
  const [message, setMessage] = createSignal("")
  const [error, setError] = createSignal(false)
  const [tone, setTone] = createSignal<StatusTone>("info")

  return {
    message,
    error,
    tone,
    set(next: string, isError = false, nextTone: StatusTone = "info") {
      setMessage(next)
      setError(isError)
      setTone(isError ? "info" : nextTone)
    },
    clear() {
      setMessage("")
      setError(false)
      setTone("info")
    },
  }
}

// CardIds names every settings card that can report a result, in the order the
// Settings page renders them.
export type CardId =
  | "application"
  | "updates"
  | "queued"
  | "profiles"
  | "backups"
  | "checkpoints"
  | "cloud"
  | "autoBackup"
  | "savedVariables"
  | "health"
  | "packs"

// Cards bundles one status per card so Settings can pass the right one to
// each hook and the right one to each card component.
export function createCards(): Record<CardId, CardStatus> {
  return {
    application: createCardStatus(),
    updates: createCardStatus(),
    queued: createCardStatus(),
    profiles: createCardStatus(),
    backups: createCardStatus(),
    checkpoints: createCardStatus(),
    cloud: createCardStatus(),
    autoBackup: createCardStatus(),
    savedVariables: createCardStatus(),
    health: createCardStatus(),
    packs: createCardStatus(),
  }
}
