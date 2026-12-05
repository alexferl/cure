import { fireEvent, screen, waitFor, within } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { appUpdate } from "./test-fixtures"
import { chooseOption, confirmDialog, expectInCard, renderHome } from "./test-helpers"

describe("Home", () => {
  it("shows appearance in Settings", async () => {
    renderHome()

    expect(screen.queryByLabelText("Theme")).not.toBeInTheDocument()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByLabelText("Theme")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "dark" })).toBeInTheDocument()
    const headings = screen.getAllByRole("heading", { level: 3 })
    expect(headings.at(-1)).toHaveTextContent("Appearance")
  })

  it("shows the app version in Settings", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const application = (await screen.findByText("Application")).closest("[data-slot='card']")
    expect(application).not.toBeNull()
    expect(within(application as HTMLElement).getByText("Cure 0.1.0")).toBeInTheDocument()
  })

  it("keeps the version in the footer on every tab", async () => {
    renderHome()

    // Installed, Browse, and Settings all carry it, so a screenshot says
    // which build it came from.
    expect(await screen.findByText("v0.1.0")).toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: "Browse" }))
    expect(await screen.findByText("v0.1.0")).toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: "Settings" }))
    expect(await screen.findByText("v0.1.0")).toBeInTheDocument()
  })

  it("shows a Cure update in the footer and opens Settings from it", async () => {
    vi.mocked(AppService.GetAppUpdate).mockResolvedValue(appUpdate)

    renderHome()

    const pill = await screen.findByRole("button", { name: "Cure 0.2.0 available" })
    fireEvent.click(pill)
    expect(await screen.findByText("Application")).toBeInTheDocument()

    vi.mocked(AppService.GetAppUpdate).mockResolvedValue(undefined as never)
  })

  it("checks for a newer Cure release and shows its changelog", async () => {
    vi.mocked(AppService.GetAppUpdate).mockResolvedValue(appUpdate)
    vi.mocked(AppService.CheckAppUpdate).mockResolvedValue(appUpdate)

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const application = (await screen.findByText("Application")).closest("[data-slot='card']")
    expect(application).not.toBeNull()
    const card = application as HTMLElement
    expect(within(card).getByText("Cure 0.2.0 is available. You have 0.1.0.")).toBeInTheDocument()
    expect(within(card).getByText("Changelog")).toBeInTheDocument()
    expect(within(card).getByText(/Fixed the thing/)).toBeInTheDocument()
    expect(within(card).getByRole("button", { name: "Update to 0.2.0" })).toBeInTheDocument()

    fireEvent.click(within(card).getByRole("button", { name: "Check now" }))
    await waitFor(() => expect(AppService.CheckAppUpdate).toHaveBeenCalled())
    // The row shows the result; the page status line stays reserved for
    // actions the player just took.
    expect(screen.queryByRole("status")).not.toBeInTheDocument()

    fireEvent.click(await screen.findByRole("button", { name: "Update to 0.2.0" }))
    await confirmDialog("Download and install")
    await waitFor(() => expect(AppService.InstallAppUpdate).toHaveBeenCalled())
    expect(await screen.findByText(/The installer is open/)).toBeInTheDocument()
    // The install result lands on the Application card, next to the button.
    expectInCard("Application", /The installer is open/)

    // Restore the default for the remaining tests.
    vi.mocked(AppService.GetAppUpdate).mockResolvedValue(undefined as never)
    vi.mocked(AppService.CheckAppUpdate).mockResolvedValue(undefined as never)
  })

  it("configures menu bar and Dock icons", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const menuBar = await screen.findByLabelText("Show menu bar icon")
    const dock = screen.getByLabelText("Keep Dock icon")
    await waitFor(() => expect(menuBar).not.toBeDisabled())
    expect(menuBar).toBeChecked()
    expect(dock).not.toBeChecked()

    // Hiding the last menu bar icon keeps the Dock icon so Cure stays reachable.
    fireEvent.click(menuBar)
    await waitFor(() => {
      expect(AppService.SaveSettings).toHaveBeenCalledWith({
        autoUpdate: false,
        periodicChecks: true,
        checkIntervalMinutes: 180,
        showDockIcon: true,
        showMenuBarIcon: false,
        platform: "darwin",
      })
    })
    await waitFor(() => expect(screen.getByLabelText("Keep Dock icon")).toBeChecked())
  })

  it("toggles auto-update on launch", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    // The switch is disabled until the install has loaded; re-query it because
    // the disabled and enabled branches are separate elements.
    await waitFor(() => expect(screen.getByLabelText("Auto-update on launch")).not.toBeDisabled())
    const toggle = screen.getByLabelText("Auto-update on launch")
    expect(toggle).not.toBeChecked()
    fireEvent.click(toggle)

    await waitFor(() => {
      expect(AppService.SaveSettings).toHaveBeenCalledWith({
        autoUpdate: true,
        periodicChecks: true,
        checkIntervalMinutes: 180,
        showDockIcon: false,
        showMenuBarIcon: true,
        platform: "darwin",
      })
    })
    await waitFor(() => expect(toggle).toBeChecked())
  })

  it("toggles launch at login", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const toggle = await screen.findByLabelText("Launch at login")
    await waitFor(() => expect(toggle).not.toBeDisabled())
    expect(toggle).not.toBeChecked()
    fireEvent.click(toggle)

    await waitFor(() => expect(AppService.SetLaunchAtLogin).toHaveBeenCalledWith(true))
    await waitFor(() => expect(toggle).toBeChecked())
  })

  it("configures periodic checks", async () => {
    vi.mocked(AppService.SaveSettings).mockClear()

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    await waitFor(() => expect(screen.getByLabelText("Check for updates periodically")).not.toBeDisabled())
    const toggle = screen.getByLabelText("Check for updates periodically")
    expect(toggle).toBeChecked()
    expect(screen.getByLabelText("Check interval")).toHaveTextContent("Every 3 hours")

    fireEvent.click(toggle)
    await waitFor(() => {
      expect(AppService.SaveSettings).toHaveBeenLastCalledWith({
        autoUpdate: false,
        periodicChecks: false,
        checkIntervalMinutes: 180,
        showDockIcon: false,
        showMenuBarIcon: true,
        platform: "darwin",
      })
    })
    await waitFor(() => expect(screen.getByLabelText("Check for updates periodically")).not.toBeChecked())
    await waitFor(() => expect(screen.getByLabelText("Check for updates periodically")).not.toBeDisabled())

    // Re-enable and choose a different interval.
    fireEvent.click(screen.getByLabelText("Check for updates periodically"))
    await waitFor(() => expect(screen.getByLabelText("Check interval")).toBeInTheDocument())
    await chooseOption("Check interval", "Every hour")
    await waitFor(() => {
      expect(AppService.SaveSettings).toHaveBeenLastCalledWith({
        autoUpdate: false,
        periodicChecks: true,
        checkIntervalMinutes: 60,
        showDockIcon: false,
        showMenuBarIcon: true,
        platform: "darwin",
      })
    })
  })
})
