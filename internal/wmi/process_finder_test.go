//go:build windows

package wmi

import "testing"

func TestWindowsProcessFinderReadOnly(t *testing.T) {
	procs := (WindowsProcessFinder{}).FindProcessesUsingDrive("C:")
	if len(procs) > maxBlockingProcesses {
		t.Fatalf("returned %d processes, want <= %d", len(procs), maxBlockingProcesses)
	}
	t.Logf("FindProcessesUsingDrive(C:) returned %d process(es)", len(procs))
}
