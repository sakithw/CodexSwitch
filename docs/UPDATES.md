# Updating CodexSwitch

Open **Settings → Updates** to see the stable channel, last attempt and latest result. After the dashboard loads, the launcher checks GitHub's public latest release by default if 24 hours have passed since the last attempt. The first launch can make this request. Turn off **Check GitHub automatically every 24 hours** to stop scheduled checks. There is no timer, service or reason to keep the launcher open. **Check for updates** works manually even with scheduling off, subject to rate limits.

GitHub receives a normal HTTPS request including your IP and the application version. The launcher sends no account details, profiles, project paths, machine identifier or analytics. It does not use your GitHub sign-in. Check times, rate limits, notification choices and cached release information live in `Data/updates.json`.

## Install a stable update

1. Review the version, date, size and plain-text summary. Open full notes in your browser if needed. Skip applies to that version only. Later defers reminders for a day. Restore notifications clears both choices.
2. Choose **Update now** and confirm the full download. Cancel stops the operation at the next network boundary. Small signature and checksum files are checked during discovery. The executable requires your approval.
3. Close other CodexSwitch instances in this folder and finish pending operations. Choose **Install and restart** and confirm. Keep the drive connected. VS Code can stay open.

The launcher checks [signed metadata and executable bytes](SIGNING.md). Development builds and builds without a trusted key cannot install. Never bypass a verification failure or rely on a checksum alone.

## Troubleshooting and recovery

- Offline, private repository or no published stable release? Keep working. Retry manually later. Wait for a GitHub rate limit to expire. There is no automatic download retry.
- Use a writable directory with space for the new file, helper, backup and overhead. Keep the original filename `CodexSwitch.exe`. Reconnect removable storage and close other launcher copies before retrying.
- If the new process fails startup, the helper tries to restore and restart the previous executable once. After interruption, start the normal executable once. Matching transaction files are checked before cleanup. Never run leftover helpers or unverified backups.
- If recovery is incomplete, keep `Data` and `.CodexSwitch-update` intact. Close CodexSwitch, obtain the [official stable release](https://github.com/sakithw/CodexSwitch/releases/latest) and verify all five assets using independently trusted [signing information](SIGNING.md). Preserve the old executable separately. Replace only `CodexSwitch.exe` in the same folder. If the directory remains read-only or the recovery warning persists, seek maintainer support before removing anything. Never share private profile data.
