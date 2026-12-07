import * as AppService from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/app/appservice'
import type { Preferences } from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/app/models'
import type {
  CloseResult,
  CloseTarget,
  DiagnosticReport,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/diagnostics/models'
import type {
  OperationResult,
  VolumeSnapshot,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'

export interface VolumeClient {
  listVolumes(): Promise<VolumeSnapshot[]>
  refreshVolumes(): Promise<VolumeSnapshot[]>
  lockVolume(volumeID: string): Promise<OperationResult>
  forceLockVolume(volumeID: string, consentToken: string): Promise<OperationResult>
  cancelForceLock(volumeID: string): Promise<void>
  scanVolumeDiagnostics(volumeID: string, mountPoint: string): Promise<DiagnosticReport>
  requestGracefulClose(targets: CloseTarget[]): Promise<CloseResult[]>
  unlockWithPassphrase(volumeID: string, secret: string): Promise<OperationResult>
  unlockWithRecoveryPassword(volumeID: string, secret: string): Promise<OperationResult>
  getPreferences(): Promise<Preferences>
  setPreferences(p: Preferences): Promise<void>
  listSystemFonts(): Promise<string[]>
  getStartupEnabled(): Promise<boolean>
  setStartupEnabled(enabled: boolean): Promise<void>
}

export const wailsVolumeClient: VolumeClient = {
  listVolumes: () => AppService.ListVolumes(),
  refreshVolumes: () => AppService.RefreshVolumes(),
  lockVolume: (volumeID) => AppService.LockVolume(volumeID),
  forceLockVolume: (volumeID, consentToken) => AppService.ForceLockVolume(volumeID, consentToken),
  cancelForceLock: (volumeID) => AppService.CancelForceLock(volumeID),
  scanVolumeDiagnostics: (volumeID, mountPoint) =>
    AppService.ScanVolumeDiagnostics(volumeID, mountPoint),
  requestGracefulClose: (targets) => AppService.RequestGracefulClose(targets),
  unlockWithPassphrase: (volumeID, secret) => AppService.UnlockWithPassphrase(volumeID, secret),
  unlockWithRecoveryPassword: (volumeID, secret) =>
    AppService.UnlockWithRecoveryPassword(volumeID, secret),
  getPreferences: () => AppService.GetPreferences(),
  setPreferences: (p) => AppService.SetPreferences(p),
  listSystemFonts: () => AppService.ListSystemFonts(),
  getStartupEnabled: () => AppService.GetStartupEnabled(),
  setStartupEnabled: (enabled) => AppService.SetStartupEnabled(enabled),
}
