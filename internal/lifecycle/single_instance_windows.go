//go:build windows

package lifecycle

import (
	"errors"

	"golang.org/x/sys/windows"
)

// AcquireSingleInstance creates or opens a local named mutex.
// If another instance already holds it, alreadyRunning is true.
func AcquireSingleInstance(name string) (release func(), alreadyRunning bool, err error) {
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, false, err
	}
	handle, err := windows.CreateMutex(nil, false, ptr)
	if handle == 0 {
		return nil, false, err
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(handle)
		return nil, true, nil
	}
	return func() {
		_ = windows.CloseHandle(handle)
	}, false, nil
}
