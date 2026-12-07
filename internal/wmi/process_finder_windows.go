//go:build windows

package wmi

import (
	"sort"
	"strings"
	"unsafe"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
	"golang.org/x/sys/windows"
)

const maxBlockingProcesses = 20

// WindowsProcessFinder discovers running applications whose executable or loaded modules
// reside on the target drive letter using read-only Windows Toolhelp32 / QueryFullProcessImageName APIs.
type WindowsProcessFinder struct{}

// FindProcessesUsingDrive returns up to 20 unique processes using the specified drive letter.
func (WindowsProcessFinder) FindProcessesUsingDrive(driveLetter string) []volume.BlockingProcess {
	prefix := strings.ToUpper(volume.NormalizeDriveLetter(driveLetter)) + `\`
	if len(prefix) < 3 {
		return nil
	}

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return nil
	}

	seen := make(map[uint32]bool)
	var out []volume.BlockingProcess

	for {
		pid := entry.ProcessID
		if pid != 0 && !seen[pid] {
			name := windows.UTF16ToString(entry.ExeFile[:])
			if matchPath := processMatchesDrive(pid, prefix); matchPath != "" {
				seen[pid] = true
				out = append(out, volume.BlockingProcess{
					PID:  pid,
					Name: name,
					Path: matchPath,
				})
				if len(out) >= maxBlockingProcesses {
					break
				}
			}
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == out[j].Name {
			return out[i].PID < out[j].PID
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func processMatchesDrive(pid uint32, prefix string) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err == nil {
		defer func() { _ = windows.CloseHandle(h) }()
		var buf [windows.MAX_PATH]uint16
		size := uint32(len(buf))
		if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil {
			exePath := windows.UTF16ToString(buf[:size])
			if strings.HasPrefix(strings.ToUpper(exePath), prefix) {
				return exePath
			}
		}
	}

	// Best-effort check of loaded modules (DLLs/executables) on the target drive.
	modSnap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPMODULE|windows.TH32CS_SNAPMODULE32, pid)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(modSnap) }()

	var me windows.ModuleEntry32
	me.Size = uint32(unsafe.Sizeof(me))
	if err := windows.Module32First(modSnap, &me); err != nil {
		return ""
	}
	for {
		modPath := windows.UTF16ToString(me.ExePath[:])
		if strings.HasPrefix(strings.ToUpper(modPath), prefix) {
			return modPath
		}
		if err := windows.Module32Next(modSnap, &me); err != nil {
			break
		}
	}
	return ""
}
