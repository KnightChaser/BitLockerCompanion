import type { VolumeSnapshot } from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'

const UNITS = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'] as const

export function formatCapacityBytes(bytes?: string | null): string {
  if (!bytes || !/^\d+$/.test(bytes)) {
    return 'Unavailable'
  }
  let val = BigInt(bytes)
  if (val < 1024n) {
    return `${val.toString()} B`
  }
  let unitIdx = 0
  let rem = 0n
  while (val >= 1024n && unitIdx < UNITS.length - 1) {
    rem = val % 1024n
    val = val / 1024n
    unitIdx++
  }
  const tenths = Number((rem * 10n) / 1024n)
  return `${val.toString()}.${tenths} ${UNITS[unitIdx]}`
}

export function formatUnknown(value?: string | null): string {
  if (!value || value === 'unknown') {
    return 'Unknown'
  }
  return value.replace(/_/g, ' ')
}

export function isValidRecoveryPasswordFormat(input: string): boolean {
  let digits = 0
  for (let i = 0; i < input.length; i++) {
    const c = input[i]
    if (c >= '0' && c <= '9') {
      digits++
    } else if (c !== '-' && c !== ' ') {
      return false
    }
  }
  return digits === 48
}

export interface GroupedVolumes {
  data: VolumeSnapshot[]
  system: VolumeSnapshot[]
  other: VolumeSnapshot[]
}

export function groupVolumes(vols: VolumeSnapshot[]): GroupedVolumes {
  const data: VolumeSnapshot[] = []
  const system: VolumeSnapshot[] = []
  const other: VolumeSnapshot[] = []

  for (const v of vols) {
    if (v.isOsVolume) {
      system.push(v)
    } else if (v.driveType === 'fixed' || v.driveType === 'removable') {
      data.push(v)
    } else {
      other.push(v)
    }
  }
  return { data, system, other }
}
