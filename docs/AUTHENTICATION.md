# Codex sign-in and isolation

**Account isolation is unverified.** Use the [two-account procedure](AUTHENTICATION_TEST.md) before relying on it. A launcher profile identifies local directories. Only the official extension can show which account is active in the selected window.

## What the upstream sources establish

- [Codex environment variables](https://learn.chatgpt.com/docs/config-file/environment-variables) describe `CODEX_HOME` as the state root used by Codex clients. The launcher creates it before starting the editor. Other settings like `CODEX_SQLITE_HOME` can redirect state independently.
- [Codex authentication](https://learn.chatgpt.com/docs/auth) describes a shared CLI and IDE login cache. Clients using the same backing store can share a login or sign-out across VS Code data directories. The [CLI status command](https://learn.chatgpt.com/docs/cli/reference) concerns the invoked CLI context. It cannot establish activation, effective configuration or account identity inside a particular IDE window. CodexSwitch does not run it.
- `cli_auth_credentials_store` supports an OS keyring, file storage and automatic selection. Automatic selection can fall back to a file. The launcher requests `keyring` only when creating a missing native config. Existing files and legacy settings stay intact. A keyring error requires investigation. Never silently fall back to file storage.
- In the public [Codex storage implementation](https://github.com/openai/codex/blob/main/codex-rs/login/src/auth/storage.rs), the direct keyring backend uses the service `Codex Auth` and derives its key from the canonical Codex home path, using the original path if resolution fails. [Windows credential writes](https://learn.microsoft.com/en-us/windows/win32/api/wincred/nf-wincred-credwritew) can replace an entry with the same target and type. Distinct canonical homes suggest distinct keys on that code path. The upstream branch can change. We have no runtime evidence of which backend or target names this installed IDE uses.
- [VS Code launch options](https://code.visualstudio.com/docs/configure/command-line) explain how later windows can inherit an existing instance's environment. Separate user-data directories allow different environments. Reusing a directory can reuse its first environment even with a new window. [Extension storage](https://code.visualstudio.com/api/extension-capabilities/common-capabilities) includes workspace and global state, storage directories and encrypted, unsynced secrets. Shared extension binaries tell us nothing about which API Codex uses or the scope of its credential store.

## Local evidence

Static inspection of the installed Windows x64 `openai.chatgpt` 26.1215.41732 found a native lookup of `process.env.CODEX_HOME` with a default home fallback. Its manifest registers **Codex: Open Codex Sidebar**. Use the [IDE interface](https://learn.chatgpt.com/docs/ide) in the intended window. No reliable external command targeting that exact window was established.

The installed build has a separate WSL lookup and marks the older WSL option deprecated. See [IDE settings](https://learn.chatgpt.com/docs/ide/settings). The local Windows launch path does not select WSL. Reopening remotely can change the extension host, filesystem, environment and available credential services. Validate the Linux home and storage independently in that environment. Windows arguments alone cannot configure or verify it.

A temporary extension in a clean Windows VS Code installation environment confirmed the expected project, extension-host environment and storage location for each window. See the [live test](VSCODE_INTEGRATION.md#phase-5-live-check). The probe did not activate Codex. Runtime home selection by Codex, actual keyring separation, session retention, browser account selection and independent sign-out remain unknown.

## Troubleshooting

1. Open **Profile diagnostics** and refresh. A new profile can show unprepared until first launch. Check folder access and the expected project. Directory checks only open a handle. A successful check cannot guarantee write access.
2. Check the extension is enabled in the intended window. A detected version describes one matching manifest, which may differ from the version actually loaded. Close only that test profile's windows before retrying after environment changes.
3. If storage fails, check the official error and organization policy. Keep existing configs and credential protection. Do not inspect, move or delete authentication files.
4. If an unexpected account appears, stop immediately. Leave all sessions intact and report the step and symptom without identities. Shared browser sessions, remote hosts, policies and overrides need separate investigation.
