import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"

export type Props = {
  addons: AddonView[]
  selected: AddonView | null
  hasInstall: boolean
  character: Character | null
  updates: Record<string, UpdateInfo>
  checking: boolean
  updating: string
  updatingAll: boolean
  batchUpdating: boolean
  checked: Set<string>
  onCheck: (folder: string, checked: boolean) => void
  onSelect: (addon: AddonView) => void
  onToggle: (addon: AddonView) => void
  onUpdate: (addon: AddonView) => void
  onUpdateAll: () => void
  onUpdateSelected: () => void
  onEnableSelected: () => void
  onDisableSelected: () => void
  locked?: boolean
}

export type SortKey = "name" | "name-desc" | "updates"
export type FilterKey = "all" | "updates" | "outdated" | "disabled"

export const filters: {
  key: FilterKey
  label: "addons.filterAll" | "addons.filterUpdates" | "addons.filterOutdated" | "addons.filterDisabled"
}[] = [
  { key: "all", label: "addons.filterAll" },
  { key: "updates", label: "addons.filterUpdates" },
  { key: "outdated", label: "addons.filterOutdated" },
  { key: "disabled", label: "addons.filterDisabled" },
]
