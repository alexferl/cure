import { onCleanup } from "solid-js"

import type { Tab } from "../../components/Sidebar"

function popupOpen(): boolean {
  return document.querySelector('[data-slot="dialog-content"], [data-slot="select-content"]') !== null
}

function isTextEntry(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  return target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName)
}

function searchInputFor(tab: Tab): HTMLInputElement | null {
  let id = ""
  if (tab === "installed") id = "installed-search"
  if (tab === "browse") id = "browse-search"
  if (!id) return null
  const input = document.getElementById(id)
  return input instanceof HTMLInputElement ? input : null
}

export function useHomeShortcuts(tab: () => Tab, hasDetail: () => boolean, closeDetail: () => void) {
  function onKeyDown(event: KeyboardEvent) {
    if (event.defaultPrevented) return

    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "f" && !popupOpen()) {
      const input = searchInputFor(tab())
      if (!input) return
      event.preventDefault()
      input.focus()
      input.select()
      return
    }

    if (event.key === "Escape" && hasDetail() && !popupOpen() && !isTextEntry(event.target)) {
      closeDetail()
    }
  }

  window.addEventListener("keydown", onKeyDown)
  onCleanup(() => window.removeEventListener("keydown", onKeyDown))
}
