<div align="center">

<img src="docs/images/logo.png" width="96" alt="CodexSwitch logo">

# CodexSwitch

**Switch accounts. Keep coding.**

A small, portable Windows app that opens your projects in separate VS Code environments for OpenAI Codex.

[![MIT License](https://img.shields.io/badge/license-MIT-5355DB)](LICENSE)
[![Latest release](https://img.shields.io/github/v/release/sakithw/CodexSwitch?label=release&color=5355DB)](https://github.com/sakithw/CodexSwitch/releases)

[**Download Latest Version**](https://github.com/sakithw/CodexSwitch/releases/latest/download/CodexSwitch.exe)

[English](README.md) · [සිංහල](docs/README.si.md)

</div>

> [!IMPORTANT]
> **The first public release is still pending.** The download link starts working once it is published. Until then you can [build from source](#build-from-source).

![CodexSwitch dashboard with five sample profiles](docs/images/dashboard-dark.png)

## What it does

If you use Codex in VS Code for more than one purpose, such as work and personal projects, CodexSwitch keeps a profile for each. A profile remembers its projects and opens VS Code with its own settings folder and its own `CODEX_HOME`. You sign in yourself, inside VS Code, through the official Codex extension.

> [!NOTE]
> Tests confirm that each profile gets separate folders and environment settings. Whether two signed-in Codex accounts stay fully independent **has not been confirmed yet**. See [what is known](docs/AUTHENTICATION.md) and check the active account in each window before you rely on it.

## Features

- **Profiles:** names, colors, favorites, search and a default project for each.
- **Several environments at once:** open different profiles side by side in separate VS Code windows.
- **Project library:** pin, search and reopen projects, and choose which profile opens each one.
- **Optional GitHub and Git tools:** check GitHub CLI accounts, browse and clone repositories, and view local changes.
- **Backup and restore:** move profile names and preferences without including sign-in data.
- **English and Sinhala**, light and dark themes, keyboard shortcuts and an optional system tray icon.
- **Portable:** one executable, with no installer, administrator rights or extra runtime.

| Projects | GitHub |
| --- | --- |
| ![Project library](docs/images/projects.png) | ![GitHub tools](docs/images/github.png) |
| **Light theme** | **Sinhala** |
| ![Dashboard in the light theme](docs/images/dashboard-light.png) | ![Dashboard in Sinhala](docs/images/sinhala.png) |

Screenshots use sample profiles and projects.

## Requirements

- Windows 10 or 11, 64-bit (x64). Testing so far has been on Windows 11.
- [VS Code](https://code.visualstudio.com/) Stable, standard installation.
- The official [Codex extension](https://marketplace.visualstudio.com/items?itemName=openai.chatgpt).
- Optional: [Git for Windows](https://gitforwindows.org/) and [GitHub CLI](https://cli.github.com/).

## Quick start

1. Put `CodexSwitch.exe` in a folder you can write to, such as `D:\Tools\CodexSwitch`. Avoid `Program Files`.
2. Run it. It creates a `Data` folder beside itself for your profiles and settings.
3. Choose **Create first profile**, enter a name and select a project folder.
4. Choose **Open VS Code**, then sign in through the Codex extension in that window.

The executable is not code-signed, so Windows SmartScreen may show a warning. Download it only from [this repository's releases](https://github.com/sakithw/CodexSwitch/releases) and [compare the checksum](docs/RELEASING.md#compare-a-download) first.

### Use several profiles together

CodexSwitch closes after opening VS Code by default. To open more than one profile, turn on **Settings → General → Keep open after launch**, then choose **Open VS Code** on each card. Avoid opening the same project folder from two profiles at once.

![New profile form](docs/images/profiles.png)

### GitHub integration

Profiles and projects work without Git or a GitHub account. The GitHub page contacts GitHub only when you ask. A saved login is a reminder: it never switches accounts or credentials for you. See the [GitHub guide](docs/GITHUB_INTEGRATION.md).

## Updating

CodexSwitch checks for a new release at most once a day and tells you when there is one. You can turn this off in **Settings → Updates**. It never downloads or installs anything by itself.

1. Choose **Download update** and save the new `CodexSwitch.exe` to a different folder, such as Downloads.
2. Open it. It finds your existing copy and shows both versions and the exact location.
3. Choose **Review update**, check the path, then **Update**.

Only the executable is replaced. Your `Data` folder stays where it is, and the previous version is restored if the new one fails to start. See [updates and recovery](docs/UPDATES.md).

![Update confirmation with sample version numbers](docs/images/update.png)

## Backup and moving

- **Same PC:** close CodexSwitch and move its whole folder, including `Data`. On the next start, if it shows the old location, choose **Run separately** to continue with the moved folder.
- **Another PC:** use **Settings → Backup and restore**, then select your project folders again. Sign-ins and project files are not included.

See [backup and restore](docs/BACKUP_RESTORE.md) and [moving CodexSwitch](docs/PORTABILITY.md).

## Privacy and security

- It never asks for your ChatGPT password and never reads or copies sign-in tokens.
- It has no telemetry, account system or background service.
- The daily update check is an ordinary request to GitHub's public API. GitHub sees your IP address and the app version.
- Profile metadata is plain JSON in `Data`. Keep passwords and tokens out of names and descriptions.
- Removing a profile leaves your projects and VS Code data in place.

Read [SECURITY.md](SECURITY.md) for the boundaries and for reporting a vulnerability.

## Troubleshooting

| Problem | Try this |
| --- | --- |
| VS Code shows as missing | **Settings → VS Code → Locate VS Code**, then select Stable `Code.exe`. |
| Codex shows as missing | Install the official extension, then refresh. |
| "Use a writable folder with enough free space" | Move the app out of a protected or full folder. Do not run it as administrator. |
| A project is unavailable | Reconnect the drive, or choose **Locate folder…** if it moved. |
| An old location appears at startup | If you moved the folder, choose **Run separately**. |
| The wrong Codex account appears | Stop and leave both windows signed in, then see [the sign-in notes](docs/AUTHENTICATION.md#troubleshooting). |

Still stuck? [Open an issue](https://github.com/sakithw/CodexSwitch/issues). **Copy safe summary** in a profile's diagnostics gives details without names or paths.

## Build from source

You need Windows x64, [Go](https://go.dev/dl/) 1.26 or later and MinGW's `windres.exe` on `PATH`.

```powershell
git clone https://github.com/sakithw/CodexSwitch.git
cd CodexSwitch
.\scripts\release.ps1
go test ./...
```

The result is `dist\CodexSwitch.exe`. Use `.\scripts\build.ps1` for a development build. There are no third-party Go modules. See the [architecture](docs/ARCHITECTURE.md) and [performance measurements](docs/PERFORMANCE.md).

## Contributing

Bug reports, translations and focused pull requests are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md) and the [roadmap](ROADMAP.md). Sinhala wording in particular would benefit from [native-speaker review](docs/LOCALIZATION.md).

## License

[MIT](LICENSE) © 2026 Sakith Wijesinghe

CodexSwitch is an independent, unofficial project. It is not affiliated with, endorsed by or supported by OpenAI, Microsoft or GitHub. Their product names are used only to describe compatibility.
