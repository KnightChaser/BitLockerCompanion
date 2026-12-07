//go:build windows

package diagnostics

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestClassifyCloseEligibility(t *testing.T) {
	if elig, _ := ClassifyCloseEligibility(100, "app.exe", true, true, true); elig != CloseIneligible {
		t.Fatalf("self should be ineligible, got %q", elig)
	}
	if elig, _ := ClassifyCloseEligibility(100, "explorer.exe", true, true, false); elig != CloseIneligible {
		t.Fatalf("explorer.exe should be ineligible, got %q", elig)
	}
	if elig, _ := ClassifyCloseEligibility(100, "app.exe", true, false, false); elig != CloseIneligible {
		t.Fatalf("foreign session should be ineligible, got %q", elig)
	}
	if elig, _ := ClassifyCloseEligibility(100, "bun.exe", false, true, false); elig != CloseManualCloseRequired {
		t.Fatalf("headless process should be manual_close_required, got %q", elig)
	}
	if elig, _ := ClassifyCloseEligibility(100, "notepad.exe", true, true, false); elig != CloseEligible {
		t.Fatalf("GUI app should be eligible, got %q", elig)
	}
}

func TestRequestGracefulCloseIdentityMismatchAndHeadless(t *testing.T) {
	dir := t.TempDir()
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
		t.Fatalf("helper READY failed: %q %v", line, err)
	}
	pid := uint32(cmd.Process.Pid)

	// 1. Mismatched CreationTime must return identity_changed.
	res := RequestGracefulClose(context.Background(), []CloseTarget{
		{PID: pid, CreationTime: "1999-01-01T00:00:00Z", ImageName: "diagnostics.test.exe"},
	}, 200*time.Millisecond)
	if len(res) != 1 || res[0].Outcome != OutcomeIdentityChanged {
		t.Fatalf("expected OutcomeIdentityChanged, got %+v", res)
	}

	// 2. Valid CreationTime on headless helper must return manual_close_required.
	_, _, ctime := queryProcessMetadata(pid)
	res2 := RequestGracefulClose(context.Background(), []CloseTarget{
		{PID: pid, CreationTime: ctime, ImageName: "diagnostics.test.exe"},
	}, 200*time.Millisecond)
	if len(res2) != 1 || res2[0].Outcome != OutcomeManualCloseRequired {
		t.Fatalf("expected OutcomeManualCloseRequired, got %+v", res2)
	}
}
