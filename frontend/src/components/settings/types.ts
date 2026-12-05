import type { InstallInfo } from "@/bindings/github.com/alexferl/cure/internal/app"
import type {
  Settings as AppSettings,
  AutoBackupSettings,
  CheckpointInfo,
  CloudBackupContents,
  CloudBackupInfo,
  CloudBackupRevision,
  GitHubDeviceSignIn,
  HealthReport,
  ProfileInfo,
  QueuedChange,
  SavedVariableAddon,
  SavedVariablesDiff,
  SavedVariablesDiffEntry,
  SavedVariablesReport,
  UpdateState,
} from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type { Info as BackupInfo } from "@/bindings/github.com/alexferl/cure/internal/backup/models"
import type { Character } from "@/bindings/github.com/alexferl/cure/internal/wow/models"
import type { CardId, CardStatus } from "./cardStatus"

export type PendingConfirmation = {
  title: string
  description: string
  confirmLabel: string
  destructive?: boolean
  run: () => void | Promise<void>
}

export type Props = {
  install: InstallInfo | null
  character: Character | null
  characters: Character[]
  settings: AppSettings | null
  version: string
  gameRunning: boolean
  onSettingsChange: (settings: AppSettings) => void
  onApplied: () => void | Promise<void>
}

export type SettingsModel = {
  props: Props
  busy: () => boolean
  // statuses holds one result line per card, keyed by CardId.
  statuses: Record<CardId, CardStatus>
  pendingConfirm: () => PendingConfirmation | null
  setPendingConfirm: (value: PendingConfirmation | null) => void
  runConfirmation: () => Promise<void>

  autoUpdate: () => boolean
  periodicChecks: () => boolean
  checkInterval: () => number
  showDockIcon: () => boolean
  showMenuBarIcon: () => boolean
  savingSettings: () => boolean
  toggleAutoUpdate: (enabled: boolean) => void
  togglePeriodicChecks: (enabled: boolean) => void
  setCheckInterval: (minutes: number) => void
  toggleShowDockIcon: (enabled: boolean) => void
  toggleShowMenuBarIcon: (enabled: boolean) => void
  settingsToggleTitle: (reason: string) => string | undefined
  checkIntervalOptions: () => { value: string; label: string }[]

  launchAtLogin: () => boolean
  launchAtLoginLoading: () => boolean
  launchAtLoginSupported: () => boolean
  toggleLaunchAtLogin: (enabled: boolean) => Promise<void>

  appUpdate: () => UpdateState | null
  appUpdateAvailable: () => boolean
  checkingAppUpdate: () => boolean
  installingAppUpdate: () => boolean
  refreshAppUpdate: () => Promise<void>
  checkAppUpdate: () => Promise<void>
  installAppUpdate: () => void
  openRelease: (url: string) => Promise<void>

  cloud: () => CloudBackupInfo | null
  deviceSignIn: () => GitHubDeviceSignIn | null
  cloudBusy: () => boolean
  cloudToken: () => string
  setCloudToken: (value: string) => void
  cloudRepo: () => string
  setCloudRepo: (value: string) => void
  cloudHistory: () => CloudBackupRevision[]
  cloudHistoryOpen: () => boolean
  cloudHistoryLoading: () => boolean
  cloudHistoryError: () => string
  cloudPreview: () => CloudBackupContents | null
  cloudPreviewSHA: () => string
  cloudPreviewBusy: () => boolean
  cloudPreviewError: () => string
  autoBackup: () => AutoBackupSettings | null
  savingAutoBackup: () => boolean
  autoBackupIntervalOptions: () => { value: string; label: string }[]
  copyCloudText: (text: string, label: string) => Promise<void>
  openCloudRepoPage: () => Promise<void>
  startDeviceSignIn: () => Promise<void>
  cancelDeviceSignIn: () => Promise<void>
  openDevicePage: () => Promise<void>
  signInGitHub: (event: Event) => Promise<void>
  openGitHubTokenPage: () => Promise<void>
  openGitHubAppAccessPage: () => Promise<void>
  signOutGitHub: () => Promise<void>
  saveCloudRepo: (event: Event) => Promise<void>
  backupToCloud: () => Promise<void>
  restoreFromCloud: () => void
  restoreAddonsFromCloud: (revision?: CloudBackupRevision) => void
  restoreFromCloudRevision: (revision: CloudBackupRevision) => void
  toggleCloudHistory: () => Promise<void>
  refreshCloudHistory: () => Promise<void>
  setCloudHistoryLimit: (limit: number) => Promise<void>
  viewCloudRevision: (revision: CloudBackupRevision) => Promise<void>
  clearCloudPreview: () => void
  restoreAddonsLabel: () => string

  toggleAutoCloudBackup: (enabled: boolean) => void
  toggleAutoLocalBackup: (enabled: boolean) => void
  setAutoBackupInterval: (hours: number) => void
  setAutoLocalRetention: (count: number) => void
  autoCloudDescription: () => string
  autoLocalDescription: () => string

  queued: () => QueuedChange[]
  applyQueue: () => Promise<void>
  clearQueue: () => Promise<void>
  removeQueued: (id: string) => Promise<void>

  scanningHealth: () => boolean
  healthReport: () => HealthReport | null
  refreshHealth: () => Promise<void>
  removeLibrary: (folder: string) => Promise<void>

  savedVariables: () => SavedVariablesReport | null
  savedVariablesLoading: () => boolean
  savedVariablesDiff: () => SavedVariablesDiff | null
  compareCharacter: () => string
  setCompareCharacter: (value: string) => void
  compareCharacterOptions: () => { value: string; label: string }[]
  otherCharacters: () => Character[]
  savedVariableAddons: () => SavedVariableAddon[]
  savedVariableDiffEntries: () => SavedVariablesDiffEntry[]
  refreshSavedVariables: () => Promise<void>
  exportSavedVariables: () => Promise<void>
  importSavedVariables: () => Promise<void>
  compareSavedVariables: () => Promise<void>
  compareSavedVariablesFile: () => Promise<void>
  setSavedVariablesDiff: (value: SavedVariablesDiff | null) => void

  checkpoints: () => CheckpointInfo[]
  createCheckpoint: () => Promise<void>
  restoreCheckpoint: (info: CheckpointInfo) => void
  deleteCheckpoint: (id: string) => void

  backups: () => BackupInfo[]
  createBackup: () => Promise<void>
  restoreBackup: (name: string) => void
  deleteBackup: (name: string) => void

  profiles: () => ProfileInfo[]
  profileName: () => string
  setProfileName: (value: string) => void
  saveProfile: (event: Event) => Promise<void>
  applyProfile: (name: string) => void
  exportProfile: (name: string) => Promise<void>
  importProfile: () => Promise<void>
  deleteProfile: (name: string) => void

  packName: () => string
  setPackName: (value: string) => void
  packCode: () => string
  setPackCode: (value: string) => void
  importCode: () => string
  setImportCode: (value: string) => void
  exportPack: () => Promise<void>
  exportPackCode: () => Promise<void>
  copyPackCode: () => Promise<void>
  importPackFile: () => Promise<void>
  importPackCode: () => Promise<void>
}
