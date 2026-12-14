import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { addon, character, install, otherAddon, retailInstall } from "./test-fixtures"
import { confirmDialog, renderHome } from "./test-helpers"

describe("Home", () => {
  it("offers onboarding when no install is detected", async () => {
    vi.mocked(AppService.GetInstall).mockResolvedValueOnce({
      ...install,
      detected: false,
      path: "",
      root: "",
      addonsPath: "",
      interface: "",
    })

    renderHome()

    expect(await screen.findByText("Welcome to Cure")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Choose WoW folder" })).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Use Forever" })).toBeInTheDocument()
  })

  it("selects a detected install from the welcome panel", async () => {
    vi.mocked(AppService.GetInstall).mockResolvedValueOnce({
      ...install,
      detected: false,
      path: "",
      root: "",
      addonsPath: "",
      interface: "",
    })
    vi.mocked(AppService.SelectInstall).mockResolvedValueOnce(install)

    renderHome()

    const useRetail = await screen.findByRole("button", { name: "Use Forever" })
    await waitFor(() => expect(useRetail).not.toBeDisabled())
    fireEvent.click(useRetail)
    await waitFor(() => expect(AppService.SelectInstall).toHaveBeenCalledWith(install.path))
    expect(await screen.findByText("Some Addon")).toBeInTheDocument()
  })

  it("focuses the installed search with Command-F", async () => {
    renderHome()

    const search = await screen.findByLabelText("Filter installed addons")
    fireEvent.keyDown(window, { key: "f", metaKey: true })
    expect(search).toHaveFocus()
  })

  it("closes the addon detail with Escape", async () => {
    renderHome()

    fireEvent.click(await screen.findByText("Some Addon"))
    expect(await screen.findByLabelText("Close")).toBeInTheDocument()

    fireEvent.keyDown(window, { key: "Escape" })
    await waitFor(() => expect(screen.queryByLabelText("Close")).not.toBeInTheDocument())
  })

  it("lists installed addons for the detected install", async () => {
    renderHome()

    expect(await screen.findByText("Some Addon")).toBeInTheDocument()
    expect(screen.getByText("Forever")).toBeInTheDocument()
    expect(screen.getByText("Yabika")).toBeInTheDocument()
    // The list is loaded for the auto-selected character.
    await waitFor(() => {
      expect(AppService.ListAddons).toHaveBeenCalledWith(character.path)
    })
  })

  it("removes a stale character after confirmation", async () => {
    renderHome()

    fireEvent.click(await screen.findByRole("button", { name: `Remove ${character.displayName}` }))
    await confirmDialog("Remove character")

    await waitFor(() => expect(AppService.RemoveCharacter).toHaveBeenCalledWith(character.path))
  })

  it("clears the removal result after a few seconds", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      renderHome()

      fireEvent.click(await screen.findByRole("button", { name: `Remove ${character.displayName}` }))
      await confirmDialog("Remove character")

      const status = await screen.findByRole("status")
      expect(status).toHaveTextContent(`Removed ${character.displayName} from Cure.`)

      await vi.advanceTimersByTimeAsync(6000)
      await waitFor(() => expect(screen.queryByRole("status")).not.toBeInTheDocument())
    } finally {
      vi.useRealTimers()
    }
  })

  it("lists detected flavors and switches between them", async () => {
    vi.mocked(AppService.DetectInstalls).mockResolvedValueOnce([install, retailInstall])
    vi.mocked(AppService.SelectInstall).mockResolvedValueOnce(retailInstall)

    renderHome()

    expect(await screen.findByText("Forever")).toBeInTheDocument()
    const retail = screen.getByRole("button", { name: /Retail/ })
    await waitFor(() => expect(retail).not.toBeDisabled())

    fireEvent.click(retail)

    await waitFor(() => {
      expect(AppService.SelectInstall).toHaveBeenCalledWith(retailInstall.path)
    })
    // The addon list is reloaded for the newly selected install.
    await waitFor(() => {
      expect(AppService.ListAddons).toHaveBeenLastCalledWith(character.path)
    })
  })

  it("filters the installed list by text and status", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({ addons: [addon, otherAddon] })
    vi.mocked(AppService.CheckUpdates).mockResolvedValueOnce([
      {
        folder: "SomeAddon",
        currentVersion: "1.9.4",
        latestVersion: "2.0.0",
        available: true,
        source: "github",
        slug: "owner/repo",
        url: "https://github.com/owner/repo",
        iconUrl: "",
      },
    ])

    renderHome()
    expect(await screen.findByText("Other Addon")).toBeInTheDocument()

    const search = screen.getByLabelText("Filter installed addons")
    fireEvent.input(search, { target: { value: "other" } })
    await waitFor(() => expect(screen.queryByText("Some Addon")).not.toBeInTheDocument())
    expect(screen.getByText("Other Addon")).toBeInTheDocument()

    fireEvent.input(search, { target: { value: "" } })
    await waitFor(() => expect(screen.getByText("Some Addon")).toBeInTheDocument())

    fireEvent.click(screen.getByRole("button", { name: "Updates" }))
    await waitFor(() => expect(screen.queryByText("Other Addon")).not.toBeInTheDocument())
    expect(screen.getByText("Some Addon")).toBeInTheDocument()
  })

  it("shows project icons and letter avatars", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({
      addons: [{ ...addon, iconUrl: "https://example.com/some.png" }, otherAddon],
    })

    const { container } = renderHome()
    await screen.findByText("Some Addon")

    await waitFor(() => {
      const icon = container.querySelector('[data-slot="item-media"] img')
      expect(icon).toHaveAttribute("src", "https://example.com/some.png")
    })
    const letter = container.querySelector('[data-slot="item-media"] span')
    expect(letter).toHaveTextContent("O")
  })

  it("adopts untracked addons", async () => {
    renderHome()

    const button = await screen.findByRole("button", { name: "Adopt addons (1)" })
    await waitFor(() => expect(button).not.toBeDisabled())
    fireEvent.click(button)

    await waitFor(() => {
      expect(AppService.AdoptAddons).toHaveBeenCalled()
    })
    expect(await screen.findByText(/Adopted 1 addon/)).toBeInTheDocument()
  })

  it("toggles an addon for the selected character", async () => {
    renderHome()

    const toggle = await screen.findByLabelText("Enable Some Addon")
    fireEvent.click(toggle)

    await waitFor(() => {
      expect(AppService.SetAddonEnabled).toHaveBeenCalledWith(character.path, "SomeAddon", false)
    })
  })

  it("enables and disables selected addons in a batch", async () => {
    renderHome()

    fireEvent.click(await screen.findByLabelText("Select Some Addon"))
    const enable = await screen.findByRole("button", { name: "Enable selected (1)" })
    fireEvent.click(enable)
    await waitFor(() => {
      expect(AppService.SetAddonsEnabled).toHaveBeenCalledWith(character.path, ["SomeAddon"], true)
    })
    expect(await screen.findByText("Enabled 1 addon.")).toBeInTheDocument()

    const disable = screen.getByRole("button", { name: "Disable selected (1)" })
    fireEvent.click(disable)
    await waitFor(() => {
      expect(AppService.SetAddonsEnabled).toHaveBeenLastCalledWith(character.path, ["SomeAddon"], false)
    })
    expect(await screen.findByText("Disabled 1 addon.")).toBeInTheDocument()
  })

  it("locks toggles and shows a banner while the game is running", async () => {
    vi.mocked(AppService.GetGameRunning).mockResolvedValue(true)
    vi.mocked(AppService.GetInstall).mockResolvedValueOnce({ ...install, gameRunning: true })

    renderHome()

    expect(await screen.findByText(/World of Warcraft is running/)).toBeInTheDocument()

    const toggle = await screen.findByLabelText("Enable Some Addon")
    expect(toggle).toBeDisabled()
    fireEvent.click(toggle)
    expect(AppService.SetAddonEnabled).not.toHaveBeenCalled()

    // Restore the default for the remaining tests.
    vi.mocked(AppService.GetGameRunning).mockResolvedValue(false)
    vi.mocked(AppService.GetInstall).mockResolvedValue({ ...install, gameRunning: false })
  })
})
