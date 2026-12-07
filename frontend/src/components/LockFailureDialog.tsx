import { useEffect, useState } from 'react'
import {
  Badge,
  Body1,
  Button,
  Caption1,
  Checkbox,
  Dialog,
  DialogActions,
  DialogBody,
  DialogContent,
  DialogSurface,
  DialogTitle,
  Spinner,
} from '@fluentui/react-components'
import type {
  CloseResult,
  CloseTarget,
  DiagnosticReport,
  ProcessOwner,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/diagnostics/models'
import type {
  OperationResult,
  VolumeSnapshot,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'
import { CopyableCode } from './CopyableCode'

interface LockFailureDialogProps {
  volume: VolumeSnapshot | null
  result: OperationResult | null
  report: DiagnosticReport | null
  closeResults: CloseResult[]
  scanning: boolean
  closingApps: boolean
  submitting: boolean
  onCancel: () => void
  onRescan: () => void
  onCloseSelected: (targets: CloseTarget[]) => void
  onRetry: (volumeID: string) => void
  onForceLock: (volumeID: string, consentToken: string) => void
}

function ownerKey(o: ProcessOwner): string {
  return `${o.pid}:${o.creationTime}`
}

function OwnerRow({
  owner,
  checked,
  onToggle,
}: {
  owner: ProcessOwner
  checked: boolean
  onToggle: (checked: boolean) => void
}) {
  const [expanded, setExpanded] = useState(false)
  const paths = owner.evidence ?? []
  const visible = expanded ? paths : paths.slice(0, 2)
  const extra = paths.length - visible.length
  const eligible = owner.closeEligibility === 'eligible'

  return (
    <div style={{ marginTop: 8, paddingBottom: 6, borderBottom: '1px solid rgba(128,128,128,0.2)' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Checkbox
          checked={checked}
          disabled={!eligible}
          onChange={(_, data) => onToggle(Boolean(data.checked))}
          label={
            <span>
              <strong>{owner.imageName}</strong>
            </span>
          }
        />
        <Caption1>
          PID <CopyableCode value={String(owner.pid)} />
        </Caption1>
      </div>
      {owner.closeReason && (
        <div style={{ marginLeft: 28 }}>
          <Caption1>{owner.closeReason}</Caption1>
        </div>
      )}
      {visible.map((ev, idx) => (
        <div key={`${ev.path}-${idx}`} style={{ marginLeft: 28, marginTop: 2, wordBreak: 'break-all' }}>
          <Caption1>
            <CopyableCode value={ev.path} /> ({ev.objectKind} ·{' '}
            {ev.kind === 'observed_handle' ? 'observed' : ev.kind})
          </Caption1>
        </div>
      ))}
      {paths.length > 2 && (
        <div style={{ marginLeft: 24 }}>
          <Button appearance="transparent" size="small" onClick={() => setExpanded((e) => !e)}>
            {expanded ? 'Show fewer paths' : `+${extra} more path(s)`}
          </Button>
        </div>
      )}
    </div>
  )
}

export function LockFailureDialog({
  volume,
  result,
  report,
  closeResults,
  scanning,
  closingApps,
  submitting,
  onCancel,
  onRescan,
  onCloseSelected,
  onRetry,
  onForceLock,
}: LockFailureDialogProps) {
  const [confirmingForce, setConfirmingForce] = useState(false)
  const [confirmingClose, setConfirmingClose] = useState(false)
  const [selectedKeys, setSelectedKeys] = useState<Record<string, boolean>>({})
  const [hadOwners, setHadOwners] = useState(false)
  const [readyToLock, setReadyToLock] = useState(false)

  useEffect(() => {
    setConfirmingForce(false)
    setConfirmingClose(false)
    setSelectedKeys({})
    setHadOwners(false)
    setReadyToLock(false)
  }, [result?.operationId])

  useEffect(() => {
    setSelectedKeys({})
    if (!scanning && report) {
      const count = report.owners?.length ?? 0
      if (count > 0) {
        setHadOwners(true)
        setReadyToLock(false)
      } else if (hadOwners && count === 0) {
        setReadyToLock(true)
      }
    }
  }, [scanning, report, hadOwners])

  const open = volume !== null && result !== null
  const label = volume?.label ? `${volume.label} (${volume.driveLetter})` : volume?.driveLetter ?? ''
  const canForce = Boolean(result?.forceLockToken)
  const owners = report?.owners ?? []

  const selectedTargets: CloseTarget[] = owners
    .filter((o) => o.closeEligibility === 'eligible' && selectedKeys[ownerKey(o)])
    .map((o) => ({
      pid: o.pid,
      creationTime: o.creationTime ?? '',
      imageName: o.imageName,
    }))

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
      <DialogSurface style={{ maxWidth: 660, width: '92vw' }}>
        <DialogBody>
          <DialogTitle>
            {confirmingForce
              ? `Force lock ${label}?`
              : confirmingClose
                ? `Request close for ${selectedTargets.length} app(s)?`
                : readyToLock
                  ? `Volume ${label} is ready`
                  : `Unable to lock ${label}`}
          </DialogTitle>
          <DialogContent>
            {readyToLock ? (
              <Body1>
                All previously detected handles on {label} have been cleared. Would you like to lock
                the volume now?
              </Body1>
            ) : confirmingForce ? (
              <Body1>
                Windows will attempt to dismount this volume even if applications are using it. Open
                files may become inaccessible, unsaved data may be lost, and ongoing writes or
                database operations may fail. Diagnostic results may be incomplete. Save your work
                and stop active transfers before proceeding.
              </Body1>
            ) : confirmingClose ? (
              <>
                <Body1>
                  Send a normal close request (WM_CLOSE) to the following applications using{' '}
                  {label}? Applications with unsaved work may prompt you to save.
                </Body1>
                <ul style={{ margin: '8px 0 0 18px', padding: 0 }}>
                  {selectedTargets.map((t) => (
                    <li key={`${t.pid}-${t.creationTime}`}>
                      <strong>{t.imageName}</strong> (PID {t.pid})
                    </li>
                  ))}
                </ul>
              </>
            ) : (
              <>
                <Body1>{result?.message}</Body1>
                {result?.rawCodeHex && (
                  <div style={{ marginTop: 4 }}>
                    <Caption1>
                      Code: <CopyableCode value={result.rawCodeHex} />
                    </Caption1>
                  </div>
                )}

                {closeResults.length > 0 && (
                  <div style={{ marginTop: 8 }}>
                    <Caption1>
                      <strong>Close request outcomes:</strong>
                    </Caption1>
                    <ul style={{ margin: '4px 0 0 18px', padding: 0 }}>
                      {closeResults.map((cr) => (
                        <li key={`${cr.pid}-${cr.outcome}`}>
                          <Caption1>
                            <strong>{cr.imageName}</strong> (PID {cr.pid}): {cr.outcome} —{' '}
                            {cr.message}
                          </Caption1>
                        </li>
                      ))}
                    </ul>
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

                {scanning || closingApps ? (
                  <div style={{ marginTop: 8 }}>
                    <Spinner
                      size="small"
                      label={
                        closingApps
                          ? 'Requesting graceful closure…'
                          : 'Scanning open volume handles…'
                      }
                    />
                  </div>
                ) : (
                  <div style={{ maxHeight: 220, overflowY: 'auto', marginTop: 4, paddingRight: 12 }}>
                    {owners.length > 0 ? (
                      <>
                        <Caption1>
                          These applications have observed handles on this volume. They may prevent
                          locking.
                        </Caption1>
                        {owners.map((o) => {
                          const key = ownerKey(o)
                          return (
                            <OwnerRow
                              key={key}
                              owner={o}
                              checked={Boolean(selectedKeys[key])}
                              onToggle={(chk) =>
                                setSelectedKeys((prev) => ({ ...prev, [key]: chk }))
                              }
                            />
                          )
                        })}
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
          <DialogActions
            style={{
              display: 'flex',
              justifyContent: 'flex-end',
              gap: 8,
              flexWrap: 'wrap',
            }}
          >
            {readyToLock ? (
              <>
                <Button appearance="secondary" onClick={onCancel} disabled={submitting}>
                  Cancel
                </Button>
                <Button
                  appearance="primary"
                  autoFocus
                  disabled={submitting}
                  onClick={() => volume && onRetry(volume.volumeId)}
                >
                  Lock Now
                </Button>
              </>
            ) : confirmingForce ? (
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
            ) : confirmingClose ? (
              <>
                <Button
                  appearance="secondary"
                  onClick={() => setConfirmingClose(false)}
                  autoFocus
                  disabled={closingApps}
                >
                  Cancel
                </Button>
                <Button
                  appearance="primary"
                  disabled={closingApps || selectedTargets.length === 0}
                  onClick={() => {
                    setConfirmingClose(false)
                    onCloseSelected(selectedTargets)
                  }}
                >
                  Send Close Request
                </Button>
              </>
            ) : (
              <>
                <Button
                  appearance="secondary"
                  onClick={onCancel}
                  autoFocus
                  disabled={submitting || closingApps}
                >
                  Cancel
                </Button>
                <Button
                  appearance="secondary"
                  disabled={scanning || submitting || closingApps}
                  onClick={onRescan}
                >
                  Rescan
                </Button>
                {selectedTargets.length > 0 && (
                  <Button
                    appearance="secondary"
                    disabled={scanning || submitting || closingApps}
                    onClick={() => setConfirmingClose(true)}
                  >
                    Request Close for Selected Apps
                  </Button>
                )}
                <Button
                  appearance="primary"
                  disabled={submitting || closingApps}
                  onClick={() => volume && onRetry(volume.volumeId)}
                >
                  Retry
                </Button>
                {canForce && (
                  <Button
                    appearance="secondary"
                    style={{ whiteSpace: 'nowrap' }}
                    disabled={submitting || closingApps}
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
