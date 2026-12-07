//go:build windows

package diagnostics

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPathBelongsToVolumeBoundarySafety(t *testing.T) {
	aliases := VolumeAliases{
		DriveRoot:      `D:\`,
		NTDevicePath:   `\Device\HarddiskVolume1`,
		VolumeGUIDPath: `\\?\Volume{11111111-1111-1111-1111-111111111111}\`,
	}

	if !PathBelongsToVolume(`D:\`, aliases) {
		t.Fatal("expected D:\\ to match")
	}
	if !PathBelongsToVolume(`\\?\D:\Projects\한글\file.txt`, aliases) {
		t.Fatal("expected extended-length Unicode path to match")
	}
	if !PathBelongsToVolume(`\Device\HarddiskVolume1\test.txt`, aliases) {
		t.Fatal("expected HarddiskVolume1 path to match")
	}
	if PathBelongsToVolume(`\Device\HarddiskVolume10\test.txt`, aliases) {
		t.Fatal("HarddiskVolume10 must NOT match HarddiskVolume1")
	}
	if PathBelongsToVolume(`E:\other.txt`, aliases) {
		t.Fatal("E: must NOT match D:")
	}
}

func TestUnavailableProvider(t *testing.T) {
	rep := (UnavailableProvider{}).ScanVolume(context.Background(), "vol-1", `D:\`)
	if rep.ScanStatus != StatusUnavailable || len(rep.CoverageReasons) == 0 {
		t.Fatalf("unexpected UnavailableProvider report: %+v", rep)
	}
}

func TestRestartManagerRejectsDirectoriesAndQueriesFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := QueryRestartManagerFiles([]string{dir}); err == nil {
		t.Fatal("expected error when passing a directory to QueryRestartManagerFiles")
	}

	f, err := os.Create(filepath.Join(dir, "sample.txt"))
	if err != nil {
		t.Fatalf("Create temp file: %v", err)
	}
	defer f.Close()

	owners, err := QueryRestartManagerFiles([]string{f.Name()})
	if err != nil {
		t.Fatalf("QueryRestartManagerFiles failed: %v", err)
	}
	t.Logf("Restart Manager returned %d owner(s) for temp file", len(owners))
}

func TestBaselineProviderNeverClaimsCompleteOrObservedHandle(t *testing.T) {
	rep := (BaselineProvider{}).ScanVolume(context.Background(), "vol-c", `C:\`)
	if rep.ScanStatus != StatusPartial {
		t.Fatalf("ScanStatus = %q, want %q", rep.ScanStatus, StatusPartial)
	}
	if len(rep.CoverageReasons) == 0 {
		t.Fatal("expected non-empty CoverageReasons")
	}
	for _, o := range rep.Owners {
		for _, ev := range o.Evidence {
			if ev.Kind != EvidenceCandidate {
				t.Fatalf("BaselineProvider emitted %q, want %q", ev.Kind, EvidenceCandidate)
			}
		}
	}
}
