package volume

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultVerifyTimeout  = 5 * time.Second
	defaultVerifyInterval = 250 * time.Millisecond
)

// Service coordinates read-only enumeration and safe, serialized Lock/Unlock operations.
type Service struct {
	provider       VolumeProvider
	processFinder  ProcessFinder
	mu             sync.Mutex
	inFlight       map[string]bool
	forceTokens    map[string]string
	opSeq          atomic.Uint64
	verifyTimeout  time.Duration
	verifyInterval time.Duration
}

// SetProcessFinder configures an optional read-only ProcessFinder for busy-volume diagnostics.
func (s *Service) SetProcessFinder(pf ProcessFinder) {
	s.processFinder = pf
}

// SetVerifyTiming overrides the post-operation status reconciliation timeout and polling interval.
func (s *Service) SetVerifyTiming(timeout, interval time.Duration) {
	if timeout > 0 {
		s.verifyTimeout = timeout
	}
	if interval > 0 {
		s.verifyInterval = interval
	}
}

// NewService creates a Service backed by the given VolumeProvider.
func NewService(provider VolumeProvider) *Service {
	return &Service{
		provider:       provider,
		inFlight:       make(map[string]bool),
		forceTokens:    make(map[string]string),
		verifyTimeout:  defaultVerifyTimeout,
		verifyInterval: defaultVerifyInterval,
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
	res := s.executeMutation(ctx, OpLock, volumeID, LockStatusLocked, func() ProviderCallResult {
		return s.provider.LockVolume(ctx, volumeID)
	})
	if res.Category == ResultVolumeBusy || res.Category == ResultAccessDenied || res.Category == ResultOtherError {
		if !res.Discrepancy && res.Snapshot != nil && !res.Snapshot.IsOSVolume && res.Snapshot.Eligibility == EligibilityEligible {
			token := fmt.Sprintf("fl-%s", res.OperationID)
			s.mu.Lock()
			s.forceTokens[volumeID] = token
			s.mu.Unlock()
			res.ForceLockToken = token
		}
	}
	return res
}

// CancelForceLock discards any pending one-shot Force Lock consent token for volumeID.
func (s *Service) CancelForceLock(volumeID string) {
	s.mu.Lock()
	delete(s.forceTokens, volumeID)
	s.mu.Unlock()
}

// ForceLockVolume executes a one-shot forced dismount (ForceDismount=true) after explicit user consent
// following a failed normal lock attempt.
func (s *Service) ForceLockVolume(ctx context.Context, volumeID string, consentToken string) OperationResult {
	s.mu.Lock()
	expected, ok := s.forceTokens[volumeID]
	if ok {
		delete(s.forceTokens, volumeID)
	}
	s.mu.Unlock()

	if !ok || consentToken == "" || expected != consentToken {
		return OperationResult{
			OperationID: fmt.Sprintf("%s-%d", OpForceLock, s.opSeq.Add(1)),
			Operation:   OpForceLock,
			VolumeID:    volumeID,
			Category:    ResultNotEligible,
			Message:     "Explicit confirmation after a normal lock attempt is required",
		}
	}

	return s.executeMutation(ctx, OpForceLock, volumeID, LockStatusLocked, func() ProviderCallResult {
		return s.provider.ForceLockVolume(ctx, volumeID)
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
	opID := fmt.Sprintf("%s-%d", op, s.opSeq.Add(1))

	if !s.acquireInFlight(volumeID) {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultVolumeBusy,
			Message:     "Another operation is already in progress for this volume",
		}
	}
	defer s.releaseInFlight(volumeID)

	vols, err := s.provider.ListVolumes(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return OperationResult{
				OperationID: opID,
				Operation:   op,
				VolumeID:    volumeID,
				Category:    ResultTimeoutOutcomeUnknown,
				Message:     "Volume enumeration timed out; refresh to verify state",
			}
		}
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultProviderUnavailable,
			Message:     "Unable to enumerate volumes",
		}
	}

	snap, found := findVolumeByID(vols, volumeID)
	if !found {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultRemovedOrIDChanged,
			Message:     "Volume was removed or its identity changed",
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
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    cat,
			Message:     msg,
			Snapshot:    &snap,
		}
	}

	if snap.LockStatus != nil && *snap.LockStatus == targetLock {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultAlreadyInTargetState,
			Message:     "Volume is already in the target state",
			Verified:    true,
			Snapshot:    &snap,
		}
	}

	res := call()
	if ctx.Err() != nil {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultTimeoutOutcomeUnknown,
			Message:     "Operation timed out; outcome is unknown until refreshed",
		}
	}
	if res.Err != nil {
		var hrPtr *uint32
		var rawHex string
		if res.HRESULT != 0 {
			hr := res.HRESULT
			hrPtr = &hr
			rawHex = FormatHRESULT(hr)
		}
		out := OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultOtherError,
			Message:     "Provider call failed",
			HRESULT:     hrPtr,
			RawCodeHex:  rawHex,
		}
		s.checkErrorDiscrepancy(ctx, volumeID, targetLock, &out)
		return out
	}
	if res.ReturnCode != 0 {
		rc := res.ReturnCode
		cat, msg := MapWMIReturnCode(rc)
		out := OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    cat,
			Message:     msg,
			ReturnCode:  &rc,
			RawCodeHex:  FormatHRESULT(rc),
		}
		if op == OpLock && cat == ResultVolumeBusy && s.processFinder != nil {
			out.BlockingProcesses = s.processFinder.FindProcessesUsingDrive(snap.DriveLetter)
		}
		s.checkErrorDiscrepancy(ctx, volumeID, targetLock, &out)
		return out
	}

	// Bounded postcondition verification: re-enumerate without repeating mutations.
	after, found, err := s.reconcileTargetState(ctx, volumeID, targetLock)
	if err != nil {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultTimeoutOutcomeUnknown,
			Message:     "Operation returned success; state could not be verified",
		}
	}
	if !found {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultRemovedOrIDChanged,
			Message:     "Volume was removed or its identity changed after operation",
		}
	}
	if after.LockStatus == nil || *after.LockStatus == LockStatusUnknown {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultTimeoutOutcomeUnknown,
			Message:     "Operation returned success; state could not be verified",
			Snapshot:    &after,
		}
	}
	if *after.LockStatus != targetLock {
		return OperationResult{
			OperationID: opID,
			Operation:   op,
			VolumeID:    volumeID,
			Category:    ResultTimeoutOutcomeUnknown,
			Message:     "Post-operation state did not match expected target state",
			Snapshot:    &after,
		}
	}

	return OperationResult{
		OperationID: opID,
		Operation:   op,
		VolumeID:    volumeID,
		Category:    ResultSuccess,
		Message:     "Operation completed and verified",
		Verified:    true,
		Snapshot:    &after,
	}
}

func (s *Service) reconcileTargetState(ctx context.Context, volumeID string, targetLock LockStatus) (VolumeSnapshot, bool, error) {
	deadline := time.Now().Add(s.verifyTimeout)
	var lastSnap VolumeSnapshot
	var lastFound bool

	for {
		refreshed, err := s.provider.ListVolumes(ctx)
		if err != nil {
			return lastSnap, lastFound, err
		}
		after, found := findVolumeByID(refreshed, volumeID)
		if !found {
			return VolumeSnapshot{}, false, nil
		}
		lastSnap = after
		lastFound = true
		if after.LockStatus != nil && *after.LockStatus == targetLock {
			return after, true, nil
		}
		if time.Now().After(deadline) {
			return lastSnap, lastFound, nil
		}
		select {
		case <-ctx.Done():
			return lastSnap, lastFound, ctx.Err()
		case <-time.After(s.verifyInterval):
		}
	}
}

func (s *Service) checkErrorDiscrepancy(ctx context.Context, volumeID string, targetLock LockStatus, out *OperationResult) {
	refreshed, err := s.provider.ListVolumes(ctx)
	if err != nil {
		return
	}
	after, found := findVolumeByID(refreshed, volumeID)
	if !found {
		return
	}
	out.Snapshot = &after
	if after.LockStatus != nil && *after.LockStatus == targetLock {
		out.Discrepancy = true
		out.Message = fmt.Sprintf("%s (note: volume is now observed as %s)", out.Message, targetLock)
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
