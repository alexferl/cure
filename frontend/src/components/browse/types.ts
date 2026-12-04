import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"

export type Props = {
  disabled: boolean
  flavor: string
  addons: AddonView[]
  onInstalled: (queued: boolean) => void | Promise<void>
}
