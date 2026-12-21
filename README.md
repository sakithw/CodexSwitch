# CodexSwitch

**Switch accounts. Keep coding.**

CodexSwitch is an independent, unofficial, portable native Windows app for organizing Codex profiles and launching separate VS Code environments. It is not affiliated with or endorsed by OpenAI, GitHub, or Microsoft.

## Development status

The v0.10.0-dev dashboard lets you search profiles, filter favorites and launch VS Code Stable. New and duplicated profiles open a setup guide once. Reopen it or choose **Profile diagnostics** from the card menu. See [Dashboard and keyboard controls](docs/UI_DESIGN.md).

**Account isolation remains unverified.** Two temporary VS Code windows received separate project folders, user data and Codex homes. See the [authentication findings](docs/AUTHENTICATION.md) and [manual test](docs/AUTHENTICATION_TEST.md).

## Updates and license

Sakith Wijesinghe distributes CodexSwitch under the [MIT License](LICENSE). The first stable target is v1.0.0. The [stable executable link](https://github.com/sakithw/CodexSwitch/releases/latest/download/CodexSwitch.exe) requires a public release.

By default the dashboard checks public GitHub Releases at most once per 24 hours, starting on first launch. Disable this in **Settings → Updates**. No GitHub login or telemetry is involved. **Download update** opens the [official release page](https://github.com/sakithw/CodexSwitch/releases/latest). Download manually, open the trusted file and confirm the destination before replacing an older version. Development builds cannot perform replacement. Public delivery remains unverified.

See [Updates and recovery](docs/UPDATES.md) and [Releasing](docs/RELEASING.md).

## First launch

1. Put CodexSwitch.exe in a writable folder. It creates a portable Data directory beside itself.
2. Choose **Create first profile**. Enter a name, choose a color and optionally browse for a default project. Alternatively, choose **Import existing profiles** and select a complete pair.
3. Use **Change project** or drop one folder onto its profile card. Select **Set as default** if desired and confirm with **Use project**.
4. Choose **Open VS Code**. Sign in through the official extension in the editor. To start additional profiles, turn on **Keep open after launch** in Settings → General.

See the [VS Code guide](docs/VSCODE_INTEGRATION.md) and [profile storage guide](docs/PROFILE_ENGINE.md). A local label does not verify a signed-in account.

## Project library

Open **Projects** to add or discover folders, search by name or path, and choose a preferred profile for one-click launch. Use **Recent** to pin projects or manage global history. From a profile, choose **Change project → Library**. The [project guide](docs/PROJECT_MANAGEMENT.md) covers keyboard navigation, shortcuts, simultaneous editing warnings and missing folders.

Project metadata shares the portable profile catalog. Back up that catalog before upgrading. Earlier builds may reject the extended schema. Removing a library entry preserves all project files.

## Optional GitHub and Git tools

Scope is limited to OpenAI Codex, VS Code and GitHub. **GitHub** lets you verify CLI accounts on demand, save profile preferences, browse accessible repositories or clone by HTTPS. **Projects → … → Git repository** shows local changes, branch, upstream counts and authors. Fetch, repository-local author changes and worktree creation require explicit confirmation.

Local projects work offline without Git or GitHub CLI. A preferred login never switches credentials. Read the [GitHub integration guide](docs/GITHUB_INTEGRATION.md) before connecting accounts or using private repositories.

## Personalization and portability

Open [Settings](docs/SETTINGS.md) to customize profile cards, shortcuts, themes, startup and optional tray behavior. [English and Sinhala](docs/LOCALIZATION.md) are built in. Windows and external tool messages may use their own language. Manual VS Code selection persists for this Windows user and stays out of portable backups.

Use [Backup and restore](docs/BACKUP_RESTORE.md) to transfer selected metadata. Review free text before sharing and reconnect project folders locally. Read [Moving CodexSwitch](docs/PORTABILITY.md) before changing PCs. Sign-in may be required again.

## System requirements

- Windows 10 or 11, x64.
- Developers need Go 1.26 or later and MinGW GNU windres.exe on PATH for the build scripts. The standalone executable needs neither tool.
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

Both scripts regenerate the original multi-resolution icon and embed it in the Windows binary. The release script strips symbols and uses the GUI subsystem. Run `go test ./...` for the regression suite. See [performance measurements](docs/PERFORMANCE.md) for benchmark commands and limitations.

## Security

CodexSwitch must not collect ChatGPT passwords, copy raw authentication tokens, put credentials in settings/backups, change global environment variables or Git identity automatically, or remove user projects. Separate `CODEX_HOME` directories alone do not prove authentication isolation. See [SECURITY.md](SECURITY.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). The [roadmap](ROADMAP.md) tracks planned work and acceptance criteria.
