import { useState } from 'react'
import {
  Badge,
  Body1,
  Button,
  Caption1,
  Card,
  makeStyles,
  tokens,
} from '@fluentui/react-components'
import {
  LockClosedRegular,
  LockOpenRegular,
  ShieldQuestionRegular,
  ChevronDownRegular,
  ChevronUpRegular,
} from '@fluentui/react-icons'
import type { VolumeSnapshot } from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'
import { STRINGS } from '../strings'
import { formatCapacityBytes, formatUnknown } from '../utils/volumeFormat'

const useStyles = makeStyles({
  card: {
    borderRadius: '8px',
    padding: tokens.spacingHorizontalL,
  },
  row: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: tokens.spacingHorizontalM,
    flexWrap: 'wrap',
  },
  info: {
    display: 'flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalM,
  },
  titleRow: {
    display: 'flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalS,
    flexWrap: 'wrap',
  },
  actions: {
    display: 'flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalS,
  },
  details: {
    marginTop: tokens.spacingVerticalM,
    paddingTop: tokens.spacingVerticalS,
    borderTop: `1px solid ${tokens.colorNeutralStroke2}`,
    display: 'grid',
    gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
    gap: tokens.spacingVerticalXS,
  },
})

interface VolumeCardProps {
  volume: VolumeSnapshot
  pending: boolean
  onLock: (volumeID: string) => void
  onUnlockClick: (volume: VolumeSnapshot) => void
}

export function VolumeCard({ volume, pending, onLock, onUnlockClick }: VolumeCardProps) {
  const styles = useStyles()
  const [expanded, setExpanded] = useState(false)

  const isLocked = volume.lockStatus === 'locked'
  const isUnlocked = volume.lockStatus === 'unlocked'
  const isEligible = volume.eligibility === 'eligible' && !volume.isOsVolume

  const statusIcon = isLocked ? (
    <LockClosedRegular fontSize={24} />
  ) : isUnlocked ? (
    <LockOpenRegular fontSize={24} />
  ) : (
    <ShieldQuestionRegular fontSize={24} />
  )

  const statusText =
    volume.detectionState === 'unknown'
      ? STRINGS.unavailable
      : isLocked
        ? 'Locked'
        : isUnlocked
          ? 'Unlocked'
          : formatUnknown(volume.detectionState)

  return (
    <Card className={styles.card}>
      <div className={styles.row}>
        <div className={styles.info}>
          {statusIcon}
          <div>
            <div className={styles.titleRow}>
              <Body1>
                <strong>{volume.driveLetter}</strong>{' '}
                {volume.label ? volume.label : STRINGS.unavailable}
              </Body1>
              {volume.isOsVolume && (
                <Badge appearance="tint" color="informative">
                  {STRINGS.readOnlyBadge}
                </Badge>
              )}
              <Badge appearance="outline">{statusText}</Badge>
            </div>
            <Caption1>
              {formatUnknown(volume.driveType)} · {formatCapacityBytes(volume.capacityBytes)}
              {volume.eligibilityReason ? ` · ${volume.eligibilityReason}` : ''}
            </Caption1>
          </div>
        </div>

        <div className={styles.actions}>
          {isEligible && isLocked && (
            <Button
              appearance="primary"
              disabled={pending}
              onClick={() => onUnlockClick(volume)}
            >
              {STRINGS.unlock}
            </Button>
          )}
          {isEligible && isUnlocked && (
            <Button
              appearance="secondary"
              disabled={pending}
              onClick={() => onLock(volume.volumeId)}
            >
              {STRINGS.lock}
            </Button>
          )}
          <Button
            appearance="subtle"
            icon={expanded ? <ChevronUpRegular /> : <ChevronDownRegular />}
            onClick={() => setExpanded((e) => !e)}
            aria-expanded={expanded}
          >
            {expanded ? STRINGS.detailsHide : STRINGS.detailsShow}
          </Button>
        </div>
      </div>

      {expanded && (
        <div className={styles.details}>
          <Caption1>Detection: {formatUnknown(volume.detectionState)}</Caption1>
          <Caption1>Lock: {formatUnknown(volume.lockStatus)}</Caption1>
          <Caption1>Protection: {formatUnknown(volume.protectionStatus)}</Caption1>
          <Caption1>Conversion: {formatUnknown(volume.conversionStatus)}</Caption1>
          <Caption1>Method: {formatUnknown(volume.encryptionMethod)}</Caption1>
          {volume.encryptionPercentage !== undefined && volume.encryptionPercentage !== null && (
            <Caption1>Progress: {volume.encryptionPercentage}%</Caption1>
          )}
          <Caption1>
            Auto-unlock:{' '}
            {volume.autoUnlockEnabled === undefined || volume.autoUnlockEnabled === null
              ? STRINGS.unavailable
              : volume.autoUnlockEnabled
                ? 'Enabled'
                : 'Disabled'}
          </Caption1>
          <Caption1>
            Protectors:{' '}
            {volume.protectorTypes && volume.protectorTypes.length > 0
              ? volume.protectorTypes.map((p) => formatUnknown(p)).join(', ')
              : STRINGS.unavailable}
          </Caption1>
        </div>
      )}
    </Card>
  )
}
