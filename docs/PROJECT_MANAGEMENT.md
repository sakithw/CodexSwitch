# Managing projects

## Quick start

1. Choose **Projects** on the dashboard. Use **Add project** to browse or paste an existing folder. A blank display name uses the folder name. Dropping a folder on the library opens the same form.
2. Open the row's **…** menu and choose **Profiles and shortcuts**. Select a profile, then choose **Preferred profile** to enable one-click launch from the project. Repeat with **Assigned to this project** to associate more profiles. Associations are organizational and do not restrict access.
3. Choose **Default project for this profile** to enable one-click launch from the profile card. To choose another folder temporarily, use **Change project → Library → Use project** and confirm the choice. A session choice takes precedence over the default.
4. Choose **Open VS Code**. An unconfigured project asks for a profile. A successful handoff associates that profile with the folder. Sign in only through the official Codex extension. [Account isolation remains pending](AUTHENTICATION_TEST.md).

Search by display name or path. The sort button cycles through name, last opening and favorites first. The star toggles a favorite. **Edit name or folder** shows the editable full path and any recorded handoff time. **Copy full path** places potentially personal information on the clipboard. **Open folder in Explorer** opens the selected directory.

Use Tab and Shift+Tab to reach actions, Enter to activate, and arrow, Home, End and page keys to navigate outside edit fields. Ctrl+F focuses search, Ctrl+N adds a folder, F2 edits a focused row and F5 reloads the library. Escape goes back.

## History and availability

**Recent** opens the global list. Pinning keeps a project visible above normal history even after clearing it. Use the menu to forget a global entry. **History settings** clears global entries or sets a shared limit of 1–1,000 for global and individual profile lists. Reducing it trims the lists after confirmation. **Change project** on each profile manages that profile's own history. Clearing lists preserves library entries, pins and the last successful handoff timestamp.

Paths are compared after cleaning Windows separators and folding case. Mapped drives, junctions and UNC aliases can still represent one folder under different names. Availability is checked on demand on a worker. A disconnected network location can take time to return. Use **Check availability** or attempt launch. **Retry** checks again, **Locate folder** updates matching defaults and histories, and **Remove from library** removes those references after confirmation. Project files stay in place. Existing shortcuts must be recreated after a move.

When another profile's recorded editor process still matches a live process ID and creation time, CodexSwitch offers a choice to continue or cancel. A live process can outlast a folder window. Process reuse, simultaneous first launches and external editors can escape detection. This warning provides no lock. Use separate working directories for concurrent edits. Git worktree management remains outside this phase.

## Discovery

Choose **Discover** and select a parent below a drive or share root. The scan includes the parent and at most three descendant levels, with a budget of 50,000 entries. It checks names for `.git`, `go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`, `pom.xml`, `*.sln` and `*.code-workspace`. It imports containing directories. It skips links, hidden dot directories, common dependency trees, caches and build output. It never reads project file contents.

Review the candidates, select individual folders or toggle all, then choose **Import selected**. Existing references retain their preferences. Cancel or press Escape during discovery. A pending Windows directory operation must return before cancellation completes. Inaccessible subdirectories or an exhausted budget produce a partial-results notice.

## Explorer and shortcuts

Drop one folder on a profile card to choose it for that profile. Dropping onto the dashboard background or executable follows the same flow as a single folder argument. Known projects use their preferred profile or ask for one. Unlisted folders open the add form.

```powershell
.\CodexSwitch.exe "D:\Projects\Example App"
.\CodexSwitch.exe --profile 0123456789abcdef0123456789abcdef "D:\Projects\Example App"
```

The second command uses a fictional profile ID. Use **Profiles and shortcuts → a profile → Create desktop shortcut** for a native Windows link pointing to the current executable, profile ID and folder. Existing links are never overwritten. A link can reveal names and paths. No command interpreter, Explorer registration or background service is required.

## Storage and migration

The version 1 library is an optional section of the portable `Data/profiles.json` catalog. Earlier catalogs are projected into a library on read and persisted on the next successful catalog change. Defaults and recent folders become associations. Global history interleaves earlier profile lists by rank because older metadata lacks individual timestamps. Earlier lists are preserved even if they exceed the initial limit of 20. No preferred account or project time is inferred.

All updates share the profile store lock, validation, flushed temporary file, atomic replacement and [backup recovery procedure](PROFILE_ENGINE.md#recovery). Keep a safe copy of portable metadata before upgrading. Earlier builds with strict field validation may reject the extended catalog. Metadata and backups include private paths in plain text. Keep credentials out of display names. Project contents and authentication state are excluded.
