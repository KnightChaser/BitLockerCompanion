package tray

import (
	"testing"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

func TestAggregateTooltip(t *testing.T) {
	locked := volume.LockStatusLocked
	unlocked := volume.LockStatusUnlocked

	osOnly := []volume.VolumeSnapshot{
		{VolumeID: "c", DriveLetter: "C:", IsOSVolume: true, Eligibility: volume.EligibilityReadOnlyOS, LockStatus: &unlocked},
	}
	if got := AggregateTooltip(osOnly); got != "BitLocker Companion — No eligible data drives" {
		t.Fatalf("osOnly tooltip = %q", got)
	}

	allLocked := []volume.VolumeSnapshot{
		{VolumeID: "d", DriveLetter: "D:", Eligibility: volume.EligibilityEligible, LockStatus: &locked},
	}
	if got := AggregateTooltip(allLocked); got != "BitLocker Companion — All data drives locked" {
		t.Fatalf("allLocked tooltip = %q", got)
	}

	allUnlocked := []volume.VolumeSnapshot{
		{VolumeID: "d", DriveLetter: "D:", Eligibility: volume.EligibilityEligible, LockStatus: &unlocked},
	}
	if got := AggregateTooltip(allUnlocked); got != "BitLocker Companion — All data drives unlocked" {
		t.Fatalf("allUnlocked tooltip = %q", got)
	}

	mixed := []volume.VolumeSnapshot{
		{VolumeID: "d", DriveLetter: "D:", Eligibility: volume.EligibilityEligible, LockStatus: &locked},
		{VolumeID: "e", DriveLetter: "E:", Eligibility: volume.EligibilityEligible, LockStatus: &unlocked},
	}
	if got := AggregateTooltip(mixed); got != "BitLocker Companion — Mixed data drive states" {
		t.Fatalf("mixed tooltip = %q", got)
	}
}

func TestBuildMenuItems(t *testing.T) {
	locked := volume.LockStatusLocked
	unlocked := volume.LockStatusUnlocked

	vols := []volume.VolumeSnapshot{
		{VolumeID: "c", DriveLetter: "C:", IsOSVolume: true, Eligibility: volume.EligibilityReadOnlyOS, LockStatus: &unlocked},
		{VolumeID: "d", DriveLetter: "D:", Eligibility: volume.EligibilityEligible, LockStatus: &unlocked},
		{VolumeID: "e", DriveLetter: "E:", Eligibility: volume.EligibilityEligible, LockStatus: &locked},
		{VolumeID: "f", DriveLetter: "F:", Eligibility: volume.EligibilityNotEncrypted, LockStatus: &unlocked},
	}

	items := BuildMenuItems(vols)
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].DriveLetter != "D:" || items[0].Action != "lock" {
		t.Fatalf("items[0] = %+v, want D: lock", items[0])
	}
	if items[1].DriveLetter != "E:" || items[1].Action != "unlock" {
		t.Fatalf("items[1] = %+v, want E: unlock", items[1])
	}
}
