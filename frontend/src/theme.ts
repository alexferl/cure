import { createSignal } from "solid-js"

export const themes = ["system", "light", "dark"] as const
export type Theme = (typeof themes)[number]

const STORAGE_KEY = "cure-theme"

function stored(): Theme {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    if (value === "light" || value === "dark" || value === "system") {
      return value
    }
  } catch {
    // localStorage can be unavailable; fall back to system.
  }
  return "system" // default: follow the OS
}

const [theme, setThemeSignal] = createSignal<Theme>(stored())

export { theme }

const media =
  typeof window !== "undefined" && typeof window.matchMedia === "function"
    ? window.matchMedia("(prefers-color-scheme: dark)")
    : undefined

function syncDocument(value: Theme) {
  const root = document.documentElement
  if (value === "system") {
    delete root.dataset.theme
  } else {
    root.dataset.theme = value
  }
  // Solid UI uses the shadcn `.dark` class, while Cure's own tokens follow
  // data-theme. Keep both in sync so generated components and existing screens
  // switch together.
  root.classList.toggle("dark", value === "dark" || (value === "system" && !!media?.matches))
}

// applyTheme sets the choice, persists it, and updates the document so the
// CSS token blocks switch.
export function applyTheme(value: Theme) {
  setThemeSignal(value)
  try {
    localStorage.setItem(STORAGE_KEY, value)
  } catch {
    // Ignore: the choice simply won't persist.
  }
  syncDocument(value)
}

media?.addEventListener("change", () => {
  if (theme() === "system") syncDocument("system")
})

// Apply the stored choice at module load.
applyTheme(theme())
