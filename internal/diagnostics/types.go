package diagnostics

import (
	"context"
	"time"
)

// ScanStatus represents the completion and coverage state of a diagnostic scan.
type ScanStatus string

const (
	StatusNotStarted          ScanStatus = "not_started"
	StatusRunning             ScanStatus = "running"
	StatusCompletedBestEffort ScanStatus = "completed_best_effort"
	StatusPartial             ScanStatus = "partial"
	StatusUnavailable         ScanStatus = "unavailable"
	StatusCancelled           ScanStatus = "cancelled"
	StatusFailed              ScanStatus = "failed"
)

// EvidenceKind distinguishes observed open handles from Restart Manager associations and candidates.
type EvidenceKind string

const (
	EvidenceObservedHandle      EvidenceKind = "observed_handle"
	EvidenceRegisteredFileOwner EvidenceKind = "registered_file_owner"
	EvidenceCandidate           EvidenceKind = "candidate"
)

// ObjectKind identifies the filesystem object type for an evidence item.
type ObjectKind string

const (
	ObjectFile      ObjectKind = "file"
	ObjectDirectory ObjectKind = "directory"
	ObjectUnknown   ObjectKind = "unknown"
)

// CloseEligibility indicates whether a process can be safely targeted for graceful closure.
type CloseEligibility string

const (
	CloseEligible            CloseEligibility = "eligible"
	CloseManualCloseRequired CloseEligibility = "manual_close_required"
	CloseIneligible          CloseEligibility = "ineligible"
	CloseUnknown             CloseEligibility = "unknown"
)

// HandleEvidence records a single observed handle, Restart Manager association, or candidate path.
type HandleEvidence struct {
	Kind       EvidenceKind `json:"kind"`
	Path       string       `json:"path"`
	ObjectKind ObjectKind   `json:"objectKind"`
	Count      int          `json:"count,omitempty"`
}

// ProcessOwner groups diagnostic evidence under a unique process identity (PID + CreationTime).
type ProcessOwner struct {
	PID              uint32           `json:"pid"`
	CreationTime     string           `json:"creationTime,omitempty"`
	ImageName        string           `json:"imageName"`
	ImagePath        *string          `json:"imagePath,omitempty"`
	CloseEligibility CloseEligibility `json:"closeEligibility"`
	CloseReason      string           `json:"closeReason,omitempty"`
	Evidence         []HandleEvidence `json:"evidence"`
}

// DiagnosticReport is the structured, read-only diagnostic output for a volume.
type DiagnosticReport struct {
	VolumeID            string         `json:"volumeId"`
	MountPoint          string         `json:"mountPoint"`
	ScanStatus          ScanStatus     `json:"scanStatus"`
	CapturedAt          string         `json:"capturedAt"`
	CoverageReasons     []string       `json:"coverageReasons,omitempty"`
	SkippedProcessCount int            `json:"skippedProcessCount,omitempty"`
	Owners              []ProcessOwner `json:"owners,omitempty"`
}

// Provider discovers resource owners on a volume without mutating external processes or handles.
type Provider interface {
	ScanVolume(ctx context.Context, volumeID string, mountPoint string) DiagnosticReport
}

// UnavailableProvider is a safe fallback when no diagnostic scanner is available.
type UnavailableProvider struct {
	Reason string
}

// ScanVolume returns an explicit unavailable report with coverage explanation.
func (u UnavailableProvider) ScanVolume(_ context.Context, volumeID string, mountPoint string) DiagnosticReport {
	reason := u.Reason
	if reason == "" {
		reason = "Handle diagnostics are unavailable on this system"
	}
	return DiagnosticReport{
		VolumeID:        volumeID,
		MountPoint:      mountPoint,
		ScanStatus:      StatusUnavailable,
		CapturedAt:      time.Now().UTC().Format(time.RFC3339),
		CoverageReasons: []string{reason},
	}
}
