import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"

export type Props = {
  addon: AddonView | null
  character: Character | null
  update: UpdateInfo | null
  updating: boolean
  onClose: () => void
  onToggle: (addon: AddonView) => void
  onUpdate: (addon: AddonView) => void
  onRemove: (addon: AddonView) => void
  onChannel: (addon: AddonView, channel: string) => void
  onPolicy: (addon: AddonView, policy: string) => void
  locked?: boolean
}
