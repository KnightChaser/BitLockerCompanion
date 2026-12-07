# BitLocker Companion

Windows provides a built-in GUI for unlocking BitLocker drives, but it does not offer a built-in graphical way to **manually lock** an unlocked BitLocker data volume without dropping to an elevated command prompt (`manage-bde -lock`). **BitLocker Companion** is a lightweight, offline-only Windows 11 x64 desktop utility built to fill that gap using native Windows WMI (`Win32_EncryptableVolume`).

![Main Window](docs/images/main-window.jpg)

## Capabilities
- **Read-Only Volume Inspection & Unlock:** Enumerates local drive-letter volumes, enforces OS-volume read-only protection, and unlocks eligible volumes via passphrase or 48-digit recovery password.
- **Safe Lock Workflow:** Always attempts normal lock (`ForceDismount=false`) first, followed by bounded `GetLockStatus()` verification.
- **Volume Lock Diagnostics:** On lock failure, runs an isolated headless native handle scanner (`--diag-scan`, `NtQuerySystemInformation(SystemExtendedHandleInformation)` + `GetFinalPathNameByHandleW`) with automatic fallback to a documented baseline scanner, reporting observed file/directory handles, PIDs, and coverage status.

![Lock Diagnostics](docs/images/lock-diagnostics.jpg)

- **Graceful App Closure:** Allows selecting eligible interactive GUI applications and requesting normal `WM_CLOSE` closure after `PID + CreationTime` revalidation (headless/CLI processes are marked manual closure required; never uses `TerminateProcess` or `RmShutdown`).
- **Explicit One-Shot Force Lock:** Provides a separately confirmed, one-shot `ForceDismount=true` option after a failed normal lock on eligible data volumes.
- **Native System Tray & Customization:** Quick-access tray menu (`Open BitLocker Companion`, per-drive `Lock` / `Unlock`, `Refresh`, `Exit`), system/light/dark theme, dynamic system font selection (`Consolas` default), and opt-in `Start with Windows` (`HKCU\...\Run`).

![System Tray](docs/images/system-tray.jpg)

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

## Usage & Limitations
- **Read-Only OS Volume:** The running OS volume is always read-only.
- **No Destructive/Policy Actions:** Does not create, encrypt, decrypt, format, or alter key protectors or Group Policy.
- **Offline-Only:** Zero application-initiated network traffic; see [docs/SECURITY.md](docs/SECURITY.md) for CSP, WebView2 hardening, and verification notes.
