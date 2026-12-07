package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/KnightChaser/BitLockerCompanion/internal/diagnostics"
	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

// Preferences holds non-secret UI preferences.
type Preferences struct {
	Theme      string `json:"theme"`                // "system", "light", "dark"
	FontFamily string `json:"fontFamily,omitempty"` // "consolas", "segoe", "cascadia"
}

// AppService exposes the narrow, allowlisted Wails v3 bindings to the frontend.
type AppService struct {
	svc      *volume.Service
	diag     diagnostics.Provider
	mu       sync.RWMutex
	prefs    Preferences
	prefPath string
}

// NewAppService creates an AppService backed by svc and loads non-secret preferences.
func NewAppService(svc *volume.Service) *AppService {
	p := defaultPreferencesPath()
	return newAppServiceWithPath(svc, p)
}

// NewAppServiceWithDiagnostics creates an AppService with a configured diagnostic provider.
func NewAppServiceWithDiagnostics(svc *volume.Service, diag diagnostics.Provider) *AppService {
	a := NewAppService(svc)
	a.diag = diag
	return a
}

func newAppServiceWithPath(svc *volume.Service, prefPath string) *AppService {
	a := &AppService{
		svc:      svc,
		prefs:    Preferences{Theme: "system", FontFamily: "Consolas"},
		prefPath: prefPath,
	}
	a.loadPreferences()
	return a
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
	return a.svc.LockVolume(ctx, volumeID)
}

// ForceLockVolume executes a one-shot forced dismount after explicit user confirmation.
func (a *AppService) ForceLockVolume(volumeID string, consentToken string) volume.OperationResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.svc.ForceLockVolume(ctx, volumeID, consentToken)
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
	return a.svc.UnlockWithPassphrase(ctx, volumeID, secret)
}

// UnlockWithRecoveryPassword unlocks an eligible locked data volume using a 48-digit recovery password.
func (a *AppService) UnlockWithRecoveryPassword(volumeID string, secret string) volume.OperationResult {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.svc.UnlockWithRecoveryPassword(ctx, volumeID, secret)
}

// ListSystemFonts returns a sorted list of installed Windows font family names.
func (a *AppService) ListSystemFonts() []string {
	return listInstalledFonts()
}

// GetStartupEnabled reports whether BitLocker Companion is registered in HKCU\...\Run.
func (a *AppService) GetStartupEnabled() bool {
	return getStartupEnabled()
}

// SetStartupEnabled registers or removes BitLocker Companion from HKCU\...\Run.
func (a *AppService) SetStartupEnabled(enabled bool) error {
	return setStartupEnabled(enabled)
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
	if p.FontFamily == "" {
		p.FontFamily = "Consolas"
	} else if len(p.FontFamily) > 100 || strings.ContainsAny(p.FontFamily, "\r\n\";<>") {
		return errors.New("invalid font preference")
	}

	a.mu.Lock()
	a.prefs = p
	prefPath := a.prefPath
	a.mu.Unlock()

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
		a.prefs.Theme = p.Theme
	}
	if p.FontFamily != "" && !strings.ContainsAny(p.FontFamily, "\r\n\";<>") {
		a.prefs.FontFamily = p.FontFamily
	}
}

func defaultPreferencesPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "BitLockerCompanion", "preferences.json")
}
