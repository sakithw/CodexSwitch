# Opening a project in VS Code

## Discovery

Startup and **Refresh** inspect known installations, Windows App Paths in the current-user and machine registry, and absolute PATH entries. The detector skips relative directories and executables directly in the working directory. It checks the executable header and Stable product metadata in standard or versioned resources folders. Checks establish file compatibility, not publisher signatures. Use trusted installations only.

**Locate VS Code** selects Code.exe and remembers it for this Windows user. A sibling data directory indicates [VS Code portable mode](https://code.visualstudio.com/docs/editor/portable), which can override directory arguments. Choose a standard installation instead. Detection does not execute candidates. Git, GitHub CLI and standalone Codex CLI are optional. The extension's bundled Codex executable is excluded from standalone PATH results. Script shims and nonstandard installations may be missed.

**Available** means a candidate passed the relevant file checks. **Missing** means none was found. **Invalid** means a candidate failed validation. **Unverified** covers an inaccessible extensions directory.

## Extension files

The [official Marketplace listing](https://marketplace.visualstudio.com/items?itemName=openai.chatgpt) identifies `openai.chatgpt`. The detector checks immediate versioned folders under `%USERPROFILE%\.vscode\extensions`, skips obsolete entries, and checks publisher, name and the declared entry file in package.json. Files can exist while the extension is disabled, incompatible or signed out. Check its status inside the selected editor window.

If missing, open the listing, approve opening VS Code for manual installation, or select a profile and confirm **Install Codex** when the bundled CLI is available. This invokes Code.exe in Node mode with the bundled cli.js, profile data arguments and `--install-extension openai.chatgpt`. The CLI action has a two-minute timeout. Installation affects the shared extension directory and can require network access. Refresh after manual changes.

## Launch and history

Choose **Change project** on a card, or drop one directory onto it. Browse, enter an absolute drive or UNC path, use the saved default or choose a recent project. Confirm with **Use project**. Checking **Set as default** saves the preference at selection time and prompts before replacing a different default. Session choices take precedence over the saved default and latest history entry. Forget removes one entry. Clearing history leaves the default intact.

The launcher validates the editor and folder before preparing state. It supplies these arguments individually through Go process APIs.

```text
Code.exe --new-window --user-data-dir <profile editor data> --extensions-dir <shared extensions> <project>
```

The working directory is the editor installation. No command shell parses the project path. See the [VS Code command line](https://code.visualstudio.com/docs/configure/command-line) and [Codex environment variables](https://learn.chatgpt.com/docs/config-file/environment-variables).

The child receives its own CODEX_HOME. Case-insensitive filtering removes inherited VSCODE_, ELECTRON_, CODEX_, OPENAI_, AZURE_OPENAI_ and CHATGPT_ variables plus Node overrides, Git directory and work-tree overrides, VS Code Git askpass helpers and GitHub tokens including enterprise variants. Standalone askpass helpers, SSH agent sockets, PATH and proxies remain available. The CLI installation path adds its own Electron Node switch. Parent and global settings stay unchanged. A project that relies on filtered variables may need separate configuration.

See [project management](PROJECT_MANAGEMENT.md) for preferred profiles, project shortcuts and live-process conflict warnings.

## Phase 5 live check

The release launcher opened Isolation Test A and B in real Stable windows using redirected test homes, empty projects and a temporary shared extensions directory. Process arguments and window titles matched the two projects. A temporary local test extension compared the workspace folder, process CODEX_HOME and global storage URI prefix with the expected profile values and emitted only match flags. All three matched for both windows and again for A on relaunch.

Keep-open allowed both launches. Closing A left B running. A retained its marked synthetic config after relaunch with auto-exit enabled, and the launcher exited. The one pre-existing editor process with a window remained running. Its settings and sign-in were deliberately left uninspected. The probe did not load the official Codex extension. See [manual authentication checks](AUTHENTICATION_TEST.md).

The launcher checks for failure during the first 1.2 seconds. An early clean exit can mean another instance accepted the request. A process still running at the deadline is released and can continue independently. Either outcome counts as a provisional handoff. A late failure can still occur. An early error leaves history unchanged. If saving history fails after handoff, check the editor before retrying.

The UI blocks duplicate requests during handoff. By default it exits after saving. Keep-open mode allows further launches. Distinct user-data directories support simultaneous profiles. The same profile may reuse an existing editor process and its environment. Avoid concurrent edits to the same working tree. Local profile names, folder separation and installed files cannot verify independent sign-ins. Authenticate only through the official extension.

## Troubleshooting and verification

- If VS Code is missing or invalid, select a trusted Stable executable. Choose Automatic in Settings → VS Code to discard a manual selection.
- For an unavailable project, browse to another folder or reconnect the drive. For missing legacy state, restore both original directories.
- If saving fails, check write access beside the executable. See [recovery](PROFILE_ENGINE.md#recovery) before touching the data files.
- The desktop smoke check used a temporary launcher copy, redirected Windows profile paths, an empty project and an empty extension directory. It exercised creation, restart, picker cancellation, a real isolated Stable window, saved history, keep-open and automatic exit. Exact argument and environment assertions used a controlled child executable.
- Still verify Explorer drag/drop, picker acceptance, extension installation, disabled extensions, simultaneous signed-in profiles, different monitor scaling and long paths on target machines. No authentication was performed.

## Optional profile identification

Settings → VS Code can create a new User/settings.json inside the selected native profile after confirmation. Choose the title, active title bar color or both together. The title uses the profile name, active editor and project. The color uses the current profile color. Later profile edits do not rewrite this file. Existing files including JSONC are preserved. Customize those in VS Code. Legacy and default editor settings are never targeted.
