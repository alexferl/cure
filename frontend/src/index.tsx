import { render } from "@solidjs/web"

import { I18nProvider } from "./i18n"
import { Home } from "./pages/Home/index"
import "./theme.ts" // applies the saved theme before first paint
import "./style.css"

const root = document.getElementById("app")
if (!root) throw new Error("Cure's app root is missing")

render(
  () => (
    <I18nProvider>
      <Home />
    </I18nProvider>
  ),
  root,
)
