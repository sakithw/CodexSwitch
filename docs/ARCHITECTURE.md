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

The [optional GitHub integration](GITHUB_INTEGRATION.md) uses installed executables through a Windows process boundary in `internal/github`. Tool discovery is local. Manual status checks project successful CLI account records into memory. The active CLI identity gates each REST page. Repository and account data are never polled. Git for Windows provides local status, worktrees and author configuration. HTTPS transport delegates to Git Credential Manager.

The UI uses the existing single-worker gate and a posted progress message. Only recognized progress fields reach the UI. API cancellation discards in-flight results while allowing CLI credential refresh to finish. Clone requests use a Windows job for cancellation when supported. Login runs in a separate CLI console. Portable profile preferences retain only the optional GitHub login and author fields. No login selection is applied on VS Code launch.

## Performance strategy

Use an event-driven message loop, no idle polling, and minimal dependencies. Measure release binary size, warm startup, idle private working set, and CPU over 60 seconds on Windows. Targets are under 5 MB preferred/10 MB maximum, under 25 MB idle working set, under 0.1% average idle CPU, and under one-second warm startup. No target is claimed achieved until measured. The app should exit after successful VS Code launch by default.

## Windows libraries

`internal/system` loads Windows DLLs that are not on the protected KnownDLLs list from the system directory only, because the executable often runs from a Downloads folder that may hold untrusted files. It also provides random IDs and SHA-256 through Windows CNG. Avoid importing Go's `crypto` packages in the application: they link a 32 MiB array, as [measured](PERFORMANCE.md#phase-11--first-launch-memory). Tests may use them.

## Risks and limitations

- The [legacy launcher review](LEGACY_ANALYSIS.md) documents the launch contract. Implement it in Go without invoking or distributing the original scripts.
- [Measurements](PERFORMANCE.md) cover the integrated launcher on one Windows host.
- Authentication storage and isolation depend on external Codex/VS Code behavior and need verification.
- Windows syscall APIs are platform-specific; this initial command is intentionally Windows-only.

## Phase 8

The UI applies validated settings on its message thread. Native notification-area callbacks show the window or build a popup menu on demand. Sibling launchers cooperate on explicit exit using a Windows message scoped by executable path. No polling thread or additional service is needed. The embedded text catalog uses English keys.

Portable transfer uses separate display and folder records. Restore revalidates local folders, updates both metadata files under the existing store lock and uses a flushed rollback journal. See [the recovery protocol](BACKUP_RESTORE.md).

## Portable updates

WinHTTP fetches up to 1 MiB of release metadata from a fixed GitHub API endpoint with Windows TLS validation. The scheduler locks per installation, reserves attempts before access and posts results to the dashboard. Download opens the official page in the system browser.

Before opening portable storage the launcher checks a per-user list of paths and versions. Registration follows dashboard initialization. Separate copies retain independent data. The downloaded launcher coordinates replacement without a helper. It checks the selected local path, adjacent Data directory, PE format and Windows product resources. It rechecks identity and content after confirmation, asks matching launchers to close cooperatively, acquires the exclusive launcher lock and stages files beside the destination.

SHA-256 checks cover copying consistency. A flushed receipt records the basename and old and new digests. MoveFileExW replaces the target. The coordinator checks the pinned result before starting it. The child must report its version after initializing its window and portable catalog within 25 seconds. Failure triggers one rollback attempt. Only the child launched for that attempt can be stopped. Matching temporary files are reconciled after startup. Ambiguous state is preserved for [manual recovery](UPDATES.md).
