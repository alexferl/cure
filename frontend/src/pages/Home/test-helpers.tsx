import { fireEvent, render, screen, within } from "@solidjs/testing-library"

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
