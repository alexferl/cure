import type { PendingConfirmation, Props } from "./types"

// SettingsServices carries what every settings hook needs but no hook owns:
// the page props, the shared busy flag, the confirmation dialog, and the list
// refresh. Results do not travel through here; each hook receives the setter
// of the card it drives and reports through that.
export type SettingsServices = {
  props: Props
  setBusy: (busy: boolean) => void
  askConfirmation: (confirmation: PendingConfirmation) => void
  refreshLists: () => Promise<void>
}
