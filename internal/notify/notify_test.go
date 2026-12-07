package notify

import (
	"errors"
	"testing"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

type spyBackend struct {
	sent []struct{ title, body string }
	err  error
}

func (s *spyBackend) Send(title, body string) error {
	s.sent = append(s.sent, struct{ title, body string }{title, body})
	return s.err
}

func TestNotifyVerifiedTransitionRules(t *testing.T) {
	spy := &spyBackend{}
	svc := NewService(spy)
	lbl := "Shelter"
	snap := &volume.VolumeSnapshot{VolumeID: "vol-1", DriveLetter: "D:", Label: &lbl}

	// 1. Verified normal lock -> 1 notification.
	resLock := volume.OperationResult{
		OperationID: "lock-1",
		Operation:   volume.OpLock,
		VolumeID:    "vol-1",
		Category:    volume.ResultSuccess,
		Verified:    true,
		Snapshot:    snap,
	}
	svc.NotifyVerifiedTransition(resLock)
	// Duplicate OperationID must be deduplicated.
	svc.NotifyVerifiedTransition(resLock)
	if len(spy.sent) != 1 || spy.sent[0].title != "Volume locked" || spy.sent[0].body != "Shelter (D:) is now locked." {
		t.Fatalf("unexpected notifications after lock: %+v", spy.sent)
	}

	// 2. Verified unlock -> 1 notification.
	svc.NotifyVerifiedTransition(volume.OperationResult{
		OperationID: "unlock-2",
		Operation:   volume.OpUnlockPassphrase,
		VolumeID:    "vol-1",
		Category:    volume.ResultSuccess,
		Verified:    true,
		Snapshot:    snap,
	})
	if len(spy.sent) != 2 || spy.sent[1].title != "Volume unlocked" {
		t.Fatalf("expected unlock notification, got %+v", spy.sent)
	}

	// 3. Unverified / already_in_target_state / discrepancy / failed -> 0 notifications.
	svc.NotifyVerifiedTransition(volume.OperationResult{OperationID: "noop-3", Operation: volume.OpLock, Category: volume.ResultAlreadyInTargetState, Verified: true})
	svc.NotifyVerifiedTransition(volume.OperationResult{OperationID: "fail-4", Operation: volume.OpLock, Category: volume.ResultVolumeBusy, Verified: false})
	svc.NotifyVerifiedTransition(volume.OperationResult{OperationID: "disc-5", Operation: volume.OpLock, Category: volume.ResultSuccess, Verified: true, Discrepancy: true})
	if len(spy.sent) != 2 {
		t.Fatalf("expected no extra notifications, got %d", len(spy.sent))
	}

	// 4. Disabled preference -> 0 notifications.
	svc.SetEnabled(false)
	svc.NotifyVerifiedTransition(volume.OperationResult{OperationID: "fl-6", Operation: volume.OpForceLock, Category: volume.ResultSuccess, Verified: true, Snapshot: snap})
	if len(spy.sent) != 2 {
		t.Fatalf("expected no notification when disabled, got %d", len(spy.sent))
	}

	// 5. Backend error is isolated.
	svc.SetEnabled(true)
	spy.err = errors.New("shell unavailable")
	svc.NotifyVerifiedTransition(volume.OperationResult{OperationID: "fl-7", Operation: volume.OpForceLock, Category: volume.ResultSuccess, Verified: true, Snapshot: snap})
}
