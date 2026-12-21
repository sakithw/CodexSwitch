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

## Phase 3: functional launcher
- [x] Add native profile controls, folder picker, recent projects and drag/drop.
- [x] Detect Codex extension files, VS Code Stable and optional command-line tools.
- [x] Launch with separate profile paths, shared extensions and filtered process environments.
- [x] Check handoff, save history and support automatic exit or persistent keep-open mode.
- [x] Measure the integrated launcher and exercise a temporary VS Code environment.

A user can create a profile, choose a project and open VS Code from the native window. See [verification limits](docs/VSCODE_INTEGRATION.md).

## Phase 4: dashboard
- [x] Add a resizable dashboard, visible profile cards, favorites, search, project selection and dedicated editing and settings views.
- [x] Add system, light, dark and Windows high-contrast handling, keyboard navigation and the original embedded icon.
- [x] Capture the interface and measure startup, idle resources and repeated UI interactions.
- [ ] Exercise keyboard, DPI, drag/drop and concurrent editor workflows on supported Windows versions.

The dashboard identifies local profiles. Cross-device, accessibility and simultaneous authenticated editor checks remain part of release validation. See [UI design](docs/UI_DESIGN.md).

## Phase 5 authentication and environment verification
- [x] Guide manual sign-in through the official Codex extension and add on-demand diagnostics with a safe summary.
- [x] Verify environment separation in controlled children and two live VS Code windows.
- [ ] Complete [two-account authentication tests](docs/AUTHENTICATION_TEST.md), including persistence and approved independent sign-out.

## Phase 6 project management

Scope is limited to OpenAI Codex, VS Code and GitHub.

- [x] Add a searchable project library, profile associations, preferences and recent projects.
- [x] Support explicit discovery, offline recovery, launch warnings, folder arguments and optional Windows shortcuts.
- [x] Preserve earlier profile history and store library changes atomically.

See [project management](docs/PROJECT_MANAGEMENT.md). Phase 5 account verification remains pending.

## Phase 7 optional GitHub integration

- [x] Add explicit CLI account checks, browser login handoff and per-profile author and login preferences.
- [x] Add on-demand repository pages, visibility filters, search and reviewed HTTPS cloning.
- [x] Add local status, change lists, reviewed fetch, local author updates and linked worktrees.
- [x] Test with disposable Git repositories and mocked GitHub responses.
- [ ] Validate live account, private repository and transport behavior with authorized test accounts.

See [GitHub integration](docs/GITHUB_INTEGRATION.md). Concurrent account isolation remains unverified.

## Phase 8 settings and portable management

- [x] Add section navigation, appearance, profile styles, shortcuts and optional tray mode.
- [x] Embed English and Sinhala UI text with English fallback.
- [x] Add allowlisted transfer, local reconnection, rollback and sanitized diagnostics.
- [x] Exercise settings, tray shutdown and performance using temporary catalogs.
- [ ] Review remaining English messages with Sinhala speakers and validate additional display scales.

See [Settings](docs/SETTINGS.md) and [Portability](docs/PORTABILITY.md).

## Final engineering and verification · v0.9.0-dev

This milestone combines the former Phases 9, 10 and 11.

- [x] Persist and validate the local VS Code selection, translate dynamic prompts and clarify page filtering.
- [x] Verify tray launch, concurrent isolated editor environments, standalone startup and exit.
- [ ] Complete [manual two-account verification](docs/AUTHENTICATION_TEST.md) and authorized live GitHub checks.

## Phase 10 · v0.10.0-dev

- [x] Check for stable releases and open the official download page.
- [x] Detect portable copies and confirm the exact destination before replacement.
- [x] Test disposable upgrades and rollback. Configure Windows CI and manual draft preparation.
- [ ] Validate hosted workflows, anonymous delivery and the [first stable release](docs/RELEASING.md).

## Phase 11 · release preparation

- [x] Explain and fix first-launch memory, and measure size, startup, idle memory and CPU on Windows 11.
- [x] Verify portable operation in new folders, and replacement and rollback with test builds.
- [x] Prepare public documentation, screenshots and draft release notes.
- [ ] Review the outstanding checks in [Release readiness](docs/RELEASE_READINESS.md).

## Next phase · first stable release

- [ ] Repeat measurements on a clean Windows 10 PC.
- [ ] Verify public v1.0.0 downloads and checksums after publication.

Acceptance: publish measured results and known limitations; release artifact remains within the 10 MB maximum.
