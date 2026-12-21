# Roadmap

This roadmap lists planned work; unchecked items are not available features.

## Phase 1: foundation
- [x] Initialize Go module and project guidance.
- [x] Add native Win32 window skeleton.
- [x] Add repeatable development and release scripts.
- [x] Document architecture, scope, and security boundaries.
- [x] Build and verify the native window opens and closes.
- [x] [Review the legacy launchers](docs/LEGACY_ANALYSIS.md) through static inspection.

Acceptance: Windows x64 build opens a basic window titled `CodexSwitch`; source and build steps are documented; no credentials or legacy files are altered.

## Phase 2: configuration and profiles
- [x] Store versioned portable JSON with locking, atomic replacement and explicit recovery.
- [x] Implement profile CRUD, duplication, favorites, colors, projects, search, sorting and validation.
- [x] Resolve host state and child environments independently of the GUI.
- [x] Preview and reference selected legacy folders without executing scripts or copying credentials.
- [x] Test the [profile engine](docs/PROFILE_ENGINE.md) and [benchmark its operations](docs/PERFORMANCE.md).

Acceptance: profiles persist across restart; malformed config is recoverable; profile removal never removes project folders or authentication material.

## Phase 3: project selection and dependency detection
- [ ] Add folder picker, recent projects, and drag/drop.
- [ ] Detect Codex, VS Code, Git, and supported installation variants.

Acceptance: selection and detection are read-only, with clear explanations for missing tools.

## Phase 4: VS Code launch isolation
- [ ] Launch with profile-specific `CODEX_HOME` and user-data directory.
- [ ] Share extensions through supported VS Code CLI options.
- [ ] Support concurrent instances and profile/window identification.

Acceptance: test simultaneous profiles and verify data-directory behavior; document observed credential boundaries and limitations.

## Phase 5: authentication and GitHub
- [ ] Integrate official Codex authentication entry points without handling passwords/tokens.
- [ ] Design optional multi-account GitHub integration around supported GitHub tooling and explicit user actions.

Acceptance: no raw secrets enter app configuration, logs, or backups; no automatic global Git identity changes.

## Phase 6: usability and portability
- [ ] Add light/dark themes and English/Sinhala localization.
- [ ] Add credential-free settings backup/restore and optional desktop shortcuts.
- [ ] Consider optional tray mode.

Acceptance: backup inspection confirms credentials are absent; UI is usable by non-technical users and supports both locales.

## Phase 7: release validation
- [ ] Measure executable size, startup, idle memory, and CPU on supported Windows systems.
- [ ] Validate portable operation, security boundaries, and upgrade behavior.

Acceptance: publish measured results and known limitations; release artifact remains within the 10 MB maximum.
