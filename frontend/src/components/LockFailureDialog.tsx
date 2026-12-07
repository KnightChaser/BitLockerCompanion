import { useEffect, useState } from 'react'
import {
  Body1,
  Button,
  Caption1,
  Dialog,
  DialogActions,
  DialogBody,
  DialogContent,
  DialogSurface,
  DialogTitle,
} from '@fluentui/react-components'
import type {
  OperationResult,
  VolumeSnapshot,
} from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'

interface LockFailureDialogProps {
  volume: VolumeSnapshot | null
  result: OperationResult | null
  submitting: boolean
  onCancel: () => void
  onRetry: (volumeID: string) => void
  onForceLock: (volumeID: string, consentToken: string) => void
}

export function LockFailureDialog({
  volume,
  result,
  submitting,
  onCancel,
  onRetry,
  onForceLock,
}: LockFailureDialogProps) {
  const [confirmingForce, setConfirmingForce] = useState(false)

  useEffect(() => {
    setConfirmingForce(false)
  }, [result?.operationId])

  const open = volume !== null && result !== null
  const label = volume?.label ? `${volume.label} (${volume.driveLetter})` : volume?.driveLetter ?? ''
  const procs = result?.blockingProcesses ?? []
  const canForce = Boolean(result?.forceLockToken)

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
                {procs.length > 0 ? (
                  <ul style={{ margin: '8px 0 0 18px', padding: 0 }}>
                    {procs.map((p) => (
                      <li key={`${p.pid}-${p.path}`}>
                        <strong>{p.name}</strong> (PID {p.pid}) — {p.path}
                      </li>
                    ))}
                  </ul>
                ) : (
                  <div style={{ marginTop: 8 }}>
                    <Caption1>
                      No matching processes were detected. Other open file handles or system
                      references may exist.
                    </Caption1>
                  </div>
                )}
              </>
            )}
          </DialogContent>
          <DialogActions>
            {confirmingForce ? (
              <>
                <Button appearance="secondary" onClick={() => setConfirmingForce(false)} autoFocus disabled={submitting}>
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
