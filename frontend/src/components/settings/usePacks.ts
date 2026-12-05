import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { PackImportResult } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import { useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

export function usePacks(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy, refreshLists } = services
  const { t } = useI18n()
  const [packName, setPackName] = createSignal("")
  const [packCode, setPackCode] = createSignal("")
  const [importCode, setImportCode] = createSignal("")

  function requirePackCharacter(): string | null {
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return null
    }
    if (props.gameRunning) {
      setStatus(t("settings.packs.runningImport"))
      return null
    }
    return character.path
  }

  function summarizePackNames(names: string[]): string {
    if (names.length <= 3) return names.join(", ")
    return t("settings.packs.nameSummary", {
      names: names.slice(0, 3).join(", "),
      count: names.length - 3,
    })
  }

  function packResultStatus(action: string, result: PackImportResult): string {
    const parts: string[] = []
    if (result.installed) parts.push(t("settings.packs.partInstalled", { count: result.installed }))
    if (result.alreadyInstalled) {
      parts.push(t("settings.packs.partAlreadyInstalled", { count: result.alreadyInstalled }))
    }
    if (result.enabled) parts.push(t("settings.packs.partStatesApplied", { count: result.enabled }))
    if (result.unavailable?.length) {
      parts.push(
        t("settings.packs.partUnavailable", {
          count: result.unavailable.length,
          names: summarizePackNames(result.unavailable),
        }),
      )
    }
    if (result.failed?.length) {
      parts.push(
        t("settings.packs.partFailed", {
          count: result.failed.length,
          names: summarizePackNames(result.failed),
        }),
      )
    }
    const profile = result.profile ? t("settings.packs.profileSaved", { name: result.profile }) : ""
    return t("settings.packs.result", {
      action,
      summary: parts.length ? parts.join(", ") : t("common.nothingChanged"),
      profile,
    })
  }

  async function exportPack() {
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return
    }
    setBusy(true)
    setStatus("")
    setPackCode("")
    try {
      const path = await AppService.ExportPack(character.path, packName().trim())
      if (path) setStatus(t("settings.packs.statusExported", { path }), false, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function exportPackCode() {
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return
    }
    setBusy(true)
    setStatus("")
    setPackCode("")
    try {
      setPackCode(await AppService.ExportPackCode(character.path, packName().trim()))
      setStatus(t("settings.packs.statusCodeReady"), false, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function copyPackCode() {
    if (!packCode()) return
    try {
      await navigator.clipboard.writeText(packCode())
      setStatus(t("common.copiedPackCode"), false, "success")
    } catch {
      setStatus(t("common.copyManually"))
    }
  }

  async function importPackFile() {
    const path = requirePackCharacter()
    if (!path) return
    setBusy(true)
    setStatus("")
    setPackCode("")
    try {
      const result = await AppService.ImportPack(path)
      if (result?.profile) {
        await refreshLists()
        await props.onApplied()
        setStatus(
          packResultStatus(t("settings.packs.actionImportedPack"), result),
          (result.failed?.length ?? 0) > 0,
          "success",
        )
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function importPackCode() {
    const path = requirePackCharacter()
    if (!path) return
    const code = importCode().trim()
    if (!code) {
      setStatus(t("common.pastePackCode"))
      return
    }
    setBusy(true)
    setStatus("")
    setPackCode("")
    try {
      const result = await AppService.ImportPackCode(path, code)
      setImportCode("")
      await refreshLists()
      await props.onApplied()
      setStatus(
        packResultStatus(t("settings.packs.actionImportedPack"), result),
        (result.failed?.length ?? 0) > 0,
        "success",
      )
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  return {
    packName,
    setPackName,
    packCode,
    setPackCode,
    importCode,
    setImportCode,
    exportPack,
    exportPackCode,
    copyPackCode,
    importPackFile,
    importPackCode,
    packResultStatus,
  }
}
