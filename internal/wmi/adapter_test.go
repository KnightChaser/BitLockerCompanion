//go:build windows

package wmi

import (
	"context"
	"testing"
	"time"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
)

func TestAdapterListVolumesReadOnly(t *testing.T) {
	adapter := NewAdapter()
	defer func() { _ = adapter.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	vols, err := adapter.ListVolumes(ctx)
	if err != nil {
		t.Fatalf("Adapter.ListVolumes() failed: %v", err)
	}
	if len(vols) < 1 {
		t.Fatalf("expected at least 1 volume, got %d", len(vols))
	}

	foundOS := false
	for _, v := range vols {
		if v.IsOSVolume {
			foundOS = true
			if v.Eligibility != volume.EligibilityReadOnlyOS {
				t.Fatalf("OS volume %s eligibility = %q, want %q", v.DriveLetter, v.Eligibility, volume.EligibilityReadOnlyOS)
			}
		}
		// Log only non-secret summary fields (never volume labels or secrets).
		t.Logf("drive=%s type=%s isOS=%v detection=%s eligibility=%s fieldErrors=%d",
			v.DriveLetter, v.DriveType, v.IsOSVolume, v.DetectionState, v.Eligibility, len(v.FieldErrors))
	}
	if !foundOS {
		t.Fatal("expected at least one volume marked IsOSVolume=true")
	}
}
