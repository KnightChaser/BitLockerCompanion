# Security & Offline Hardening — BitLocker Companion

## 1. Threat Model & Boundaries
BitLocker Companion is a local, offline-only Windows 11 x64 GUI wrapper around native `Win32_EncryptableVolume` WMI interfaces. It is designed to prevent accidental destructive operations, credential leakage, incorrect state reporting, untrusted web content in an elevated GUI, and unwanted network traffic. It is not a defense against a compromised Windows kernel, malicious local administrator, or keylogger.

## 2. Bridge & WMI Allowlist
- **Wails v3 Bindings (`internal/app/service.go`):** Audited by `TestAppServiceMethodAllowlist` to expose only: `ListVolumes`, `RefreshVolumes`, `LockVolume`, `UnlockWithPassphrase`, `UnlockWithRecoveryPassword`, `GetPreferences`, `SetPreferences`.
- **WMI Methods (`internal/wmi/adapter.go`):**
  - Read-only getters: `GetLockStatus`, `GetProtectionStatus`, `GetEncryptionMethod`, `GetConversionStatus`, `IsAutoUnlockEnabled`.
  - Allowlisted mutations: `Lock` (`ForceDismount=false` hardcoded), `UnlockWithPassphrase`, `UnlockWithNumericalPassword`.
  - Local machine only (`"."`); no remote WMI, no shell execution fallback (`TestWMIPackageHasNoShellFallback`).
- **OS Volume & State Safeguards (`internal/volume/service.go`):**
  - Running OS volume is detected via `Win32_OperatingSystem.SystemDrive` (fallback `SystemDrive` env var) and enforced read-only.
  - Pre-operation re-enumeration, per-volume in-flight suppression, and post-operation state verification.

## 3. WebView2 & Content Security Policy
- **CSP (`frontend/index.html`):** `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'`.
- **Window Hardening (`main.go`):** `DevToolsEnabled: false`, `DefaultContextMenuDisabled: true`, `EnableFileDrop: false`, `AllowSimpleEventEmit: false`.
- **Zero External Assets:** `TestFrontendHasNoExternalURLs` verifies no `http://` or `https://` references in `frontend/src/`.

## 4. Credential Handling & Memory Limits
- Passphrases and recovery passwords are never persisted, logged, or echoed in error messages.
- `UnlockDialog` uses `type="password"`, `autoComplete="off"`, `spellCheck={false}`, and clears React state on submit, cancel, close, or volume removal.
- **Managed Runtime Limitation:** Neither Go, JavaScript, nor WebView2 guarantees immediate physical memory zeroization of strings after garbage collection.

## 5. Offline & Live Verification Status
- **Automated Audits & Unit Tests:** Passing (`go test -v ./...`, `npm test`, `npm run build`, `go build -tags production`).
- **Pending Human Verification (Required Before Release):**
  1. Disconnected-network functional test of `BitLockerCompanion.exe`.
  2. Windows packet capture / network monitoring of the process tree (host + WebView2 child processes) to confirm zero observed network traffic.
  3. Live Lock/Unlock verification on a human-authorized, pre-encrypted disposable VHDX.
