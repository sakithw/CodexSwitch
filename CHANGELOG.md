# Changelog

All notable changes to CodexSwitch are recorded here. The project is in early development.

## Unreleased

### Phase 11 · v0.10.0-dev

- Fixed first-launch private memory reaching about 40 MiB. It now stays under 10 MiB, and the executable is smaller.
- Fixed startup loading `dwmapi.dll` from the application folder if a file with that name was there. It now always comes from Windows. `comctl32.dll` uses the same safe path.
- Added a public README, Sinhala guide, sample-data screenshots, draft v1.0.0 notes and a release readiness checklist.
- Made the CI fallback locate MinGW after installing it.

### Phase 10 · v0.10.0-dev

- Added stable GitHub discovery, notification preferences and localized update controls.
- Added manual GitHub downloads, machine-local detection, confirmed replacement and rollback on failed initialization.
- Added Windows CI, draft release preparation, checksums, version resources and disposable updater tests.
- Adopted the [MIT License](LICENSE).

### Final engineering · v0.9.0-dev

- Remember manual VS Code selection locally, recheck Stable installations and support returning to automatic detection.
- Translate dynamic Sinhala validation, notifications and confirmations. Clarify current-page repository search.
- Verified tray launch and shutdown with two disposable VS Code environments. Live account independence remains pending.

### Phase 8

- Added organized settings, Sinhala UI, profile styling, local shortcut preferences and optional tray behavior.
- Added selective metadata export, validated restore with local recovery, dependency diagnostics and create-only editor customization.
- Added a native tray menu, window placement on the nearest monitor, partial merge of backups and a Sinhala coverage test.
- Fixed backup export rejecting ordinary names such as "task-scheduler".

### Phase 7 · v0.7.0-dev

- Added optional GitHub CLI account checks, official sign-in handoff, profile preferences and paginated repository browsing.
- Added HTTPS clone, on-demand local Git status and reviewed fetch, repository author and worktree actions.
- Added disposable Git tests and offline UI captures. Live authentication and remote transport remain unverified.

### Phase 6 · v0.6.0-dev

- Added the project library, profile assignments, preferred launches, pinning, history limits and optional desktop links.
- Added bounded discovery, missing folder recovery and an advisory check for simultaneous editing.
- Preserved earlier profile history through an additive catalog migration. Account isolation remains pending manual verification.

### Phase 5 · v0.5.0-dev

- Added a dismissible Codex setup guide and local profile diagnostics with a sanitized clipboard summary.
- Preserved independent developer askpass helpers while filtering editor-specific helpers and inherited enterprise tokens.
- Tested concurrent children and temporary VS Code windows. Two-account authentication checks remain pending.

### Phase 4 · v0.4.0-dev

- Added a resizable card dashboard with favorites, search, direct launch, project drops, profile actions, preferences duplication and dedicated settings.
- Added theme persistence, Windows high-contrast handling, keyboard commands and a generated nine-size Windows icon.
- Added dashboard tests, repeatable screenshots and GDI stress measurements.

### Earlier phases
- Connected the native Windows launcher to profile editing, legacy imports, dependency checks, project history and direct VS Code process handoff.
- Added optional keep-open behavior, explicit Codex installation, controlled launch tests and an integrated benchmark.
- Added a backend for native and linked legacy profiles, project preferences, favorites and recent folders. The window remains a skeleton.
- Added Windows file locking, recovery backups, isolated test fixtures and profile benchmarks.
- Initialized the Go module and native Win32 window skeleton.
- Added project architecture, security, performance, and roadmap documentation.
- Added local build scripts and contribution/security guidance.
