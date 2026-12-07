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

// Close is a no-op for FakeProvider.
func (f *FakeProvider) Close() error {
	return nil
}
