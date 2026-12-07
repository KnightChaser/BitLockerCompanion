import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  Body1,
  Button,
  Dialog,
  DialogActions,
  DialogBody,
  DialogContent,
  DialogSurface,
  DialogTitle,
  Dropdown,
  Field,
  FluentProvider,
  MessageBar,
  MessageBarActions,
  MessageBarBody,
  Option,
  Spinner,
  Subtitle1,
  Switch,
  Title2,
  makeStyles,
  tokens,
  webDarkTheme,
  webLightTheme,
} from '@fluentui/react-components'
import { ArrowClockwiseRegular, DismissRegular, SettingsRegular } from '@fluentui/react-icons'
import { Events } from '@wailsio/runtime'
import type {
  CloseResult,
  CloseTarget,
  DiagnosticReport,
} from './bindings/github.com/KnightChaser/BitLockerCompanion/internal/diagnostics/models'
import type {
  BlockingProcess,
  OperationResult,
  VolumeSnapshot,
} from './bindings/github.com/KnightChaser/BitLockerCompanion/internal/volume/models'
import { wailsVolumeClient } from './api/client'
import { LockFailureDialog } from './components/LockFailureDialog'
import { UnlockDialog } from './components/UnlockDialog'
import { VolumeCard } from './components/VolumeCard'
import { STRINGS } from './strings'
import { groupVolumes } from './utils/volumeFormat'

type ThemeChoice = 'system' | 'light' | 'dark'

const useStyles = makeStyles({
  root: {
    minHeight: '100vh',
    backgroundColor: tokens.colorNeutralBackground2,
    padding: tokens.spacingHorizontalXL,
    boxSizing: 'border-box',
    fontFamily: '"Segoe UI Variable", "Segoe UI", system-ui, sans-serif',
  },
  container: {
    maxWidth: '860px',
    margin: '0 auto',
    display: 'flex',
    flexDirection: 'column',
    gap: tokens.spacingVerticalL,
  },
  header: {
    display: 'flex',
    alignItems: 'flex-start',
    justifyContent: 'space-between',
    gap: tokens.spacingHorizontalM,
    flexWrap: 'wrap',
  },
  headerActions: {
    display: 'flex',
    alignItems: 'center',
    gap: tokens.spacingHorizontalS,
  },
  section: {
    display: 'flex',
    flexDirection: 'column',
    gap: tokens.spacingVerticalS,
  },
})

export default function App() {
  const styles = useStyles()
  const [volumes, setVolumes] = useState<VolumeSnapshot[]>([])
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [pendingVolumeID, setPendingVolumeID] = useState<string | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [blockingProcesses, setBlockingProcesses] = useState<BlockingProcess[]>([])
  const [unlockTarget, setUnlockTarget] = useState<VolumeSnapshot | null>(null)
  const [unlockError, setUnlockError] = useState<string | null>(null)
  const [lockFailure, setLockFailure] = useState<{
    volume: VolumeSnapshot
    result: OperationResult
  } | null>(null)
  const [diagReport, setDiagReport] = useState<DiagnosticReport | null>(null)
  const [diagScanning, setDiagScanning] = useState(false)
  const [closeResults, setCloseResults] = useState<CloseResult[]>([])
  const [closingApps, setClosingApps] = useState(false)
  const scanGenRef = useRef(0)
  const [themeChoice, setThemeChoice] = useState<ThemeChoice>('system')
  const [fontChoice, setFontChoice] = useState<string>('Consolas')
  const [systemFonts, setSystemFonts] = useState<string[]>(['Consolas'])
  const [startupEnabled, setStartupEnabled] = useState(false)
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [systemDark, setSystemDark] = useState(() => {
    if (typeof window === 'undefined' || !window.matchMedia) return true
    return !window.matchMedia('(prefers-color-scheme: light)').matches
  })

  useEffect(() => {
    if (!window.matchMedia) return
    const mq = window.matchMedia('(prefers-color-scheme: light)')
    const onChange = (e: MediaQueryListEvent) => setSystemDark(!e.matches)
    mq.addEventListener('change', onChange)
    return () => mq.removeEventListener('change', onChange)
  }, [])

  const loadVolumes = useCallback(async (isRefresh = false) => {
    if (isRefresh) setRefreshing(true)
    else setLoading(true)
    try {
      const list = isRefresh
        ? await wailsVolumeClient.refreshVolumes()
        : await wailsVolumeClient.listVolumes()
      setVolumes(list ?? [])
      setLoadError(null)
    } catch {
      setLoadError(`${STRINGS.unavailable}. ${STRINGS.retryGuidance}`)
    } finally {
      setLoading(false)
      setRefreshing(false)
    }
  }, [])

  useEffect(() => {
    void wailsVolumeClient
      .getPreferences()
      .then((p) => {
        if (p.theme === 'light' || p.theme === 'dark' || p.theme === 'system') {
          setThemeChoice(p.theme)
        }
        if (p.fontFamily) {
          setFontChoice(p.fontFamily)
        }
      })
      .catch(() => {})
    void wailsVolumeClient
      .listSystemFonts()
      .then((fonts) => {
        if (fonts && fonts.length > 0) {
          setSystemFonts(fonts)
        }
      })
      .catch(() => {})
    void wailsVolumeClient
      .getStartupEnabled()
      .then((enabled) => setStartupEnabled(Boolean(enabled)))
      .catch(() => {})
    void loadVolumes(false)
  }, [loadVolumes])

  // Refresh on window focus.
  useEffect(() => {
    const onFocus = () => void loadVolumes(true)
    window.addEventListener('focus', onFocus)
    return () => window.removeEventListener('focus', onFocus)
  }, [loadVolumes])

  // Route tray "Unlock D:…" action to UnlockDialog.
  useEffect(() => {
    const cancel = Events.On('tray:unlock', (ev: { data?: unknown }) => {
      const volID = typeof ev?.data === 'string' ? ev.data : ''
      if (!volID) return
      const target = volumes.find((v) => v.volumeId === volID)
      if (target) {
        setUnlockError(null)
        setUnlockTarget(target)
      }
    })
    return () => {
      if (typeof cancel === 'function') cancel()
    }
  }, [volumes])

  // Close unlock dialog safely if target volume was removed.
  useEffect(() => {
    if (unlockTarget && !volumes.some((v) => v.volumeId === unlockTarget.volumeId)) {
      setUnlockTarget(null)
      setUnlockError(null)
    }
  }, [volumes, unlockTarget])

  const handleThemeChange = async (next: ThemeChoice) => {
    setThemeChoice(next)
    try {
      await wailsVolumeClient.setPreferences({ theme: next, fontFamily: fontChoice })
    } catch {
      // Non-fatal preference persistence failure.
    }
  }

  const handleFontChange = async (next: string) => {
    setFontChoice(next)
    try {
      await wailsVolumeClient.setPreferences({ theme: themeChoice, fontFamily: next })
    } catch {
      // Non-fatal preference persistence failure.
    }
  }

  const runDiagnostics = useCallback(async (vol: VolumeSnapshot) => {
    const gen = ++scanGenRef.current
    setDiagScanning(true)
    setDiagReport(null)
    try {
      const rep = await wailsVolumeClient.scanVolumeDiagnostics(vol.volumeId, `${vol.driveLetter}\\`)
      if (scanGenRef.current === gen) {
        setDiagReport(rep)
      }
    } catch {
      if (scanGenRef.current === gen) {
        setDiagReport(null)
      }
    } finally {
      if (scanGenRef.current === gen) {
        setDiagScanning(false)
      }
    }
  }, [])

  const handleCloseSelected = async (targets: CloseTarget[]) => {
    setClosingApps(true)
    try {
      const results = await wailsVolumeClient.requestGracefulClose(targets)
      setCloseResults(results ?? [])
      if (lockFailure) {
        await runDiagnostics(lockFailure.volume)
      }
    } finally {
      setClosingApps(false)
    }
  }

  const handleLock = async (volumeID: string) => {
    setPendingVolumeID(volumeID)
    setActionError(null)
    setBlockingProcesses([])
    setCloseResults([])
    try {
      const res = await wailsVolumeClient.lockVolume(volumeID)
      if (res.category !== 'success' && res.category !== 'already_in_target_state') {
        const vol = volumes.find((v) => v.volumeId === volumeID)
        if (vol) {
          setLockFailure({ volume: vol, result: res })
          void runDiagnostics(vol)
        } else {
          setActionError(res.message)
          setBlockingProcesses(res.blockingProcesses ?? [])
        }
      } else {
        scanGenRef.current++
        setLockFailure(null)
        setDiagReport(null)
      }
      await loadVolumes(true)
    } catch {
      setActionError(`${STRINGS.unavailable}. ${STRINGS.retryGuidance}`)
    } finally {
      setPendingVolumeID(null)
    }
  }

  const handleForceLock = async (volumeID: string, consentToken: string) => {
    setPendingVolumeID(volumeID)
    setActionError(null)
    try {
      const res = await wailsVolumeClient.forceLockVolume(volumeID, consentToken)
      setLockFailure(null)
      if (res.category !== 'success' && res.category !== 'already_in_target_state') {
        setActionError(res.message)
      }
      await loadVolumes(true)
    } catch {
      setLockFailure(null)
      setActionError(`${STRINGS.unavailable}. ${STRINGS.retryGuidance}`)
    } finally {
      setPendingVolumeID(null)
    }
  }

  const handleUnlockSubmit = async (
    volumeID: string,
    mode: 'passphrase' | 'recovery',
    secret: string,
  ) => {
    setPendingVolumeID(volumeID)
    setUnlockError(null)
    try {
      const res =
        mode === 'passphrase'
          ? await wailsVolumeClient.unlockWithPassphrase(volumeID, secret)
          : await wailsVolumeClient.unlockWithRecoveryPassword(volumeID, secret)
      if (res.category === 'success' || res.category === 'already_in_target_state') {
        setUnlockTarget(null)
        setUnlockError(null)
        await loadVolumes(true)
      } else {
        setUnlockError(res.message)
      }
    } finally {
      setPendingVolumeID(null)
    }
  }

  const activeTheme = useMemo(() => {
    if (themeChoice === 'dark') return webDarkTheme
    if (themeChoice === 'light') return webLightTheme
    return systemDark ? webDarkTheme : webLightTheme
  }, [themeChoice, systemDark])

  const grouped = useMemo(() => groupVolumes(volumes), [volumes])

  const activeFontStack = `"${fontChoice}", Consolas, system-ui, sans-serif`

  return (
    <FluentProvider
      theme={activeTheme}
      style={{
        fontFamily: activeFontStack,
        ['--fontFamilyBase' as string]: activeFontStack,
      }}
    >
      <div className={styles.root}>
      <div className={styles.container}>
        <header className={styles.header}>
          <div>
            <Title2 as="h1">{STRINGS.appTitle}</Title2>
            <div>
              <Body1>{STRINGS.appSubtitle}</Body1>
            </div>
          </div>
          <div className={styles.headerActions}>
            <Button
              appearance="subtle"
              icon={<SettingsRegular />}
              aria-label="Settings"
              title="Settings"
              onClick={() => setSettingsOpen(true)}
            />
            <Button
              appearance="secondary"
              icon={<ArrowClockwiseRegular />}
              disabled={refreshing || loading}
              onClick={() => void loadVolumes(true)}
            >
              {refreshing ? STRINGS.refreshing : STRINGS.refresh}
            </Button>
          </div>
        </header>

        {loadError && (
          <MessageBar intent="error">
            <MessageBarBody>{loadError}</MessageBarBody>
          </MessageBar>
        )}

        {actionError && (
          <MessageBar intent="error">
            <MessageBarBody>
              <div>{actionError}</div>
              {blockingProcesses.length > 0 && (
                <ul style={{ margin: '6px 0 0 18px', padding: 0 }}>
                  {blockingProcesses.map((p) => (
                    <li key={`${p.pid}-${p.path}`}>
                      <strong>{p.name}</strong> (PID {p.pid}) — {p.path}
                    </li>
                  ))}
                </ul>
              )}
            </MessageBarBody>
            <MessageBarActions
              containerAction={
                <Button
                  appearance="transparent"
                  aria-label="Dismiss"
                  icon={<DismissRegular />}
                  onClick={() => {
                    setActionError(null)
                    setBlockingProcesses([])
                  }}
                />
              }
            />
          </MessageBar>
        )}

        {loading ? (
          <Spinner label={STRINGS.loading} />
        ) : volumes.length === 0 ? (
          <Body1>{STRINGS.empty}</Body1>
        ) : (
          <>
            {grouped.data.length > 0 && (
              <section className={styles.section}>
                <Subtitle1 as="h2">{STRINGS.sectionData}</Subtitle1>
                {grouped.data.map((v) => (
                  <VolumeCard
                    key={v.volumeId}
                    volume={v}
                    pending={pendingVolumeID === v.volumeId}
                    onLock={(id) => void handleLock(id)}
                    onUnlockClick={(vol) => {
                      setUnlockError(null)
                      setUnlockTarget(vol)
                    }}
                  />
                ))}
              </section>
            )}

            {grouped.system.length > 0 && (
              <section className={styles.section}>
                <Subtitle1 as="h2">{STRINGS.sectionSystem}</Subtitle1>
                {grouped.system.map((v) => (
                  <VolumeCard
                    key={v.volumeId}
                    volume={v}
                    pending={pendingVolumeID === v.volumeId}
                    onLock={(id) => void handleLock(id)}
                    onUnlockClick={() => {}}
                  />
                ))}
              </section>
            )}

            {grouped.other.length > 0 && (
              <section className={styles.section}>
                <Subtitle1 as="h2">{STRINGS.sectionOther}</Subtitle1>
                {grouped.other.map((v) => (
                  <VolumeCard
                    key={v.volumeId}
                    volume={v}
                    pending={pendingVolumeID === v.volumeId}
                    onLock={(id) => void handleLock(id)}
                    onUnlockClick={() => {}}
                  />
                ))}
              </section>
            )}
          </>
        )}

        <UnlockDialog
          volume={unlockTarget}
          submitting={unlockTarget !== null && pendingVolumeID === unlockTarget.volumeId}
          errorMessage={unlockError}
          onCancel={() => {
            setUnlockTarget(null)
            setUnlockError(null)
          }}
          onSubmit={handleUnlockSubmit}
        />

        <LockFailureDialog
          volume={lockFailure?.volume ?? null}
          result={lockFailure?.result ?? null}
          report={diagReport}
          closeResults={closeResults}
          scanning={diagScanning}
          closingApps={closingApps}
          submitting={lockFailure !== null && pendingVolumeID === lockFailure.volume.volumeId}
          onCancel={() => {
            scanGenRef.current++
            setDiagScanning(false)
            setDiagReport(null)
            setCloseResults([])
            if (lockFailure) {
              void wailsVolumeClient.cancelForceLock(lockFailure.volume.volumeId)
            }
            setLockFailure(null)
          }}
          onRescan={() => {
            if (lockFailure) {
              void runDiagnostics(lockFailure.volume)
            }
          }}
          onCloseSelected={(targets) => void handleCloseSelected(targets)}
          onRetry={(id) => void handleLock(id)}
          onForceLock={(id, token) => void handleForceLock(id, token)}
        />
        <Dialog open={settingsOpen} onOpenChange={(_, data) => setSettingsOpen(data.open)}>
          <DialogSurface style={{ maxWidth: 380, width: '90vw' }}>
            <DialogBody>
              <DialogTitle>Settings</DialogTitle>
              <DialogContent style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                <Field label="Font">
                  <Dropdown
                    aria-label="Font"
                    value={fontChoice}
                    selectedOptions={[fontChoice]}
                    onOptionSelect={(_, data) =>
                      void handleFontChange(data.optionValue || 'Consolas')
                    }
                  >
                    {systemFonts.map((f) => (
                      <Option key={f} value={f}>
                        {f}
                      </Option>
                    ))}
                  </Dropdown>
                </Field>
                <Field label={STRINGS.themeLabel}>
                  <Dropdown
                    aria-label={STRINGS.themeLabel}
                    value={
                      themeChoice === 'system'
                        ? STRINGS.themeSystem
                        : themeChoice === 'light'
                          ? STRINGS.themeLight
                          : STRINGS.themeDark
                    }
                    selectedOptions={[themeChoice]}
                    onOptionSelect={(_, data) =>
                      void handleThemeChange((data.optionValue as ThemeChoice) || 'system')
                    }
                  >
                    <Option value="system">{STRINGS.themeSystem}</Option>
                    <Option value="light">{STRINGS.themeLight}</Option>
                    <Option value="dark">{STRINGS.themeDark}</Option>
                  </Dropdown>
                </Field>
                <Field
                  label="Startup"
                  hint="Windows will prompt UAC at sign-in when starting elevated."
                >
                  <Switch
                    label="Start with Windows"
                    checked={startupEnabled}
                    onChange={(_, data) => {
                      const next = Boolean(data.checked)
                      setStartupEnabled(next)
                      void wailsVolumeClient.setStartupEnabled(next).catch(() => {
                        setStartupEnabled(!next)
                      })
                    }}
                  />
                </Field>
              </DialogContent>
              <DialogActions>
                <Button appearance="primary" onClick={() => setSettingsOpen(false)}>
                  Close
                </Button>
              </DialogActions>
            </DialogBody>
          </DialogSurface>
        </Dialog>
      </div>
      </div>
    </FluentProvider>
  )
}
