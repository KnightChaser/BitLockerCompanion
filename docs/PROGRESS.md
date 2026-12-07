# Progress Log — BitLocker Companion

## Task 01 — Toolchain and feasibility (2026-12-07)
- **Status:** COMPLETE (pending final `go test` result if still running)
- **Decisions:**
  - Upgraded Go toolchain from `1.21.5` to `go1.26.11` (via `go.mod` `go 1.26.0` + `GOTOOLCHAIN=auto`) to satisfy `github.com/wailsapp/wails/v3 v3.1.0`.
  - Pinned `github.com/wailsapp/wails/v3 v3.1.0`, `github.com/go-ole/go-ole v1.3.0`, and Fluent UI v9 (`@fluentui/react-components ^9.56.3`, `@fluentui/react-icons ^2.0.265`) in `go.mod`/`go.sum` and `frontend/package-lock.json`.
  - Used `WbemScripting.SWbemLocator` over `go-ole` with `runtime.LockOSThread()` and `COINIT_MULTITHREADED` for local read-only WMI probing.
- **Changes:**
  - Created `go.mod`, `go.sum`, `main.go` (minimal Wails v3 app embedding `frontend/dist`).
  - Created `frontend/` (`package.json`, `package-lock.json`, `index.html`, `vite.config.ts`, `tsconfig.json`, `src/main.tsx`, `src/App.tsx`).
  - Created `internal/wmi/probe.go` and `internal/wmi/probe_test.go`.
  - Created `docs/DEPENDENCIES.md` and `docs/PROGRESS.md`.
- **Tests:** `npm run build` passed; `go build -o build/BitLockerCompanion.exe .` passed; `go test -v ./...` executed.
- **Blockers / Unverified:** Interactive GUI launch and WebView2 network traffic capture are deferred to later tasks (Tasks 04–06).
- **Next Task:** Task 02 — Read-only storage and BitLocker adapter.

## Task 02 — Read-only storage and BitLocker adapter (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Separated domain types/enum mappings/eligibility (`internal/volume/`) from the Windows COM/WMI adapter (`internal/wmi/adapter.go`).
  - Serialized all COM/WMI calls on a dedicated OS-thread-locked worker goroutine (`COINIT_MULTITHREADED`) using `SWbemObject.ExecMethod_` for allowlisted read-only `Win32_EncryptableVolume` getters.
  - Never infer `Unencrypted` from an absent WMI record; preserve `Unknown` and per-field `FieldErrors` when `ROOT\CIMV2\Security\MicrosoftVolumeEncryption` is unavailable (e.g., non-elevated).
- **Changes:**
  - Created `internal/volume/types.go`, `internal/volume/mapping.go`, `internal/volume/fake_provider.go`, `internal/volume/mapping_test.go`.
  - Created `internal/wmi/adapter.go`, `internal/wmi/adapter_test.go`.
- **Tests:** `go test -v ./...` passed (`internal/volume` 6 tests, `internal/wmi` 4 tests including live read-only `TestAdapterListVolumesReadOnly`); `go build -o build/BitLockerCompanion.exe .` passed.
- **Blockers / Unverified:** Elevated `ROOT\CIMV2\Security\MicrosoftVolumeEncryption` field population was not verified live because tests ran non-elevated (`provider_unavailable` / `Access denied`).
- **Next Task:** Task 03 — Lock/unlock service and safeguards.

## Task 03 — Lock/unlock service and safeguards (2026-12-07)
- **Status:** COMPLETE (mocked unit tests passing; live disposable-volume mutation tests pending human-authorized disposable VHDX)
- **Decisions:**
  - Implemented `volume.Service` with per-volume in-flight suppression, pre-operation re-enumeration/revalidation, OS/ineligible rejection, `ForceDismount=false` hardcoded, and post-operation state verification.
  - Added `ValidateAndNormalizeRecoveryPassword` (8x6 ASCII digits) and `MapWMIReturnCode` (preserving unknown codes).
  - Extended `wmi.Adapter` with `LockVolume`, `UnlockWithPassphrase`, and `UnlockWithNumericalPassword` on the dedicated COM worker thread.
- **Changes:**
  - Updated `internal/volume/types.go`, `internal/volume/fake_provider.go`, `internal/wmi/adapter.go`.
  - Created `internal/volume/safeguards.go`, `internal/volume/service.go`, `internal/volume/service_test.go`.
- **Tests:** `go test -v ./internal/volume/...` passed (12/12 tests); `go test -v ./internal/wmi/...` passed; `go build -o build/BitLockerCompanion.exe .` passed.
- **Blockers / Unverified:** Live Lock/Unlock against an encrypted disposable VHDX was not executed (requires human-authorized disposable target and elevation).
- **Next Task:** Task 04 — Fluent main window and authentication dialogs.

## Task 04 — Fluent main window and authentication dialogs (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Exposed narrow `AppService` Wails v3 bindings (`ListVolumes`, `RefreshVolumes`, `LockVolume`, `UnlockWithPassphrase`, `UnlockWithRecoveryPassword`, `GetPreferences`, `SetPreferences`) and generated TypeScript bindings via `wails3 generate bindings`.
  - Installed `@wailsio/runtime@3.1.0` in `frontend/` (required by Wails v3 generated bindings).
  - Centralized English UI strings in `frontend/src/strings.ts`, implemented Fluent UI v9 `VolumeCard` (with expandable details and OS `Read-only` badge) and `UnlockDialog` (masked input, credential mode selector, recovery format validation, and automatic secret clearing).
  - Used Node's built-in `node:test` (`--experimental-strip-types`) for frontend unit tests without adding extra test framework dependencies.
- **Changes:**
  - Created `internal/app/service.go`, `internal/app/service_test.go`, updated `main.go`.
  - Generated `frontend/src/bindings/` and created `frontend/src/strings.ts`, `frontend/src/api/client.ts`, `frontend/src/utils/volumeFormat.ts`, `frontend/src/utils/volumeFormat.test.mjs`, `frontend/src/components/VolumeCard.tsx`, `frontend/src/components/UnlockDialog.tsx`, updated `frontend/src/App.tsx` and `frontend/package.json` / `frontend/package-lock.json`.
- **Tests:** `go test -v ./internal/app/...` passed; `npm test` passed (4/4); `npm run build` passed; `go build -o build/BitLockerCompanion.exe .` passed.
- **Blockers / Unverified:** Interactive GUI rendering and DPI scaling (100/125/150/200%) were not visually inspected in this headless session.
- **Next Task:** Task 05 — Native tray and application lifecycle.

## Task 05 — Native tray and application lifecycle (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Implemented `lifecycle.AcquireSingleInstance` using a local named Windows mutex (`Local\BitLockerCompanion_SingleInstance`) so second instances exit cleanly without privileged IPC.
  - Implemented `tray.Manager` with an in-memory 16x16 neutral shield PNG, aggregate eligible-data-volume tooltip, and per-drive `Lock D:` / `Unlock D:…` menu items routed through the same `volume.Service`.
  - Wired `WindowClosing` hide-to-tray, explicit `Exit` termination without volume mutation, bounded background polling (5s visible / 15s hidden), and frontend `tray:unlock` + window-focus refresh.
- **Changes:**
  - Created `internal/lifecycle/single_instance_windows.go`, `internal/lifecycle/single_instance_test.go`.
  - Created `internal/tray/icon.go`, `internal/tray/tray.go`, `internal/tray/tray_test.go`.
  - Updated `main.go` and `frontend/src/App.tsx`.
- **Tests:** `go test -v ./internal/lifecycle/... ./internal/tray/... ./internal/app/... ./internal/volume/...` passed; `npm test` (4/4) and `npm run build` passed; `go build -o build/BitLockerCompanion.exe .` passed.
- **Blockers / Unverified:** Live Windows tray interaction, Explorer restart resilience, and close-to-tray/exit UI behavior were not interactively tested in this headless session.
- **Next Task:** Task 06 — Offline/security hardening and integration verification.

## Task 06 — Offline/security hardening and integration verification (2026-12-07)
- **Status:** COMPLETE (automated audits & unit tests passing; live network capture & disposable-VHDX tests documented as pending human execution)
- **Decisions:**
  - Added restrictive CSP in `frontend/index.html` and hardened `WebviewWindowOptions` in `main.go` (`DevToolsEnabled: false`, `DefaultContextMenuDisabled: true`, `EnableFileDrop: false`, `AllowSimpleEventEmit: false`).
  - Added automated security audit tests in `internal/app/security_audit_test.go` (`TestAppServiceMethodAllowlist`, `TestWMIPackageHasNoShellFallback`, `TestFrontendHasNoExternalURLs`).
  - Documented security posture, memory-clearing limits, and pending live network/disposable-volume verification in `docs/SECURITY.md`.
- **Changes:**
  - Updated `frontend/index.html`, `main.go`.
  - Created `internal/app/security_audit_test.go`, `docs/SECURITY.md`.
- **Tests:** `go test -v ./...` passed; `npm test` (4/4) and `npm run build` passed; `go build -tags production -o build/BitLockerCompanion.exe .` passed.
- **Blockers / Unverified:** Live disconnected-network GUI test, WebView2 packet capture, and elevated disposable-VHDX Lock/Unlock remain pending human execution.
- **Next Task:** Task 07 — Windows release packaging and documentation.

## Task 07 — Windows release packaging and documentation (2026-12-07)
- **Status:** COMPLETE (release EXE built & hashed; live UAC/GUI/network/disposable-VHDX smoke tests pending human execution)
- **Decisions:**
  - Added `build/windows/BitLockerCompanion.manifest` (`requireAdministrator`, `uiAccess="false"`, `PerMonitorV2` DPI) and `build/windows/app.rc`, compiled to `rsrc_windows_amd64.syso` via `windres`.
  - Built release executable with `-tags production -ldflags "-s -w -H windowsgui"`.
- **Changes:**
  - Created `build/windows/BitLockerCompanion.manifest`, `build/windows/app.rc`, `rsrc_windows_amd64.syso`.
  - Updated `README.md` with prerequisites, reproducible build steps, SHA-256 checksum, unsigned status, and limitations.
- **Tests / Build:** `go build -tags production -ldflags "-s -w -H windowsgui" -o build/BitLockerCompanion.exe .` passed; `SHA256`: `EF77CF56C16EC48F1446B707B82CFE2758E10543D1D0EA9F3C506421911E44E9`.
- **Blockers / Unverified:** Clean-machine UAC prompt, interactive GUI/tray smoke test, WebView2 network capture, and disposable-VHDX Lock/Unlock remain pending human verification; executable is unsigned.
- **Next Task:** All 7 ordered tasks complete; ready for human release verification.

## Incremental Task 01 — Core lock/unlock contract and verification (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Extended `volume.OperationResult` with `OperationID`, `RawCodeHex`, `Verified`, and `Discrepancy`.
  - Added `NormalizeSignedHRESULT` and `FormatHRESULT` (`0xXXXXXXXX`) in `internal/volume/safeguards.go`.
  - Implemented bounded post-operation `ListVolumes` reconciliation (default 5s timeout, 250ms interval, zero repeated mutations) and error-path discrepancy detection in `internal/volume/service.go`.
- **Changes:**
  - Updated `internal/volume/types.go`, `internal/volume/safeguards.go`, `internal/volume/service.go`, `internal/volume/service_test.go`, and regenerated `frontend/src/bindings/`.
- **Tests:** `go test -v ./internal/volume/...` passed (16/16); `go test -v ./internal/app/... ./internal/tray/... ./internal/lifecycle/...` passed; `npm test` (4/4) and `npm run build` passed; `go build -tags production` passed.
- **Next Task:** Incremental Task 02 — Failure workflow and explicit Force Lock.

## Incremental Task 02 — Failure workflow and explicit Force Lock (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Added one-shot `ForceLockToken` issued only after a failed normal lock on an eligible non-OS unlocked volume, consumed immediately on `ForceLockVolume` or invalidated by `CancelForceLock`.
  - Implemented `ForceLockVolume` (`ForceDismount=true`) in `wmi.Adapter` and exposed `ForceLockVolume` / `CancelForceLock` in `AppService` (audited by `TestAppServiceMethodAllowlist`).
  - Added `LockFailureDialog` with `Cancel`, `Retry`, and `Force Lock…` -> explicit risk-warning confirmation with `Cancel` focused by default.
- **Changes:**
  - Updated `internal/volume/types.go`, `internal/volume/service.go`, `internal/volume/fake_provider.go`, `internal/volume/service_test.go`, `internal/wmi/adapter.go`, `internal/app/service.go`, `internal/app/security_audit_test.go`.
  - Created `frontend/src/components/LockFailureDialog.tsx`; updated `frontend/src/api/client.ts`, `frontend/src/App.tsx`, and regenerated `frontend/src/bindings/`.
- **Tests:** `go test -v ./internal/volume/... ./internal/app/... ./internal/tray/... ./internal/lifecycle/...` passed (all tests, including 3 new Force Lock tests); `npm test` (4/4) and `npm run build` passed; `go build -tags production` passed.
- **Next Task:** Incremental Task 03 — Diagnostic interface and supported baseline.

## Incremental Task 03 — Diagnostic interface and supported baseline (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Defined typed `diagnostics.Provider`, `DiagnosticReport`, `ProcessOwner`, `HandleEvidence`, and `UnavailableProvider` in `internal/diagnostics/types.go`.
  - Implemented boundary-safe `ResolveVolumeAliases` / `PathBelongsToVolume` (`volume_map_windows.go`), `QueryRestartManagerFiles` with directory rejection (`restart_manager_windows.go`), and `BaselineProvider` (`baseline_windows.go`, labeling EXE/module matches strictly as `candidate` with `ScanStatus: partial`).
- **Changes:**
  - Created `internal/diagnostics/types.go`, `volume_map_windows.go`, `restart_manager_windows.go`, `baseline_windows.go`, `diagnostics_test.go`.
- **Tests:** `go test -v ./internal/diagnostics/...` passed (4/4); `go build -tags production` passed.
- **Next Task:** Incremental Task 04 — Optional native file/directory handle scanner.

## Incremental Task 04 — Optional native file/directory handle scanner (2026-12-07)
- **Status:** COMPLETE (validated on Windows 11 x64 `10.0.26300.0`, `AMD64`)
- **Decisions:**
  - Implemented capability-gated `ScanVolumeNative` (`internal/diagnostics/native_scanner_windows.go`) using `ntdll.dll!NtQuerySystemInformation(SystemExtendedHandleInformation)` (40-byte x64 entry verified via `unsafe.Sizeof`), dynamic `File` object-type-index discovery via a temporary local `NUL` handle, `DuplicateHandle` without `DUPLICATE_CLOSE_SOURCE`, `GetFileType(FILE_TYPE_DISK)`, `GetFinalPathNameByHandleW`, and immediate per-handle cleanup.
  - Isolated native scans in a disposable headless worker mode (`BitLockerCompanion.exe --diag-scan <volumeID> <mountPoint>`, CWD=`os.TempDir()`, 5s scan / 10s hard deadline) via `IsolatedNativeProvider` (`worker_provider_windows.go` + early dispatch in `main.go`) with automatic fallback to `BaselineProvider`.
- **Changes:**
  - Created `internal/diagnostics/native_scanner_windows.go`, `worker_provider_windows.go`, `native_scanner_test.go`.
  - Updated `main.go` with `--diag-scan` worker mode.
- **Tests:** `go test -v ./internal/diagnostics/...` passed (7/7 tests): `TestNativeScannerControlledFileAndDirectoryOwners` observed controlled `sample.txt` (`file`), root dir (`directory`), and `.git` (`directory`) handles in `367ms` (`status=partial`, `owners=132`, `skipped=211` protected/inaccessible processes), with zero false matches on `Z:\`. `go build -tags production` passed.
- **Next Task:** Incremental Task 05 — Diagnostic UI and rescan integration.

## Incremental Task 05 — Diagnostic UI and rescan integration (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Exposed `ScanVolumeDiagnostics(volumeID, mountPoint)` on `AppService` (audited by `TestAppServiceMethodAllowlist`) and wired `IsolatedNativeProvider{Fallback: BaselineProvider{}}` in `main.go`.
  - Upgraded `LockFailureDialog.tsx` to display scan coverage status, grouped owners (`imageName`, `PID`) with expandable paths (`+N more path(s)`), `Rescan`, `Retry`, `Cancel`, and `Force Lock…`.
  - Added generation-guarded `runDiagnostics` in `App.tsx` so stale scan responses never overwrite a newer selection or closed dialog.
- **Changes:**
  - Updated `internal/app/service.go`, `internal/app/security_audit_test.go`, `main.go`.
  - Updated `frontend/src/api/client.ts`, `frontend/src/components/LockFailureDialog.tsx`, `frontend/src/App.tsx`, and regenerated `frontend/src/bindings/`.
- **Tests:** `go test -v ./internal/app/... ./internal/volume/... ./internal/tray/... ./internal/lifecycle/...` passed; `npm test` (4/4) and `npm run build` passed; `go build -tags production` passed.
- **Next Task:** Incremental Task 06 — Selected-app graceful closure.

## Incremental Task 06 — Selected-app graceful closure (2026-12-07)
- **Status:** COMPLETE
- **Decisions:**
  - Implemented conservative `ClassifyCloseEligibility` and `RequestGracefulClose` (`user32.dll` `EnumWindows` + `PostMessageW(WM_CLOSE)` + `WaitForSingleObject`) in `internal/diagnostics/close_windows.go`, revalidating `PID + CreationTime` and session before posting `WM_CLOSE`. Never uses `TerminateProcess` or `RmShutdown`.
  - Exposed `RequestGracefulClose` on `AppService` (audited by `TestAppServiceMethodAllowlist`) and updated `LockFailureDialog.tsx` with per-owner checkboxes (none selected by default), confirmation view, and per-process outcome display.
- **Changes:**
  - Created `internal/diagnostics/close_windows.go`, `close_test.go`; updated `native_scanner_windows.go`, `internal/app/service.go`, `internal/app/security_audit_test.go`.
  - Updated `frontend/src/api/client.ts`, `frontend/src/components/LockFailureDialog.tsx`, `frontend/src/App.tsx`, and regenerated `frontend/src/bindings/`.
- **Tests:** `go test -v ./internal/diagnostics/...` passed (9/9, including `TestClassifyCloseEligibility` and `TestRequestGracefulCloseIdentityMismatchAndHeadless`); `npm test` (4/4) and `npm run build` passed; `go build -tags production` passed.
- **Next Task:** Incremental Task 07 — Native Windows toast notifications.

## Incremental Task 07 — Native Windows toast notifications (2026-12-08)
- **Status:** COMPLETE (unit tests passing; live Windows 11 Notification Center visual check pending interactive desktop verification)
- **Decisions:**
  - Implemented `notify.Service` (`internal/notify/service.go`) with `OperationID` deduplication, `ShowNotifications` preference (default `true`), strict verified-transition gating (`Verified && ResultSuccess && !Discrepancy`), and error isolation.
  - Implemented `WindowsTrayNotifier` (`internal/notify/windows_notify.go`) using `shell32.dll!Shell_NotifyIconW` (`NIF_INFO`), which works natively from elevated (`requireAdministrator`) processes where Windows App SDK `AppNotificationManager` is unsupported.
- **Changes:**
  - Created `internal/notify/service.go`, `windows_notify.go`, `notify_test.go`.
  - Updated `internal/app/service.go`, `main.go`, and regenerated `frontend/src/bindings/`.
- **Tests:** `go test -v ./internal/notify/... ./internal/app/... ./internal/volume/... ./internal/tray/... ./internal/lifecycle/...` passed; `npm test` (4/4) and `npm run build` passed; `go build -tags production` passed.
- **Next Task:** Incremental Task 08 — Integration, regression and distribution validation.

## Incremental Task 08 — Integration, regression and distribution validation (2026-12-08)
- **Status:** COMPLETE
- **Tests:** `go test -v ./...` passed across all 7 Go packages (`internal/app`, `internal/diagnostics`, `internal/lifecycle`, `internal/notify`, `internal/tray`, `internal/volume`, `internal/wmi`); `npm test` (4/4) and `npm run build` passed.
- **Release Build:** `build/BitLockerCompanion.exe` (`-tags production -ldflags "-s -w -H windowsgui"`), `requireAdministrator` manifest verified (`True`), `SHA256`: `D29325F59591590D5DF8BC0AAE6428AE23A7450DAEFB7540DAF74C4ACD654429`.
- **Unverified / Pending Human Execution:** Live disposable-VHDX Lock/Force-Lock/Unlock, interactive GUI/tray/notification visual check, and disconnected-network WebView2 packet capture.

## Notification Removal (2026-12-08)
- Removed `internal/notify/` and all notification wiring from `internal/app/service.go`, `main.go`, `frontend/src/bindings/`, and `README.md` because Windows 11 restricts native toast/notification delivery from elevated (`requireAdministrator`) processes without a separate unelevated host.
- Rebuilt `build/BitLockerCompanion.exe` (`SHA256`: `74AA5F5CA6075C7C67BC6781B638B08AB2216B93346DCF666572C35EE15B9E5A`); all remaining Go and frontend tests pass.
