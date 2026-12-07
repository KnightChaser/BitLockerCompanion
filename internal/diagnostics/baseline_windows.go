//go:build windows

package diagnostics

import (
	"context"
	"sort"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const maxBaselineOwners = 20

// BaselineProvider is the documented, read-only fallback diagnostic provider.
// It reports processes whose executable or loaded modules reside on the target volume
// strictly as unverified candidates (EvidenceCandidate), never as observed open handles.
type BaselineProvider struct{}

// ScanVolume enumerates candidate processes on mountPoint using documented Toolhelp32 APIs.
func (BaselineProvider) ScanVolume(ctx context.Context, volumeID string, mountPoint string) DiagnosticReport {
	report := DiagnosticReport{
		VolumeID:   volumeID,
		MountPoint: mountPoint,
		ScanStatus: StatusPartial,
		CapturedAt: time.Now().UTC().Format(time.RFC3339),
		CoverageReasons: []string{
			"Baseline scan checks executable and module paths only; open file or directory handles are not inspected.",
		},
	}

	aliases, err := ResolveVolumeAliases(mountPoint)
	if err != nil {
		report.ScanStatus = StatusFailed
		report.CoverageReasons = append(report.CoverageReasons, err.Error())
		return report
	}

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		report.ScanStatus = StatusUnavailable
		report.CoverageReasons = append(report.CoverageReasons, err.Error())
		return report
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return report
	}

	seen := make(map[uint32]bool)
	for {
		if ctx.Err() != nil {
			report.ScanStatus = StatusCancelled
			return report
		}
		pid := entry.ProcessID
		if pid != 0 && !seen[pid] {
			name := windows.UTF16ToString(entry.ExeFile[:])
			if matchPath, ctime, skipped := inspectProcessCandidate(pid, aliases); skipped {
				report.SkippedProcessCount++
			} else if matchPath != "" {
				seen[pid] = true
				imgPath := matchPath
				report.Owners = append(report.Owners, ProcessOwner{
					PID:              pid,
					CreationTime:     ctime,
					ImageName:        name,
					ImagePath:        &imgPath,
					CloseEligibility: CloseUnknown,
					Evidence: []HandleEvidence{
						{
							Kind:       EvidenceCandidate,
							Path:       matchPath,
							ObjectKind: ObjectFile,
							Count:      1,
						},
					},
				})
				if len(report.Owners) >= maxBaselineOwners {
					break
				}
			}
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}

	sort.Slice(report.Owners, func(i, j int) bool {
		if report.Owners[i].ImageName == report.Owners[j].ImageName {
			return report.Owners[i].PID < report.Owners[j].PID
		}
		return strings.ToLower(report.Owners[i].ImageName) < strings.ToLower(report.Owners[j].ImageName)
	})
	return report
}

func inspectProcessCandidate(pid uint32, aliases VolumeAliases) (matchPath string, creationTime string, skipped bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", "", true
	}
	defer func() { _ = windows.CloseHandle(h) }()

	var ct, et, kt, ut windows.Filetime
	if err := windows.GetProcessTimes(h, &ct, &et, &kt, &ut); err == nil {
		creationTime = time.Unix(0, ct.Nanoseconds()).UTC().Format(time.RFC3339)
	}

	var buf [windows.MAX_PATH]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil {
		exePath := windows.UTF16ToString(buf[:size])
		if PathBelongsToVolume(exePath, aliases) {
			return exePath, creationTime, false
		}
	}
	return "", creationTime, false
}
