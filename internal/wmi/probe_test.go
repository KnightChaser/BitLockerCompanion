//go:build windows

package wmi

import (
	"errors"
	"testing"
)

type mockProber struct {
	res ProbeResult
	err error
}

func (m mockProber) ProbeLocal() (ProbeResult, error) {
	return m.res, m.err
}

func TestMockProberSuccess(t *testing.T) {
	p := mockProber{
		res: ProbeResult{
			LogicalDiskCount:            2,
			BitLockerNamespaceReachable: true,
		},
	}
	got, err := p.ProbeLocal()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.LogicalDiskCount != 2 || !got.BitLockerNamespaceReachable {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestMockProberFailure(t *testing.T) {
	p := mockProber{err: errors.New("com unavailable")}
	if _, err := p.ProbeLocal(); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCOMProberLocalReadOnly(t *testing.T) {
	got, err := (COMProber{}).ProbeLocal()
	if err != nil {
		t.Fatalf("COMProber.ProbeLocal() failed: %v", err)
	}
	if got.LogicalDiskCount < 1 {
		t.Fatalf("expected at least 1 logical disk, got %d", got.LogicalDiskCount)
	}
	t.Logf("LogicalDiskCount=%d BitLockerNamespaceReachable=%v BitLockerNamespaceError=%q",
		got.LogicalDiskCount, got.BitLockerNamespaceReachable, got.BitLockerNamespaceError)
}
