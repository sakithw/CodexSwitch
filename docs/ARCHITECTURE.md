# Architecture

## Application architecture

The initial entry point is `cmd/codexswitch`; it owns the Win32 message loop and creates a standard native window using Windows system calls. Platform-specific code uses Go filename suffixes. Planned responsibilities are configuration persistence (`internal/config`), profile rules (`internal/profile`), process launch (`internal/launcher`), dependency discovery (`internal/detection`), GitHub integration (`internal/github`), UI orchestration (`internal/app`, `internal/ui`), and OS helpers (`internal/platform`). These directories remain empty until their behavior is needed.

The initial GUI uses only Win32 APIs through Go's standard library syscall facilities. There is no UI framework or background service.

## Profile isolation

Each profile will have a distinct `CODEX_HOME` path and VS Code user-data directory. The launcher should pass the environment only to the child process and use VS Code's supported `--user-data-dir` and `--extensions-dir` options. A separate `CODEX_HOME` does not establish credential isolation by itself: this must be verified against actual Codex CLI/extension behavior and documented before making security claims.

## Portable storage

Configuration will be versioned JSON, with a future documented policy for writable portable storage and fallback when the executable directory is read-only. Runtime data and credentials must never be committed or included in settings backups. Authentication state belongs to the supported host-side authentication mechanism, not portable configuration.

## Authentication boundaries

CodexSwitch must not collect passwords, scrape authentication state, or copy raw tokens. Authentication should be initiated through official supported mechanisms. Profile separation is an organizational and process-launch boundary until testing demonstrates more; the app must not imply otherwise.

## GitHub integration strategy

GitHub support is deferred. Prefer supported GitHub CLI/account tooling and explicit user actions. Do not automatically rewrite global Git identity or persist credentials in CodexSwitch settings.

## Performance strategy

Use an event-driven message loop, no idle polling, and minimal dependencies. Measure release binary size, warm startup, idle private working set, and CPU over 60 seconds on Windows. Targets are under 5 MB preferred/10 MB maximum, under 25 MB idle working set, under 0.1% average idle CPU, and under one-second warm startup. No target is claimed achieved until measured. The app should exit after successful VS Code launch by default.

## Risks and limitations

- The [legacy launcher review](LEGACY_ANALYSIS.md) documents the launch contract. Implement it in Go without invoking or distributing the original scripts.
- Go was not installed; this skeleton could not be compiled or measured in this environment.
- Authentication storage and isolation depend on external Codex/VS Code behavior and need verification.
- Windows syscall APIs are platform-specific; this initial command is intentionally Windows-only.
