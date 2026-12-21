# Profile engine

`internal/profile` powers the Windows launcher. Startup creates a portable store if absent and loads existing profiles. Profile creation and import require user action.

## Storage and schema

`profile.Open()` uses `os.Executable()` and Windows user folders. It creates the portable store only beside the executable. If that location is unavailable or unwritable, show the error and let the user reconnect the drive or move the app and its Data folder together.

```text
<portable folder>/
  CodexSwitch.exe
  Data/
    settings.json
    profiles.json
    store.lock
    Backups/
      settings.json
      profiles.json
%LOCALAPPDATA%/CodexSwitch/Profiles/<id>/
  codex-home/config.toml
  vscode-data/
%USERPROFILE%/.vscode/extensions/    shared reference
```

Settings support `{"version":1,"keepOpen":true,"theme":"dark"}`. An omitted flag defaults to automatic exit. The optional theme is system, light or dark and defaults to system. The profile backup appears on the first change. Native directories appear on first preparation. Shared extensions are referenced in place. Moving the portable folder carries preferences, including potentially private project paths and usernames. It does not carry the local state tree. Paths may be unavailable on another machine.

Fictional `profiles.json` with optional fields populated

```json
{
  "version": 1,
  "profiles": [{
    "id": "e6539de081d04e1f94aed624953f0b14",
    "type": "native",
    "name": "වැඩ",
    "description": "Demo projects",
    "color": "#2563EB",
    "github": "example-dev",
    "favorite": true,
    "defaultProject": "D:\\Demo",
    "recent": ["D:\\Demo"],
    "created": "2026-12-01T09:00:00Z",
    "updated": "2026-12-02T09:00:00Z",
    "lastLaunched": "2026-12-02T09:00:00Z"
  }]
}
```

IDs are immutable 128-bit random values in lowercase hexadecimal. Names are trimmed, case-insensitively unique Unicode labels. Colors use #RRGGBB. GitHub names are preferences only. Empty descriptions, usernames, project paths, recent lists and unset launch times can be omitted. Timestamps are written in UTC. Legacy entries add a positive decimal string such as `"legacyNumber":"13"`.

## Lifecycle and UI

1. Open the store and call `List` or `Get`. Use `Search` on a snapshot and `Sort` in place by name, optionally grouping favorites first. Run disk operations away from the Win32 message loop. Refresh after changes.
2. Use `Create` or transactional `CreateMany`. Edit only preferences through `Update`, `Rename`, `Favorite` and `SetDefault`. The update callback runs under lock and must not reenter the store. Renaming preserves all paths.
3. Use absolute, clean Windows drive or UNC paths. Use `CheckProject` before opening a folder. Offline folders survive loading. `AddRecent` moves a folder to the front without duplicates. `RemoveRecent` and `ClearRecent` work offline. Pass an empty default to unset it.
4. `Duplicate` copies preferences to a new native ID, omitting history, state and legacy linkage. `Remove` forgets only metadata. State and project files survive. A previous backup may still list the removed profile.
5. `Resolve` calculates paths. `Prepare` creates native directories and installs a complete, flushed config only if absent. Existing configuration is never rewritten. The launcher uses `ChildEnv` and separate directory flags. After handoff, `RecordLaunch` writes history, timestamp and any confirmed default together. A concurrent default change blocks replacement.

See [project management](PROJECT_MANAGEMENT.md) for the optional versioned library section, shared defaults, history migration and removal semantics.

## Legacy preview

`Discover` enumerates immediate directory names in the user home and roaming Code directory. It pairs `%USERPROFILE%\.codex-accountN` with `%APPDATA%\Code\CodexAccountN` by positive number, including numbers beyond two. It reports missing halves and imported status. No authentication files are opened. Only call `Import(number, name)` after selection. Missing pairs and duplicate numbers are rejected. Legacy profiles have no common root. Preparation checks both directories without changing them.

The number refers to the current host's convention. On a different Windows account the same number can refer to a different person. Confirm the resolved paths and identity before future use.

## Recovery

Every store operation takes an exclusive Windows byte-range lock on the same file. Writers reload and validate before applying edits. They save the previous valid catalog, flush a sibling temporary file and replace the destination using Windows rename semantics. The next write discards stale staging data. Keep the lock file in place.

If loading fails, show the error. Never initialize an empty replacement. Offer `Recover` only after confirmation. It validates backups, keeps damaged originals as `*.damaged-*` under Data, and restores missing or invalid metadata. Recovery can lose the most recent change. An unsupported version requires a compatible build. If no usable backup remains, preserve the files for manual repair. The backup shares the drive and cannot protect against drive loss.

## Security boundaries

New native configs request `cli_auth_credentials_store = "keyring"`. [Codex authentication documentation](https://learn.chatgpt.com/docs/auth) describes failure if the OS credential store is unavailable. Existing configs may differ. The engine never signs in, scans credentials or changes the parent environment. Directory separation cannot establish independent credentials. Verify both the extension and CLI with disposable accounts before claiming isolation.

Portable JSON and its backups are unencrypted. Keep secrets out of free text and treat the drive as trusted. The engine has no password, token, cookie or API key fields. It uses no network service, script runtime or background polling.
