package volume

import "strings"

// NormalizeDriveLetter normalizes a Windows drive letter (e.g. "c", "C:", "C:\") to "C:".
func NormalizeDriveLetter(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, `\/`)
	if len(s) == 1 {
		return strings.ToUpper(s) + ":"
	}
	if len(s) >= 2 && s[1] == ':' {
		return strings.ToUpper(s[:2])
	}
	return strings.ToUpper(s)
}

// MapDriveType maps Win32_LogicalDisk.DriveType uint32 codes.
func MapDriveType(code uint32) DriveType {
	switch code {
	case 2:
		return DriveTypeRemovable
	case 3:
		return DriveTypeFixed
	case 4:
		return DriveTypeNetwork
	case 5:
		return DriveTypeOptical
	case 6:
		return DriveTypeRAMDisk
	default:
		return DriveTypeUnknown
	}
}

// MapLockStatus maps Win32_EncryptableVolume.GetLockStatus codes.
func MapLockStatus(code uint32) LockStatus {
	switch code {
	case 0:
		return LockStatusUnlocked
	case 1:
		return LockStatusLocked
	default:
		return LockStatusUnknown
	}
}

// MapProtectionStatus maps Win32_EncryptableVolume.GetProtectionStatus codes.
func MapProtectionStatus(code uint32) ProtectionStatus {
	switch code {
	case 0:
		return ProtectionOff
	case 1:
		return ProtectionOn
	case 2:
		return ProtectionUnknown
	default:
		return ProtectionUnknown
	}
}

// MapConversionStatus maps Win32_EncryptableVolume.GetConversionStatus codes.
func MapConversionStatus(code uint32) ConversionStatus {
	switch code {
	case 0:
		return ConversionFullyDecrypted
	case 1:
		return ConversionFullyEncrypted
	case 2:
		return ConversionEncryptionInProg
	case 3:
		return ConversionDecryptionInProg
	case 4:
		return ConversionEncryptionPaused
	case 5:
		return ConversionDecryptionPaused
	default:
		return ConversionUnknown
	}
}

// MapEncryptionMethod maps Win32_EncryptableVolume.GetEncryptionMethod codes.
func MapEncryptionMethod(code uint32) EncryptionMethod {
	switch code {
	case 0:
		return EncryptionNone
	case 1:
		return EncryptionAES128WithDiffuser
	case 2:
		return EncryptionAES256WithDiffuser
	case 3:
		return EncryptionAES128
	case 4:
		return EncryptionAES256
	case 5:
		return EncryptionHardware
	case 6:
		return EncryptionXTSAES128
	case 7:
		return EncryptionXTSAES256
	default:
		return EncryptionUnknown
	}
}

// MapKeyProtectorType maps Win32_EncryptableVolume.GetKeyProtectorType codes.
func MapKeyProtectorType(code uint32) KeyProtectorType {
	switch code {
	case 0:
		return ProtectorUnknown
	case 1:
		return ProtectorTPM
	case 2:
		return ProtectorExternalKey
	case 3:
		return ProtectorNumericalPassword
	case 4:
		return ProtectorTPMAndPIN
	case 5:
		return ProtectorTPMAndStartupKey
	case 6:
		return ProtectorTPMAndPINAndStartupKey
	case 7:
		return ProtectorPublicKey
	case 8:
		return ProtectorPassphrase
	case 9:
		return ProtectorTPMCertificate
	case 10:
		return ProtectorCryptoAPI
	default:
		return ProtectorUnknown
	}
}

// DeriveDetectionState determines BitLockerDetectionState from available WMI fields.
// An absent WMI record alone must never be inferred as Unencrypted.
func DeriveDetectionState(hasEncryptableRecord bool, lock *LockStatus, conv *ConversionStatus) BitLockerDetectionState {
	if !hasEncryptableRecord {
		return DetectionUnknown
	}
	if conv != nil {
		switch *conv {
		case ConversionFullyDecrypted:
			return DetectionUnencrypted
		case ConversionFullyEncrypted:
			return DetectionEncrypted
		case ConversionEncryptionInProg, ConversionDecryptionInProg,
			ConversionEncryptionPaused, ConversionDecryptionPaused:
			return DetectionPartiallyEncrypted
		}
	}
	if lock != nil && *lock == LockStatusLocked {
		return DetectionEncrypted
	}
	return DetectionUnknown
}

// EvaluateEligibility determines v1 Lock/Unlock action eligibility and a safe reason.
func EvaluateEligibility(s VolumeSnapshot, providerAvailable bool) (ActionEligibility, string) {
	if s.IsOSVolume {
		return EligibilityReadOnlyOS, "Operating system volume is read-only"
	}
	if s.DriveType != DriveTypeFixed && s.DriveType != DriveTypeRemovable {
		return EligibilityUnsupportedDriveType, "Only fixed and removable data volumes are supported"
	}
	if !providerAvailable {
		return EligibilityProviderUnavailable, "BitLocker WMI provider is unavailable"
	}
	if s.ConversionStatus != nil {
		switch *s.ConversionStatus {
		case ConversionEncryptionInProg, ConversionDecryptionInProg,
			ConversionEncryptionPaused, ConversionDecryptionPaused:
			return EligibilityInProgress, "Volume encryption or decryption is in progress or paused"
		case ConversionFullyDecrypted:
			return EligibilityNotEncrypted, "Volume is not encrypted"
		}
	}
	if s.LockStatus != nil && *s.LockStatus == LockStatusLocked {
		return EligibilityEligible, "Locked BitLocker data volume can be unlocked"
	}
	if s.DetectionState == DetectionEncrypted {
		if s.ProtectionStatus != nil && *s.ProtectionStatus == ProtectionOff {
			return EligibilityProtectionSuspended, "BitLocker protection is suspended"
		}
		return EligibilityEligible, "Encrypted data volume is eligible"
	}
	if s.DetectionState == DetectionUnencrypted {
		return EligibilityNotEncrypted, "Volume is not encrypted"
	}
	return EligibilityUnknown, "BitLocker state is unknown"
}
