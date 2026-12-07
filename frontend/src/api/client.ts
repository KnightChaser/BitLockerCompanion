import * as AppService from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/app/appservice'
import type { Preferences } from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/app/models'
import type {
  OperationResult,
  VolumeSnapshot,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'

export interface VolumeClient {
  listVolumes(): Promise<VolumeSnapshot[]>
  refreshVolumes(): Promise<VolumeSnapshot[]>
  lockVolume(volumeID: string): Promise<OperationResult>
  unlockWithPassphrase(volumeID: string, secret: string): Promise<OperationResult>
  unlockWithRecoveryPassword(volumeID: string, secret: string): Promise<OperationResult>
  getPreferences(): Promise<Preferences>
  setPreferences(p: Preferences): Promise<void>
}

export const wailsVolumeClient: VolumeClient = {
  listVolumes: () => AppService.ListVolumes(),
  refreshVolumes: () => AppService.RefreshVolumes(),
  lockVolume: (volumeID) => AppService.LockVolume(volumeID),
  unlockWithPassphrase: (volumeID, secret) => AppService.UnlockWithPassphrase(volumeID, secret),
  unlockWithRecoveryPassword: (volumeID, secret) =>
    AppService.UnlockWithRecoveryPassword(volumeID, secret),
  getPreferences: () => AppService.GetPreferences(),
  setPreferences: (p) => AppService.SetPreferences(p),
}
