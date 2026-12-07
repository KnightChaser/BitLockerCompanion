# BitLocker Companion — Software Requirements Specification

Version 1.0 | 2026-12-07 | Target: Windows 11 x64 | Development: Google Antigravity

## 1. Objective
A lightweight, offline-only desktop utility for discovering, inspecting, locking and unlocking existing BitLocker-protected volumes. The application is a GUI wrapper around native Windows BitLocker WMI interfaces, not an encryption engine or policy editor. Prioritize correctness, minimal scope, maintainability and Windows 11 Fluent aesthetics over feature count.

## 2. Scope
### Required
- Enumerate locally attached drive-letter volumes, including OS, fixed data and removable drives. Refresh on demand and periodically; handle insertion/removal and drive-letter reassignment.
- Identify BitLocker state: encrypted, partially encrypted/converting, unencrypted, or unknown/unavailable. Never infer that an absent WMI record alone means unencrypted.
- Display lock state, protection status, encryption method, conversion state, encryption percentage, volume label, capacity, drive type, auto-unlock state and protector types when obtainable. No protector secret values.
- Lock an eligible existing encrypted data volume, without forced dismount.
- Unlock eligible volumes using their existing passphrase or 48-digit numerical recovery password. No bypass, guessing or automatic authentication.
- Native system tray with quick access, per-volume lock/unlock actions, refresh and exit. Main window hides to tray on close; explicit Exit terminates application without changing volume state.
- System/light/dark themes and accessible Windows 11-inspired interface.
### Explicitly prohibited
Creating, encrypting, decrypting, formatting, deleting or repartitioning volumes; changing encryption algorithms, key protectors, passwords, recovery passwords, auto-unlock, TPM, boot configuration, registry security settings or Group Policy; suspending/resuming protection or conversion; force dismount; credential storage; automated unlock; auto-lock policies; remote WMI; drive repair; telemetry; update checks; cloud services. No OS-volume lock/unlock action. No lock-all feature in v1. No kernel driver, background service or custom cryptography.

## 3. Technology and build constraints
- Go backend; Wails v3 stable desktop framework; React + TypeScript + Vite frontend; Fluent UI React v9 (`@fluentui/react-components` and `@fluentui/react-icons`).
- Native local COM/WMI via `github.com/go-ole/go-ole` or a narrowly scoped compatible binding, verified by Task 01. Do not use subprocesses as a production fallback: no manage-bde, PowerShell, cmd, WMIC or shell execution. CLI tools may be used by the human for independent verification only.
- Pin verified compatible releases in go.mod/go.sum and npm lockfile. Use the Wails v3 template/build system for that release; do not mix v2 API examples. Avoid adding libraries for trivial functionality. No C#, Visual Studio IDE requirement or Electron. Document any necessary Windows SDK/build tools rather than silently installing them.
- Produce a Windows x64 GUI executable with embedded frontend assets and application manifest `requestedExecutionLevel=requireAdministrator`, `uiAccess=false`. The installed WebView2 runtime is a prerequisite; no runtime downloading or bootstrap installer. No claim of a dependency-free executable. Use native title bar initially; no custom Mica implementation required.
- Build dependencies may be fetched during an explicitly approved development step. This exception does not apply to the shipped application. Offline production builds should work after dependencies are provisioned; document the precise process and limitations.

## 4. Architecture
```
React/Fluent UI (embedded assets)
    | typed Wails bindings (narrow allowlist)
Go application service (validation, authorization, state, serialization)
    | VolumeProvider interface
Local Windows COM/WMI adapter
    | ROOT\\CIMV2 and ROOT\\CIMV2\\Security\\MicrosoftVolumeEncryption
Windows storage + BitLocker provider
```
Suggested layout (adapt to generated Wails template): `internal/volume/` domain types and service, `internal/wmi/` Windows adapter, `internal/tray/` tray, `frontend/src/` views and typed client, `tests/` fixtures, `docs/` test and architecture notes. Keep WMI implementation behind an interface; fake provider is for tests/dev only and never shipped as an operational fallback. No generic ExecuteWMI(method,args), shell or arbitrary filesystem bridge exposed to frontend.

## 5. Native API contract
Discover drive letters/type/label/capacity via local storage APIs or `Win32_LogicalDisk` and map to `Win32_EncryptableVolume` using current volume identity. Use provider DeviceID/volume GUID as opaque stable identity, not drive letter alone. Enumerate both sources; exclude network drives, optical media, and mount-point-only volumes from v1 operations. Display inaccessible/unsupported cases honestly. Use local machine only; do not connect to remote namespaces.

Allowlisted BitLocker WMI methods (verify signatures against Microsoft documentation):

| Method | Use |
|---|---|
| GetLockStatus | Authoritative current lock status |
| GetProtectionStatus | Active/off/unknown protection |
| GetEncryptionMethod | Algorithm enum (including hardware/unknown) |
| GetConversionStatus | Conversion and encryption percentage |
| GetKeyProtectors | Retrieve protector IDs internally, only if needed to determine types |
| GetKeyProtectorType | Display type names, never secret values |
| IsAutoUnlockEnabled | Read-only auto-unlock state, where supported |
| Lock | Data volumes only; ForceDismount = false |
| UnlockWithPassphrase | User-entered passphrase |
| UnlockWithNumericalPassword | User-entered 48-digit recovery password |

No other mutating WMI method is permitted. Never call methods retrieving protector passwords or external key material. Provider output fields may be inaccessible while locked; preserve null/unknown rather than replacing with zero, false or a guessed status. Map documented enum values and preserve unknown raw codes for diagnostics. Distinguish COM HRESULT failures from WMI method ReturnValue (uint32); success requires both layers to succeed and post-operation state verification. Do not report success on dispatch alone.

COM requirements: initialize/uninitialize on the same locked OS thread as required by the chosen apartment model; serialize calls on a dedicated worker, release COM objects and BSTR/VARIANT allocations according to ownership rules; avoid unsafe concurrent reuse of COM pointers. Verify COM security initialization compatibility with Wails/WebView2. Keep UI responsive; apply bounded queues, timeouts for UI reporting and backoff. A UI timeout does not imply the underlying WMI operation was cancelled; do not retry mutation blindly. Report outcome unknown until refreshed.

## 6. Data model and bindings
Suggested contract, refine names to actual generated bindings:
- `ListVolumes() -> VolumeSnapshot[]`
- `RefreshVolumes() -> VolumeSnapshot[]`
- `LockVolume(volumeID) -> OperationResult`
- `UnlockWithPassphrase(volumeID, secret) -> OperationResult`
- `UnlockWithRecoveryPassword(volumeID, secret) -> OperationResult`
- `GetPreferences()/SetPreferences()` restricted to non-secret theme/window/tray preferences.

VolumeSnapshot: opaque volume ID, drive letter, nullable label/capacityBytes, drive type, OS-volume flag, BitLocker detection state, nullable lock/protection/conversion states, nullable encryption method/percentage, nullable autoUnlock, protector type names, observation timestamp, per-field availability/errors, action eligibility and reason. No credentials or protector IDs in UI payloads. Use typed enums and nullable values rather than localized command output. Go uint64 byte values must be represented losslessly across the JS bridge (decimal strings if necessary).

OperationResult: operation, volumeID, result category, safe message, optional HRESULT/return code, refreshed snapshot if available. Never echo arguments containing secrets. Categories: success, already-in-target-state, not eligible, invalid credential, unsupported protector, volume busy, access denied, removed/identity changed, provider unavailable, timeout/outcome unknown, other documented error. Map only verified codes; retain unknown codes without false specificity.

## 7. State and operation safety
At every mutation, re-enumerate/re-resolve volume identity, recheck OS/system-drive exclusion, volume presence, type, conversion and protection status, and allowed action. Use running OS volume identity from Windows, not the assumption that OS is always C:. Reject unknown eligibility. OS/boot-critical volumes are read-only; exclude any detected system/boot-critical volume, and fail closed on ambiguous identity. Only operate on confirmed eligible existing encrypted data volumes; for v1, do not mutate volumes with encryption/decryption in progress or suspended protection. A locked volume may lack protection/conversion status: allow unlock when positively identified as an existing locked BitLocker data volume and supported credential type is not known to be absent; do not require unavailable locked-state fields. Let the provider enforce authentication.

Lock: user explicitly selects volume; ordinary lock only (`ForceDismount=false`); busy volume displays instructions to close files/apps and retry. No force option, no killing processes. Unlock: open modal tied to volume identity, choose credential mode, mask input, validate recovery format (eight groups of six ASCII digits; optionally normalize spaces/hyphens), let WMI validate credential. Never trim or alter a passphrase. No automated retries. Refresh identity/state after each request. Disable duplicate operations while pending; use same service for tray and main window. External changes are reflected by polling (default 5 seconds while visible, 15 seconds in tray; bounded and configurable internally) and refresh on window activation. Cache only non-secret data in memory; indicate stale/last-known fields explicitly. Do not persist volume labels or recovery metadata by default.

## 8. Security and offline requirements
Threat model: accidental destructive operations, credential leakage, incorrect state reporting, untrusted web content in an elevated GUI, and unwanted network traffic. Not a defense against a compromised Windows kernel, administrator, keylogger or malicious local process.
- No outbound/inbound network functionality in release app; no HTTP client/server sockets, localhost listener, remote WMI, analytics, crash upload, update checker, CDN, external fonts, remote images, browser navigation, link launch, external URL resources or remote debugging. Embedded asset handling through Wails internal resource mechanism is acceptable only if it does not expose a TCP listener.
- Use restrictive CSP compatible with actual Wails bindings; deny network destinations and external resources, navigation/new windows, arbitrary downloads, drag/drop of remote content, and production DevTools/context menu where supported. No runtime eval of untrusted content; render labels as text. Investigate and disable unnecessary WebView2 network features, sign-in, background services, crash reporting and telemetry where supported. No application-initiated traffic is necessary. WebView2/OS may independently initiate traffic: zero observed network traffic is a release acceptance criterion on tested configurations, not an unverified universal guarantee. If runtime controls cannot meet it, stop and report blocker; do not silently weaken the requirement. Document offline firewall/network isolation options for the user, without silently modifying machine policy.
- Never persist, log, include in errors, clipboard, command arguments, browser storage, analytics, crash reports or test fixtures any actual password/recovery secret. Disable credential autofill/save where possible. Clear UI input on completion/cancel/hide, discard backend references promptly, release native allocations; no claim of guaranteed memory zeroization in JS/Go/WebView2. Do not request real secrets from agent/user chat. Do not transmit private volume metadata to AI services.
- Prefer minimal privilege exposure; v1 uses a single elevated process for simplicity, with explicit UAC. Do not bypass UAC, create scheduled tasks/services or install elevated auto-start. Do not load user-provided plugins/scripts. Single-instance behavior should avoid unauthenticated privileged IPC; if necessary, use a local named mutex and exit second instance safely. No automatic start with Windows in v1.
- No sensitive persistent logs. Safe diagnostic output may contain operation type and numeric error codes but not credentials, raw WMI payloads or private labels. No production debug endpoints.

## 9. GUI and tray design
English UI for v1 (strings centralized for future localization). Windows 11 Fluent aesthetic: Segoe UI Variable with system fallback, Fluent v9 tokens, neutral surfaces, clear spacing, restrained accent colors, 8px corner radius for cards, native title bar, accessible contrast, visible keyboard focus, screen reader names and DPI scaling at 100/125/150/200%. Suggested initial window 760x560 logical pixels, minimum 500x420. System theme default; light/dark override, persisted locally without sensitive data. No web fonts, decorative dashboards, gradients or mandatory Mica.

Main window: title `Drive protection`, subtitle `Manage access to your encrypted drives`, refresh button, volume cards grouped by data/system/other, status icon and text, label/letter/type/size, primary Lock or Unlock button, expandable encryption details. OS volumes have read-only badge. Unknown status shown as `Unavailable` or `Unknown`, not a green security claim. No aggregate security score. Progress percentage only when reported by provider. Error banner with retry guidance; distinguish locked from protection suspended. Empty, loading, removed, unauthorized and provider-unavailable states.

Unlock dialog: volume label and letter, credential type selector (Password / Recovery password), masked field, Cancel and Unlock, non-secret error message; never reveal secret in error. On failure clear secret and require re-entry. Close safely if volume removed. Do not use recovery key as a placeholder containing a real value.

Tray: original neutral shield/lock icon, tooltip with aggregate eligible-data-volume state (locked/unlocked/mixed/unknown); native menu `Open BitLocker Companion`, per-drive `Lock D:` / `Unlock D:…`, `Refresh`, `Exit`. Unlock opens main window/modal; no password input in tray menu. Native OS menu appearance is acceptable; Fluent styling applies to main window. Tray state synchronized with same service. Close hides window, Exit terminates; no implicit lock/unlock. Tray failure must leave an accessible main window. Handle Explorer restart where supported; test actual OS behavior. No misleading claim that tray presence itself provides protection.

## 10. Test and release requirements
Unit tests with fake provider: enum mapping including unknown, nil fields, identity changes, OS exclusion, busy volume, error return codes, invalid credential handling, duplicate action suppression, postcondition mismatch, stale snapshots, missing WMI provider, refresh after external changes. Verify no prohibited mutation call can be reached through public bindings. Frontend tests: cards, unknown values, dialog validation, clearing fields, accessibility and error state. Use Go tests and minimal existing frontend test tooling; no heavy framework unless needed.

Live testing only on a disposable Windows VM/test volume (prefer a dedicated test VHDX configured by the human, not production C:/D:). Agent must not create or change BitLocker configuration even to prepare tests. Human supplies authorized pre-encrypted disposable volume and enters test credentials locally. Verify ordinary lock/unlock, wrong password, recovery password, busy files, external lock/unlock, remove/reinsert, UAC cancel, tray menu, Explorer restart, close-to-tray, exit, DPI/theme. Verify C:/boot volumes remain read-only. No real recovery secrets in screenshots or logs. Read-only verification of production volumes also requires explicit user permission; no real-drive mutation by agent.

Offline verification: run release executable with network disconnected; all core functions remain operational. Observe process tree with Windows network monitoring/packet capture on a controlled connected system; check Wails host and WebView2 child traffic, no TCP listeners, no external resource loads, no update checks. Report test duration/environment and any OS/runtime-originated traffic separately. An offline test alone is not proof of zero attempted traffic. Inspect package dependencies and source/bindings for prohibited APIs and secret leakage. No firewall/policy modifications by agent without explicit separate authorization.

Release acceptance: all required features, tests passing, no unresolved critical/high security issue, documented live results (or explicitly mark release blocked), signed/unsigned status disclosed, executable SHA-256 checksum, versioned README with dependencies, build instructions, UAC, usage, limitations and test evidence. No automatic updater or bundled network bootstrapper. Do not publish/upload artifacts without user authorization.

## 11. Ordered implementation tasks
Only one task per approval. See AGENTS.md. Difficulty 1–5 is relative engineering complexity, not time or credit estimate. Each task ends with a report and STOP. No parallel implementation agents or speculative refactors by default.

### Task 01 — Toolchain and feasibility (2/5; dependencies: none)
Scope: verify local Windows toolchain, Wails v3 stable template, Fluent UI, WebView2 availability, pinned dependencies and local COM read-only access feasibility. Create minimal app and dependency documentation. Do not implement production drive actions. Test read-only WMI probe only with user authorization; otherwise compile/mock and record pending. Deliver baseline source, build commands, dependency lockfiles and risk notes. Acceptance: minimal Fluent app builds/runs on Windows; no external asset requests; COM approach justified; UAC/tray/runtime feasibility documented. If environment unavailable, mark blocked rather than claiming success.

### Task 02 — Read-only storage and BitLocker adapter (3/5; depends on 01)
Scope: local enumeration, identity mapping, typed nullable snapshots, documented WMI getter allowlist, COM lifecycle and error mapping. Deliver adapter, domain model, fake provider and unit tests. Acceptance: mock cases pass; authorized live read-only enumeration matches Windows tools for available fields; unknown fields remain unknown; no secret getters/mutating methods. Report discrepancies.

### Task 03 — Lock/unlock service and safeguards (3/5; depends on 02)
Scope: implement three allowed mutation methods, revalidation, normal lock only, eligibility, operation serialization, postcondition verification, safe error mapping and credential handling. Deliver service and tests; no GUI required. Acceptance: mocked destructive/busy/identity/OS cases rejected; successful operation verified; human-authorized disposable-volume tests or explicit pending status. No real production mutations.

### Task 04 — Fluent main window and authentication dialogs (2/5; depends on 03)
Scope: React cards/details, refresh, masked password/recovery dialogs, error/loading/empty states, system/light/dark theme, accessible keyboard behavior. Deliver UI and component tests. Acceptance: all UI actions use typed service; no hardcoded drive letters; unknown fields accurate; credentials cleared; responsive layouts and DPI test; no remote resources.

### Task 05 — Native tray and application lifecycle (2/5; depends on 04)
Scope: tray icon, tooltip, per-volume context menu, show/hide, unlock modal routing, refresh polling, explicit exit, single instance. Deliver tray integration and tests. Acceptance: same backend and safeguards used by tray; no implicit operations; menu updates after state changes; app remains accessible if tray fails; Windows lifecycle tests recorded.

### Task 06 — Offline/security hardening and integration verification (4/5; depends on 05)
Scope: audit bridge surface, WebView2 settings, CSP, resource loading, secret paths, WMI allowlist, privileges, production logging and dependency footprint. Execute unit/integration and approved disposable-volume/network tests. Deliver `docs/SECURITY.md` and test report. Acceptance: no prohibited actions, no app/runtime network traffic observed in tested scenario, all core functions work disconnected; unresolved zero-network or safety issues block release. Record limits of memory clearing and runtime control. Do not create security bypasses.

### Task 07 — Windows release packaging and documentation (2/5; depends on 06)
Scope: release EXE, embedded assets/icon/version metadata, administrator manifest, reproducible build instructions, SHA-256, user guide, final verification. Acceptance: clean supported Windows 11 x64 with installed WebView2 can run executable without developer tools; UAC works; no installer download; release smoke tests and checksum recorded. If signing certificate absent, report unsigned executable and possible SmartScreen warning. Deliver release files only after approval; no publishing.

## 12. Definition of done and change control
A task is complete only when its acceptance criteria are evidenced. A blocked or partial task is not complete. Record deviations and proposed changes, wait for approval before changing architecture, adding dependencies or expanding scope. UI simulations are not evidence of native operations. No claim of successful Windows execution when performed only on another OS. No claims of absolute security or encryption integrity beyond observed BitLocker properties.

## 13. Primary references
- Microsoft WMI class: https://learn.microsoft.com/en-us/windows/win32/secprov/win32-encryptablevolume
- Lock: https://learn.microsoft.com/en-us/windows/win32/secprov/lock-win32-encryptablevolume
- Passphrase: https://learn.microsoft.com/en-us/windows/win32/secprov/unlockwithpassphrase-win32-encryptablevolume
- Recovery password: https://learn.microsoft.com/en-us/windows/win32/secprov/unlockwithnumericalpassword-win32-encryptablevolume
- Conversion status: https://learn.microsoft.com/en-us/windows/win32/secprov/getconversionstatus-win32-encryptablevolume
- Wails v3: https://v3.wails.io/ ; UAC: https://v3.wails.io/guides/windows-uac/
- Fluent UI React: https://react.fluentui.dev/
- Antigravity rules: https://antigravity.google/docs/rules/

Verify exact signatures and pinned release APIs before implementation. References are for development, never runtime requests.
