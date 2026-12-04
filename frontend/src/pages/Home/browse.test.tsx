import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { installedSearchResult, searchResult, similarResult, versionFile } from "./test-fixtures"
import { chooseOption, renderHome } from "./test-helpers"

describe("Home", () => {
  it("shows project details with screenshots and changelog", async () => {
    vi.mocked(AppService.Search).mockResolvedValueOnce([searchResult])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    const input = await screen.findByLabelText("Search addons")
    fireEvent.input(input, { target: { value: "lfg" } })
    await waitFor(() => expect(input).toHaveValue("lfg"))
    fireEvent.click(screen.getByRole("button", { name: "Search" }))
    await screen.findByText("LFG - How It Should Be")

    fireEvent.click(screen.getByRole("button", { name: "Details" }))

    expect(await screen.findByText("A test description")).toBeInTheDocument()
    expect(screen.getByText(/Fixed a thing/)).toBeInTheDocument()
    expect(screen.getByAltText("Shot")).toHaveAttribute("src", "https://example.com/shot.jpg")
  })

  it("suggests similar addons from the project category", async () => {
    vi.mocked(AppService.Search).mockResolvedValueOnce([searchResult]).mockResolvedValueOnce([similarResult])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    const input = await screen.findByLabelText("Search addons")
    fireEvent.input(input, { target: { value: "lfg" } })
    await waitFor(() => expect(input).toHaveValue("lfg"))
    fireEvent.click(screen.getByRole("button", { name: "Search" }))
    await screen.findByText("LFG - How It Should Be")
    fireEvent.click(screen.getByRole("button", { name: "Details" }))

    await waitFor(() => {
      expect(AppService.GetSimilarAddons).toHaveBeenCalledWith("lfg-how-it-should-be")
    })
    const similar = await screen.findByRole("button", { name: "Find addons like Similar Addon" })
    fireEvent.click(similar)

    await waitFor(() => {
      expect(AppService.Search).toHaveBeenLastCalledWith("Similar Addon", 0)
    })
    expect(await screen.findByText("Similar Addon")).toBeInTheDocument()
  })

  it("browses a category without a search term", async () => {
    vi.mocked(AppService.GetCurseForgeCategories).mockResolvedValueOnce([
      { id: 1, name: "Addons", slug: "addons", isClass: true, classId: 0, displayIndex: 0 },
      { id: 1001, name: "Chat & Communication", slug: "chat", isClass: false, classId: 1, displayIndex: 1 },
    ])
    vi.mocked(AppService.Search).mockResolvedValueOnce([searchResult])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    await chooseOption("Category", "Chat & Communication")

    await waitFor(() => {
      expect(AppService.Search).toHaveBeenLastCalledWith("", 1001)
    })
    expect(await screen.findByText("LFG - How It Should Be")).toBeInTheDocument()
  })

  it("shows starter packs and installs one", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    expect(await screen.findByText("Raid ready")).toBeInTheDocument()
    expect(screen.getByText("Quality of life")).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Install Raid ready pack" }))
    await waitFor(() => {
      expect(AppService.InstallStarterPack).toHaveBeenCalledWith("raid-ready")
    })
    expect(await screen.findByText(/Raid ready: 1 installed/)).toBeInTheDocument()
  })

  it("marks installed addons in Browse results", async () => {
    vi.mocked(AppService.Search).mockResolvedValueOnce([installedSearchResult])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    const input = await screen.findByLabelText("Search addons")
    fireEvent.input(input, { target: { value: "some" } })
    await waitFor(() => expect(input).toHaveValue("some"))
    fireEvent.click(screen.getByRole("button", { name: "Search" }))

    expect(await screen.findByText("Some Addon")).toBeInTheDocument()
    expect(await screen.findByText("installed")).toBeInTheDocument()
  })

  it("lists versions and installs a specific file", async () => {
    vi.mocked(AppService.Search).mockResolvedValueOnce([searchResult])
    vi.mocked(AppService.GetAddonReleases).mockResolvedValueOnce([versionFile])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    const input = await screen.findByLabelText("Search addons")
    fireEvent.input(input, { target: { value: "lfg" } })
    await waitFor(() => expect(input).toHaveValue("lfg"))
    fireEvent.click(screen.getByRole("button", { name: "Search" }))

    expect(await screen.findByText("LFG - How It Should Be")).toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: "Versions" }))
    await waitFor(() => {
      expect(AppService.GetAddonReleases).toHaveBeenCalledWith("curseforge", "lfg-how-it-should-be")
    })

    const install = await screen.findByRole("button", { name: "Install LFG - How It Should Be-1.9.1.zip" })
    fireEvent.click(install)
    await waitFor(() => {
      expect(AppService.InstallRelease).toHaveBeenCalledWith("curseforge", "lfg-how-it-should-be", "9919926", "stable")
    })
  })

  it("installs from Wago", async () => {
    const wagoResult = {
      ...searchResult,
      source: "wago",
      slug: "weakauras",
      name: "WeakAuras",
      url: "https://addons.wago.io/addons/weakauras",
    }
    vi.mocked(AppService.Search).mockResolvedValueOnce([wagoResult])
    vi.mocked(AppService.InstallWago).mockResolvedValueOnce({
      folder: "WeakAuras",
      version: "5.21.1",
      source: "wago:weakauras",
      files: 3,
      queued: false,
    })

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    const input = await screen.findByLabelText("Search addons")
    fireEvent.input(input, { target: { value: "weakauras" } })
    await waitFor(() => expect(input).toHaveValue("weakauras"))
    fireEvent.click(screen.getByRole("button", { name: "Search" }))

    await waitFor(() => expect(AppService.Search).toHaveBeenCalled())
    expect(await screen.findByText("WeakAuras")).toBeInTheDocument()
    expect(screen.getByText("Wago")).toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: "Install" }))

    await waitFor(() => {
      expect(AppService.InstallWago).toHaveBeenCalledWith("weakauras")
    })
  })

  it("shows a loading state while searching", async () => {
    vi.mocked(AppService.Search).mockReturnValueOnce(
      new Promise<never>(() => {}) as unknown as ReturnType<typeof AppService.Search>,
    )

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Browse" }))

    const input = await screen.findByLabelText("Search addons")
    fireEvent.input(input, { target: { value: "weak" } })
    await waitFor(() => expect(input).toHaveValue("weak"))
    fireEvent.click(screen.getByRole("button", { name: "Search" }))

    expect(await screen.findByRole("status")).toHaveTextContent("Searching...")
    expect(screen.getByRole("button", { name: "Searching..." })).toBeDisabled()
  })
})
