# Updating CodexSwitch

## Check for a release

Open **Settings → Updates** to see versions, last attempt and result. By default an anonymous GitHub check runs when the dashboard loads if at least 24 hours have passed since the last attempt. Disable automatic checking here. **Check for updates** still works manually, subject to GitHub rate limits. There is no scheduled task or service.

GitHub receives a normal HTTPS request including IP address and application version. No accounts, project paths, machine identifiers or analytics are sent. A private repository and a missing release can produce the same result. Work offline and retry later. Preferences and cached release information live in `Data\updates.json`.

Open the dashboard notification for date, size and a plain-text summary. Later defers reminders for a day. Skip applies only to that version. A manual check still shows it. Restore notifications clears both choices.

## Download and replace

1. **Download update** opens [the official latest release](https://github.com/sakithw/CodexSwitch/releases/latest) in your browser. Download `CodexSwitch.exe` to a separate folder. Check the repository and [compare the checksum](RELEASING.md#compare-a-download) before opening it.
2. Only open a file you trust. The downloaded program is already running when it asks for confirmation. These builds are unsigned. Investigate Windows SmartScreen warnings. A matching SHA-256 detects copying errors but cannot establish publisher identity.
3. Review both versions and the full path. Choose **Next location** to cycle through copies or **Locate application** to select an existing executable with its Data folder. Reconnect an unavailable drive and choose **Retry**. A renamed download like `CodexSwitch (1).exe` works.
4. Finish pending tasks and return the existing launcher to the dashboard. Select **Review update**, verify the destination, then **Update**. The old launcher saves preferences and closes when safe. Keep the drive connected. VS Code stays open. The updated launcher starts at the original path. The downloaded file remains in place.
5. **Cancel** exits before replacement. **Run separately** initializes independent portable storage beside the new copy. Use a different folder for each copy. Same or older versions can open the existing launcher. Development builds cannot replace another executable.

## Location and recovery

After successful startup, `%LOCALAPPDATA%\CodexSwitch\instance.json` records paths and versions. Registered paths launch normally. With no record, startup initializes a normal portable copy. For older builds without discovery support, close the launcher, preserve the old executable separately and manually put the trusted new executable at the original path.

If the folder is locked or unavailable, check free space and access, close other launcher copies and retry. Failed initialization triggers one restoration attempt. Open the original path after recovery or interruption to reconcile matching transaction files. If recovery is incomplete, keep `.CodexSwitch-update\previous.exe` and the current executable. Never run unknown backups. With all launcher copies closed, restore a trusted known-good executable at the original name. Preserve Data and existing backups. Ask for assistance if the warning persists.

Replacement leaves shortcuts, profiles, project references, preferences and machine-specific sign-in environments in place. Never share private metadata or authentication files.
