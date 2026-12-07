package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/KnightChaser/BitLockerCompanion/internal/diagnostics"
	"github.com/KnightChaser/BitLockerCompanion/internal/notify"
	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

// Preferences holds non-secret UI preferences.
type Preferences struct {
	Theme             string `json:"theme"`                       // "system", "light", "dark"
	ShowNotifications *bool  `json:"showNotifications,omitempty"` // default true
}

// AppService exposes the narrow, allowlisted Wails v3 bindings to the frontend.
type AppService struct {
	svc      *volume.Service
	diag     diagnostics.Provider
	notifier *notify.Service
	mu       sync.RWMutex
	prefs    Preferences
	prefPath string
}

// NewAppService creates an AppService backed by svc and loads non-secret preferences.
func NewAppService(svc *volume.Service) *AppService {
	p := defaultPreferencesPath()
	return newAppServiceWithPath(svc, p)
}

// NewAppServiceWithDiagnostics creates an AppService with a configured diagnostic provider and notifier.
func NewAppServiceWithDiagnostics(svc *volume.Service, diag diagnostics.Provider, notifier ...*notify.Service) *AppService {
	a := NewAppService(svc)
	a.diag = diag
	if len(notifier) > 0 && notifier[0] != nil {
		a.notifier = notifier[0]
		a.syncNotifierPref()
	}
	return a
}

func newAppServiceWithPath(svc *volume.Service, prefPath string) *AppService {
	a := &AppService{
		svc:      svc,
		notifier: notify.NewService(nil),
		prefs:    Preferences{Theme: "system"},
		prefPath: prefPath,
	}
	a.loadPreferences()
	return a
}

func (a *AppService) syncNotifierPref() {
	if a.notifier == nil {
		return
	}
	enabled := true
	if a.prefs.ShowNotifications != nil {
		enabled = *a.prefs.ShowNotifications
	}
	a.notifier.SetEnabled(enabled)
}

// ListVolumes returns the current local volume snapshots.
func (a *AppService) ListVolumes() ([]volume.VolumeSnapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.svc.ListVolumes(ctx)
}

// RefreshVolumes re-enumerates and returns the latest local volume snapshots.
func (a *AppService) RefreshVolumes() ([]volume.VolumeSnapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return a.svc.RefreshVolumes(ctx)
}

// LockVolume locks an eligible existing encrypted data volume (ForceDismount=false).
func (a *AppService) LockVolume(volumeID string) volume.OperationResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res := a.svc.LockVolume(ctx, volumeID)
	a.notifier.NotifyVerifiedTransition(res)
	return res
}

// ForceLockVolume executes a one-shot forced dismount after explicit user confirmation.
func (a *AppService) ForceLockVolume(volumeID string, consentToken string) volume.OperationResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res := a.svc.ForceLockVolume(ctx, volumeID, consentToken)
	a.notifier.NotifyVerifiedTransition(res)
	return res
}

// CancelForceLock discards any pending Force Lock consent token for volumeID.
func (a *AppService) CancelForceLock(volumeID string) {
	a.svc.CancelForceLock(volumeID)
}

// ScanVolumeDiagnostics runs a bounded read-only diagnostic scan for the given volume.
func (a *AppService) ScanVolumeDiagnostics(volumeID string, mountPoint string) diagnostics.DiagnosticReport {
	p := a.diag
	if p == nil {
		p = diagnostics.UnavailableProvider{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return p.ScanVolume(ctx, volumeID, mountPoint)
}

// RequestGracefulClose requests normal WM_CLOSE closure for explicitly selected,
// identity-validated interactive GUI applications.
func (a *AppService) RequestGracefulClose(targets []diagnostics.CloseTarget) []diagnostics.CloseResult {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return diagnostics.RequestGracefulClose(ctx, targets, 5*time.Second)
}

// UnlockWithPassphrase unlocks an eligible locked data volume using a user-entered passphrase.
func (a *AppService) UnlockWithPassphrase(volumeID string, secret string) volume.OperationResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res := a.svc.UnlockWithPassphrase(ctx, volumeID, secret)
	a.notifier.NotifyVerifiedTransition(res)
	return res
}

// UnlockWithRecoveryPassword unlocks an eligible locked data volume using a 48-digit recovery password.
func (a *AppService) UnlockWithRecoveryPassword(volumeID string, secret string) volume.OperationResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res := a.svc.UnlockWithRecoveryPassword(ctx, volumeID, secret)
	a.notifier.NotifyVerifiedTransition(res)
	return res
}

// GetPreferences returns the current non-secret UI preferences.
func (a *AppService) GetPreferences() Preferences {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.prefs
}

// SetPreferences validates and persists non-secret UI preferences.
func (a *AppService) SetPreferences(p Preferences) error {
	switch p.Theme {
	case "system", "light", "dark":
	default:
		return errors.New("invalid theme preference")
	}

	a.mu.Lock()
	a.prefs = p
	prefPath := a.prefPath
	a.mu.Unlock()
	a.syncNotifierPref()

	if prefPath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(prefPath), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(prefPath, data, 0o600)
}

func (a *AppService) loadPreferences() {
	if a.prefPath == "" {
		return
	}
	data, err := os.ReadFile(a.prefPath)
	if err != nil {
		return
	}
	var p Preferences
	if err := json.Unmarshal(data, &p); err != nil {
		return
	}
	if p.Theme == "system" || p.Theme == "light" || p.Theme == "dark" {
		a.prefs = p
	}
}

func defaultPreferencesPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "BitLockerCompanion", "preferences.json")
}
