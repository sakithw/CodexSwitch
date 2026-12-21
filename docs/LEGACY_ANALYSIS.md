# Legacy Windows launcher review

The two launchers select different directories for Codex and VS Code while sharing extension installations. They leave sign-in to the user in the Codex extension. The account number selects a local environment. It does not establish which account is signed in.

## Evidence and scope

This is a static review of all five files in the local, Git-ignored `legacy/` directory. No launcher was run and no host credential store or live profile was inspected.

| Files | Role |
| --- | --- |
| `Codex_Account_1.bat`, `Codex_Account_2.bat` | Set the console title, locate the matching PowerShell file beside the wrapper, forward arguments and pause on failure. |
| `Launch_Codex_Account_1.ps1`, `Launch_Codex_Account_2.ps1` | Implement the same launch sequence. Only the hardcoded account number differs. |
| `README.txt` | Describes folder selection, drag and drop, separate sign-ins, standard VS Code and concurrent editing risks. Its runtime claims remain unverified. |

## What each launch selects

| State | Account 1 | Account 2 |
| --- | --- | --- |
| `CODEX_HOME` | `%USERPROFILE%\.codex-account1` | `%USERPROFILE%\.codex-account2` |
| VS Code `--user-data-dir` | `%APPDATA%\Code\CodexAccount1` | `%APPDATA%\Code\CodexAccount2` |
| VS Code `--extensions-dir` | `%USERPROFILE%\.vscode\extensions` | Same directory |

PowerShell creates the Codex home and VS Code user-data directory before displaying the folder picker. It sets `CODEX_HOME` in its own process just before invoking VS Code. A newly started child inherits that environment. The launchers make no persistent change to the Windows environment.

The user-data argument directs editor settings and local state to separate roots. Both profiles use the standard extension installation directory, so changing installed extension versions can affect both. These directories are accessible under the same Windows user. They provide no OS access boundary.

### Configuration and Windows credentials

Each launcher writes `cli_auth_credentials_store = "keyring"` to its own `config.toml` only if the file is absent. Existing settings survive, including a different or missing storage preference. The wrappers and scripts contain no apparent embedded credentials. They neither handle tokens nor call Windows Credential Manager directly.

The setting requests OS keyring storage. The scripts do not check backend availability, inspect credential identifiers, or establish whether the CLI and extension use the same backend or distinguish profiles. The README warns that sign-in may fail if the keyring is unavailable. Fallback behavior and independent sign-out remain unverified. Treat both data roots as sensitive and keep them out of portable backups.

### Project selection and launch

1. The BAT file starts Windows PowerShell with profiles disabled and an execution-policy bypass. It passes through all arguments. The script resolves only the first argument if it names an existing directory, supporting a folder dropped onto the BAT file.
2. Missing or invalid input opens a Windows Forms folder picker labeled for the account with folder creation disabled. Cancel returns success after a console prompt. The directories and initial config may already exist. The script rechecks that the selected folder exists.
3. It resolves `code` through PowerShell, then searches for `bin\code.cmd` under the standard per-user and both Program Files VS Code locations. Insiders is outside the documented scope.
4. It requests `--new-window`, both directory arguments and the selected folder. Distinct user-data roots are intended to allow concurrent instances. A new window alone cannot prove a fresh process or environment. Reopening the same profile may reuse a running instance.

Both windows can target the same working tree. Edits and Git operations then affect the same files and index. Preserve the README's advice to use separate worktrees for concurrent edits.

### Errors and limitations

PowerShell stops on errors, catches exceptions and reports missing folders, failed discovery and nonzero CLI exits. It prints local paths and waits for input even on success. A failure can prompt twice because the wrapper also pauses. A successful command exit confirms neither window readiness nor the active account.

The fallback search can yield a single string when exactly one candidate exists. In that case `$candidates[0]` can return the first character instead of the full path. The PATH lookup also accepts a command without validating its type.

## Native Go implementation decisions

| Decision | Guidance |
| --- | --- |
| Preserve | Keep independent Codex and editor roots, a shared extensions directory, existing configuration, official interactive sign-in, folder arguments, drag and drop, a picker and concurrent windows. |
| Improve | Use stable profile IDs independent of labels. Detect duplicate roots. Offer a preview linking existing directories in place without copying authentication state. Validate the folder and editor before creating new state. Treat cancellation as a normal return. |
| Replace | Implement discovery, a native Windows folder picker and process creation in Go. Resolve a validated VS Code executable, pass individual arguments and set the child environment through `exec.Cmd.Env`. Avoid shell interpolation, execution-policy changes and any runtime dependency on BAT or PowerShell. |
| Report | Show actionable errors in the UI, omit private paths from shared diagnostics and exit by default after a successful launch request. Keep launch status separate from sign-in status. |

## Verification before claiming isolation

Use disposable profiles and official sign-in flows when the native launcher exists. Record only non-sensitive observations.

- Open both profiles in each launch order, including with ordinary VS Code already running. Reopen one profile while both are active. Check each window's effective home, editor settings, extension availability and displayed account.
- Restart both profiles, then sign out of one and check the other. Compare CLI and extension behavior separately. Repeat with an existing config and unavailable keyring. Never read or export raw credentials.
- Check a single fallback installation, missing VS Code, invalid folders, paths with spaces and Unicode, cancellation, denied directory creation and launch failure. Verify project contents and existing configuration survive.
