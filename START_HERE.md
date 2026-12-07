# Antigravity quick start

1. Create an empty local Windows workspace (e.g. `BitLockerCompanion`). Copy `SPECIFICATION.md` and `AGENTS.md` to the workspace root. Open that folder in Google Antigravity. Keep the IDE non-elevated.
2. Use a local agent for Windows-specific testing; remote/cloud environments are not substitutes for local Windows WMI tests. Review workspace rules and terminal permissions. Disable auto-approval for privileged/destructive commands. Do not share real credentials or private drive inventories with the agent.
3. Start with this prompt:

> Read AGENTS.md and SPECIFICATION.md. Execute Task 01 only. First verify the toolchain and propose a minimal implementation plan. Request approval before dependency installation or live WMI access. Do not perform any BitLocker mutation. Run the authorized tests, update docs/PROGRESS.md, report evidence and stop. Wait for my approval before Task 02.

4. After reviewing a checkpoint, authorize the next task with `Proceed with Task 02 only, following AGENTS.md and SPECIFICATION.md.` Change the model if desired. Repeat for Tasks 03–07. For a model switch, start a new conversation in the same workspace and have it read the three project documents first.
5. Prepare an isolated disposable test volume yourself before live integration testing. Never use your actual Shelter or operating-system volume for agent-driven mutation tests.

The policy files guide agent behavior; they do not constitute an operating-system security sandbox. Review commands and keep actual permissions restricted. The release app must be offline; Antigravity itself and approved development dependency retrieval are separate from the release app's runtime requirement.
