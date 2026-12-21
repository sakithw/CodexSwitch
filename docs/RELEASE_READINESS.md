# Release readiness · v1.0.0

This historical checklist records the pre-release review. Checked on v0.10.0-dev, Windows 11 x64 at 125% scaling, 22 December 2026. **Verified** means it was run and observed. **Pending** means nobody has confirmed it yet.

## Checklist

| Area | Status | Evidence |
| --- | --- | --- |
| Core functionality | Verified | Automated tests and desktop runs cover profiles, projects, settings, languages, tray launch, automatic exit and restore preview |
| Profile isolation | Verified for folders and environment | Two real VS Code windows received different projects, user data and `CODEX_HOME` |
| Authenticated account isolation | **Pending** | Needs the [manual two-account test](AUTHENTICATION_TEST.md) |
| Live GitHub integration | **Pending** | Offline behavior and simulated responses pass. Real accounts, private repositories, clone and fetch are untested |
| Portable operation | Verified on a local disk | See [portable checks](#portable-checks) |
| Update replacement | Verified with test builds | A test v1.0.1 replaced v1.0.0 at its original path. Settings were unchanged |
| Rollback | Verified in automated tests | A failed start restores the previous executable |
| Performance | Verified on one PC | All targets met. See [measurements](PERFORMANCE.md) |
| Privacy | Verified by review | No telemetry, password prompts or token access |
| Public repository safety | Verified | All commits reviewed. No credentials, signing keys, account data or binaries found |
| Documentation | Ready for review | README, Sinhala guide, release notes and screenshots prepared |
| MIT License | Done | [LICENSE](../LICENSE) |
| GitHub Actions | Ready, never run | Lint passes and pinned actions match their tags. No hosted run has happened |

## Portable checks

Only `CodexSwitch.exe` was copied to each new folder. It ran without administrator rights and imports only `kernel32.dll` directly.

| Case | Result |
| --- | --- |
| Folder names with spaces, Sinhala and other Unicode text | Profile and language saved and restored after restart |
| Moved application folder | Old location shown. **Run separately** keeps the existing profiles, and later starts are direct |
| Second copy | Existing copy detected. Nothing is written before a choice |
| No VS Code, Git or GitHub CLI | Starts, creates profiles and asks for `Code.exe` on launch. Simulated with a test build |
| Project on a missing drive | Launch stops, the project link is kept and recovery options are shown |
| Storage that cannot be created | Clear message, exits and writes nothing elsewhere. Simulated with a blocked `Data` path |
| Physical USB drive | **Pending**, no hardware available |

## Original pre-release checklist

1. Authenticated account isolation remains unverified and is disclosed in the README and release notes.
2. **Have a Sinhala speaker review** the [Sinhala guide](README.si.md) and the main screens.
3. **Get a passing hosted run** of `ci.yml`, then of `release.yml` as a draft.
4. **Owner decisions on GitHub:** make the repository public, merge to `main`, protect `main` and `v*` tags, and turn on private vulnerability reporting. The release workflow refuses to run unless `main` is protected. On a free plan, branch protection needs a public repository.
5. **Set the version** to v1.0.0, add its changelog section and test the published download without signing in.

## Manual testing still useful

These should be done, but do not block the release if the notes stay accurate.

- A clean Windows 10 PC and a Windows 11 PC without developer tools
- Live GitHub sign-in, private repositories, clone and fetch with a test account
- A real USB drive, including removal and a changed drive letter
- High contrast, other display scales, native file pickers and drag and drop

## Known limitations

- The executable is unsigned, so SmartScreen can warn about it.
- A development build cannot replace another copy. Only stable versions can.
- After a move, the start screen suggests reconnecting the drive when **Run separately** is the right choice.

## Optional after v1.0.0

- Clearer wording on the moved-folder screen
- Code signing
