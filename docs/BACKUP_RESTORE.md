# Portable backup and restore

## Export

In Settings → Backup and restore choose Export metadata, review the selected fields and choose a destination folder. Each export creates a new plaintext JSON file. Review names, descriptions, groups and folder labels for personal information. Never put secrets into these fields. Export stops at text that looks like a token, a password, a web address carrying credentials or a drive or network path, and names the profile or project to edit. Ordinary web links are allowed. A project named after a drive root is exported as "Drive X". Pattern checks cannot identify every private string.

Format `CodexSwitch metadata` version 1 uses a dedicated allowlist. Preferences and app shortcuts are independent. Profile display data includes names, descriptions, avatar symbols and order. Colors, groups, favorites and project pins can be omitted. Project associations, preferred profiles and defaults require both profiles and projects. Associations use archive-local numbers. GitHub usernames and local drive path hints are off by default.

The exporter excludes internal IDs, author details, session selections, recent history, activity timestamps, running editors, command arguments, executable paths, Codex homes, editor storage and authentication data. It reads launcher metadata only. Project files require a separate backup.

## Import

Browse for a JSON file using Preview a backup, or paste its local path first. The reader limits size to 8 MiB, checks UTF-8, schema, field names, values and references, and rejects repeated profile names and duplicate path hints. Review the counts and sample names. Select each project with the arrows and reconnect it using the local folder picker. Merge can skip projects left unconnected, and the confirmation states how many; their associations and defaults are not imported. Replace requires every project to be connected. Hints are display only. Duplicate local destinations are refused. Restoring checks availability again.

- Merge retains matching local profiles, adds missing profiles and combines assignments by locally chosen folder. Existing preferred profiles and defaults take priority. Included global preferences and shortcuts apply in either mode.
- Replace rebuilds included lists. An included project replacement clears old project history and defaults. Profile names match case-insensitively and retain their local IDs and host bindings. New profiles receive new native IDs. Review matches carefully before confirming. Removed entries leave files and host state intact.

Imported preferences disable tray mode and restore both removal prompts. No imported file is executed. Import never launches an editor or signs in.

## Local recovery

Before applying changes the store validates the result and saves a private local checkpoint under `Data/Backups/before-import-*.json`. It also writes `Data/restore.pending` under the store lock. Failed writes attempt rollback. After an interruption the next locked operation retries rollback before normal access. Preserve the files and restore drive access if recovery fails.

A checkpoint contains the previous local Settings and Catalog objects, including private local paths and history. It is separate from the portable import format. To undo a successful import, close all instances, preserve Data, then recover those two objects as settings.json and profiles.json together in a working copy. Test the copy before use. Keep all local recovery files private. The ordinary damaged-file prompt uses the last per-file backups and preserves damaged bytes.
