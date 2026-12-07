//go:build windows

package wmi

import (
	"fmt"
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// ProbeResult holds non-secret read-only local COM/WMI feasibility results.
type ProbeResult struct {
	LogicalDiskCount           int
	BitLockerNamespaceReachable bool
	BitLockerNamespaceError     string
}

// Prober defines the read-only local WMI feasibility check interface.
type Prober interface {
	ProbeLocal() (ProbeResult, error)
}

// COMProber implements Prober using local Windows COM/WMI via go-ole.
type COMProber struct{}

// ProbeLocal connects to local ROOT\CIMV2 to count Win32_LogicalDisk entries
// and checks reachability of ROOT\CIMV2\Security\MicrosoftVolumeEncryption.
func (COMProber) ProbeLocal() (ProbeResult, error) {
	var res ProbeResult

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		return res, fmt.Errorf("CoInitializeEx: %w", err)
	}
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return res, fmt.Errorf("CreateObject(WbemScripting.SWbemLocator): %w", err)
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return res, fmt.Errorf("QueryInterface(IDispatch): %w", err)
	}
	defer locator.Release()

	// 1. Connect to local ROOT\CIMV2 and run a read-only logical disk query.
	cimv2Var, err := oleutil.CallMethod(locator, "ConnectServer", ".", `ROOT\CIMV2`)
	if err != nil {
		return res, fmt.Errorf("ConnectServer(ROOT\\CIMV2): %w", err)
	}
	cimv2 := cimv2Var.ToIDispatch()
	defer cimv2Var.Clear()

	disksVar, err := oleutil.CallMethod(cimv2, "ExecQuery", "SELECT DeviceID, DriveType FROM Win32_LogicalDisk")
	if err != nil {
		return res, fmt.Errorf("ExecQuery(Win32_LogicalDisk): %w", err)
	}
	disks := disksVar.ToIDispatch()
	defer disksVar.Clear()

	countVar, err := oleutil.GetProperty(disks, "Count")
	if err != nil {
		return res, fmt.Errorf("Win32_LogicalDisk.Count: %w", err)
	}
	res.LogicalDiskCount = int(countVar.Val)
	_ = countVar.Clear()

	// 2. Check reachability of local BitLocker WMI namespace (may require elevation).
	blVar, err := oleutil.CallMethod(locator, "ConnectServer", ".", `ROOT\CIMV2\Security\MicrosoftVolumeEncryption`)
	if err != nil {
		res.BitLockerNamespaceReachable = false
		res.BitLockerNamespaceError = err.Error()
		return res, nil
	}
	_ = blVar.Clear()
	res.BitLockerNamespaceReachable = true
	return res, nil
}
