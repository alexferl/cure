import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { SavedVariablesDiff, SavedVariablesReport } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useCount, useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"
import { formatBytes } from "./shared"

export function useSavedVariables(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy, refreshLists } = services
  const { t } = useI18n()
  const countNoun = useCount()
  const [savedVariables, setSavedVariables] = createSignal<SavedVariablesReport | null>(null)
  const [savedVariablesLoading, setSavedVariablesLoading] = createSignal(false)
  const [savedVariablesDiff, setSavedVariablesDiff] = createSignal<SavedVariablesDiff | null>(null)
  const [compareCharacter, setCompareCharacter] = createSignal("")

  async function refreshSavedVariables() {
    if (!props.character) {
      setSavedVariables(null)
      return
    }
    setSavedVariablesLoading(true)
    try {
      setSavedVariables(await AppService.GetSavedVariables(props.character.path))
    } catch {
      setSavedVariables(null)
    } finally {
      setSavedVariablesLoading(false)
    }
  }

  function compareCharacterOptions() {
    return [
      { value: "", label: t("settings.savedVariables.chooseCharacterOption") },
      ...otherCharacters().map((candidate) => ({
        value: candidate.path,
        label: candidate.displayName,
      })),
    ]
  }

  async function exportSavedVariables() {
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return
    }
    setBusy(true)
    setStatus("")
    try {
      const result = await AppService.ExportSavedVariables(character.path)
      if (result?.path) {
        setStatus(
          t("settings.savedVariables.status.exported", {
            files: countNoun("savedVariablesFile", result.files),
            size: formatBytes(result.bytes),
            path: result.path,
          }),
          false,
          "success",
        )
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function importSavedVariables() {
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return
    }
    if (props.gameRunning) {
      setStatus(t("settings.savedVariables.running"))
      return
    }
    setBusy(true)
    setStatus("")
    try {
      const result = await AppService.ImportSavedVariables(character.path)
      if (result?.files) {
        await refreshSavedVariables()
        await refreshLists()
        setSavedVariablesDiff(null)
        const backup = result.backup ? t("settings.savedVariables.status.backupCreated", { name: result.backup }) : ""
        setStatus(
          t("settings.savedVariables.status.imported", {
            files: countNoun("savedVariablesFile", result.files),
            account: result.account,
            character: result.character,
            backup,
          }),
          false,
          "success",
        )
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  function otherCharacters() {
    return props.characters.filter((candidate) => candidate.path !== props.character?.path)
  }

  const savedVariableAddons = () => savedVariables()?.addons ?? []
  const savedVariableDiffEntries = () => savedVariablesDiff()?.entries ?? []

  async function compareSavedVariables() {
    const character = props.character
    const other = compareCharacter()
    if (!character || !other) return
    setStatus("")
    try {
      const diff = await AppService.CompareSavedVariables(character.path, other)
      setSavedVariablesDiff(diff)
    } catch (err) {
      setStatus(String(err), true)
    }
  }

  async function compareSavedVariablesFile() {
    const character = props.character
    if (!character) return
    setBusy(true)
    setStatus("")
    try {
      const diff = await AppService.CompareSavedVariablesFile(character.path)
      if (diff?.from) setSavedVariablesDiff(diff)
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  return {
    savedVariables,
    savedVariablesLoading,
    savedVariablesDiff,
    setSavedVariablesDiff,
    compareCharacter,
    setCompareCharacter,
    compareCharacterOptions,
    otherCharacters,
    savedVariableAddons,
    savedVariableDiffEntries,
    refreshSavedVariables,
    exportSavedVariables,
    importSavedVariables,
    compareSavedVariables,
    compareSavedVariablesFile,
  }
}
