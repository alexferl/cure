import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { character, otherCharacter } from "./test-fixtures"
import { chooseOption, confirmDialog, expectInCard, renderHome } from "./test-helpers"

describe("Home", () => {
  it("backs up WTF and restores a backup after confirmation", async () => {
    vi.mocked(AppService.ListBackups).mockResolvedValue([
      { name: "cure-backup-20260101-120000.zip", size: 4096, createdAt: "2026-01-01T12:00:00Z" },
    ])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const backup = await screen.findByRole("button", { name: "Back up WTF" })
    await waitFor(() => expect(backup).not.toBeDisabled())
    fireEvent.click(backup)
    await waitFor(() => expect(AppService.CreateBackup).toHaveBeenCalled())
    expect(await screen.findByText(/Backed up WTF/)).toBeInTheDocument()
    expectInCard("Backups", /Backed up WTF/)

    const restore = await screen.findByRole("button", { name: "Restore" })
    fireEvent.click(restore)
    await confirmDialog("Restore")
    await waitFor(() => {
      expect(AppService.RestoreBackup).toHaveBeenCalledWith("cure-backup-20260101-120000.zip")
    })
    expect(await screen.findByText(/Restored cure-backup/)).toBeInTheDocument()
    expectInCard("Backups", /Restored cure-backup/)

    // Restore the default for the remaining tests.
    vi.mocked(AppService.ListBackups).mockResolvedValue([])
  })

  it("saves a profile of the selected character", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const name = await screen.findByLabelText("Profile name")
    fireEvent.input(name, { target: { value: "Raid" } })
    await waitFor(() => expect(name).toHaveValue("Raid"))

    const save = screen.getByRole("button", { name: "Save current" })
    await waitFor(() => expect(save).not.toBeDisabled())
    fireEvent.click(save)

    await waitFor(() => {
      expect(AppService.SaveProfile).toHaveBeenCalledWith("Raid", character.path)
    })
    expect(await screen.findByText(/Saved profile "Raid"/)).toBeInTheDocument()
  })

  it("exports a shareable pack as a file or code", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const name = await screen.findByLabelText("Pack name")
    fireEvent.input(name, { target: { value: "Raid night" } })
    await waitFor(() => expect(name).toHaveValue("Raid night"))

    const exportFile = screen.getByRole("button", { name: "Export file..." })
    await waitFor(() => expect(exportFile).not.toBeDisabled())
    fireEvent.click(exportFile)
    await waitFor(() => {
      expect(AppService.ExportPack).toHaveBeenCalledWith(character.path, "Raid night")
    })
    expect(await screen.findByText(/Exported pack to \/tmp\/Raid.json/)).toBeInTheDocument()
    expectInCard("Shareable packs", /Exported pack/)

    const exportCode = screen.getByRole("button", { name: "Export code" })
    await waitFor(() => expect(exportCode).not.toBeDisabled())
    fireEvent.click(exportCode)
    await waitFor(() => {
      expect(AppService.ExportPackCode).toHaveBeenCalledWith(character.path, "Raid night")
    })
    expect(await screen.findByLabelText("Pack code")).toHaveValue("cure1:ABC")
    expect(screen.getByText("Pack code ready. Copy it to share.")).toBeInTheDocument()
  })

  it("imports a pack from a code", async () => {
    vi.mocked(AppService.ImportPackCode).mockResolvedValueOnce({
      profile: "Raid",
      installed: 1,
      alreadyInstalled: 2,
      enabled: 3,
      unavailable: ["Ghost"],
      failed: [],
    })

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const input = await screen.findByLabelText("Pack code to import")
    fireEvent.input(input, { target: { value: "cure1:ABC" } })
    await waitFor(() => expect(input).toHaveValue("cure1:ABC"))

    const importCode = screen.getByRole("button", { name: "Import code" })
    await waitFor(() => expect(importCode).not.toBeDisabled())
    fireEvent.click(importCode)

    await waitFor(() => {
      expect(AppService.ImportPackCode).toHaveBeenCalledWith(character.path, "cure1:ABC")
    })
    expect(
      await screen.findByText(/1 installed, 2 already installed, 3 states applied, 1 unavailable/),
    ).toBeInTheDocument()
    expect(screen.getByText(/Saved profile "Raid"/)).toBeInTheDocument()
  })

  it("imports a pack from a file", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const importFile = await screen.findByRole("button", { name: "Import file..." })
    await waitFor(() => expect(importFile).not.toBeDisabled())
    fireEvent.click(importFile)

    await waitFor(() => {
      expect(AppService.ImportPack).toHaveBeenCalledWith(character.path)
    })
    expect(await screen.findByText(/Imported pack: 1 installed/)).toBeInTheDocument()
    expectInCard("Shareable packs", /Imported pack/)
  })

  it("shows SavedVariables sizes per addon", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByText("SavedVariables explorer")).toBeInTheDocument()
    expect(await screen.findByText("Weak Auras")).toBeInTheDocument()
    expect(screen.getByText("Some Addon")).toBeInTheDocument()
    expect(screen.getByText(/2 addons/)).toBeInTheDocument()
    expect(screen.getByText("2.0 KB")).toBeInTheDocument()
    expect(screen.getByText("1.0 KB")).toBeInTheDocument()
  })

  it("exports and imports SavedVariables", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const exportButton = await screen.findByRole("button", { name: "Export SavedVariables..." })
    await waitFor(() => expect(exportButton).not.toBeDisabled())
    fireEvent.click(exportButton)
    await waitFor(() => {
      expect(AppService.ExportSavedVariables).toHaveBeenCalledWith(character.path)
    })
    expect(await screen.findByText(/Exported 3 SavedVariables files \(4.0 KB\)/)).toBeInTheDocument()
    expectInCard("SavedVariables explorer", /Exported 3 SavedVariables files/)

    const importButton = screen.getByRole("button", { name: "Import SavedVariables..." })
    await waitFor(() => expect(importButton).not.toBeDisabled())
    fireEvent.click(importButton)
    await waitFor(() => {
      expect(AppService.ImportSavedVariables).toHaveBeenCalledWith(character.path)
    })
    expect(await screen.findByText(/Imported 3 SavedVariables files \(2 account, 1 character\)/)).toBeInTheDocument()
    expectInCard("SavedVariables explorer", /Imported 3 SavedVariables files/)
    expect(screen.getByText(/cure-backup-20260101-120000\.zip/)).toBeInTheDocument()
  })

  it("compares SavedVariables with another character or an export", async () => {
    vi.mocked(AppService.GetCharacters).mockResolvedValueOnce([character, otherCharacter])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    await waitFor(() => expect(screen.getByLabelText("Compare with character")).not.toBeDisabled())
    await chooseOption("Compare with character", otherCharacter.displayName)

    const compare = screen.getByRole("button", { name: "Compare" })
    await waitFor(() => expect(compare).not.toBeDisabled())
    fireEvent.click(compare)
    await waitFor(() => {
      expect(AppService.CompareSavedVariables).toHaveBeenCalledWith(character.path, otherCharacter.path)
    })
    expect(await screen.findByText("Alt-Earthshield to Yabika-Earthshield")).toBeInTheDocument()
    expect(screen.getByText(/1 changed · 1 added · 1 removed · 2 unchanged/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Compare file..." }))
    await waitFor(() => {
      expect(AppService.CompareSavedVariablesFile).toHaveBeenCalledWith(character.path)
    })
  })

  it("applies a profile to the selected character", async () => {
    vi.mocked(AppService.ListProfiles).mockResolvedValueOnce([
      { name: "Raid", createdAt: "2026-01-01T12:00:00Z", addons: 2 },
    ])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const apply = await screen.findByRole("button", { name: "Apply" })
    fireEvent.click(apply)
    await confirmDialog("Apply")
    await waitFor(() => {
      expect(AppService.ApplyProfile).toHaveBeenCalledWith("Raid", character.path)
    })
    expect(await screen.findByText(/Applied "Raid"/)).toBeInTheDocument()

    // The result is reported on the Profiles card, next to the control that
    // produced it, not on some other card lower down the page.
    const alert = screen.getByRole("status")
    const profilesCard = screen
      .getByText("Profiles", { selector: "[data-slot='card-title']" })
      .closest("[data-slot='card']")
    expect(profilesCard).not.toBeNull()
    expect(profilesCard).toContainElement(alert)
    expect(screen.getAllByRole("status")).toHaveLength(1)
  })
})
