# Moving CodexSwitch

1. Exit all launcher windows and keep an unchanged copy of the original metadata. Eject removable storage only after writes finish.
2. Copy the executable to a writable folder. Keep its sibling `Data` folder for continuity on the same trusted machine. For another PC use a [selective export](BACKUP_RESTORE.md) and start with a fresh Data directory. Only transfer the export and executable. Move the projects separately.
3. On the first start after a move, CodexSwitch can show the old location as unavailable. Choose **Run separately** to continue with the moved folder and its existing profiles. Later starts open directly.
4. Open Settings → Diagnostics and refresh. VS Code Stable, the extension, Git and GitHub CLI are detected locally. Use Settings → VS Code to locate Stable if required. Manual selection is saved in `%LOCALAPPDATA%\CodexSwitch\editor.json` outside portable backups. An invalid choice falls back to detection with a startup warning. Choose Automatic to clear it.
5. Reconnect projects in the restore preview. If you retained an existing catalog and a folder moved, use Locate folder when launching it. Check associations before launch.
6. Sign in again through official tools as needed. Review the active GitHub CLI account and local Git identity separately.

Native editor and Codex state live under the Windows user's local application data. Shared extensions, linked legacy folders, keyring entries and Windows credentials stay on their original machine. Linking a numbered legacy folder requires the original local pair. A separate CODEX_HOME alone cannot establish authentication isolation.

The app requires ordinary write access beside its executable. It reports unavailable storage and avoids silently creating a different catalog elsewhere. If a drive disconnects, close the launcher, reconnect it and verify the original folder before retrying. Keep damaged files and pending recovery data together. Do not run as administrator to work around read-only storage.

The current schema adds optional fields to version 1. Older strict readers may reject a newer file. Keep a separate original before upgrading. Remembered window bounds are limited to the work area of the nearest connected monitor on startup. Filter text, local paths and profile selections are private local metadata.
