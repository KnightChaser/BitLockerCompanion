package notify

import (
	"fmt"
	"sync"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

// Backend delivers a local desktop notification.
type Backend interface {
	Send(title string, body string) error
}

// Service deduplicates and dispatches safe, credential-free transition notifications.
type Service struct {
	backend Backend
	mu      sync.Mutex
	enabled bool
	seen    map[string]bool
}

// NewService creates a notification Service (enabled by default).
func NewService(backend Backend) *Service {
	return &Service{
		backend: backend,
		enabled: true,
		seen:    make(map[string]bool),
	}
}

// SetEnabled toggles whether transition notifications are emitted.
func (s *Service) SetEnabled(enabled bool) {
	s.mu.Lock()
	s.enabled = enabled
	s.mu.Unlock()
}

// NotifyVerifiedTransition emits at most one notification per verified lock/unlock transition.
// Notification failures are isolated and never affect the caller's OperationResult.
func (s *Service) NotifyVerifiedTransition(res volume.OperationResult) {
	if !res.Verified || res.Category != volume.ResultSuccess || res.Discrepancy || res.OperationID == "" {
		return
	}

	s.mu.Lock()
	if !s.enabled || s.backend == nil || s.seen[res.OperationID] {
		s.mu.Unlock()
		return
	}
	s.seen[res.OperationID] = true
	backend := s.backend
	s.mu.Unlock()

	title, body := formatTransitionMessage(res)
	if title == "" {
		return
	}
	_ = backend.Send(title, body)
}

func formatTransitionMessage(res volume.OperationResult) (string, string) {
	target := res.VolumeID
	if res.Snapshot != nil {
		if res.Snapshot.Label != nil && *res.Snapshot.Label != "" {
			target = fmt.Sprintf("%s (%s)", *res.Snapshot.Label, res.Snapshot.DriveLetter)
		} else if res.Snapshot.DriveLetter != "" {
			target = res.Snapshot.DriveLetter
		}
	}

	switch res.Operation {
	case volume.OpLock, volume.OpForceLock:
		return "Volume locked", fmt.Sprintf("%s is now locked.", target)
	case volume.OpUnlockPassphrase, volume.OpUnlockRecoveryPassword:
		return "Volume unlocked", fmt.Sprintf("%s is now unlocked.", target)
	default:
		return "", ""
	}
}
