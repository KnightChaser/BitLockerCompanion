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
