# Architecture

## Application architecture

`cmd/codexswitch` owns the Win32 message loop. The independent [profile engine](PROFILE_ENGINE.md) in `internal/profile` groups validation, storage and environment resolution so all mutations use the same locked transaction. Its Windows file operations live in `store_windows.go`. The command does not yet import the engine.

The initial GUI uses only Win32 APIs through Go's standard library syscall facilities. There is no UI framework or background service.

## Profile isolation

Each profile will have a distinct `CODEX_HOME` path and VS Code user-data directory. The launcher should pass the environment only to the child process and use VS Code's supported `--user-data-dir` and `--extensions-dir` options. A separate `CODEX_HOME` does not establish credential isolation by itself: this must be verified against actual Codex CLI/extension behavior and documented before making security claims.

## Portable storage

The store uses schema 1 under `Data` beside the executable. An unavailable or read-only location produces an error without fallback. Only metadata enters recovery backups. Native state is prepared under the Windows user's local application data. Linked legacy profiles retain their original directories.

## Authentication boundaries

CodexSwitch must not collect passwords, scrape authentication state, or copy raw tokens. Authentication should be initiated through official supported mechanisms. Profile separation is an organizational and process-launch boundary until testing demonstrates more; the app must not imply otherwise.

## GitHub integration strategy

GitHub support is deferred. Prefer supported GitHub CLI/account tooling and explicit user actions. Do not automatically rewrite global Git identity or persist credentials in CodexSwitch settings.

## Performance strategy

Use an event-driven message loop, no idle polling, and minimal dependencies. Measure release binary size, warm startup, idle private working set, and CPU over 60 seconds on Windows. Targets are under 5 MB preferred/10 MB maximum, under 25 MB idle working set, under 0.1% average idle CPU, and under one-second warm startup. No target is claimed achieved until measured. The app should exit after successful VS Code launch by default.

## Risks and limitations

- The [legacy launcher review](LEGACY_ANALYSIS.md) documents the launch contract. Implement it in Go without invoking or distributing the original scripts.
- [Measurements](PERFORMANCE.md) cover the window binary and separate backend benchmarks. Integrated costs remain unknown.
- Authentication storage and isolation depend on external Codex/VS Code behavior and need verification.
- Windows syscall APIs are platform-specific; this initial command is intentionally Windows-only.
