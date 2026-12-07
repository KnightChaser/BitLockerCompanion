package volume

import (
	"context"
	"time"
)

// DriveType represents Win32_LogicalDisk.DriveType values.
type DriveType string

const (
	DriveTypeUnknown   DriveType = "unknown"
	DriveTypeRemovable DriveType = "removable"
	DriveTypeFixed     DriveType = "fixed"
	DriveTypeNetwork   DriveType = "network"
	DriveTypeOptical   DriveType = "optical"
	DriveTypeRAMDisk   DriveType = "ram_disk"
)

// BitLockerDetectionState represents the derived BitLocker state of a volume.
// An absent WMI record alone must never be inferred as Unencrypted.
type BitLockerDetectionState string

const (
	DetectionUnknown             BitLockerDetectionState = "unknown"
	DetectionUnencrypted         BitLockerDetectionState = "unencrypted"
	DetectionEncrypted           BitLockerDetectionState = "encrypted"
	DetectionPartiallyEncrypted  BitLockerDetectionState = "partially_encrypted"
)

// LockStatus represents Win32_EncryptableVolume.GetLockStatus values.
type LockStatus string

const (
	LockStatusUnlocked LockStatus = "unlocked"
	LockStatusLocked   LockStatus = "locked"
	LockStatusUnknown  LockStatus = "unknown"
)

// ProtectionStatus represents Win32_EncryptableVolume.GetProtectionStatus values.
type ProtectionStatus string

const (
	ProtectionOff     ProtectionStatus = "off"
	ProtectionOn      ProtectionStatus = "on"
	ProtectionUnknown ProtectionStatus = "unknown"
)

// ConversionStatus represents Win32_EncryptableVolume.GetConversionStatus values.
type ConversionStatus string

const (
	ConversionFullyDecrypted    ConversionStatus = "fully_decrypted"
	ConversionFullyEncrypted    ConversionStatus = "fully_encrypted"
	ConversionEncryptionInProg  ConversionStatus = "encryption_in_progress"
	ConversionDecryptionInProg  ConversionStatus = "decryption_in_progress"
	ConversionEncryptionPaused  ConversionStatus = "encryption_paused"
	ConversionDecryptionPaused  ConversionStatus = "decryption_paused"
	ConversionUnknown           ConversionStatus = "unknown"
)

// EncryptionMethod represents Win32_EncryptableVolume.GetEncryptionMethod values.
type EncryptionMethod string

const (
	EncryptionNone               EncryptionMethod = "none"
	EncryptionAES128WithDiffuser EncryptionMethod = "aes_128_with_diffuser"
	EncryptionAES256WithDiffuser EncryptionMethod = "aes_256_with_diffuser"
	EncryptionAES128             EncryptionMethod = "aes_128"
	EncryptionAES256             EncryptionMethod = "aes_256"
	EncryptionHardware           EncryptionMethod = "hardware"
	EncryptionXTSAES128          EncryptionMethod = "xts_aes_128"
	EncryptionXTSAES256          EncryptionMethod = "xts_aes_256"
	EncryptionUnknown            EncryptionMethod = "unknown"
)

// KeyProtectorType represents Win32_EncryptableVolume.GetKeyProtectorType values.
type KeyProtectorType string

const (
	ProtectorUnknown                 KeyProtectorType = "unknown"
	ProtectorTPM                     KeyProtectorType = "tpm"
	ProtectorExternalKey             KeyProtectorType = "external_key"
	ProtectorNumericalPassword       KeyProtectorType = "numerical_password"
	ProtectorTPMAndPIN               KeyProtectorType = "tpm_and_pin"
	ProtectorTPMAndStartupKey        KeyProtectorType = "tpm_and_startup_key"
	ProtectorTPMAndPINAndStartupKey  KeyProtectorType = "tpm_and_pin_and_startup_key"
	ProtectorPublicKey               KeyProtectorType = "public_key"
	ProtectorPassphrase              KeyProtectorType = "passphrase"
	ProtectorTPMCertificate          KeyProtectorType = "tpm_certificate"
	ProtectorCryptoAPI               KeyProtectorType = "crypto_api"
)

// ActionEligibility indicates whether a volume is eligible for v1 Lock/Unlock actions.
type ActionEligibility string

const (
	EligibilityEligible             ActionEligibility = "eligible"
	EligibilityReadOnlyOS           ActionEligibility = "read_only_os"
	EligibilityUnsupportedDriveType ActionEligibility = "unsupported_drive_type"
	EligibilityInProgress           ActionEligibility = "in_progress"
	EligibilityProtectionSuspended  ActionEligibility = "protection_suspended"
	EligibilityNotEncrypted         ActionEligibility = "not_encrypted"
	EligibilityProviderUnavailable  ActionEligibility = "provider_unavailable"
	EligibilityUnknown              ActionEligibility = "unknown"
)

// FieldError records a non-secret per-field WMI/COM error.
type FieldError struct {
	Field      string  `json:"field"`
	ReturnCode *uint32 `json:"returnCode,omitempty"`
	HRESULT    *uint32 `json:"hresult,omitempty"`
	Message    string  `json:"message"`
}

// VolumeSnapshot is the read-only, non-secret representation of a local drive-letter volume.
// It intentionally excludes protector IDs and any secret values.
type VolumeSnapshot struct {
	VolumeID             string                  `json:"volumeId"`
	DriveLetter          string                  `json:"driveLetter"`
	Label                *string                 `json:"label,omitempty"`
	CapacityBytes        *string                 `json:"capacityBytes,omitempty"` // decimal string for lossless uint64 across JS
	DriveType            DriveType               `json:"driveType"`
	IsOSVolume           bool                    `json:"isOsVolume"`
	DetectionState       BitLockerDetectionState `json:"detectionState"`
	LockStatus           *LockStatus             `json:"lockStatus,omitempty"`
	LockStatusRaw        *uint32                 `json:"lockStatusRaw,omitempty"`
	ProtectionStatus     *ProtectionStatus       `json:"protectionStatus,omitempty"`
	ProtectionStatusRaw  *uint32                 `json:"protectionStatusRaw,omitempty"`
	ConversionStatus     *ConversionStatus       `json:"conversionStatus,omitempty"`
	ConversionStatusRaw  *uint32                 `json:"conversionStatusRaw,omitempty"`
	EncryptionMethod     *EncryptionMethod       `json:"encryptionMethod,omitempty"`
	EncryptionMethodRaw  *uint32                 `json:"encryptionMethodRaw,omitempty"`
	EncryptionPercentage *float64                `json:"encryptionPercentage,omitempty"`
	AutoUnlockEnabled    *bool                   `json:"autoUnlockEnabled,omitempty"`
	ProtectorTypes       []KeyProtectorType      `json:"protectorTypes,omitempty"`
	ObservedAt           time.Time               `json:"observedAt"`
	FieldErrors          []FieldError            `json:"fieldErrors,omitempty"`
	Eligibility          ActionEligibility       `json:"eligibility"`
	EligibilityReason    string                  `json:"eligibilityReason,omitempty"`
}

// OperationType identifies a v1 volume operation.
type OperationType string

const (
	OpLock                   OperationType = "lock"
	OpForceLock              OperationType = "force_lock"
	OpUnlockPassphrase       OperationType = "unlock_passphrase"
	OpUnlockRecoveryPassword OperationType = "unlock_recovery_password"
)

// ResultCategory classifies operation outcomes without leaking secrets.
type ResultCategory string

const (
	ResultSuccess                ResultCategory = "success"
	ResultAlreadyInTargetState   ResultCategory = "already_in_target_state"
	ResultNotEligible            ResultCategory = "not_eligible"
	ResultInvalidCredential      ResultCategory = "invalid_credential"
	ResultUnsupportedProtector   ResultCategory = "unsupported_protector"
	ResultVolumeBusy             ResultCategory = "volume_busy"
	ResultAccessDenied           ResultCategory = "access_denied"
	ResultRemovedOrIDChanged     ResultCategory = "removed_or_identity_changed"
	ResultProviderUnavailable    ResultCategory = "provider_unavailable"
	ResultTimeoutOutcomeUnknown  ResultCategory = "timeout_or_outcome_unknown"
	ResultOtherError             ResultCategory = "other_error"
)

// BlockingProcess describes a running application using a drive that prevented locking.
type BlockingProcess struct {
	PID  uint32 `json:"pid"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// ProcessFinder discovers running applications whose executable or loaded modules reside on a drive.
type ProcessFinder interface {
	FindProcessesUsingDrive(driveLetter string) []BlockingProcess
}

// OperationResult is the safe, non-secret result of a Lock/Unlock request.
type OperationResult struct {
	OperationID       string            `json:"operationId"`
	Operation         OperationType     `json:"operation"`
	VolumeID          string            `json:"volumeId"`
	Category          ResultCategory    `json:"category"`
	Message           string            `json:"message"`
	ReturnCode        *uint32           `json:"returnCode,omitempty"`
	HRESULT           *uint32           `json:"hresult,omitempty"`
	RawCodeHex        string            `json:"rawCodeHex,omitempty"`
	Verified          bool              `json:"verified"`
	Discrepancy       bool              `json:"discrepancy,omitempty"`
	Snapshot          *VolumeSnapshot   `json:"snapshot,omitempty"`
	BlockingProcesses []BlockingProcess `json:"blockingProcesses,omitempty"`
	ForceLockToken    string            `json:"forceLockToken,omitempty"`
}

// ProviderCallResult represents the low-level COM/WMI result of a provider call.
type ProviderCallResult struct {
	ReturnCode uint32
	HRESULT    uint32
	Err        error
}

// VolumeProvider is the storage and BitLocker interface (read-only + 3 allowlisted mutations).
type VolumeProvider interface {
	ListVolumes(ctx context.Context) ([]VolumeSnapshot, error)
	LockVolume(ctx context.Context, volumeID string) ProviderCallResult
	ForceLockVolume(ctx context.Context, volumeID string) ProviderCallResult
	UnlockWithPassphrase(ctx context.Context, volumeID string, passphrase string) ProviderCallResult
	UnlockWithNumericalPassword(ctx context.Context, volumeID string, recoveryPassword string) ProviderCallResult
	Close() error
}
