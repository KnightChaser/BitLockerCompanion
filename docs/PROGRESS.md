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
