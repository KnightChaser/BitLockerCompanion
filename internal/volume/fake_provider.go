package volume

import (
	"context"
	"sync"
)

// FakeProvider is a thread-safe in-memory VolumeProvider for deterministic tests.
type FakeProvider struct {
	mu        sync.RWMutex
	snapshots []VolumeSnapshot
	err       error

	OnLock                      func(ctx context.Context, volumeID string) ProviderCallResult
	OnForceLock                 func(ctx context.Context, volumeID string) ProviderCallResult
	OnUnlockWithPassphrase      func(ctx context.Context, volumeID, passphrase string) ProviderCallResult
	OnUnlockWithNumericalPass   func(ctx context.Context, volumeID, recoveryPassword string) ProviderCallResult
}

// NewFakeProvider creates a FakeProvider initialized with a copy of snapshots.
func NewFakeProvider(snapshots []VolumeSnapshot, err error) *FakeProvider {
	cp := make([]VolumeSnapshot, len(snapshots))
	copy(cp, snapshots)
	return &FakeProvider{snapshots: cp, err: err}
}

// SetSnapshots replaces the snapshots and error returned by ListVolumes.
func (f *FakeProvider) SetSnapshots(snapshots []VolumeSnapshot, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make([]VolumeSnapshot, len(snapshots))
	copy(cp, snapshots)
	f.snapshots = cp
	f.err = err
}

// ListVolumes returns a copy of the configured snapshots or error.
func (f *FakeProvider) ListVolumes(ctx context.Context) ([]VolumeSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if f.err != nil {
		return nil, f.err
	}
	cp := make([]VolumeSnapshot, len(f.snapshots))
	copy(cp, f.snapshots)
	return cp, nil
}

// LockVolume invokes the configured OnLock hook or returns success.
func (f *FakeProvider) LockVolume(ctx context.Context, volumeID string) ProviderCallResult {
	if f.OnLock != nil {
		return f.OnLock(ctx, volumeID)
	}
	return ProviderCallResult{}
}

// ForceLockVolume invokes the configured OnForceLock hook or returns success.
func (f *FakeProvider) ForceLockVolume(ctx context.Context, volumeID string) ProviderCallResult {
	if f.OnForceLock != nil {
		return f.OnForceLock(ctx, volumeID)
	}
	return ProviderCallResult{}
}

// UnlockWithPassphrase invokes the configured OnUnlockWithPassphrase hook or returns success.
func (f *FakeProvider) UnlockWithPassphrase(ctx context.Context, volumeID string, passphrase string) ProviderCallResult {
	if f.OnUnlockWithPassphrase != nil {
		return f.OnUnlockWithPassphrase(ctx, volumeID, passphrase)
	}
	return ProviderCallResult{}
}

// UnlockWithNumericalPassword invokes the configured OnUnlockWithNumericalPass hook or returns success.
func (f *FakeProvider) UnlockWithNumericalPassword(ctx context.Context, volumeID string, recoveryPassword string) ProviderCallResult {
	if f.OnUnlockWithNumericalPass != nil {
		return f.OnUnlockWithNumericalPass(ctx, volumeID, recoveryPassword)
	}
	return ProviderCallResult{}
}

// Close is a no-op for FakeProvider.
func (f *FakeProvider) Close() error {
	return nil
}
