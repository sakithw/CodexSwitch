# Settings

![Settings, General section](images/settings.png)

Open the gear or press Ctrl+, on the dashboard. Changes apply immediately except where a Save button is shown. The selected dashboard profile is the target for profile-specific actions.

| Page | What to do |
| --- | --- |
| General | Choose English or Sinhala, startup view, keep-open, tray mode and which selections, window bounds and dashboard filter to remember on close. Reset preferences also clears saved selections and shortcut overrides. |
| Appearance | Choose system, light or dark, one of five accents, compact rows, description visibility, activity, status bar and sorting. High contrast takes priority. Narrow windows keep two rows of controls. |
| Profiles | Confirm removal by default. Personalize group, order (0–99999, ascending), initials or symbol and hex color. Edit names, descriptions, favorites and default folders in the editor. Groups are searchable. |
| Projects | Control removal prompts, open the library or manage recent history. Removing references preserves files. |
| VS Code | Detect Stable, remember Code.exe for this Windows user or return to automatic lookup. Review the shared extension directory. With consent, create a native profile title, color or both in one operation. |
| Codex | Check extension files, open official instructions, install via VS Code or inspect the selected profile. Sign in within the official extension. |
| GitHub | Check Git and CLI availability, review the preferred login or open the GitHub tools. Login preferences cannot select Git credentials. |
| Keyboard shortcuts | Assign three distinct Ctrl combinations to create, search and settings. Restore defaults with one click. |
| Backup and restore | [Export and review metadata](BACKUP_RESTORE.md). |
| Diagnostics | Refresh after reconnecting storage. Copy a report containing version, architecture, OS build, portable storage status, dependency states, schema and counts. Inspect paths separately in profile diagnostics. |
| About | Review the build label, repository, documentation and project status. |

The default shortcuts are Ctrl+N, Ctrl+F and Ctrl+comma. Use N, F, G, K, L, P, J, M, U or comma. Shortcuts operate only inside the launcher. F2 edits, F5 refreshes, Enter activates the focused action and Esc goes back. See [dashboard navigation](UI_DESIGN.md).

## Closing the launcher

Both persistence modes are off by default. A successful handoff exits the launcher. Keep-open leaves the window visible. With tray enabled, Close hides the window and a successful handoff hides it unless keep-open is enabled. Left-click the notification icon to show the window. Right-click opens a native menu with Open CodexSwitch, up to three favorite profiles, up to three recent projects, Settings and Exit completely. While a dialog is open or work is running, the other entries only show the window; Exit always works.

Exit completely asks other launchers from the same executable path on this desktop to quit after active operations finish. It leaves VS Code running. No Windows startup entry or service is installed. If the notification icon cannot be registered the window remains accessible and Close exits.

## Updates

[Updates](UPDATES.md) offers stable release checks, history, skip, reminder and restore controls. The default is an anonymous check on startup when due. Disabling this leaves manual checks available. Scheduling and cached release metadata are local to the installation in `Data/updates.json`, separate from profile transfers.
