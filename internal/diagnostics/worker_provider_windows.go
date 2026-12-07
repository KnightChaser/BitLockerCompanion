//go:build windows

package diagnostics

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"time"
)

const (
	defaultWorkerScanTimeout  = 5 * time.Second
	defaultWorkerHardDeadline = 10 * time.Second
	maxWorkerOutputBytes      = 4 * 1024 * 1024 // 4 MB
)

// IsolatedNativeProvider runs ScanVolumeNative inside a disposable headless child process
// of the same application binary (--diag-scan) so blocked kernel calls can be bounded and
// terminated cleanly without leaking duplicated handles in the main process.
type IsolatedNativeProvider struct {
	ScanTimeout  time.Duration
	HardDeadline time.Duration
	Fallback     Provider
	ExecPath     string // optional override for testing; defaults to os.Executable()
}

// ScanVolume executes the isolated worker with bounded timeouts and falls back cleanly on error.
func (p IsolatedNativeProvider) ScanVolume(ctx context.Context, volumeID string, mountPoint string) DiagnosticReport {
	fallback := p.Fallback
	if fallback == nil {
		fallback = BaselineProvider{}
	}
	if !NativeScannerSupported() {
		return fallback.ScanVolume(ctx, volumeID, mountPoint)
	}

	execPath := p.ExecPath
	if execPath == "" {
		var err error
		execPath, err = os.Executable()
		if err != nil {
			return fallback.ScanVolume(ctx, volumeID, mountPoint)
		}
	}

	hard := p.HardDeadline
	if hard <= 0 {
		hard = defaultWorkerHardDeadline
	}
	scanCtx, cancel := context.WithTimeout(ctx, hard)
	defer cancel()

	cmd := exec.CommandContext(scanCtx, execPath, "--diag-scan", volumeID, mountPoint)
	// Never run the worker with CWD on the target volume.
	cmd.Dir = os.TempDir()

	var stdout bytes.Buffer
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fallback.ScanVolume(ctx, volumeID, mountPoint)
	}
	if err := cmd.Start(); err != nil {
		return fallback.ScanVolume(ctx, volumeID, mountPoint)
	}

	_, readErr := io.Copy(&stdout, io.LimitReader(stdoutPipe, maxWorkerOutputBytes))
	waitErr := cmd.Wait()

	if ctx.Err() != nil {
		return DiagnosticReport{
			VolumeID:        volumeID,
			MountPoint:      mountPoint,
			ScanStatus:      StatusCancelled,
			CapturedAt:      time.Now().UTC().Format(time.RFC3339),
			CoverageReasons: []string{"Diagnostic scan was cancelled."},
		}
	}
	if scanCtx.Err() != nil || readErr != nil || waitErr != nil {
		rep := fallback.ScanVolume(ctx, volumeID, mountPoint)
		rep.CoverageReasons = append([]string{"Native handle worker timed out or failed; degraded to baseline."}, rep.CoverageReasons...)
		return rep
	}

	var report DiagnosticReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		rep := fallback.ScanVolume(ctx, volumeID, mountPoint)
		rep.CoverageReasons = append([]string{"Native handle worker produced invalid output; degraded to baseline."}, rep.CoverageReasons...)
		return rep
	}
	return report
}
