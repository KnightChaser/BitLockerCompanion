# Agentic Development Policy — BitLocker Companion

Read SPECIFICATION.md in full before planning or modifying code. It is the authoritative project scope. If instructions conflict, take the safer action and ask the user to resolve the conflict.

## Authorization and checkpoints
1. Only implement the explicitly authorized numbered Task from Section 11. Initial authorization is Task 01 only when the user explicitly requests it. Do not begin another task automatically.
2. Before edits, identify the task, dependencies, files likely to change, acceptance tests and risks. Keep the plan concise. If a prerequisite is missing, stop and report it.
3. Implement the smallest coherent solution using documented APIs and existing dependencies. No speculative refactoring, feature expansion, unrelated cleanup, extra agents or model escalation without approval. Do not repeat large discovery steps already recorded.
4. Run appropriate tests/builds for the current task. Never invent test results. Do not run live BitLocker operations on user drives, even for validation. Human-authorized disposable test targets only; do not create/alter BitLocker configuration. No real credentials in prompts or tool calls.
5. Stop after the current task, even if later work appears trivial. Report task ID, status (COMPLETE/PARTIAL/BLOCKED), implemented scope, changed files, exact test/build commands and outcomes, unverified items, security findings, deviations, and suggested next task. Await explicit approval or model switch. A successful build alone is not completion.

## Non-negotiable security boundaries
- Go + Wails v3 + React/TypeScript + Fluent UI. Native local WMI for BitLocker. Only allowlisted getter and Lock/Unlock methods in SPECIFICATION.md; no force dismount, encryption changes, protector changes, boot/system-volume mutations, shell execution fallback or remote WMI.
- Release application is offline-only. No telemetry, updater, network sockets, external assets or runtime downloads. Treat WebView2 traffic as a verification concern and release blocker if unresolved. Do not alter firewall or machine policies automatically.
- No secrets in source, logs, persistence, CLI arguments, screenshots, chat, generated artifacts or AI tool input. Use synthetic test credentials; human enters disposable-volume credentials locally. No claims of guaranteed zeroization in managed runtimes.
- Never elevate the agent/IDE itself simply to run tests. Explicit UAC for the application; no bypass. No destructive commands or real disk modifications. No external publication or commits/pushes without explicit approval.
- Development dependency downloads require user authorization; use pinned dependencies and official docs. No hidden installations or new third-party packages without justification.

## Continuity and token economy
Maintain `docs/PROGRESS.md` with one concise entry per task: decision, changes, tests, blockers, next task. Update it before stopping. A new agent/model should read AGENTS.md, SPECIFICATION.md and PROGRESS.md, inspect relevant files, then execute only the authorized task. Prefer deterministic unit tests and existing APIs over lengthy exploratory implementations. Do not carry unrelated conversation history into subsequent work. Avoid redundant large code dumps in reports.
