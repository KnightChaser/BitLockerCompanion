//go:build windows

package diagnostics

import (
	"strings"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
	"golang.org/x/sys/windows"
)

// VolumeAliases holds normalized path prefixes for a local drive-letter volume.
type VolumeAliases struct {
	DriveRoot      string // e.g. "D:\"
	NTDevicePath   string // e.g. "\Device\HarddiskVolume3"
	VolumeGUIDPath string // e.g. "\\?\Volume{...}\"
}

// ResolveVolumeAliases resolves the NT device path and volume GUID path for a drive letter.
func ResolveVolumeAliases(driveLetter string) (VolumeAliases, error) {
	norm := volume.NormalizeDriveLetter(driveLetter)
	aliases := VolumeAliases{
		DriveRoot: norm + `\`,
	}

	devPtr, err := windows.UTF16PtrFromString(norm)
	if err == nil {
		var buf [windows.MAX_PATH]uint16
		n, qerr := windows.QueryDosDevice(devPtr, &buf[0], uint32(len(buf)))
		if qerr == nil && n > 0 {
			aliases.NTDevicePath = strings.TrimRight(windows.UTF16ToString(buf[:n]), "\x00")
		}
	}

	mpPtr, err := windows.UTF16PtrFromString(aliases.DriveRoot)
	if err == nil {
		var gbuf [windows.MAX_PATH]uint16
		if gerr := windows.GetVolumeNameForVolumeMountPoint(mpPtr, &gbuf[0], uint32(len(gbuf))); gerr == nil {
			aliases.VolumeGUIDPath = windows.UTF16ToString(gbuf[:])
		}
	}

	return aliases, nil
}

// PathBelongsToVolume checks whether path belongs to aliases using case-insensitive,
// boundary-safe prefix matching (e.g. \Device\HarddiskVolume1 never matches \Device\HarddiskVolume10).
func PathBelongsToVolume(path string, aliases VolumeAliases) bool {
	if path == "" {
		return false
	}
	p := strings.TrimPrefix(path, `\\?\`)
	pUpper := strings.ToUpper(p)

	if aliases.DriveRoot != "" {
		rootUpper := strings.ToUpper(aliases.DriveRoot) // e.g. "D:\"
		if pUpper == strings.TrimSuffix(rootUpper, `\`) || strings.HasPrefix(pUpper, rootUpper) {
			return true
		}
	}

	if aliases.NTDevicePath != "" {
		ntUpper := strings.ToUpper(strings.TrimRight(aliases.NTDevicePath, `\`))
		origUpper := strings.ToUpper(path)
		if origUpper == ntUpper || strings.HasPrefix(origUpper, ntUpper+`\`) {
			return true
		}
	}

	if aliases.VolumeGUIDPath != "" {
		guidUpper := strings.ToUpper(aliases.VolumeGUIDPath)
		origUpper := strings.ToUpper(path)
		if origUpper == strings.TrimSuffix(guidUpper, `\`) || strings.HasPrefix(origUpper, guidUpper) {
			return true
		}
	}

	return false
}
