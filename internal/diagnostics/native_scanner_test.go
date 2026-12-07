//go:build windows

package diagnostics

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// TestHelperHoldHandles is a controlled helper subprocess invoked by
// TestNativeScannerControlledFileAndDirectoryOwners to hold open file and directory handles.
func TestHelperHoldHandles(t *testing.T) {
	dir := os.Getenv("BLC_HOLD_HANDLES_DIR")
	if dir == "" {
		return
	}

	// 1. Open a concrete file handle.
	filePath := filepath.Join(dir, "sample.txt")
	fPtr, err := windows.UTF16PtrFromString(filePath)
	if err != nil {
		os.Exit(2)
	}
	fh, err := windows.CreateFile(fPtr, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		os.Exit(3)
	}
	defer windows.CloseHandle(fh)

	// 2. Open a directory-only handle (FILE_FLAG_BACKUP_SEMANTICS).
	dirPtr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		os.Exit(4)
	}
	dh, err := windows.CreateFile(dirPtr, windows.FILE_LIST_DIRECTORY, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		os.Exit(5)
	}
	defer windows.CloseHandle(dh)

	// 3. Open a .git subdirectory handle (simulating Bun/OpenCode directory ownership).
	gitDir := filepath.Join(dir, ".git")
	_ = os.MkdirAll(gitDir, 0o755)
	gitPtr, err := windows.UTF16PtrFromString(gitDir)
	if err != nil {
		os.Exit(6)
	}
	gh, err := windows.CreateFile(gitPtr, windows.FILE_LIST_DIRECTORY, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		os.Exit(7)
	}
	defer windows.CloseHandle(gh)

	fmt.Println("READY")
	// Wait until parent closes stdin.
	_, _ = bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func TestNativeScannerControlledFileAndDirectoryOwners(t *testing.T) {
	if !NativeScannerSupported() {
		t.Skip("native scanner not supported on this architecture/build")
	}

	dir := t.TempDir()
	drive := filepath.VolumeName(dir)
	if drive == "" {
		t.Fatalf("could not determine volume name for temp dir %q", dir)
	}
	mountPoint := drive + `\`

	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperHoldHandles$")
	cmd.Env = append(os.Environ(), "BLC_HOLD_HANDLES_DIR="+dir)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start helper: %v", err)
	}
	defer func() {
		_ = stdin.Close()
		_ = cmd.Wait()
	}()

	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || !strings.Contains(line, "READY") {
		t.Fatalf("helper failed to signal READY: line=%q err=%v", line, err)
	}
	helperPID := uint32(cmd.Process.Pid)

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	report := ScanVolumeNative(ctx, "test-vol", mountPoint)
	elapsed := time.Since(start)

	t.Logf("ScanVolumeNative(%s) status=%s elapsed=%s owners=%d skipped=%d",
		mountPoint, report.ScanStatus, elapsed, len(report.Owners), report.SkippedProcessCount)

	var foundOwner *ProcessOwner
	for i := range report.Owners {
		if report.Owners[i].PID == helperPID {
			foundOwner = &report.Owners[i]
			break
		}
	}
	if foundOwner == nil {
		t.Fatalf("expected helper PID %d in native scan owners (got %d owners, status=%s, reasons=%v)",
			helperPID, len(report.Owners), report.ScanStatus, report.CoverageReasons)
	}

	var sawFile, sawDir, sawGit bool
	for _, ev := range foundOwner.Evidence {
		if ev.Kind != EvidenceObservedHandle {
			t.Fatalf("expected EvidenceObservedHandle, got %q", ev.Kind)
		}
		if strings.EqualFold(ev.Path, filepath.Join(dir, "sample.txt")) && ev.ObjectKind == ObjectFile {
			sawFile = true
		}
		if strings.EqualFold(ev.Path, dir) && ev.ObjectKind == ObjectDirectory {
			sawDir = true
		}
		if strings.EqualFold(ev.Path, filepath.Join(dir, ".git")) && ev.ObjectKind == ObjectDirectory {
			sawGit = true
		}
	}
	if !sawFile || !sawDir || !sawGit {
		t.Fatalf("missing expected handles for helper PID %d: sawFile=%v sawDir=%v sawGit=%v; evidence=%+v",
			helperPID, sawFile, sawDir, sawGit, foundOwner.Evidence)
	}

	// Verify zero false membership on an unrelated drive letter.
	other := ScanVolumeNative(ctx, "other-vol", `Z:\`)
	for _, o := range other.Owners {
		if o.PID == helperPID {
			t.Fatalf("false membership: helper PID %d appeared on unrelated drive Z:\\", helperPID)
		}
	}
}

func TestNativeScannerCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rep := ScanVolumeNative(ctx, "vol-x", `C:\`)
	if rep.ScanStatus != StatusCancelled {
		t.Fatalf("ScanStatus = %q, want %q", rep.ScanStatus, StatusCancelled)
	}
}
