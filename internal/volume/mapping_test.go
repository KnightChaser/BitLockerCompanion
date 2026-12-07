package volume

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestEnumMappingsAndUnknownCodes(t *testing.T) {
	if got := MapDriveType(3); got != DriveTypeFixed {
		t.Fatalf("MapDriveType(3) = %q, want %q", got, DriveTypeFixed)
	}
	if got := MapDriveType(99); got != DriveTypeUnknown {
		t.Fatalf("MapDriveType(99) = %q, want %q", got, DriveTypeUnknown)
	}

	if got := MapLockStatus(1); got != LockStatusLocked {
		t.Fatalf("MapLockStatus(1) = %q, want %q", got, LockStatusLocked)
	}
	if got := MapLockStatus(42); got != LockStatusUnknown {
		t.Fatalf("MapLockStatus(42) = %q, want %q", got, LockStatusUnknown)
	}

	if got := MapProtectionStatus(1); got != ProtectionOn {
		t.Fatalf("MapProtectionStatus(1) = %q, want %q", got, ProtectionOn)
	}
	if got := MapProtectionStatus(77); got != ProtectionUnknown {
		t.Fatalf("MapProtectionStatus(77) = %q, want %q", got, ProtectionUnknown)
	}

	if got := MapConversionStatus(1); got != ConversionFullyEncrypted {
		t.Fatalf("MapConversionStatus(1) = %q, want %q", got, ConversionFullyEncrypted)
	}
	if got := MapConversionStatus(88); got != ConversionUnknown {
		t.Fatalf("MapConversionStatus(88) = %q, want %q", got, ConversionUnknown)
	}

	if got := MapEncryptionMethod(7); got != EncryptionXTSAES256 {
		t.Fatalf("MapEncryptionMethod(7) = %q, want %q", got, EncryptionXTSAES256)
	}
	if got := MapEncryptionMethod(123); got != EncryptionUnknown {
		t.Fatalf("MapEncryptionMethod(123) = %q, want %q", got, EncryptionUnknown)
	}

	if got := MapKeyProtectorType(3); got != ProtectorNumericalPassword {
		t.Fatalf("MapKeyProtectorType(3) = %q, want %q", got, ProtectorNumericalPassword)
	}
	if got := MapKeyProtectorType(255); got != ProtectorUnknown {
		t.Fatalf("MapKeyProtectorType(255) = %q, want %q", got, ProtectorUnknown)
	}
}

func TestAbsentWMIRecordNeverInfersUnencrypted(t *testing.T) {
	got := DeriveDetectionState(false, nil, nil)
	if got != DetectionUnknown {
		t.Fatalf("DeriveDetectionState(false, nil, nil) = %q, want %q", got, DetectionUnknown)
	}
}

func TestLockedVolumeWithMissingConversionAndProtectionIsEligible(t *testing.T) {
	locked := LockStatusLocked
	det := DeriveDetectionState(true, &locked, nil)
	if det != DetectionEncrypted {
		t.Fatalf("DeriveDetectionState = %q, want %q", det, DetectionEncrypted)
	}
	snap := VolumeSnapshot{
		VolumeID:       `\\?\Volume{00000000-0000-0000-0000-000000000001}\`,
		DriveLetter:    "D:",
		DriveType:      DriveTypeFixed,
		IsOSVolume:     false,
		DetectionState: det,
		LockStatus:     &locked,
		ObservedAt:     time.Now().UTC(),
	}
	elig, _ := EvaluateEligibility(snap, true)
	if elig != EligibilityEligible {
		t.Fatalf("EvaluateEligibility = %q, want %q", elig, EligibilityEligible)
	}
}

func TestOSVolumeExclusionNonCDrive(t *testing.T) {
	if NormalizeDriveLetter("e") != "E:" {
		t.Fatalf("NormalizeDriveLetter(e) = %q, want E:", NormalizeDriveLetter("e"))
	}
	snap := VolumeSnapshot{
		DriveLetter:    "E:",
		DriveType:      DriveTypeFixed,
		IsOSVolume:     true,
		DetectionState: DetectionEncrypted,
	}
	elig, _ := EvaluateEligibility(snap, true)
	if elig != EligibilityReadOnlyOS {
		t.Fatalf("EvaluateEligibility = %q, want %q", elig, EligibilityReadOnlyOS)
	}
}

func TestSnapshotHasNoSecretOrProtectorIDFields(t *testing.T) {
	typ := reflect.TypeOf(VolumeSnapshot{})
	for i := 0; i < typ.NumField(); i++ {
		name := strings.ToLower(typ.Field(i).Name)
		if strings.Contains(name, "password") || strings.Contains(name, "passphrase") ||
			strings.Contains(name, "secret") || strings.Contains(name, "protectorid") {
			t.Fatalf("VolumeSnapshot contains prohibited field %q", typ.Field(i).Name)
		}
	}
}

func TestFakeProvider(t *testing.T) {
	fp := NewFakeProvider([]VolumeSnapshot{{DriveLetter: "D:", DriveType: DriveTypeFixed}}, nil)
	vols, err := fp.ListVolumes(context.Background())
	if err != nil || len(vols) != 1 || vols[0].DriveLetter != "D:" {
		t.Fatalf("unexpected FakeProvider result: vols=%+v err=%v", vols, err)
	}
}
