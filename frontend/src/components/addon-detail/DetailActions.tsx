import type { AddonView } from "@/bindings/github.com/alexferl/cure/internal/app"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { UpdateInfo } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"
import { Button } from "@/components/ui/button"
import { useI18n } from "../../i18n"

export function DetailActions(props: {
  addon: () => AddonView
  character: Character | null
  update: UpdateInfo | null
  updating: boolean
  previewing: boolean
  hasPreview: boolean
  locked: boolean
  onToggle: () => void
  onUpdate: () => void
  onDelete: () => void
}) {
  const { t } = useI18n()
  const characterName = () => props.character?.displayName || props.character?.name || ""

  function toggleTitle(): string | undefined {
    if (!props.character) return t("detail.chooseCharacterToToggle")
    if (props.locked) return t("common.closeGameToChange")
    return undefined
  }

  function toggleLabel(): string {
    const name = characterName()
    if (!name) return props.addon().enabled ? t("detail.disable") : t("detail.enable")
    return props.addon().enabled
      ? t("detail.disableFor", { character: name })
      : t("detail.enableFor", { character: name })
  }

  return (
    <div class="mt-4.5 flex flex-wrap gap-2 border-t border-[var(--glass-hairline)] pt-3.5">
      {props.update?.available && !props.hasPreview && (
        <Button onClick={props.onUpdate} disabled={props.updating || props.previewing}>
          {props.updating ? t("detail.updating") : t("detail.updateTo", { version: props.update.latestVersion })}
        </Button>
      )}
      <Button
        variant="secondary"
        class="max-w-full whitespace-normal"
        onClick={props.onToggle}
        disabled={props.locked || !props.character}
        title={toggleTitle()}
      >
        {toggleLabel()}
      </Button>
      <Button variant="outline" onClick={() => AppService.RevealAddon(props.addon().folder)}>
        {t("detail.showFolder")}
      </Button>
      <Button variant="outline" onClick={props.onDelete}>
        {t("detail.delete")}
      </Button>
    </div>
  )
}
