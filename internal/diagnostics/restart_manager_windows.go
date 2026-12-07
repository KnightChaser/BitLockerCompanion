//go:build windows

package diagnostics

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modRstrtmgr           = windows.NewLazySystemDLL("rstrtmgr.dll")
	procRmStartSession    = modRstrtmgr.NewProc("RmStartSession")
	procRmRegisterRes     = modRstrtmgr.NewProc("RmRegisterResources")
	procRmGetList         = modRstrtmgr.NewProc("RmGetList")
	procRmEndSession      = modRstrtmgr.NewProc("RmEndSession")
)

const (
	rmSessionKeyLen = 32
	rmMaxRetries    = 3
)

type rmUniqueProcess struct {
	dwProcessId      uint32
	processStartTime windows.Filetime
}

type rmProcessInfo struct {
	Process          rmUniqueProcess
	strAppName       [256]uint16
	strServiceName   [64]uint16
	ApplicationType  uint32
	AppStatus        uint32
	TSSessionId      uint32
	bRestartable     int32
}

// QueryRestartManagerFiles queries Restart Manager for processes holding concrete files.
// Directories are explicitly rejected before calling RmRegisterResources.
func QueryRestartManagerFiles(filePaths []string) ([]ProcessOwner, error) {
	if len(filePaths) == 0 {
		return nil, nil
	}

	var validPtrs []*uint16
	for _, p := range filePaths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("stat %q: %w", p, err)
		}
		if info.IsDir() {
			return nil, errors.New("restart manager does not accept directories")
		}
		ptr, err := windows.UTF16PtrFromString(p)
		if err != nil {
			return nil, err
		}
		validPtrs = append(validPtrs, ptr)
	}

	var session uint32
	var sessionKey [rmSessionKeyLen + 1]uint16
	r1, _, _ := procRmStartSession.Call(
		uintptr(unsafe.Pointer(&session)),
		0,
		uintptr(unsafe.Pointer(&sessionKey[0])),
	)
	if r1 != 0 {
		return nil, fmt.Errorf("RmStartSession failed: %d", r1)
	}
	defer procRmEndSession.Call(uintptr(session))

	r1, _, _ = procRmRegisterRes.Call(
		uintptr(session),
		uintptr(len(validPtrs)),
		uintptr(unsafe.Pointer(&validPtrs[0])),
		0, 0,
		0, 0,
	)
	if r1 != 0 {
		return nil, fmt.Errorf("RmRegisterResources failed: %d", r1)
	}

	var needed, count, reasons uint32
	for attempt := 0; attempt < rmMaxRetries; attempt++ {
		var buf []rmProcessInfo
		var bufPtr uintptr
		if count > 0 {
			buf = make([]rmProcessInfo, count)
			bufPtr = uintptr(unsafe.Pointer(&buf[0]))
		}
		r1, _, _ = procRmGetList.Call(
			uintptr(session),
			uintptr(unsafe.Pointer(&needed)),
			uintptr(unsafe.Pointer(&count)),
			bufPtr,
			uintptr(unsafe.Pointer(&reasons)),
		)
		if r1 == 0 {
			owners := make([]ProcessOwner, 0, count)
			for i := uint32(0); i < count; i++ {
				pi := buf[i]
				owners = append(owners, ProcessOwner{
					PID:              pi.Process.dwProcessId,
					ImageName:        syscall.UTF16ToString(pi.strAppName[:]),
					CloseEligibility: CloseUnknown,
					Evidence: []HandleEvidence{
						{
							Kind:       EvidenceRegisteredFileOwner,
							Path:       filePaths[0],
							ObjectKind: ObjectFile,
							Count:      1,
						},
					},
				})
			}
			return owners, nil
		}
		if r1 != uintptr(windows.ERROR_MORE_DATA) {
			return nil, fmt.Errorf("RmGetList failed: %d", r1)
		}
		count = needed
	}
	return nil, errors.New("RmGetList exceeded max retries")
}
