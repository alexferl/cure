import { createSignal } from "solid-js"
import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { useCount, useI18n } from "../../i18n"
import type { CardStatusSetter } from "./cardStatus"
import type { SettingsServices } from "./services"

export function useProfiles(services: SettingsServices, setStatus: CardStatusSetter) {
  const { props, setBusy, askConfirmation, refreshLists } = services
  const { t } = useI18n()
  const countNoun = useCount()
  const [profileName, setProfileName] = createSignal("")

  async function saveProfile(event: Event) {
    event.preventDefault()
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return
    }
    const name = profileName().trim()
    if (!name) return

    setBusy(true)
    setStatus("")
    try {
      const info = await AppService.SaveProfile(name, character.path)
      setProfileName("")
      await refreshLists()
      setStatus(
        t("settings.profiles.statusSaved", {
          name: info.name,
          addons: countNoun("addon", info.addons),
        }),
        false,
        "success",
      )
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  function applyProfile(name: string) {
    const character = props.character
    if (!character) {
      setStatus(t("common.chooseCharacterFirst"))
      return
    }
    if (props.gameRunning) {
      setStatus(t("common.gameRunning"))
      return
    }
    askConfirmation({
      title: t("settings.profiles.dialogApplyTitle", { name }),
      description: t("settings.profiles.dialogApplyDescription", { character: character.displayName }),
      confirmLabel: t("common.apply"),
      run: async () => {
        setBusy(true)
        setStatus("")
        try {
          const result = await AppService.ApplyProfile(name, character.path)
          await props.onApplied()
          const missing = result.missing?.length ?? 0
          setStatus(
            t("settings.profiles.statusApplied", {
              name,
              character: character.displayName,
              addons: countNoun("addon", result.applied),
              missing: missing ? t("settings.profiles.missing", { count: missing }) : "",
            }),
            false,
            "success",
          )
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setBusy(false)
        }
      },
    })
  }

  async function exportProfile(name: string) {
    setBusy(true)
    setStatus("")
    try {
      await AppService.ExportProfile(name)
      setStatus(t("settings.profiles.statusExported", { name }), false, "success")
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  async function importProfile() {
    setBusy(true)
    setStatus("")
    try {
      const info = await AppService.ImportProfile()
      if (info?.name) {
        await refreshLists()
        setStatus(t("settings.profiles.statusImported", { name: info.name }), false, "success")
      }
    } catch (err) {
      setStatus(String(err), true)
    } finally {
      setBusy(false)
    }
  }

  function deleteProfile(name: string) {
    askConfirmation({
      title: t("settings.profiles.dialogDeleteTitle", { name }),
      description: t("settings.profiles.dialogDeleteDescription"),
      confirmLabel: t("common.delete"),
      destructive: true,
      run: async () => {
        setBusy(true)
        setStatus("")
        try {
          await AppService.DeleteProfile(name)
          await refreshLists()
        } catch (err) {
          setStatus(String(err), true)
        } finally {
          setBusy(false)
        }
      },
    })
  }

  return { profileName, setProfileName, saveProfile, applyProfile, exportProfile, importProfile, deleteProfile }
}
