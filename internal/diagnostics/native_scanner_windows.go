//go:build windows

package diagnostics

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	systemExtendedHandleInformation = 64
	statusInfoLengthMismatch        = 0xC0000004
	volumeNameDOS                   = 0x0
	volumeNameNT                    = 0x2
	initialHandleBufSize            = 4 * 1024 * 1024  // 4 MB
	maxHandleBufSize                = 64 * 1024 * 1024 // 64 MB
	maxHandleQueryRetries           = 5
	maxNativeOwners                 = 512
	maxPathsPerOwner                = 64
)

var (
	modNtdll                     = windows.NewLazySystemDLL("ntdll.dll")
	procNtQuerySystemInformation = modNtdll.NewProc("NtQuerySystemInformation")
)

// Windows x64 ABI for SYSTEM_HANDLE_INFORMATION_EX header (16 bytes on amd64).
type systemHandleInformationExHeader struct {
	NumberOfHandles uintptr
	Reserved        uintptr
}

// Windows x64 ABI for SYSTEM_HANDLE_TABLE_ENTRY_INFO_EX (40 bytes on amd64).
// Object pointer is never logged or exposed.
type systemHandleTableEntryInfoEx struct {
	Object                uintptr
	UniqueProcessId       uintptr
	HandleValue           uintptr
	GrantedAccess         uint32
	CreatorBackTraceIndex uint16
	ObjectTypeIndex       uint16
	HandleAttributes      uint32
	Reserved              uint32
}

// NativeScannerSupported checks whether the current architecture and ntdll symbol meet the gate.
func NativeScannerSupported() bool {
	if runtime.GOARCH != "amd64" {
		return false
	}
	if unsafe.Sizeof(systemHandleTableEntryInfoEx{}) != 40 {
		return false
	}
	return procNtQuerySystemInformation.Find() == nil
}

// ScanVolumeNative performs a read-only native handle scan for the target volume on Windows x64.
// It never closes foreign handles (no DUPLICATE_CLOSE_SOURCE) and releases every duplicated handle immediately.
func ScanVolumeNative(ctx context.Context, volumeID string, mountPoint string) DiagnosticReport {
	report := DiagnosticReport{
		VolumeID:   volumeID,
		MountPoint: mountPoint,
		ScanStatus: StatusCompletedBestEffort,
		CapturedAt: time.Now().UTC().Format(time.RFC3339),
	}

	if ctx.Err() != nil {
		report.ScanStatus = StatusCancelled
		report.CoverageReasons = []string{"Diagnostic scan was cancelled before starting."}
		return report
	}

	if !NativeScannerSupported() {
		report.ScanStatus = StatusUnavailable
		report.CoverageReasons = []string{"Native handle scanner is unsupported on this architecture or Windows build."}
		return report
	}

	aliases, err := ResolveVolumeAliases(mountPoint)
	if err != nil || aliases.DriveRoot == "" {
		report.ScanStatus = StatusFailed
		report.CoverageReasons = []string{"Unable to resolve volume aliases for target mount point."}
		return report
	}

	// Open a benign local NUL handle (never on the target volume) to discover the exact File ObjectTypeIndex for this boot.
	nulPtr, err := windows.UTF16PtrFromString("NUL")
	if err != nil {
		report.ScanStatus = StatusFailed
		report.CoverageReasons = []string{"Failed to prepare object-type probe."}
		return report
	}
	probeH, err := windows.CreateFile(nulPtr, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		report.ScanStatus = StatusUnavailable
		report.CoverageReasons = []string{"Unable to initialize File object-type probe."}
		return report
	}
	defer func() { _ = windows.CloseHandle(probeH) }()

	entries, err := queryExtendedHandles()
	if err != nil {
		report.ScanStatus = StatusUnavailable
		report.CoverageReasons = []string{fmt.Sprintf("System handle snapshot unavailable: %v", err)}
		return report
	}

	myPID := uintptr(windows.GetCurrentProcessId())
	fileTypeIdx, ok := findObjectTypeIndex(entries, myPID, uintptr(probeH))
	// Close the probe handle as soon as we have the type index.
	_ = windows.CloseHandle(probeH)
	if !ok {
		report.ScanStatus = StatusUnavailable
		report.CoverageReasons = []string{"Could not dynamically determine kernel File object type index."}
		return report
	}

	// Group candidate File handles by PID (excluding System/Idle/self).
	byPID := make(map[uint32][]systemHandleTableEntryInfoEx)
	for _, e := range entries {
		if e.ObjectTypeIndex != fileTypeIdx {
			continue
		}
		if e.UniqueProcessId == 0 || e.UniqueProcessId == 4 || e.UniqueProcessId == myPID {
			continue
		}
		if isKnownPipeBlockingAccess(e.GrantedAccess) {
			continue
		}
		pid := uint32(e.UniqueProcessId)
		byPID[pid] = append(byPID[pid], e)
	}

	curProc := windows.CurrentProcess()
	for pid, handles := range byPID {
		if ctx.Err() != nil {
			report.ScanStatus = StatusCancelled
			report.CoverageReasons = append(report.CoverageReasons, "Diagnostic scan was cancelled.")
			break
		}

		dupProc, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE, false, pid)
		if err != nil {
			report.SkippedProcessCount++
			continue
		}

		ownerEv := make(map[string]*HandleEvidence)
		for _, h := range handles {
			if ctx.Err() != nil {
				break
			}
			var dup windows.Handle
			// NEVER pass DUPLICATE_CLOSE_SOURCE.
			if derr := windows.DuplicateHandle(dupProc, windows.Handle(h.HandleValue), curProc, &dup, 0, false, 0); derr != nil {
				continue
			}

			// Inspect and immediately close dup before moving to the next handle.
			finalPath, objKind, matched := inspectDuplicatedFileHandle(dup, aliases)
			_ = windows.CloseHandle(dup)

			if !matched {
				continue
			}
			key := strings.ToUpper(finalPath)
			if existing, exists := ownerEv[key]; exists {
				existing.Count++
			} else if len(ownerEv) < maxPathsPerOwner {
				ownerEv[key] = &HandleEvidence{
					Kind:       EvidenceObservedHandle,
					Path:       finalPath,
					ObjectKind: objKind,
					Count:      1,
				}
			}
		}
		_ = windows.CloseHandle(dupProc)

		if len(ownerEv) == 0 {
			continue
		}

		imgName, imgPathPtr, ctime := queryProcessMetadata(pid)
		elig, reason := ClassifyCloseEligibility(pid, imgName, len(findVisibleTopLevelWindows(pid)) > 0, isSameSession(pid), pid == uint32(myPID))
		evList := make([]HandleEvidence, 0, len(ownerEv))
		for _, ev := range ownerEv {
			evList = append(evList, *ev)
		}
		sort.Slice(evList, func(i, j int) bool {
			return strings.ToLower(evList[i].Path) < strings.ToLower(evList[j].Path)
		})

		report.Owners = append(report.Owners, ProcessOwner{
			PID:              pid,
			CreationTime:     ctime,
			ImageName:        imgName,
			ImagePath:        imgPathPtr,
			CloseEligibility: elig,
			CloseReason:      reason,
			Evidence:         evList,
		})
		if len(report.Owners) >= maxNativeOwners {
			report.CoverageReasons = append(report.CoverageReasons, "Owner list truncated at safety limit.")
			break
		}
	}

	sort.Slice(report.Owners, func(i, j int) bool {
		if report.Owners[i].ImageName == report.Owners[j].ImageName {
			return report.Owners[i].PID < report.Owners[j].PID
		}
		return strings.ToLower(report.Owners[i].ImageName) < strings.ToLower(report.Owners[j].ImageName)
	})

	if report.ScanStatus == StatusCompletedBestEffort && report.SkippedProcessCount > 0 {
		report.ScanStatus = StatusPartial
		report.CoverageReasons = append(report.CoverageReasons, "Some protected or inaccessible processes could not be inspected.")
	}
	return report
}

func queryExtendedHandles() ([]systemHandleTableEntryInfoEx, error) {
	bufSize := initialHandleBufSize
	for attempt := 0; attempt < maxHandleQueryRetries; attempt++ {
		buf := make([]byte, bufSize)
		var retLen uint32
		r1, _, _ := procNtQuerySystemInformation.Call(
			uintptr(systemExtendedHandleInformation),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&retLen)),
		)
		status := uint32(r1)
		if status == 0 {
			hdrSize := int(unsafe.Sizeof(systemHandleInformationExHeader{}))
			entrySize := int(unsafe.Sizeof(systemHandleTableEntryInfoEx{}))
			if len(buf) < hdrSize {
				return nil, errors.New("buffer smaller than header")
			}
			hdr := (*systemHandleInformationExHeader)(unsafe.Pointer(&buf[0]))
			count := int(hdr.NumberOfHandles)
			if count < 0 || hdrSize+count*entrySize > len(buf) {
				return nil, errors.New("unrecognized handle table layout or truncated buffer")
			}
			if count == 0 {
				return nil, nil
			}
			src := unsafe.Slice((*systemHandleTableEntryInfoEx)(unsafe.Pointer(&buf[hdrSize])), count)
			out := make([]systemHandleTableEntryInfoEx, count)
			copy(out, src)
			return out, nil
		}
		if status != statusInfoLengthMismatch {
			return nil, fmt.Errorf("NTSTATUS 0x%08X", status)
		}
		nextSize := bufSize * 2
		if int(retLen) > nextSize {
			nextSize = int(retLen) + 1024*1024
		}
		if nextSize > maxHandleBufSize {
			return nil, errors.New("handle table exceeded maximum bounded buffer size")
		}
		bufSize = nextSize
	}
	return nil, errors.New("handle table query exceeded max retries")
}

func findObjectTypeIndex(entries []systemHandleTableEntryInfoEx, pid, handleVal uintptr) (uint16, bool) {
	for _, e := range entries {
		if e.UniqueProcessId == pid && e.HandleValue == handleVal {
			return e.ObjectTypeIndex, true
		}
	}
	return 0, false
}

// isKnownPipeBlockingAccess skips access masks commonly associated with synchronous named pipes
// that can hang GetFileType/GetFinalPathNameByHandleW in user mode.
func isKnownPipeBlockingAccess(access uint32) bool {
	switch access {
	case 0x0012019F, 0x001A019F, 0x00120189, 0x00100000:
		return true
	default:
		return false
	}
}

func inspectDuplicatedFileHandle(dup windows.Handle, aliases VolumeAliases) (string, ObjectKind, bool) {
	ft, err := windows.GetFileType(dup)
	if err != nil || ft != windows.FILE_TYPE_DISK {
		return "", ObjectUnknown, false
	}

	var buf [windows.MAX_PATH * 4]uint16
	n, err := windows.GetFinalPathNameByHandle(dup, &buf[0], uint32(len(buf)), volumeNameDOS)
	if err != nil || n == 0 || int(n) >= len(buf) {
		n, err = windows.GetFinalPathNameByHandle(dup, &buf[0], uint32(len(buf)), volumeNameNT)
		if err != nil || n == 0 || int(n) >= len(buf) {
			return "", ObjectUnknown, false
		}
	}
	rawPath := windows.UTF16ToString(buf[:n])
	if !PathBelongsToVolume(rawPath, aliases) {
		return "", ObjectUnknown, false
	}

	cleanPath := strings.TrimPrefix(rawPath, `\\?\`)
	objKind := ObjectFile
	var fi windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(dup, &fi); err == nil {
		if fi.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
			objKind = ObjectDirectory
		}
	} else if pPtr, perr := windows.UTF16PtrFromString(rawPath); perr == nil {
		if attrs, aerr := windows.GetFileAttributes(pPtr); aerr == nil && attrs&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
			objKind = ObjectDirectory
		}
	}
	return cleanPath, objKind, true
}

func queryProcessMetadata(pid uint32) (imageName string, imagePath *string, creationTime string) {
	imageName = fmt.Sprintf("PID %d", pid)
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return imageName, nil, ""
	}
	defer func() { _ = windows.CloseHandle(h) }()

	var ct, et, kt, ut windows.Filetime
	if err := windows.GetProcessTimes(h, &ct, &et, &kt, &ut); err == nil {
		creationTime = time.Unix(0, ct.Nanoseconds()).UTC().Format(time.RFC3339)
	}

	var buf [windows.MAX_PATH]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil && size > 0 {
		full := windows.UTF16ToString(buf[:size])
		imagePath = &full
		imageName = filepath.Base(full)
	}
	return imageName, imagePath, creationTime
}
