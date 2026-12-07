# BitLocker Companion (v1.0.0)

An offline-only Windows 11 x64 desktop utility for discovering, inspecting, locking, and unlocking existing BitLocker-protected data volumes using native Windows WMI (`Win32_EncryptableVolume`).

## Capabilities
- **Read-Only Volume Inspection & Unlock:** Enumerates local drive-letter volumes, enforces OS-volume read-only protection, and unlocks eligible volumes via passphrase or 48-digit recovery password.
- **Safe Lock Workflow:** Always attempts normal lock (`ForceDismount=false`) first, followed by bounded `GetLockStatus()` verification.
- **Volume Lock Diagnostics:** On lock failure, runs an isolated headless native handle scanner (`--diag-scan`, `NtQuerySystemInformation(SystemExtendedHandleInformation)` + `GetFinalPathNameByHandleW`) with automatic fallback to a documented baseline scanner, reporting observed file/directory handles, PIDs, and coverage status.
- **Graceful App Closure:** Allows selecting eligible interactive GUI applications and requesting normal `WM_CLOSE` closure after `PID + CreationTime` revalidation (headless/CLI processes are marked manual closure required; never uses `TerminateProcess` or `RmShutdown`).
- **Explicit One-Shot Force Lock:** Provides a separately confirmed, one-shot `ForceDismount=true` option after a failed normal lock on eligible data volumes.
- **Windows Transition Notifications:** Emits deduplicated, credential-free Windows Notification Center notifications (`Shell_NotifyIconW` `NIF_INFO`) on verified lock/unlock transitions.

## Prerequisites
- **OS:** Windows 11 x64
- **Runtime:** Microsoft Edge WebView2 Runtime (installed on the target machine; not downloaded at runtime)
- **Privileges:** Administrator (`requireAdministrator` UAC manifest embedded; no UAC bypass)

## Pinned Dependencies
- **Go:** `go1.26.11` (`github.com/wailsapp/wails/v3 v3.1.0`, `github.com/go-ole/go-ole v1.3.0`, `golang.org/x/sys`)
- **Frontend:** React `^18.3.1`, Fluent UI React v9 (`@fluentui/react-components ^9.56.3`, `@fluentui/react-icons ^2.0.265`), `@wailsio/runtime@3.1.0`, Vite `^5.4.11`, TypeScript `^5.6.3`
- See [docs/DEPENDENCIES.md](docs/DEPENDENCIES.md) for full details.

## Reproducible Build & Test Instructions
```powershell
# 1. Build frontend (offline once node_modules is provisioned)
Set-Location frontend
npm ci
npm test
npm run build
Set-Location ..

# 2. Compile Windows UAC manifest, icon, & version resource (requires windres)
windres -i build/windows/app.rc -o rsrc_windows_amd64.syso -O coff

# 3. Run Go unit, diagnostics, & security audit tests
go test -v ./...

# 4. Build release executable
go build -tags production -ldflags "-s -w -H windowsgui" -o build/BitLockerCompanion.exe .
```

## Release Artifact
- **Executable:** `build/BitLockerCompanion.exe` (unsigned; Windows SmartScreen may display an unrecognized-app warning)
- **SHA-256:** `D29325F59591590D5DF8BC0AAE6428AE23A7450DAEFB7540DAF74C4ACD654429`

## Usage & Limitations
- **Read-Only OS Volume:** The running OS volume is always read-only.
- **No Destructive/Policy Actions:** Does not create, encrypt, decrypt, format, or alter key protectors or Group Policy.
- **Offline-Only:** Zero application-initiated network traffic; see [docs/SECURITY.md](docs/SECURITY.md) for CSP, WebView2 hardening, and pending live network/disposable-volume verification notes.
