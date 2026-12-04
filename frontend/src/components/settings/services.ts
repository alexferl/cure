import type { PendingConfirmation, Props } from "./types"

export type SettingsServices = {
  props: Props
  setStatus: (message: string, isError?: boolean, tone?: "info" | "success") => void
  setBusy: (busy: boolean) => void
  askConfirmation: (confirmation: PendingConfirmation) => void
  refreshLists: () => Promise<void>
}
