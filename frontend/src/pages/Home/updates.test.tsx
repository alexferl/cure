import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { addon, install, otherAddon } from "./test-fixtures"
import { renderHome } from "./test-helpers"

describe("Home", () => {
  it("shows an update badge and updates from the list", async () => {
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

    expect(await screen.findByText("update")).toBeInTheDocument()
    expect(screen.getByText(/→ 2.0.0/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Update" }))
    await waitFor(() => {
      expect(AppService.UpdateAddon).toHaveBeenCalledWith("SomeAddon")
    })
    const status = await screen.findByRole("status")
    expect(status).toHaveTextContent("Updated Some Addon to 2.0.0. It will load next time World of Warcraft starts.")
    expect(status).not.toHaveClass("error")
  })

  it("previews an update before applying it", async () => {
    vi.mocked(AppService.CheckUpdates).mockResolvedValueOnce([
      {
        folder: "SomeAddon",
        currentVersion: "1.9.4",
        latestVersion: "2.0.0",
        available: true,
        source: "curseforge",
        slug: "some",
        url: "https://www.curseforge.com/wow/addons/some",
        iconUrl: "",
      },
    ])

    renderHome()
    fireEvent.click(await screen.findByText("Some Addon"))

    const previewButton = await screen.findByRole("button", { name: "Preview update" })
    fireEvent.click(previewButton)

    await waitFor(() => {
      expect(AppService.PreviewUpdate).toHaveBeenCalledWith("SomeAddon")
    })
    expect(await screen.findByText("1.9.4 to 2.0.0")).toBeInTheDocument()
    expect(screen.getByText(/4.0 KB/)).toBeInTheDocument()
    expect(screen.getByText(/Fixed a thing/)).toBeInTheDocument()
    expect(screen.getByText("NewLib")).toBeInTheDocument()
    expect(screen.getByText("will be installed")).toBeInTheDocument()
    expect(screen.getByText("OldLib")).toBeInTheDocument()
    expect(screen.getByText("no longer required")).toBeInTheDocument()
  })

  it("installs an addon from a cure:// link", async () => {
    vi.mocked(AppService.FrontendReady).mockResolvedValueOnce({
      kind: "install",
      slug: "some-addon",
      source: "curseforge",
    })
    vi.mocked(AppService.InstallCurseForge).mockResolvedValueOnce({
      folder: "SomeAddon",
      version: "1.0.0",
      source: "curseforge:some-addon",
      files: 1,
      queued: false,
    })

    renderHome()

    await waitFor(() => {
      expect(AppService.InstallCurseForge).toHaveBeenCalledWith("some-addon", "", "")
    })
    expect(await screen.findByText(/Installed SomeAddon 1.0.0 from a Cure link/)).toBeInTheDocument()
  })

  it("updates only selected addons", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({ addons: [addon, otherAddon] })
    vi.mocked(AppService.CheckUpdates).mockResolvedValueOnce([
      {
        folder: "SomeAddon",
        currentVersion: "1.9.4",
        latestVersion: "2.0.0",
        available: true,
        source: "curseforge",
        slug: "some",
        url: "https://www.curseforge.com/wow/addons/some",
        iconUrl: "",
      },
    ])
    vi.mocked(AppService.UpdateAddon).mockClear()

    renderHome()
    expect(await screen.findByText("Other Addon")).toBeInTheDocument()

    fireEvent.click(screen.getByLabelText("Select Some Addon"))
    const updateSelected = await screen.findByRole("button", { name: "Update selected (1)" })
    await waitFor(() => expect(updateSelected).not.toBeDisabled())
    fireEvent.click(updateSelected)

    await waitFor(() => {
      expect(AppService.UpdateAddon).toHaveBeenCalledWith("SomeAddon")
    })
  })

  it("queues an update while the game is running", async () => {
    vi.mocked(AppService.GetGameRunning).mockResolvedValue(true)
    vi.mocked(AppService.GetInstall).mockResolvedValueOnce({ ...install, gameRunning: true })
    vi.mocked(AppService.CheckUpdates).mockResolvedValueOnce([
      {
        folder: "SomeAddon",
        currentVersion: "1.9.4",
        latestVersion: "2.0.0",
        available: true,
        source: "curseforge",
        slug: "some",
        url: "https://www.curseforge.com/wow/addons/some",
        iconUrl: "",
      },
    ])
    vi.mocked(AppService.UpdateAddon).mockResolvedValueOnce({
      folder: "SomeAddon",
      version: "1.9.4",
      source: "curseforge:some",
      files: 1,
      queued: true,
    })

    renderHome()
    const update = await screen.findByRole("button", { name: "Update" })
    fireEvent.click(update)

    expect(await screen.findByText(/Queued Some Addon/)).toBeInTheDocument()

    // Restore the defaults for the remaining tests.
    vi.mocked(AppService.GetGameRunning).mockResolvedValue(false)
    vi.mocked(AppService.GetInstall).mockResolvedValue(install)
  })

  it("updates all addons from the installed list", async () => {
    vi.mocked(AppService.UpdateAddon).mockClear()
    vi.mocked(AppService.CheckUpdates).mockResolvedValueOnce([
      {
        folder: "SomeAddon",
        currentVersion: "1.9.4",
        latestVersion: "2.0.0",
        available: true,
        source: "curseforge",
        slug: "some",
        url: "https://www.curseforge.com/wow/addons/some",
        iconUrl: "",
      },
    ])

    renderHome()

    const updateAll = await screen.findByRole("button", { name: "Update all (1)" })
    await waitFor(() => expect(updateAll).not.toBeDisabled())
    fireEvent.click(updateAll)

    await waitFor(() => {
      expect(AppService.UpdateAddon).toHaveBeenCalledWith("SomeAddon")
    })
  })
})
