# CodexSwitch development rules

## Git workflow
- Continue development on `develop` and keep `main` stable.
- Use milestone-based commits. Automatically create a local commit after completing and verifying each significant feature or development phase.
- Group related minor changes into meaningful commits and avoid unnecessary micro-commits.
- Review the staged diff before every commit. Never commit broken builds, credentials, authentication or session data, generated binaries, runtime data, or unrelated files.
- Use conventional commit messages.
- Push to the authorized GitHub repository only when explicitly requested. Never force push.
- Never merge into `main` or publish a release without explicit approval.
- Include the milestone commit hash in completion reports. If no commit was created, say so and identify the current HEAD.
- Never modify global Git configuration. Use a per-command `safe.directory` exception only for this trusted project path when required.
- Request execution or network approval when necessary.
- Never disable sandbox security or change filesystem ownership/permissions without explicit permission.
- Do not stop unrelated development work because GitHub is unavailable.
- Provide a suggested Git commit message after each phase.

## Scope and architecture
- Keep the application a portable, native Windows 10/11 x64 desktop app written in Go.
- Keep the executable standalone. Do not add Electron, Chromium, WebView2, an application server, or a mandatory runtime.
- Prefer the Go standard library and small, justified dependencies. Avoid empty packages and speculative abstractions.
- Keep Windows-specific code behind platform-specific files. Keep the window event-driven; avoid polling and idle goroutines.
- Configuration is JSON. Store portable app data beside the executable only when writable; otherwise clearly handle an appropriate user-data location.

## Security
- Never collect ChatGPT passwords or extract/copy raw authentication tokens.
- Use supported official authentication flows. Treat each profile's CODEX_HOME as a separate directory, but never claim this alone proves credential isolation.
- Never put credentials in configuration, logs, backups, or diagnostics. Backups must omit authentication state.
- Never change global environment variables or Git identity automatically. Never delete projects when removing a profile.
- Do not rotate accounts to evade service restrictions or silently install software/change system settings.

## Performance and quality
- Targets apply to CodexSwitch, excluding VS Code/Git: preferred release size under 5 MB (10 MB maximum), idle private working set under 25 MB, idle CPU under 0.1% averaged over 60 seconds, warm startup under one second.
- Measure every target before claiming it is met. Release launch should exit after successful VS Code launch by default.
- Keep the project buildable. Run checks relevant to changed code; report actual results, never infer success.
- Use clear errors, deterministic behavior, and maintainable Go code. Do not implement fake features.
- Keep the application portable and lightweight.
