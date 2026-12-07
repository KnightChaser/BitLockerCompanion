import { useEffect, useState } from 'react'
import {
  Badge,
  Body1,
  Button,
  Caption1,
  Dialog,
  DialogActions,
  DialogBody,
  DialogContent,
  DialogSurface,
  DialogTitle,
  Spinner,
} from '@fluentui/react-components'
import type {
  DiagnosticReport,
  ProcessOwner,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/diagnostics/models'
import type {
  OperationResult,
  VolumeSnapshot,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'

interface LockFailureDialogProps {
  volume: VolumeSnapshot | null
  result: OperationResult | null
  report: DiagnosticReport | null
  scanning: boolean
  submitting: boolean
  onCancel: () => void
  onRescan: () => void
  onRetry: (volumeID: string) => void
  onForceLock: (volumeID: string, consentToken: string) => void
}

function OwnerRow({ owner }: { owner: ProcessOwner }) {
  const [expanded, setExpanded] = useState(false)
  const paths = owner.evidence ?? []
  const visible = expanded ? paths : paths.slice(0, 2)
  const extra = paths.length - visible.length

  return (
    <div style={{ marginTop: 8, paddingBottom: 6, borderBottom: '1px solid rgba(128,128,128,0.2)' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Body1>
          <strong>{owner.imageName}</strong>
        </Body1>
        <Caption1>PID {owner.pid}</Caption1>
      </div>
      {visible.map((ev, idx) => (
        <div key={`${ev.path}-${idx}`} style={{ wordBreak: 'break-all' }}>
          <Caption1>
            {ev.path} ({ev.objectKind} · {ev.kind === 'observed_handle' ? 'observed' : ev.kind})
          </Caption1>
        </div>
      ))}
      {paths.length > 2 && (
        <Button appearance="transparent" size="small" onClick={() => setExpanded((e) => !e)}>
          {expanded ? 'Show fewer paths' : `+${extra} more path(s)`}
        </Button>
      )}
    </div>
  )
}

export function LockFailureDialog({
  volume,
  result,
  report,
  scanning,
  submitting,
  onCancel,
  onRescan,
  onRetry,
  onForceLock,
}: LockFailureDialogProps) {
  const [confirmingForce, setConfirmingForce] = useState(false)

  useEffect(() => {
    setConfirmingForce(false)
  }, [result?.operationId])

  const open = volume !== null && result !== null
  const label = volume?.label ? `${volume.label} (${volume.driveLetter})` : volume?.driveLetter ?? ''
  const canForce = Boolean(result?.forceLockToken)
  const owners = report?.owners ?? []

  const statusBadge = scanning
    ? 'Scanning…'
    : report?.scanStatus === 'completed_best_effort'
      ? 'Best-effort scan'
      : report?.scanStatus === 'partial'
        ? 'Partial scan'
        : report?.scanStatus === 'unavailable'
          ? 'Unavailable'
          : report?.scanStatus === 'failed'
            ? 'Failed'
            : report?.scanStatus === 'cancelled'
              ? 'Cancelled'
              : 'Not scanned'

  return (
    <Dialog open={open} onOpenChange={(_, data) => !data.open && onCancel()}>
      <DialogSurface>
        <DialogBody>
          <DialogTitle>
            {confirmingForce ? `Force lock ${label}?` : `Unable to lock ${label}`}
          </DialogTitle>
          <DialogContent>
            {confirmingForce ? (
              <Body1>
                Windows will attempt to dismount this volume even if applications are using it. Open
                files may become inaccessible, unsaved data may be lost, and ongoing writes or
                database operations may fail. Diagnostic results may be incomplete. Save your work
                and stop active transfers before proceeding.
              </Body1>
            ) : (
              <>
                <Body1>{result?.message}</Body1>
                {result?.rawCodeHex && (
                  <div style={{ marginTop: 4 }}>
                    <Caption1>Code: {result.rawCodeHex}</Caption1>
                  </div>
                )}

                <div
                  style={{
                    marginTop: 12,
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                  }}
                >
                  <Caption1>
                    <strong>Observed volume handles</strong>
                  </Caption1>
                  <Badge appearance="outline">{statusBadge}</Badge>
                </div>

                {scanning ? (
                  <div style={{ marginTop: 8 }}>
                    <Spinner size="small" label="Scanning open volume handles…" />
                  </div>
                ) : (
                  <div style={{ maxHeight: 220, overflowY: 'auto', marginTop: 4 }}>
                    {owners.length > 0 ? (
                      <>
                        <Caption1>
                          These applications have observed handles on this volume. They may prevent
                          locking.
                        </Caption1>
                        {owners.map((o) => (
                          <OwnerRow key={`${o.pid}-${o.creationTime}`} owner={o} />
                        ))}
                      </>
                    ) : report?.scanStatus === 'unavailable' ? (
                      <Caption1>
                        Handle diagnostics are unavailable on this system. Close applications
                        manually, retry, or force lock if appropriate.
                      </Caption1>
                    ) : (
                      <Caption1>
                        No matching handles were detected. Other volume references may exist.
                      </Caption1>
                    )}

                    {report?.coverageReasons && report.coverageReasons.length > 0 && (
                      <div style={{ marginTop: 8 }}>
                        <Caption1>{report.coverageReasons.join(' ')}</Caption1>
                      </div>
                    )}
                  </div>
                )}
              </>
            )}
          </DialogContent>
          <DialogActions>
            {confirmingForce ? (
              <>
                <Button
                  appearance="secondary"
                  onClick={() => setConfirmingForce(false)}
                  autoFocus
                  disabled={submitting}
                >
                  Cancel
                </Button>
                <Button
                  appearance="primary"
                  disabled={submitting}
                  onClick={() => {
                    if (volume && result?.forceLockToken) {
                      onForceLock(volume.volumeId, result.forceLockToken)
                    }
                  }}
                >
                  Force Lock
                </Button>
              </>
            ) : (
              <>
                <Button appearance="secondary" onClick={onCancel} autoFocus disabled={submitting}>
                  Cancel
                </Button>
                <Button
                  appearance="secondary"
                  disabled={scanning || submitting}
                  onClick={onRescan}
                >
                  Rescan
                </Button>
                <Button
                  appearance="primary"
                  disabled={submitting}
                  onClick={() => volume && onRetry(volume.volumeId)}
                >
                  Retry
                </Button>
                {canForce && (
                  <Button
                    appearance="secondary"
                    disabled={submitting}
                    onClick={() => setConfirmingForce(true)}
                  >
                    Force Lock…
                  </Button>
                )}
              </>
            )}
          </DialogActions>
        </DialogBody>
      </DialogSurface>
    </Dialog>
  )
}
