package volume

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type stubProcessFinder struct {
	procs []BlockingProcess
}

func (s stubProcessFinder) FindProcessesUsingDrive(_ string) []BlockingProcess {
	return s.procs
}

func makeTestSnapshot(id, drive string, isOS bool, lock LockStatus, elig ActionEligibility) VolumeSnapshot {
	return VolumeSnapshot{
		VolumeID:       id,
		DriveLetter:    drive,
		DriveType:      DriveTypeFixed,
		IsOSVolume:     isOS,
		DetectionState: DetectionEncrypted,
		LockStatus:     &lock,
		Eligibility:    elig,
	}
}

func TestServiceRejectsOSAndIneligibleVolumes(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("os-vol", "C:", true, LockStatusUnlocked, EligibilityReadOnlyOS),
		makeTestSnapshot("unavail-vol", "D:", false, LockStatusUnlocked, EligibilityProviderUnavailable),
	}, nil)
	svc := NewService(fp)

	res := svc.LockVolume(context.Background(), "os-vol")
	if res.Category != ResultNotEligible {
		t.Fatalf("OS lock category = %q, want %q", res.Category, ResultNotEligible)
	}

	res = svc.UnlockWithPassphrase(context.Background(), "os-vol", "synth-pass")
	if res.Category != ResultNotEligible {
		t.Fatalf("OS unlock category = %q, want %q", res.Category, ResultNotEligible)
	}

	res = svc.LockVolume(context.Background(), "unavail-vol")
	if res.Category != ResultProviderUnavailable {
		t.Fatalf("unavailable lock category = %q, want %q", res.Category, ResultProviderUnavailable)
	}
}

func TestServiceRemovedOrIdentityChanged(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)

	res := svc.LockVolume(context.Background(), "vol-missing")
	if res.Category != ResultRemovedOrIDChanged {
		t.Fatalf("category = %q, want %q", res.Category, ResultRemovedOrIDChanged)
	}
}

func TestServiceAlreadyInTargetState(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusLocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)

	res := svc.LockVolume(context.Background(), "vol-1")
	if res.Category != ResultAlreadyInTargetState {
		t.Fatalf("category = %q, want %q", res.Category, ResultAlreadyInTargetState)
	}
}

func TestServiceBusyAndInvalidCredentialNeverLeakSecret(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
		makeTestSnapshot("vol-2", "E:", false, LockStatusLocked, EligibilityEligible),
	}, nil)
	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		return ProviderCallResult{ReturnCode: 0x8031003A}
	}
	fp.OnUnlockWithPassphrase = func(ctx context.Context, volumeID, passphrase string) ProviderCallResult {
		// Verify passphrase is NOT trimmed.
		if passphrase != "  synth-secret  " {
			t.Fatalf("passphrase was altered: %q", passphrase)
		}
		return ProviderCallResult{ReturnCode: 0x80310035}
	}
	svc := NewService(fp)

	busyRes := svc.LockVolume(context.Background(), "vol-1")
	if busyRes.Category != ResultVolumeBusy {
		t.Fatalf("busy category = %q, want %q", busyRes.Category, ResultVolumeBusy)
	}

	// Verify 0x80070005 (E_ACCESSDENIED from Lock when files are open) maps to ResultVolumeBusy with guidance.
	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		return ProviderCallResult{ReturnCode: 0x80070005}
	}
	svc.SetProcessFinder(stubProcessFinder{
		procs: []BlockingProcess{{PID: 1234, Name: "app.exe", Path: `D:\Tools\app.exe`}},
	})
	openFilesRes := svc.LockVolume(context.Background(), "vol-1")
	if openFilesRes.Category != ResultVolumeBusy || !strings.Contains(openFilesRes.Message, "close open files") {
		t.Fatalf("0x80070005 lock result = %+v, want ResultVolumeBusy with close-open-files guidance", openFilesRes)
	}
	if len(openFilesRes.BlockingProcesses) != 1 || openFilesRes.BlockingProcesses[0].Name != "app.exe" {
		t.Fatalf("BlockingProcesses = %+v, want app.exe", openFilesRes.BlockingProcesses)
	}

	badPass := "  synth-secret  "
	credRes := svc.UnlockWithPassphrase(context.Background(), "vol-2", badPass)
	if credRes.Category != ResultInvalidCredential {
		t.Fatalf("cred category = %q, want %q", credRes.Category, ResultInvalidCredential)
	}
	if strings.Contains(credRes.Message, "synth-secret") {
		t.Fatal("error message leaked secret")
	}
}

func TestServiceRecoveryPasswordValidation(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-2", "E:", false, LockStatusLocked, EligibilityEligible),
	}, nil)
	var seenNormalized string
	fp.OnUnlockWithNumericalPass = func(ctx context.Context, volumeID, recoveryPassword string) ProviderCallResult {
		seenNormalized = recoveryPassword
		fp.SetSnapshots([]VolumeSnapshot{
			makeTestSnapshot("vol-2", "E:", false, LockStatusUnlocked, EligibilityEligible),
		}, nil)
		return ProviderCallResult{}
	}
	svc := NewService(fp)

	bad := svc.UnlockWithRecoveryPassword(context.Background(), "vol-2", "12345")
	if bad.Category != ResultInvalidCredential {
		t.Fatalf("bad recovery category = %q, want %q", bad.Category, ResultInvalidCredential)
	}

	raw := "111111 222222-333333 444444 555555-666666 777777 888888"
	okRes := svc.UnlockWithRecoveryPassword(context.Background(), "vol-2", raw)
	if okRes.Category != ResultSuccess {
		t.Fatalf("ok recovery category = %q, want %q", okRes.Category, ResultSuccess)
	}
	wantNorm := "111111-222222-333333-444444-555555-666666-777777-888888"
	if seenNormalized != wantNorm {
		t.Fatalf("normalized = %q, want %q", seenNormalized, wantNorm)
	}
}

func TestServiceDuplicateSuppressionAndPostconditionMismatch(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		close(started)
		<-release
		// Intentionally do NOT update snapshot to LockStatusLocked to test postcondition mismatch.
		return ProviderCallResult{}
	}
	svc := NewService(fp)

	var wg sync.WaitGroup
	var firstRes, secondRes OperationResult
	wg.Add(1)
	go func() {
		defer wg.Done()
		firstRes = svc.LockVolume(context.Background(), "vol-1")
	}()

	<-started
	secondRes = svc.LockVolume(context.Background(), "vol-1")
	close(release)
	wg.Wait()

	if secondRes.Category != ResultVolumeBusy {
		t.Fatalf("duplicate suppression category = %q, want %q", secondRes.Category, ResultVolumeBusy)
	}
	if firstRes.Category != ResultTimeoutOutcomeUnknown {
		t.Fatalf("postcondition mismatch category = %q, want %q", firstRes.Category, ResultTimeoutOutcomeUnknown)
	}
	_ = errors.New("")
}

func TestHRESULTNormalization(t *testing.T) {
	u := NormalizeSignedHRESULT(-2147024891)
	if u != 0x80070005 {
		t.Fatalf("NormalizeSignedHRESULT(-2147024891) = 0x%08X, want 0x80070005", u)
	}
	if got := FormatHRESULT(u); got != "0x80070005" {
		t.Fatalf("FormatHRESULT = %q, want 0x80070005", got)
	}
}

func TestServiceBoundedReconciliationTransientDelay(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)
	svc.SetVerifyTiming(80*time.Millisecond, 5*time.Millisecond)

	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		// Simulate transient provider delay before GetLockStatus reflects Locked.
		go func() {
			time.Sleep(15 * time.Millisecond)
			fp.SetSnapshots([]VolumeSnapshot{
				makeTestSnapshot("vol-1", "D:", false, LockStatusLocked, EligibilityEligible),
			}, nil)
		}()
		return ProviderCallResult{}
	}

	res := svc.LockVolume(context.Background(), "vol-1")
	if res.Category != ResultSuccess || !res.Verified || res.OperationID == "" {
		t.Fatalf("expected verified ResultSuccess, got %+v", res)
	}
}

func TestServiceUnknownPostOperationStatus(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)
	svc.SetVerifyTiming(20*time.Millisecond, 5*time.Millisecond)

	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		fp.SetSnapshots([]VolumeSnapshot{
			{
				VolumeID:       "vol-1",
				DriveLetter:    "D:",
				DriveType:      DriveTypeFixed,
				DetectionState: DetectionUnknown,
				LockStatus:     nil,
				Eligibility:    EligibilityEligible,
			},
		}, nil)
		return ProviderCallResult{}
	}

	res := svc.LockVolume(context.Background(), "vol-1")
	if res.Category != ResultTimeoutOutcomeUnknown || res.Verified ||
		res.Message != "Operation returned success; state could not be verified" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestServiceErrorWithObservedTargetStateDiscrepancy(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)

	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		fp.SetSnapshots([]VolumeSnapshot{
			makeTestSnapshot("vol-1", "D:", false, LockStatusLocked, EligibilityEligible),
		}, nil)
		return ProviderCallResult{ReturnCode: 0x80070005}
	}

	res := svc.LockVolume(context.Background(), "vol-1")
	if !res.Discrepancy || res.Verified || res.RawCodeHex != "0x80070005" {
		t.Fatalf("expected Discrepancy=true, Verified=false, RawCodeHex=0x80070005; got %+v", res)
	}
}

func TestForceLockRequiresNormalLockAndValidToken(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)

	// Without prior failed normal lock, ForceLockVolume must reject.
	res := svc.ForceLockVolume(context.Background(), "vol-1", "forged-token")
	if res.Category != ResultNotEligible {
		t.Fatalf("expected ResultNotEligible without token, got %+v", res)
	}
}

func TestForceLockOneShotAndCancelInvalidates(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)
	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		return ProviderCallResult{ReturnCode: 0x80070005}
	}

	lockRes := svc.LockVolume(context.Background(), "vol-1")
	if lockRes.ForceLockToken == "" {
		t.Fatalf("expected ForceLockToken after busy lock failure, got %+v", lockRes)
	}

	// Cancel invalidates token.
	svc.CancelForceLock("vol-1")
	afterCancel := svc.ForceLockVolume(context.Background(), "vol-1", lockRes.ForceLockToken)
	if afterCancel.Category != ResultNotEligible {
		t.Fatalf("expected ResultNotEligible after CancelForceLock, got %+v", afterCancel)
	}
}

func TestForceLockSuccessAndOneShotConsumption(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{
		makeTestSnapshot("vol-1", "D:", false, LockStatusUnlocked, EligibilityEligible),
	}, nil)
	svc := NewService(fp)
	svc.SetVerifyTiming(30*time.Millisecond, 5*time.Millisecond)

	fp.OnLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		return ProviderCallResult{ReturnCode: 0x80070005}
	}
	fp.OnForceLock = func(ctx context.Context, volumeID string) ProviderCallResult {
		fp.SetSnapshots([]VolumeSnapshot{
			makeTestSnapshot("vol-1", "D:", false, LockStatusLocked, EligibilityEligible),
		}, nil)
		return ProviderCallResult{}
	}

	lockRes := svc.LockVolume(context.Background(), "vol-1")
	forceRes := svc.ForceLockVolume(context.Background(), "vol-1", lockRes.ForceLockToken)
	if forceRes.Category != ResultSuccess || !forceRes.Verified {
		t.Fatalf("expected verified ResultSuccess from ForceLockVolume, got %+v", forceRes)
	}

	// Reusing the same token must fail (one-shot).
	reuse := svc.ForceLockVolume(context.Background(), "vol-1", lockRes.ForceLockToken)
	if reuse.Category != ResultNotEligible {
		t.Fatalf("expected ResultNotEligible on token reuse, got %+v", reuse)
	}
}
