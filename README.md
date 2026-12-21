# CodexSwitch

**Switch accounts. Keep coding.**

CodexSwitch is an independent, unofficial, free and open-source project planned as a portable native Windows app for organizing Codex profiles and launching separate VS Code environments. It is not affiliated with or endorsed by OpenAI, GitHub, or Microsoft.

## Development status

The development build opens a native Windows launcher. It manages local profiles, links existing legacy directories and starts VS Code Stable. The final dashboard is planned for Phase 4.

## First launch

1. Put CodexSwitch.exe in a writable folder. It creates a portable Data directory beside itself.
2. Enter a profile name, choose a color and select **Add as new**. Alternatively, use **Find legacy profiles** and explicitly import a complete pair.
3. Browse for a project, drop one folder or select a recent folder. Check the default option to remember it as your preferred project.
4. Choose **Open VS Code**. Sign in using the official Codex extension in the editor. The launcher normally closes after handoff. Enable **Keep CodexSwitch open after launch** to start another profile.

See the [VS Code guide](docs/VSCODE_INTEGRATION.md) and [profile storage guide](docs/PROFILE_ENGINE.md). A local label does not verify a signed-in account.

## Planned features

- Use supported authentication mechanisms and optional GitHub account workflows.
- Themes, English/Sinhala localization, shortcuts, and credential-free settings backups.
- Optional system tray mode in a future release.

## System requirements

- Windows 10 or 11, x64.
- Developers: current stable Go for Windows x64. Go is not required by users of a future standalone release.
- Standard VS Code Stable for launching. Install the official OpenAI extension for Codex. Git, GitHub CLI and standalone Codex CLI are optional.

## Development and build

Clone the project, install Go, then from PowerShell run:

```powershell
.\scripts\build.ps1
```

The command builds `dist\CodexSwitch.exe`. For an optimized release-style binary:

```powershell
.\scripts\release.ps1
```

The release script strips symbols and uses the Windows GUI subsystem. Run `go test ./...` for the backend tests. See [performance measurements](docs/PERFORMANCE.md) for benchmark commands and limitations.

## Security

CodexSwitch must not collect ChatGPT passwords, copy raw authentication tokens, put credentials in settings/backups, change global environment variables or Git identity automatically, or remove user projects. Separate `CODEX_HOME` directories alone do not prove authentication isolation. See [SECURITY.md](SECURITY.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). The [roadmap](ROADMAP.md) tracks planned work and acceptance criteria.
