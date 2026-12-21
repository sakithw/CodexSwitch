<div align="center">

<img src="docs/images/logo.png" width="96" alt="CodexSwitch logo">

# CodexSwitch

**Switch accounts. Keep coding.**

A lightweight, portable Windows application for managing Codex profiles, VS Code environments, projects and GitHub workflows.

![Windows 10 and 11 x64](https://img.shields.io/badge/Windows-10%20%7C%2011%20x64-0078D4)
[![MIT License](https://img.shields.io/badge/license-MIT-5355DB)](LICENSE)
[![Latest release](https://img.shields.io/github/v/release/sakithw/CodexSwitch?label=release&color=5355DB)](https://github.com/sakithw/CodexSwitch/releases)

[![Download Latest Version](https://img.shields.io/badge/Download_Latest_Version-CodexSwitch.exe-5355DB?style=for-the-badge)](https://github.com/sakithw/CodexSwitch/releases/latest/download/CodexSwitch.exe)

[English](README.md) · [සිංහල](docs/README.si.md)

</div>

[Release history](https://github.com/sakithw/CodexSwitch/releases) · [Report an issue](https://github.com/sakithw/CodexSwitch/issues)

![CodexSwitch dashboard with five sample profiles](docs/images/dashboard-dark.png)

## What it does

If you use Codex in VS Code for more than one purpose, such as work and personal projects, CodexSwitch keeps a profile for each. A profile remembers its projects and opens VS Code with its own settings folder and its own `CODEX_HOME`. You sign in yourself, inside VS Code, through the official Codex extension.

## Known limitations

Independent authenticated Codex sessions and live GitHub account isolation have **not been fully verified**. Separate local folders do not guarantee separate credentials. Check the active account in each VS Code window and GitHub tool. See [authentication boundaries](docs/AUTHENTICATION.md). Testing on Windows 10 and removable drives remains limited.

## Features

- Create local profiles with names, colors, favorites and default projects, or import supported legacy profiles.
- Open a profile's project in one click. Run multiple profiles side by side in separate VS Code environments.
- Search, pin and reopen projects from the library, and choose which profile opens each one.
- Browse GitHub repositories, clone over HTTPS and review local Git changes.
- Back up and restore selected metadata without including sign-in credentials.
- Choose English or Sinhala, light or dark themes, keyboard shortcuts and an optional tray icon.

| Projects | GitHub |
| --- | --- |
| ![Project library](docs/images/projects.png) | ![GitHub tools](docs/images/github.png) |
| **Light theme** | **Sinhala** |
| ![Light dashboard](docs/images/dashboard-light.png) | ![Sinhala dashboard](docs/images/sinhala.png) |

Screenshots show fictional profiles and projects from a development build.

## Requirements

- Windows 10 or 11, 64-bit (x64). Testing so far has been on Windows 11.
- [VS Code](https://code.visualstudio.com/) Stable, standard installation.
- The official [Codex extension](https://marketplace.visualstudio.com/items?itemName=openai.chatgpt).
- Optional: [Git for Windows](https://gitforwindows.org/) and [GitHub CLI](https://cli.github.com/).

## Quick start

1. [Download CodexSwitch.exe](https://github.com/sakithw/CodexSwitch/releases/latest/download/CodexSwitch.exe) and place it in a writable folder. No installer is needed.
2. Run it. It creates a `Data` folder beside itself for your profiles and settings.
3. Choose **Create first profile**, enter a name and select a project folder.
4. Choose **Open VS Code**, then sign in through the Codex extension in that window.

The executable is not code-signed, so Windows SmartScreen may show a warning. Download it only from [this repository's releases](https://github.com/sakithw/CodexSwitch/releases) and [compare the checksum](docs/RELEASING.md#compare-a-download) first. Investigate warnings before proceeding.

### Use several profiles together

CodexSwitch closes after opening VS Code by default. To open more than one profile, turn on **Settings → General → Keep open after launch**, then choose **Open VS Code** on each card. Avoid opening the same project folder from two profiles at once.

![General settings](docs/images/settings.png)

### GitHub integration

Profiles and projects work without Git or a GitHub account. The GitHub page contacts GitHub only when you ask. A saved login is a reminder. It never switches accounts or credentials for you. See the [GitHub guide](docs/GITHUB_INTEGRATION.md).

## Updating

CodexSwitch checks for a new release at most once a day and tells you when there is one. You can turn this off in **Settings → Updates**. It never downloads or installs anything by itself.

1. Choose **Download update** and save the new `CodexSwitch.exe` to a different folder, such as Downloads.
2. Open it. It finds your existing copy and shows both versions and the exact location.
3. Choose **Review update**, check the path, then **Update**.

Only the executable is replaced. Your `Data` folder stays where it is, and the updater attempts to restore the previous version if the new one fails to start. See [updates and recovery](docs/UPDATES.md).

## Backup and moving

- **Same PC:** close CodexSwitch and move its whole folder, including `Data`. On the next start, if it shows the old location, choose **Run separately** to continue with the moved folder.
- **Another PC:** use **Settings → Backup and restore**, then select your project folders again. Sign-ins and project files are not included.

See [backup and restore](docs/BACKUP_RESTORE.md) and [moving CodexSwitch](docs/PORTABILITY.md).

## Privacy and security

- The app stores known launcher paths and versions locally in `%LOCALAPPDATA%\CodexSwitch\instance.json`.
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
