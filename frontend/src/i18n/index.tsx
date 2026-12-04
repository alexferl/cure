import { flatten, resolveTemplate, type Translator, translator } from "@solid-primitives/i18n"
import { type Accessor, createContext, createSignal, type ParentProps, useContext } from "solid-js"

import { en } from "./en"

const dictionaries = {
  en: flatten(en),
}

export type Locale = keyof typeof dictionaries

const countKeys = {
  addon: ["common.counted.addon.one", "common.counted.addon.other"],
  untrackedAddon: ["common.counted.untrackedAddon.one", "common.counted.untrackedAddon.other"],
  profile: ["common.counted.profile.one", "common.counted.profile.other"],
  checkpoint: ["common.counted.checkpoint.one", "common.counted.checkpoint.other"],
  folder: ["common.counted.folder.one", "common.counted.folder.other"],
  file: ["common.counted.file.one", "common.counted.file.other"],
  savedVariablesFile: ["common.counted.savedVariablesFile.one", "common.counted.savedVariablesFile.other"],
  revision: ["common.counted.revision.one", "common.counted.revision.other"],
  dependency: ["common.counted.dependency.one", "common.counted.dependency.other"],
  hour: ["common.counted.hour.one", "common.counted.hour.other"],
  addonVersionRecord: ["common.counted.addonVersionRecord.one", "common.counted.addonVersionRecord.other"],
} as const

export type CountNoun = keyof typeof countKeys

type ContextValue = {
  locale: Accessor<Locale>
  setLocale: (locale: Locale) => void
  t: Translator<typeof dictionaries.en>
}

const I18nContext = createContext<ContextValue>()

export function I18nProvider(props: ParentProps) {
  const [locale, setLocale] = createSignal<Locale>("en")
  const t = translator(() => dictionaries[locale()], resolveTemplate)

  return <I18nContext value={{ locale, setLocale, t }}>{props.children}</I18nContext>
}

export function useI18n(): ContextValue {
  const context = useContext(I18nContext)
  if (!context) throw new Error("useI18n must be used inside I18nProvider")
  return context
}

/**
 * Returns a helper that renders a counted noun in the active locale, for
 * example `count("addon", 2)` → "2 addons".
 */
export function useCount() {
  const { t } = useI18n()
  return (noun: CountNoun, count: number): string => {
    const [one, other] = countKeys[noun]
    return t(count === 1 ? one : other, { count })
  }
}

export { richText } from "@solid-primitives/i18n"
export type { Messages } from "./en"
