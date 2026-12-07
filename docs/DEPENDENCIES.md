# Dependencies & Toolchain (Task 01)

## Pinned Toolchain & Libraries

| Component | Version | Notes |
|---|---|---|
| **OS / Target** | Windows 11 x64 (`AMD64`) | |
| **Go** | `go1.26.11` (auto-upgraded from local `1.21.5` via `go.mod` / `wails3` requirement `>= 1.26.0`) | `go.mod` specifies `go 1.26.0` |
| **Wails v3 CLI & Module** | `github.com/wailsapp/wails/v3 v3.1.0` | Installed via `go install github.com/wailsapp/wails/v3/cmd/wails3@latest` |
| **COM / WMI Binding** | `github.com/go-ole/go-ole v1.3.0` | Local COM/WMI (`WbemScripting.SWbemLocator`) |
| **Node.js / npm** | `v22.16.0` / `10.9.2` | |
| **React / React DOM** | `^18.3.1` (locked in `frontend/package-lock.json`) | |
| **Fluent UI React v9** | `@fluentui/react-components ^9.56.3`, `@fluentui/react-icons ^2.0.265` | Local bundle, no external fonts or CDNs |
| **Vite / TypeScript** | `vite ^5.4.11` (`5.4.21`), `typescript ^5.6.3` | |
| **WebView2 Runtime** | Installed (`158.0.4370.61`) | Prerequisite on target Windows 11 x64 |

## Build & Test Commands

```powershell
# Frontend build (outputs to frontend/dist/)
Set-Location frontend
npm ci
npm run build
Set-Location ..

# Go unit & read-only WMI probe tests
go test -v ./...

# Windows x64 GUI executable (embeds frontend/dist)
go build -o build/BitLockerCompanion.exe .
```

### Offline Build Workflow & Limitations
- Once `go.mod`/`go.sum` and `frontend/package-lock.json` are provisioned (Go module cache + `frontend/node_modules`), `npm run build`, `go test ./...`, and `go build` run completely offline.
- Target machines must have the Microsoft Edge WebView2 Runtime installed; the application does not download or bootstrap WebView2 at runtime.

## Feasibility & Risk Notes

1. **COM/WMI (`go-ole`):**
   - `COMProber` locks the OS thread (`runtime.LockOSThread()`), initializes COM (`ole.COINIT_MULTITHREADED`), connects to local `.` `ROOT\CIMV2` via `WbemScripting.SWbemLocator`, and releases all `IUnknown`/`IDispatch`/`VARIANT` resources.
   - `ROOT\CIMV2\Security\MicrosoftVolumeEncryption` typically requires administrator privileges; non-elevated probes record access-denied gracefully without crashing.
2. **UAC (`requireAdministrator`):**
   - Production builds (Task 07) will embed a Windows application manifest with `requestedExecutionLevel=requireAdministrator` and `uiAccess=false`. No UAC bypass is used.
3. **System Tray:**
   - Wails v3 includes native Windows system tray support; integration and Explorer-restart resilience will be implemented and tested in Task 05.
4. **WebView2 & Offline Verification:**
   - The minimal frontend uses only local system fonts (`Segoe UI Variable`, `Segoe UI`) and bundled assets. Zero-network-traffic verification (including WebView2 child processes) is deferred to Task 06.
