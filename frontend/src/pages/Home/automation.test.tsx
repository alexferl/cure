import { fireEvent, screen, waitFor } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { checkpoint } from "./test-fixtures"
import { confirmDialog, expectInCard, renderHome } from "./test-helpers"

describe("Home", () => {
  it("creates a checkpoint", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const create = await screen.findByRole("button", { name: "Create checkpoint" })
    await waitFor(() => expect(create).not.toBeDisabled())
    fireEvent.click(create)

    await waitFor(() => expect(AppService.CreateCheckpoint).toHaveBeenCalled())
    expect(await screen.findByText(/Created checkpoint with 1 addon and a WTF snapshot/)).toBeInTheDocument()
    expectInCard("Checkpoints", /Created checkpoint/)
  })

  it("rolls back to a checkpoint and deletes it", async () => {
    vi.mocked(AppService.ListCheckpoints).mockResolvedValue([checkpoint])

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const rollback = await screen.findByRole("button", { name: "Roll back" })
    fireEvent.click(rollback)
    await confirmDialog("Roll back")

    await waitFor(() => {
      expect(AppService.RestoreCheckpoint).toHaveBeenCalledWith(checkpoint.id)
    })
    expect(await screen.findByText(/Rolled back/)).toBeInTheDocument()
    expectInCard("Checkpoints", /Rolled back/)

    fireEvent.click(screen.getByRole("button", { name: "Delete..." }))
    await confirmDialog("Delete")
    await waitFor(() => {
      expect(AppService.DeleteCheckpoint).toHaveBeenCalledWith(checkpoint.id)
    })

    // Restore the default for the remaining tests.
    vi.mocked(AppService.ListCheckpoints).mockResolvedValue([])
  })

  it("shows and applies queued changes", async () => {
    vi.mocked(AppService.ListQueuedChanges).mockResolvedValue([
      {
        id: "queued-1",
        kind: "update",
        description: "Update Some Addon",
        createdAt: "2026-01-01T12:00:00Z",
        installName: "Forever",
      },
    ])
    vi.mocked(AppService.ApplyQueuedChanges).mockResolvedValueOnce({
      applied: 1,
      deferred: 0,
      failed: [],
      skipped: false,
      reason: "",
    })

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByText("Update Some Addon")).toBeInTheDocument()
    const apply = screen.getByRole("button", { name: "Apply now" })
    await waitFor(() => expect(apply).not.toBeDisabled())
    fireEvent.click(apply)

    await waitFor(() => expect(AppService.ApplyQueuedChanges).toHaveBeenCalled())
    expect(await screen.findByText(/Queued changes: 1 applied/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Remove" }))
    await waitFor(() => {
      expect(AppService.RemoveQueuedChange).toHaveBeenCalledWith("queued-1")
    })

    // Restore the default for the remaining tests.
    vi.mocked(AppService.ListQueuedChanges).mockResolvedValue([])
  })

  it("scans addon health and removes orphaned libraries", async () => {
    vi.mocked(AppService.GetHealthReport).mockResolvedValueOnce({
      scanned: 12,
      issues: [
        {
          kind: "orphan-library",
          folder: "LibOrphan",
          title: "Orphan Lib",
          detail: "No installed addon depends on this library.",
        },
        {
          kind: "duplicate-library",
          folder: "LibDup",
          title: "Duplicate Lib",
          detail: "Also provided by Other Addon",
        },
        {
          kind: "broken-toc",
          folder: "NoTOC",
          title: "NoTOC",
          detail: "No .toc file found.",
        },
        {
          kind: "interface",
          folder: "Outdated",
          title: "Outdated",
          detail: "Interface 120107 does not match client 16001.",
        },
        {
          kind: "untracked",
          folder: "Plain",
          title: "Plain",
          detail: "No Cure provenance. Adopt it to track updates.",
        },
        {
          kind: "saved-variables",
          title: "Big.lua",
          detail: "WTF/Account/ACCOUNT/SavedVariables/Big.lua",
          size: 20971520,
        },
      ],
    })
    vi.mocked(AppService.RemoveAddon).mockClear()

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByText("Orphan Lib")).toBeInTheDocument()
    expect(screen.getByText("Duplicate Lib")).toBeInTheDocument()
    expect(screen.getByText("Broken TOCs")).toBeInTheDocument()
    expect(screen.getByText("Interface mismatches")).toBeInTheDocument()
    expect(screen.getByText("Untracked addons")).toBeInTheDocument()
    expect(screen.getByText("Large SavedVariables")).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Remove library" }))
    await waitFor(() => {
      expect(AppService.RemoveAddon).toHaveBeenCalledWith("LibOrphan")
    })
  })
  it("applies automatic updates on launch", async () => {
    vi.mocked(AppService.GetSettings).mockResolvedValueOnce({
      autoUpdate: true,
      periodicChecks: true,
      checkIntervalMinutes: 180,
      showDockIcon: false,
      showMenuBarIcon: true,
      platform: "darwin",
    })
    vi.mocked(AppService.AutoUpdateAddons).mockResolvedValueOnce({
      skipped: false,
      reason: "",
      updated: [{ folder: "SomeAddon", version: "2.0.0", source: "curseforge:some", queued: false }],
      failed: [],
    })

    renderHome()

    await waitFor(() => expect(AppService.AutoUpdateAddons).toHaveBeenCalled())
    expect(await screen.findByText(/Auto-updated 1 addon/)).toBeInTheDocument()
  })

  it("re-checks for updates periodically", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      renderHome()
      expect(await screen.findByText("Some Addon")).toBeInTheDocument()

      // Let the launch-time check finish, then watch the periodic one.
      await vi.advanceTimersByTimeAsync(0)
      await waitFor(() => expect(AppService.CheckUpdates).toHaveBeenCalled())
      vi.mocked(AppService.CheckUpdates).mockClear()
      vi.mocked(AppService.CheckAppUpdate).mockClear()

      await vi.advanceTimersByTimeAsync(180 * 60 * 1000)
      await waitFor(() => expect(AppService.CheckUpdates).toHaveBeenCalled())
      // Cure's own release check rides the same tick.
      await waitFor(() => expect(AppService.CheckAppUpdate).toHaveBeenCalled())
    } finally {
      vi.useRealTimers()
    }
  })
})
