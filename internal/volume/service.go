package volume

import (
	"context"
	"errors"
	"sync"
)

// Service coordinates read-only enumeration and safe, serialized Lock/Unlock operations.
type Service struct {
	provider      VolumeProvider
	processFinder ProcessFinder
	mu            sync.Mutex
	inFlight      map[string]bool
}

// SetProcessFinder configures an optional read-only ProcessFinder for busy-volume diagnostics.
func (s *Service) SetProcessFinder(pf ProcessFinder) {
	s.processFinder = pf
}

// NewService creates a Service backed by the given VolumeProvider.
func NewService(provider VolumeProvider) *Service {
	return &Service{
		provider: provider,
		inFlight: make(map[string]bool),
	}
}

// ListVolumes returns the current volume snapshots.
func (s *Service) ListVolumes(ctx context.Context) ([]VolumeSnapshot, error) {
	return s.provider.ListVolumes(ctx)
}

// RefreshVolumes re-enumerates and returns the latest volume snapshots.
func (s *Service) RefreshVolumes(ctx context.Context) ([]VolumeSnapshot, error) {
	return s.provider.ListVolumes(ctx)
}

// LockVolume locks an eligible existing encrypted data volume (ForceDismount=false).
func (s *Service) LockVolume(ctx context.Context, volumeID string) OperationResult {
	return s.executeMutation(ctx, OpLock, volumeID, LockStatusLocked, func() ProviderCallResult {
		return s.provider.LockVolume(ctx, volumeID)
	})
}

// UnlockWithPassphrase unlocks an eligible locked data volume using a user-entered passphrase.
// The passphrase is never trimmed, altered, logged, or echoed in errors.
func (s *Service) UnlockWithPassphrase(ctx context.Context, volumeID string, passphrase string) OperationResult {
	if passphrase == "" {
		return OperationResult{
			Operation: OpUnlockPassphrase,
			VolumeID:  volumeID,
			Category:  ResultInvalidCredential,
			Message:   "Passphrase must not be empty",
		}
	}
	return s.executeMutation(ctx, OpUnlockPassphrase, volumeID, LockStatusUnlocked, func() ProviderCallResult {
		return s.provider.UnlockWithPassphrase(ctx, volumeID, passphrase)
	})
}

// UnlockWithRecoveryPassword validates and normalizes a 48-digit recovery password and unlocks the volume.
func (s *Service) UnlockWithRecoveryPassword(ctx context.Context, volumeID string, recoveryPassword string) OperationResult {
	normalized, ok := ValidateAndNormalizeRecoveryPassword(recoveryPassword)
	if !ok {
		return OperationResult{
			Operation: OpUnlockRecoveryPassword,
			VolumeID:  volumeID,
			Category:  ResultInvalidCredential,
			Message:   "Recovery password must be 8 groups of 6 digits",
		}
	}
	return s.executeMutation(ctx, OpUnlockRecoveryPassword, volumeID, LockStatusUnlocked, func() ProviderCallResult {
		return s.provider.UnlockWithNumericalPassword(ctx, volumeID, normalized)
	})
}

func (s *Service) acquireInFlight(volumeID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inFlight[volumeID] {
		return false
	}
	s.inFlight[volumeID] = true
	return true
}

func (s *Service) releaseInFlight(volumeID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.inFlight, volumeID)
}

func (s *Service) executeMutation(
	ctx context.Context,
	op OperationType,
	volumeID string,
	targetLock LockStatus,
	call func() ProviderCallResult,
) OperationResult {
	if !s.acquireInFlight(volumeID) {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultVolumeBusy,
			Message:   "Another operation is already in progress for this volume",
		}
	}
	defer s.releaseInFlight(volumeID)

	vols, err := s.provider.ListVolumes(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return OperationResult{
				Operation: op,
				VolumeID:  volumeID,
				Category:  ResultTimeoutOutcomeUnknown,
				Message:   "Volume enumeration timed out; refresh to verify state",
			}
		}
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultProviderUnavailable,
			Message:   "Unable to enumerate volumes",
		}
	}

	snap, found := findVolumeByID(vols, volumeID)
	if !found {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultRemovedOrIDChanged,
			Message:   "Volume was removed or its identity changed",
		}
	}

	if snap.IsOSVolume || snap.Eligibility != EligibilityEligible {
		cat := ResultNotEligible
		if snap.Eligibility == EligibilityProviderUnavailable {
			cat = ResultProviderUnavailable
		}
		msg := snap.EligibilityReason
		if msg == "" {
			msg = "Volume is not eligible for this operation"
		}
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  cat,
			Message:   msg,
			Snapshot:  &snap,
		}
	}

	if snap.LockStatus != nil && *snap.LockStatus == targetLock {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultAlreadyInTargetState,
			Message:   "Volume is already in the target state",
			Snapshot:  &snap,
		}
	}

	res := call()
	if ctx.Err() != nil {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultTimeoutOutcomeUnknown,
			Message:   "Operation timed out; outcome is unknown until refreshed",
		}
	}
	if res.Err != nil {
		var hrPtr *uint32
		if res.HRESULT != 0 {
			hr := res.HRESULT
			hrPtr = &hr
		}
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultOtherError,
			Message:   "Provider call failed",
			HRESULT:   hrPtr,
		}
	}
	if res.ReturnCode != 0 {
		rc := res.ReturnCode
		cat, msg := MapWMIReturnCode(rc)
		out := OperationResult{
			Operation:  op,
			VolumeID:   volumeID,
			Category:   cat,
			Message:    msg,
			ReturnCode: &rc,
		}
		if op == OpLock && cat == ResultVolumeBusy && s.processFinder != nil {
			out.BlockingProcesses = s.processFinder.FindProcessesUsingDrive(snap.DriveLetter)
		}
		return out
	}

	// Postcondition verification: re-enumerate and confirm target lock state.
	refreshed, err := s.provider.ListVolumes(ctx)
	if err != nil {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultTimeoutOutcomeUnknown,
			Message:   "Operation completed but post-operation verification failed; refresh to confirm",
		}
	}
	after, found := findVolumeByID(refreshed, volumeID)
	if !found {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultRemovedOrIDChanged,
			Message:   "Volume was removed or its identity changed after operation",
		}
	}
	if after.LockStatus == nil || *after.LockStatus != targetLock {
		return OperationResult{
			Operation: op,
			VolumeID:  volumeID,
			Category:  ResultTimeoutOutcomeUnknown,
			Message:   "Post-operation state did not match expected target state",
			Snapshot:  &after,
		}
	}

	return OperationResult{
		Operation: op,
		VolumeID:  volumeID,
		Category:  ResultSuccess,
		Message:   "Operation completed and verified",
		Snapshot:  &after,
	}
}

func findVolumeByID(vols []VolumeSnapshot, volumeID string) (VolumeSnapshot, bool) {
	for _, v := range vols {
		if v.VolumeID == volumeID {
			return v, true
		}
	}
	return VolumeSnapshot{}, false
}
