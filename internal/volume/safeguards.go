package volume

import (
	"fmt"
	"strings"
)

// ValidateAndNormalizeRecoveryPassword validates that input consists of 8 groups of 6 ASCII digits
// (optionally separated by spaces or hyphens) and normalizes it to XXXXXX-XXXXXX-XXXXXX-XXXXXX-XXXXXX-XXXXXX-XXXXXX-XXXXXX.
func ValidateAndNormalizeRecoveryPassword(input string) (string, bool) {
	var digits strings.Builder
	digits.Grow(48)
	for i := 0; i < len(input); i++ {
		c := input[i]
		if c >= '0' && c <= '9' {
			digits.WriteByte(c)
		} else if c == '-' || c == ' ' {
			continue
		} else {
			return "", false
		}
	}
	s := digits.String()
	if len(s) != 48 {
		return "", false
	}
	var groups [8]string
	for i := 0; i < 8; i++ {
		groups[i] = s[i*6 : (i+1)*6]
	}
	return strings.Join(groups[:], "-"), true
}

// MapWMIReturnCode maps documented BitLocker WMI ReturnValue codes to ResultCategory
// and a safe, non-secret user-facing message. Unknown codes are preserved as ResultOtherError.
func MapWMIReturnCode(code uint32) (ResultCategory, string) {
	switch code {
	case 0:
		return ResultSuccess, "Operation completed"
	case 0x8031003A, 0x80070020: // FVE_E_VOLUME_BUSY / ERROR_SHARING_VIOLATION
		return ResultVolumeBusy, "Volume is busy; close open files or applications and try again"
	case 0x80310035, 0x80310052, 0x80310000: // FVE_E_FAILED_AUTHENTICATION / invalid passphrase / protector
		return ResultInvalidCredential, "Authentication failed; verify the credential and try again"
	case 0x80310033, 0x80310034: // FVE_E_NO_PROTECTORS_TO_LOCK / unsupported protector
		return ResultUnsupportedProtector, "No compatible key protector is available for this operation"
	case 0x80070005: // E_ACCESSDENIED (often returned by Lock when files are open and ForceDismount=false)
		return ResultVolumeBusy, "Cannot lock volume (0x80070005): close open files or applications using this drive and try again, or verify administrator privileges"
	case 0x80041003: // WBEM_E_ACCESS_DENIED
		return ResultAccessDenied, "Access denied; administrator privileges are required"
	case 0x80310008: // FVE_E_NOT_ACTIVATED
		return ResultNotEligible, "BitLocker is not active on this volume"
	default:
		return ResultOtherError, fmt.Sprintf("Operation failed with code 0x%08X", code)
	}
}

// NormalizeSignedHRESULT converts a signed 32-bit HRESULT (e.g. -2147024891) to unsigned uint32.
func NormalizeSignedHRESULT(signed int32) uint32 {
	return uint32(signed)
}

// FormatHRESULT formats an unsigned 32-bit HRESULT/WMI return code as 0xXXXXXXXX.
func FormatHRESULT(code uint32) string {
	return fmt.Sprintf("0x%08X", code)
}
