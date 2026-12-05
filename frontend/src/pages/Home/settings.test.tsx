import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { chooseOption, renderHome } from "./test-helpers"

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

    expect(await screen.findByText("Version")).toBeInTheDocument()
    expect(screen.getByText("Cure 0.1.0")).toBeInTheDocument()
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
      })
    })
  })
})
