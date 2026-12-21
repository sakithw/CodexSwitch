# Architecture

## Application architecture

`cmd/codexswitch` owns the Win32 message loop on a locked OS thread. It creates native controls and an STA for the Windows file picker. The [profile engine](PROFILE_ENGINE.md) in `internal/profile` groups validation, storage and environment resolution. Windows file operations live in `store_windows.go`.

The UI filters a memory snapshot. It disables actions while a worker performs storage, detection or launch work. A buffered channel and posted window message dispatch the result back to the UI thread. No timer monitors applications. `internal/detection` inspects installation metadata and `internal/launcher` handles [process handoff](VSCODE_INTEGRATION.md).

The [dashboard](UI_DESIGN.md) uses standard-library Win32 bindings. The main window dispatches events, the dashboard calculates geometry and visible row slots, and panels share native edit fields and owner-drawn buttons. Fonts and brushes belong to the UI thread. Theme preferences use the existing schema and locked settings update. The resource build uses Go and GNU windres at build time only.

## Profile isolation

Each profile resolves a distinct `CODEX_HOME` and VS Code user-data directory. The launcher sets the environment only on its child and passes `--user-data-dir` and `--extensions-dir` explicitly. Shared extensions and Windows credential services still require account-level verification.

## Portable storage

The store uses schema 1 under `Data` beside the executable. An unavailable or read-only location produces an error without fallback. Only metadata enters recovery backups. Native state is prepared under the Windows user's local application data. Linked legacy profiles retain their original directories.

## Project management

The [library](PROJECT_MANAGEMENT.md) lives in the same catalog as profiles. A versioned library section stores folder references, profile IDs, optional preferences, history and process identity hints. A single lock protects a consistent snapshot and atomic updates to matching defaults and history. Legacy catalogs migrate in memory and persist on a successful edit.

A Windows directory argument or drop enters the same selection flow as the dashboard. Native Shell links use validated profile IDs and escaped paths. Discovery reads directory entries on a cancellable worker. Launch warnings require a live matching PID and creation time for a different profile. Process reuse limits coverage. Future Git worktrees can each be referenced by their distinct working directories.

## Authentication boundaries

The launcher filters editor IPC, Node, Git and GitHub overrides in `editorEnvironment`. The profile's `ChildEnv` handles Codex and OpenAI overrides and assigns one resolved home. Product scope is limited to OpenAI Codex, VS Code and GitHub.

`Store.Inspect` resolves metadata and checks directory handles and config file type on demand. The UI combines this snapshot with installation detection. The clipboard formatter takes only boolean observations from the snapshot and fixed labels. No polling, authentication subprocess or persistent diagnostics store is involved. See [authentication evidence](AUTHENTICATION.md).

CodexSwitch must not collect passwords, scrape authentication state, or copy raw tokens. Authentication should be initiated through official supported mechanisms. Profile separation is an organizational and process-launch boundary until testing demonstrates more; the app must not imply otherwise.

## GitHub integration strategy

GitHub account management is deferred. Prefer supported GitHub CLI/account tooling and explicit user actions. Do not automatically rewrite global Git identity or persist credentials in CodexSwitch settings.

## Performance strategy

Use an event-driven message loop, no idle polling, and minimal dependencies. Measure release binary size, warm startup, idle private working set, and CPU over 60 seconds on Windows. Targets are under 5 MB preferred/10 MB maximum, under 25 MB idle working set, under 0.1% average idle CPU, and under one-second warm startup. No target is claimed achieved until measured. The app should exit after successful VS Code launch by default.

## Risks and limitations

- The [legacy launcher review](LEGACY_ANALYSIS.md) documents the launch contract. Implement it in Go without invoking or distributing the original scripts.
- [Measurements](PERFORMANCE.md) cover the integrated launcher on one Windows host.
- Authentication storage and isolation depend on external Codex/VS Code behavior and need verification.
- Windows syscall APIs are platform-specific; this initial command is intentionally Windows-only.
