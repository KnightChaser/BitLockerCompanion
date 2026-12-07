import { useEffect, useState } from 'react'
import {
  Body1,
  Button,
  Dialog,
  DialogActions,
  DialogBody,
  DialogContent,
  DialogSurface,
  DialogTitle,
  Field,
  Input,
  Radio,
  RadioGroup,
  Text,
} from '@fluentui/react-components'
import type { VolumeSnapshot } from '../bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'
import { STRINGS } from '../strings'
import { isValidRecoveryPasswordFormat } from '../utils/volumeFormat'

type CredentialMode = 'passphrase' | 'recovery'

interface UnlockDialogProps {
  volume: VolumeSnapshot | null
  submitting: boolean
  errorMessage: string | null
  onCancel: () => void
  onSubmit: (volumeID: string, mode: CredentialMode, secret: string) => Promise<void>
}

export function UnlockDialog({
  volume,
  submitting,
  errorMessage,
  onCancel,
  onSubmit,
}: UnlockDialogProps) {
  const [mode, setMode] = useState<CredentialMode>('passphrase')
  const [secret, setSecret] = useState('')
  const [localError, setLocalError] = useState<string | null>(null)

  // Clear secret whenever dialog closes or target volume changes.
  useEffect(() => {
    setSecret('')
    setLocalError(null)
  }, [volume?.volumeId])

  const handleClose = () => {
    setSecret('')
    setLocalError(null)
    onCancel()
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!volume) return

    if (mode === 'passphrase') {
      if (secret.length === 0) {
        setLocalError(STRINGS.emptyPassphrase)
        return
      }
    } else if (!isValidRecoveryPasswordFormat(secret)) {
      setLocalError(STRINGS.invalidRecoveryFormat)
      return
    }

    setLocalError(null)
    const value = secret
    setSecret('')
    await onSubmit(volume.volumeId, mode, value)
  }

  const displayError = localError || errorMessage

  return (
    <Dialog open={volume !== null} onOpenChange={(_, data) => !data.open && handleClose()}>
      <DialogSurface>
        <form onSubmit={handleSubmit}>
          <DialogBody>
            <DialogTitle>
              {STRINGS.unlockDialogTitle} {volume?.driveLetter}
            </DialogTitle>
            <DialogContent>
              {volume?.label && <Body1>{volume.label}</Body1>}
              <Field label={STRINGS.credentialTypeLabel}>
                <RadioGroup
                  value={mode}
                  onChange={(_, data) => {
                    setMode(data.value as CredentialMode)
                    setSecret('')
                    setLocalError(null)
                  }}
                >
                  <Radio value="passphrase" label={STRINGS.credentialPassphrase} />
                  <Radio value="recovery" label={STRINGS.credentialRecovery} />
                </RadioGroup>
              </Field>

              <Field
                label={
                  mode === 'passphrase'
                    ? STRINGS.credentialPassphrase
                    : STRINGS.credentialRecovery
                }
                validationMessage={displayError ?? undefined}
                validationState={displayError ? 'error' : 'none'}
              >
                <Input
                  type="password"
                  value={secret}
                  onChange={(_, data) => setSecret(data.value)}
                  placeholder={
                    mode === 'passphrase'
                      ? STRINGS.passphrasePlaceholder
                      : STRINGS.recoveryPlaceholder
                  }
                  autoComplete="off"
                  spellCheck={false}
                  disabled={submitting}
                  autoFocus
                />
              </Field>
              {displayError && (
                <Text role="alert" size={200}>
                  {displayError}
                </Text>
              )}
            </DialogContent>
            <DialogActions>
              <Button appearance="secondary" onClick={handleClose} disabled={submitting}>
                {STRINGS.cancel}
              </Button>
              <Button appearance="primary" type="submit" disabled={submitting}>
                {submitting ? STRINGS.unlocking : STRINGS.unlockSubmit}
              </Button>
            </DialogActions>
          </DialogBody>
        </form>
      </DialogSurface>
    </Dialog>
  )
}
