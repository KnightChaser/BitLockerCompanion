//go:build windows

package diagnostics

import (
	"context"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const wmClose = 0x0010

var (
	modUser32                  = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows            = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcId  = modUser32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible        = modUser32.NewProc("IsWindowVisible")
	procPostMessageW           = modUser32.NewProc("PostMessageW")
)

// CloseTarget identifies a specific process instance (PID + CreationTime) for graceful closure.
type CloseTarget struct {
	PID          uint32 `json:"pid"`
	CreationTime string `json:"creationTime"`
	ImageName    string `json:"imageName"`
}

// CloseOutcome classifies the result of a graceful close request for one target.
type CloseOutcome string

const (
	OutcomeExited              CloseOutcome = "exited"
	OutcomeStillRunning        CloseOutcome = "still_running"
	OutcomeManualCloseRequired CloseOutcome = "manual_close_required"
	OutcomeIdentityChanged     CloseOutcome = "identity_changed"
	OutcomeAccessDenied        CloseOutcome = "access_denied"
	OutcomeUnsupported         CloseOutcome = "unsupported"
	OutcomeTimedOut            CloseOutcome = "timed_out"
	OutcomeCancelled           CloseOutcome = "cancelled"
)

// CloseResult reports the per-target outcome of a graceful close batch.
type CloseResult struct {
	PID       uint32       `json:"pid"`
	ImageName string       `json:"imageName"`
	Outcome   CloseOutcome `json:"outcome"`
	Message   string       `json:"message"`
}

// ClassifyCloseEligibility applies conservative positive eligibility for graceful WM_CLOSE.
func ClassifyCloseEligibility(pid uint32, imageName string, hasTopLevelWindow bool, sameSession bool, isSelf bool) (CloseEligibility, string) {
	if isSelf || pid == 0 || pid == 4 {
		return CloseIneligible, "System or application process cannot be closed"
	}
	if !sameSession {
		return CloseIneligible, "Process belongs to another user session"
	}
	switch strings.ToLower(imageName) {
	case "explorer.exe", "csrss.exe", "wininit.exe", "winlogon.exe",
		"lsass.exe", "services.exe", "svchost.exe", "dwm.exe",
		"smss.exe", "msmpeng.exe", "securityhealthservice.exe":
		return CloseIneligible, "Critical Windows or security process"
	}
	if !hasTopLevelWindow {
		return CloseManualCloseRequired, "Manual closure required (no top-level GUI window)"
	}
	return CloseEligible, "Graceful close available"
}

func isSameSession(pid uint32) bool {
	var mySess, targetSess uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &mySess); err != nil {
		return false
	}
	if err := windows.ProcessIdToSessionId(pid, &targetSess); err != nil {
		return false
	}
	return mySess == targetSess
}

func findVisibleTopLevelWindows(pid uint32) []windows.Handle {
	var found []windows.Handle
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var wpid uint32
		_, _, _ = procGetWindowThreadProcId.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
		if wpid == pid {
			vis, _, _ := procIsWindowVisible.Call(hwnd)
			if vis != 0 {
				found = append(found, windows.Handle(hwnd))
			}
		}
		return 1 // continue enumeration
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}

// RequestGracefulClose revalidates each target's PID + CreationTime, session, and eligibility,
// posts WM_CLOSE to visible top-level windows, and waits up to waitTimeout for exit.
// It never terminates processes or uses RmShutdown.
func RequestGracefulClose(ctx context.Context, targets []CloseTarget, waitTimeout time.Duration) []CloseResult {
	if waitTimeout <= 0 {
		waitTimeout = 5 * time.Second
	}
	results := make([]CloseResult, 0, len(targets))
	myPID := windows.GetCurrentProcessId()

	for _, t := range targets {
		if ctx.Err() != nil {
			results = append(results, CloseResult{
				PID:       t.PID,
				ImageName: t.ImageName,
				Outcome:   OutcomeCancelled,
				Message:   "Close request cancelled",
			})
			continue
		}

		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, t.PID)
		if err != nil {
			results = append(results, CloseResult{
				PID:       t.PID,
				ImageName: t.ImageName,
				Outcome:   OutcomeAccessDenied,
				Message:   "Unable to open process for validation",
			})
			continue
		}

		// Revalidate CreationTime to prevent acting on a reused PID.
		var ct, et, kt, ut windows.Filetime
		var actualCT string
		if gerr := windows.GetProcessTimes(h, &ct, &et, &kt, &ut); gerr == nil {
			actualCT = time.Unix(0, ct.Nanoseconds()).UTC().Format(time.RFC3339)
		}
		if t.CreationTime == "" || actualCT != t.CreationTime {
			_ = windows.CloseHandle(h)
			results = append(results, CloseResult{
				PID:       t.PID,
				ImageName: t.ImageName,
				Outcome:   OutcomeIdentityChanged,
				Message:   "Process identity changed or exited",
			})
			continue
		}

		wins := findVisibleTopLevelWindows(t.PID)
		elig, reason := ClassifyCloseEligibility(t.PID, t.ImageName, len(wins) > 0, isSameSession(t.PID), t.PID == myPID)
		if elig != CloseEligible {
			_ = windows.CloseHandle(h)
			outcome := OutcomeUnsupported
			if elig == CloseManualCloseRequired {
				outcome = OutcomeManualCloseRequired
			}
			results = append(results, CloseResult{
				PID:       t.PID,
				ImageName: t.ImageName,
				Outcome:   outcome,
				Message:   reason,
			})
			continue
		}

		for _, hwnd := range wins {
			_, _, _ = procPostMessageW.Call(uintptr(hwnd), wmClose, 0, 0)
		}

		waitMs := uint32(waitTimeout.Milliseconds())
		ev, _ := windows.WaitForSingleObject(h, waitMs)
		_ = windows.CloseHandle(h)

		if ev == windows.WAIT_OBJECT_0 {
			results = append(results, CloseResult{
				PID:       t.PID,
				ImageName: t.ImageName,
				Outcome:   OutcomeExited,
				Message:   "Application exited",
			})
		} else {
			results = append(results, CloseResult{
				PID:       t.PID,
				ImageName: t.ImageName,
				Outcome:   OutcomeStillRunning,
				Message:   "Close requested; application is still running (may have unsaved work prompt)",
			})
		}
	}
	return results
}
