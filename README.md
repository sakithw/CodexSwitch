# CodexSwitch

**Switch accounts. Keep coding.**

CodexSwitch is an independent, unofficial, free and open-source project planned as a portable native Windows app for organizing Codex profiles and launching separate VS Code environments. It is not affiliated with or endorsed by OpenAI, GitHub, or Microsoft.

## Development status

Early development. The current code is only a basic native window skeleton. Profile management, account authentication, VS Code launching, GitHub integration, localization, and all other planned features are not implemented yet.

## Planned features

- Manage multiple Codex profiles with separate `CODEX_HOME` and VS Code user-data directories.
- Share VS Code extensions and run multiple instances.
- Select projects and remember recent folders.
- Detect dependencies and import safe settings from legacy launchers.
- Use supported authentication mechanisms and optional GitHub account workflows.
- Profile colors, themes, English/Sinhala localization, shortcuts, and credential-free settings backups.
- Optional system tray mode in a future release.

## System requirements

- Windows 10 or 11, x64.
- Developers: current stable Go for Windows x64. Go is not required by users of a future standalone release.
- VS Code and Git will be needed for planned launch and integration features, but are not required by the present skeleton.

## Development and build

Clone the project, install Go, then from PowerShell run:

```powershell
. scripts\build.ps1
```

The command builds `dist\CodexSwitch.exe`. For an optimized release-style binary:

```powershell
.\scripts\release.ps1
```

The release script strips symbols and uses the Windows GUI subsystem. Do not treat size or performance targets as achieved until measured. This project currently has no tests for implemented behavior; the native skeleton has not been built in environments without Go.

## Security

CodexSwitch must not collect ChatGPT passwords, copy raw authentication tokens, put credentials in settings/backups, change global environment variables or Git identity automatically, or remove user projects. Separate `CODEX_HOME` directories alone do not prove authentication isolation. See [SECURITY.md](SECURITY.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). The [roadmap](ROADMAP.md) tracks planned work and acceptance criteria.
