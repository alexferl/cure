import { fireEvent, screen, waitFor, within } from "@solidjs/testing-library"
import { describe, expect, it, vi } from "vitest"

vi.mock("@/bindings/github.com/alexferl/cure/internal/app", async () => {
  const { createAppMock } = await import("./test-mocks")
  return createAppMock()
})

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import { character } from "./test-fixtures"
import { chooseOption, confirmDialog, renderHome } from "./test-helpers"

describe("Home", () => {
  it("signs in to GitHub for cloud backup", async () => {
    vi.mocked(AppService.GetCloudBackup).mockResolvedValueOnce({
      available: true,
      signedIn: false,
      browserSignIn: false,
      login: "",
      repo: "",
      repoUrl: "",
      lastBackup: "",
      lastCommitUrl: "",
    })

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    const token = await screen.findByLabelText("GitHub token")
    fireEvent.input(token, { target: { value: "ghp_test" } })
    await waitFor(() => expect(token).toHaveValue("ghp_test"))
    const signIn = screen.getByRole("button", { name: "Sign in" })
    await waitFor(() => expect(signIn).not.toBeDisabled())
    fireEvent.click(signIn)

    await waitFor(() => expect(AppService.SignInGitHub).toHaveBeenCalledWith("ghp_test"))
    expect(await screen.findByText("Signed in to GitHub as alex.")).toBeInTheDocument()
    expect(screen.getByLabelText("Backup repository")).toHaveValue("alex/cure-backup")
  })

  it("shows the GitHub device code while approval is pending", async () => {
    vi.mocked(AppService.GetCloudBackup).mockResolvedValueOnce({
      available: true,
      signedIn: false,
      browserSignIn: true,
      login: "",
      repo: "",
      repoUrl: "",
      lastBackup: "",
      lastCommitUrl: "",
    })
    vi.mocked(AppService.PollGitHubDeviceSignIn).mockResolvedValueOnce({
      pending: true,
      slowDown: false,
      cloud: {
        available: true,
        signedIn: false,
        browserSignIn: true,
        login: "",
        repo: "",
        repoUrl: "",
        lastBackup: "",
        lastCommitUrl: "",
      },
    })

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))
    fireEvent.click(await screen.findByRole("button", { name: "Sign in with GitHub" }))

    expect(await screen.findByText("ABCD-1234")).toBeInTheDocument()
    expect(screen.getByText("Enter code")).toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: "Copy code" }))
    await waitFor(() => expect(AppService.CopyToClipboard).toHaveBeenCalledWith("ABCD-1234"))
    expect(screen.getByRole("button", { name: "Open GitHub" })).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeInTheDocument()
  })

  it("signs in with GitHub in the browser", async () => {
    vi.mocked(AppService.GetCloudBackup).mockResolvedValueOnce({
      available: true,
      signedIn: false,
      browserSignIn: true,
      login: "",
      repo: "",
      repoUrl: "",
      lastBackup: "",
      lastCommitUrl: "",
    })

    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    fireEvent.click(await screen.findByRole("button", { name: "Sign in with GitHub" }))
    await waitFor(() => expect(AppService.StartGitHubDeviceSignIn).toHaveBeenCalled())
    await waitFor(() => expect(AppService.PollGitHubDeviceSignIn).toHaveBeenCalled())
    expect(await screen.findByText("Signed in to GitHub as alex.")).toBeInTheDocument()
    expect(screen.getByLabelText("Backup repository")).toHaveValue("alex/cure-backup")
  })

  it("backs up and restores cloud settings", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByText("Signed in as alex")).toBeInTheDocument()
    await screen.findByText("Yabika")
    fireEvent.click(screen.getByRole("button", { name: "Back up now" }))

    await waitFor(() => expect(AppService.CreateCloudBackup).toHaveBeenCalledWith(character.path))
    expect(await screen.findByText(/Backed up 2 profiles, 1 checkpoint, and settings/)).toBeInTheDocument()
    await waitFor(() => expect(screen.getByRole("button", { name: "Back up now" })).not.toBeDisabled())

    fireEvent.click(screen.getByRole("button", { name: "Restore from cloud..." }))
    await confirmDialog("Restore")

    await waitFor(() => expect(AppService.RestoreCloudBackup).toHaveBeenCalled())
    expect(await screen.findByText(/Restored 2 profiles and 1 checkpoint/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Restore addons from cloud..." }))
    await confirmDialog("Restore addons")
    await waitFor(() => expect(AppService.RestoreCloudAddons).toHaveBeenCalledWith(character.path))
    expect(await screen.findByText(/Restored addons:/)).toBeInTheDocument()
  })

  it("restores a cloud backup revision", async () => {
    const sha = "0123456789abcdef0123456789abcdef01234567"
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByText("Signed in as alex")).toBeInTheDocument()
    fireEvent.click(screen.getByRole("button", { name: "Backup history" }))
    await waitFor(() => expect(AppService.ListCloudBackups).toHaveBeenCalled())
    expect(await screen.findByText("Cure backup 2026-01-02T12:00:00Z")).toBeInTheDocument()
    expect(screen.getByText("0123456")).toBeInTheDocument()
    expect(screen.getByText("latest")).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "View" }))
    await waitFor(() => expect(AppService.GetCloudBackupContents).toHaveBeenCalledWith(sha))
    expect(await screen.findByText("Backup contents")).toBeInTheDocument()
    const preview = (await screen.findByText("Backup contents")).closest<HTMLElement>('[data-slot="card"]')
    expect(preview).not.toBeNull()
    if (!preview) throw new Error("backup contents did not open")
    const previewScreen = within(preview)
    expect(previewScreen.getByText("Default")).toBeInTheDocument()
    expect(previewScreen.getByText("LFG")).toBeInTheDocument()
    expect(previewScreen.getByText("1.9.4 · CurseForge")).toBeInTheDocument()
    expect(previewScreen.getByText("enabled")).toBeInTheDocument()
    expect(previewScreen.getByText("Settings are included in this backup.")).toBeInTheDocument()

    fireEvent.click(screen.getAllByRole("button", { name: "Restore" })[0])
    await confirmDialog("Restore")
    await waitFor(() => expect(AppService.RestoreCloudBackupRevision).toHaveBeenCalledWith(sha))
    expect(await screen.findByText(/Restored 2 profiles and 1 checkpoint from the backup from/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole("button", { name: "Addons" }))
    await confirmDialog("Restore addons")
    await waitFor(() => expect(AppService.RestoreCloudAddonsRevision).toHaveBeenCalledWith(character.path, sha))
    expect(await screen.findByText(/Restored addons from backup history:/)).toBeInTheDocument()
  })

  it("configures automatic backups and the history cap", async () => {
    renderHome()
    fireEvent.click(await screen.findByRole("button", { name: "Settings" }))

    expect(await screen.findByText("Automatic backups")).toBeInTheDocument()
    const cloudToggle = await screen.findByLabelText("Back up to GitHub automatically")
    await waitFor(() => expect(cloudToggle).not.toBeDisabled())
    fireEvent.click(cloudToggle)
    await waitFor(() =>
      expect(AppService.SaveAutoBackupSettings).toHaveBeenCalledWith(
        expect.objectContaining({ cloud: true, intervalHours: 24 }),
      ),
    )

    const localToggle = screen.getByLabelText("Back up WTF automatically")
    await waitFor(() => expect(localToggle).not.toBeDisabled())
    fireEvent.click(localToggle)
    await waitFor(() =>
      expect(AppService.SaveAutoBackupSettings).toHaveBeenCalledWith(
        expect.objectContaining({ cloud: true, local: true }),
      ),
    )

    const interval = screen.getByLabelText("Automatic backup interval")
    await waitFor(() => expect(interval).not.toBeDisabled())
    await chooseOption("Automatic backup interval", "Weekly")
    await waitFor(() =>
      expect(AppService.SaveAutoBackupSettings).toHaveBeenCalledWith(expect.objectContaining({ intervalHours: 168 })),
    )

    const retention = screen.getByLabelText("Automatic WTF retention")
    await waitFor(() => expect(retention).not.toBeDisabled())
    await chooseOption("Automatic WTF retention", "5")
    await waitFor(() =>
      expect(AppService.SaveAutoBackupSettings).toHaveBeenCalledWith(expect.objectContaining({ localRetention: 5 })),
    )

    fireEvent.click(screen.getByRole("button", { name: "Backup history" }))
    await waitFor(() => expect(AppService.ListCloudBackups).toHaveBeenCalled())
    const historyLimit = screen.getByLabelText("Cloud history limit")
    await waitFor(() => expect(historyLimit).not.toBeDisabled())
    await chooseOption("Cloud history limit", "25")
    await waitFor(() =>
      expect(AppService.SaveAutoBackupSettings).toHaveBeenCalledWith(expect.objectContaining({ historyLimit: 25 })),
    )
  })
})
