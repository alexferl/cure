import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { addon, otherAddon } from "./test-fixtures"
import { confirmDialog, renderHome } from "./test-helpers"

describe("Home", () => {
  it("flags missing TOC dependencies", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({
      addons: [{ ...addon, missingDependencies: ["Ace3"] }],
    })

    renderHome()

    expect(await screen.findByText("missing deps")).toBeInTheDocument()
    fireEvent.click(await screen.findByText("Some Addon"))
    expect(await screen.findByText("Ace3")).toBeInTheDocument()
  })

  it("changes the release channel of a tracked addon", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({
      addons: [{ ...addon, tracked: true, channel: "stable" }],
    })

    renderHome()
    fireEvent.click(await screen.findByText("Some Addon"))

    const beta = await screen.findByRole("button", { name: "beta" })
    fireEvent.click(beta)
    await waitFor(() => {
      expect(AppService.SetAddonChannel).toHaveBeenCalledWith("SomeAddon", "beta")
    })
  })

  it("changes the update policy of a tracked addon", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({
      addons: [{ ...addon, tracked: true, channel: "stable", policy: "auto" }],
    })

    renderHome()
    fireEvent.click(await screen.findByText("Some Addon"))

    const notify = await screen.findByRole("button", { name: "notify" })
    fireEvent.click(notify)
    await waitFor(() => {
      expect(AppService.SetAddonPolicy).toHaveBeenCalledWith("SomeAddon", "notify")
    })
  })

  it("shows the dependency graph and required-by relationships", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({
      addons: [
        {
          ...addon,
          dependencies: ["LibDep"],
          optionalDeps: ["OptionalDep"],
          embeddedLibraries: ["LibEmbedded"],
          requiredBy: [{ folder: "OtherAddon", title: "Other Addon" }],
        },
      ],
    })

    renderHome()
    fireEvent.click(await screen.findByText("Some Addon"))

    expect(await screen.findByText("Dependency graph")).toBeInTheDocument()
    expect(screen.getByText("LibDep")).toBeInTheDocument()
    expect(screen.getByText("OptionalDep")).toBeInTheDocument()
    expect(screen.getByText("LibEmbedded")).toBeInTheDocument()
    expect(screen.getByText("Other Addon")).toBeInTheDocument()
  })

  it("shows why a required addon cannot be removed", async () => {
    vi.mocked(AppService.RemoveAddon).mockRejectedValueOnce(
      new Error("cannot remove SomeAddon: required by Other Addon"),
    )

    renderHome()
    fireEvent.click(await screen.findByText("Some Addon"))
    fireEvent.click(await screen.findByRole("button", { name: "Delete..." }))
    await confirmDialog("Delete addon")

    expect(await screen.findByText(/required by Other Addon/)).toBeInTheDocument()
  })

  it("shows held and pinned update policies", async () => {
    vi.mocked(AppService.ListAddons).mockResolvedValueOnce({
      addons: [
        { ...addon, tracked: true, policy: "hold" },
        { ...otherAddon, tracked: true, policy: "pin" },
      ],
    })

    renderHome()

    expect(await screen.findByText("held")).toBeInTheDocument()
    expect(await screen.findByText("pinned")).toBeInTheDocument()
  })

  it("opens the detail panel and reveals the addon folder", async () => {
    renderHome()

    fireEvent.click(await screen.findByText("Some Addon"))
    expect(await screen.findByText("v1.9.4", { exact: false })).toBeInTheDocument()

    fireEvent.click(screen.getByText("Show addon folder"))
    expect(AppService.RevealAddon).toHaveBeenCalledWith("SomeAddon")
  })
})
