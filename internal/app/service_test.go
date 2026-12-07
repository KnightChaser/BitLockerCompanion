package app

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

func TestAppServiceDelegationAndPreferences(t *testing.T) {
	locked := volume.LockStatusLocked
	fp := volume.NewFakeProvider([]volume.VolumeSnapshot{
		{
			VolumeID:       "vol-1",
			DriveLetter:    "D:",
			DriveType:      volume.DriveTypeFixed,
			DetectionState: volume.DetectionEncrypted,
			LockStatus:     &locked,
			Eligibility:    volume.EligibilityEligible,
		},
	}, nil)
	fp.OnUnlockWithPassphrase = func(ctx context.Context, volumeID, passphrase string) volume.ProviderCallResult {
		unlocked := volume.LockStatusUnlocked
		fp.SetSnapshots([]volume.VolumeSnapshot{
			{
				VolumeID:       "vol-1",
				DriveLetter:    "D:",
				DriveType:      volume.DriveTypeFixed,
				DetectionState: volume.DetectionEncrypted,
				LockStatus:     &unlocked,
				Eligibility:    volume.EligibilityEligible,
			},
		}, nil)
		return volume.ProviderCallResult{}
	}

	prefPath := filepath.Join(t.TempDir(), "preferences.json")
	appSvc := newAppServiceWithPath(volume.NewService(fp), prefPath)

	vols, err := appSvc.ListVolumes()
	if err != nil || len(vols) != 1 || vols[0].DriveLetter != "D:" {
		t.Fatalf("ListVolumes = %+v, err=%v", vols, err)
	}

	res := appSvc.UnlockWithPassphrase("vol-1", "synth-pass")
	if res.Category != volume.ResultSuccess {
		t.Fatalf("UnlockWithPassphrase category = %q, want %q", res.Category, volume.ResultSuccess)
	}

	if got := appSvc.GetPreferences(); got.Theme != "system" {
		t.Fatalf("default theme = %q, want system", got.Theme)
	}
	if err := appSvc.SetPreferences(Preferences{Theme: "invalid"}); err == nil {
		t.Fatal("expected error for invalid theme")
	}
	if err := appSvc.SetPreferences(Preferences{Theme: "dark"}); err != nil {
		t.Fatalf("SetPreferences(dark) failed: %v", err)
	}

	// Reload from disk.
	reloaded := newAppServiceWithPath(volume.NewService(fp), prefPath)
	if got := reloaded.GetPreferences(); got.Theme != "dark" {
		t.Fatalf("reloaded theme = %q, want dark", got.Theme)
	}
}
