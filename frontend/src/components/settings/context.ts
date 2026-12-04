import { createContext, useContext } from "solid-js"
import type { SettingsModel } from "./types"

export const SettingsContext = createContext<SettingsModel>()

export function useSettings(): SettingsModel {
  const model = useContext(SettingsContext)
  if (!model) throw new Error("Settings sections must be used inside SettingsContext")
  return model
}
