import { fireEvent, render, screen, within } from "@solidjs/testing-library"
import { expect } from "vitest"

import { I18nProvider } from "../../i18n"
import { Home } from "./index"

export const renderHome = () =>
  render(() => (
    <I18nProvider>
      <Home />
    </I18nProvider>
  ))

export async function chooseOption(label: string, option: string) {
  fireEvent.click(await screen.findByLabelText(label))
  fireEvent.click(await screen.findByRole("option", { name: option, hidden: true }))
}

export async function confirmDialog(buttonName: string) {
  const dialog = await screen.findByRole("dialog", { hidden: true })
  fireEvent.click(within(dialog).getByRole("button", { name: buttonName, hidden: true }))
}

// cardFor returns the card whose title is title. Settings results are scoped
// to the card that owns the control, so tests can assert a message landed on
// the right card and not merely somewhere on the page.
export function cardFor(title: string): HTMLElement {
  const heading = screen.getByText(title, { selector: "[data-slot='card-title']" })
  const card = heading.closest("[data-slot='card']")
  if (!(card instanceof HTMLElement)) throw new Error(`no card titled ${title}`)
  return card
}

// expectInCard asserts that text appears inside the card titled title.
export function expectInCard(title: string, text: RegExp | string) {
  expect(within(cardFor(title)).getByText(text)).toBeInTheDocument()
}
